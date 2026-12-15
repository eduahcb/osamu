package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// boardServer imita a API de quadros e cards, com estado.
type boardServer struct {
	*httptest.Server
	mu       sync.Mutex
	boards   []board
	columns  map[int64][]*column // por quadro
	cards    map[int64]*card
	runs     map[int64]run // por card
	projects []project
	nextCard int64
	busy     map[int64]bool // cards com execução em andamento: não mudam de coluna
}

func newBoardServer(t *testing.T) *boardServer {
	t.Helper()
	b := &boardServer{
		boards: []board{{ID: 1, Name: "Team"}},
		columns: map[int64][]*column{1: {
			{ID: 10, Name: "Todo"}, {ID: 11, Name: "Doing"}, {ID: 12, Name: "Done"},
		}},
		cards:    map[int64]*card{},
		runs:     map[int64]run{},
		projects: []project{{ID: 1, Name: "loja", Origin: "github.com/acme/loja"}, {ID: 2, Name: "api", Origin: "github.com/acme/api"}},
		busy:     map[int64]bool{},
		nextCard: 100,
	}
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+goodKey {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthenticated"}`))
				return
			}
			b.mu.Lock()
			defer b.mu.Unlock()
			h(w, r)
		}
	}
	reply := func(w http.ResponseWriter, status int, v any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, status int, msg string) { reply(w, status, map[string]string{"error": msg}) }

	mux.HandleFunc("GET /api/me", auth(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"id": 1, "name": "Ana", "email": "ana@example.com"})
	}))
	mux.HandleFunc("GET /api/projects", auth(func(w http.ResponseWriter, r *http.Request) { reply(w, 200, b.projects) }))
	mux.HandleFunc("GET /api/boards", auth(func(w http.ResponseWriter, r *http.Request) {
		// Uma página de 2, para provar que a CLI percorre todas.
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		from := min((page-1)*2, len(b.boards))
		to := min(from+2, len(b.boards))
		reply(w, 200, map[string]any{"items": b.boards[from:to], "total": len(b.boards), "page": page, "page_size": 2})
	}))
	mux.HandleFunc("GET /api/boards/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		view := boardView{Runs: []run{}}
		for _, bd := range b.boards {
			if bd.ID == id {
				view.Board = bd
			}
		}
		if view.Board.ID == 0 {
			fail(w, 404, "not found: board")
			return
		}
		for _, col := range b.columns[id] {
			c := column{ID: col.ID, Name: col.Name, Cards: []card{}}
			for pos := 0; pos < len(col.Cards); pos++ {
				c.Cards = append(c.Cards, col.Cards[pos])
			}
			view.Columns = append(view.Columns, c)
		}
		for _, r := range b.runs {
			view.Runs = append(view.Runs, r)
		}
		reply(w, 200, view)
	}))
	mux.HandleFunc("GET /api/cards/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		c, ok := b.cards[id]
		if !ok {
			fail(w, 404, "not found: card")
			return
		}
		reply(w, 200, c)
	}))
	mux.HandleFunc("POST /api/columns/{id}/cards", auth(func(w http.ResponseWriter, r *http.Request) {
		colID, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var in struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			ProjectID   int64  `json:"project_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		for _, cols := range b.columns {
			for _, col := range cols {
				if col.ID != colID {
					continue
				}
				b.nextCard++
				c := card{ID: b.nextCard, BoardID: 1, ColumnID: colID, ProjectID: in.ProjectID, Title: in.Title,
					Description: in.Description, Position: len(col.Cards), CreatedAt: time.Now(), UpdatedAt: time.Now()}
				col.Cards = append(col.Cards, c)
				b.cards[c.ID] = &c
				// A coluna "Doing" tem agente: o card entra na fila.
				if col.Name == "Doing" {
					b.runs[c.ID] = run{ID: c.ID * 10, CardID: c.ID, Kind: "agent", Status: "queued", CreatedAt: time.Now()}
				}
				reply(w, 201, c)
				return
			}
		}
		fail(w, 404, "not found: column")
	}))
	mux.HandleFunc("POST /api/cards/{id}/move", auth(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var in struct {
			ColumnID int64 `json:"column_id"`
			Position int   `json:"position"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		c, ok := b.cards[id]
		if !ok {
			fail(w, 404, "not found: card")
			return
		}
		if b.busy[id] && in.ColumnID != c.ColumnID {
			fail(w, 409, "conflict: the card has a run in progress")
			return
		}
		var dest *column
		for _, col := range b.columns[1] {
			// Tira o card de onde está.
			kept := col.Cards[:0]
			for _, x := range col.Cards {
				if x.ID != id {
					kept = append(kept, x)
				}
			}
			col.Cards = kept
			if col.ID == in.ColumnID {
				dest = col
			}
		}
		if dest == nil {
			fail(w, 404, "not found: column")
			return
		}
		at := max(0, min(in.Position, len(dest.Cards)))
		c.ColumnID = dest.ID
		dest.Cards = append(dest.Cards[:at], append([]card{*c}, dest.Cards[at:]...)...)
		for i := range dest.Cards {
			dest.Cards[i].Position = i
			b.cards[dest.Cards[i].ID].Position = i
		}
		reply(w, 200, b.cards[id])
	}))
	b.Server = httptest.NewServer(mux)
	t.Cleanup(b.Close)
	return b
}

func loggedInTo(t *testing.T, b *boardServer) {
	t.Helper()
	if _, _, err := osamu(t, "", "login", "--server", b.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}
}

func jsonOf[T any](t *testing.T, text string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("not json: %q: %v", text, err)
	}
	return v
}

func TestCardCreateShowMoveList(t *testing.T) {
	isolate(t)
	srv := newBoardServer(t)
	loggedInTo(t, srv)

	// O quadro é o único e a coluna é a primeira; o projeto vem pelo nome.
	out, _, err := osamu(t, "", "card", "create", "Fix login", "-p", "loja", "-d", "the form breaks", "--json")
	if err != nil {
		t.Fatal(err)
	}
	created := jsonOf[cardJSON](t, out)
	if created.Title != "Fix login" || created.Column.Name != "Todo" || created.Board.Name != "Team" ||
		created.Project.Name != "loja" || created.Origin != "github.com/acme/loja" || created.Position != 1 ||
		created.Description != "the form breaks" || created.Run != nil {
		t.Fatalf("created = %+v", created)
	}
	id := strconv.FormatInt(created.ID, 10)

	// Em outra coluna, por nome (sem diferenciar maiúsculas) e pelo id do projeto; a coluna tem agente.
	out, _, err = osamu(t, "", "card", "create", "Add search", "--column", "doing", "--project", "2", "--json")
	if err != nil {
		t.Fatal(err)
	}
	queued := jsonOf[cardJSON](t, out)
	if queued.Column.Name != "Doing" || queued.Run == nil || queued.Run.Status != "queued" {
		t.Fatalf("queued = %+v", queued)
	}

	// show: texto e JSON.
	out, _, _ = osamu(t, "", "card", "show", id)
	for _, want := range []string{"#" + id + " Fix login", "column:  Todo (position 1)", "project: loja", "run:     none yet", "the form breaks"} {
		if !strings.Contains(out, want) {
			t.Errorf("show is missing %q:\n%s", want, out)
		}
	}
	out, _, _ = osamu(t, "", "card", "show", "#"+strconv.FormatInt(queued.ID, 10), "--json")
	if shown := jsonOf[cardJSON](t, out); shown.Run == nil || shown.Run.Status != "queued" || shown.Column.Name != "Doing" {
		t.Fatalf("shown = %+v", shown)
	}

	// move: por nome, e vai para o fim.
	out, _, err = osamu(t, "", "card", "move", id, "--column", "Done", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if moved := jsonOf[cardJSON](t, out); moved.Column.Name != "Done" || moved.Position != 1 {
		t.Fatalf("moved = %+v", moved)
	}
	out, _, _ = osamu(t, "", "card", "move", strconv.FormatInt(queued.ID, 10), "-c", "Done", "--position", "1")
	if !strings.Contains(out, "Moved #") || !strings.Contains(out, "to Done") {
		t.Fatalf("move text = %q", out)
	}
	out, _, _ = osamu(t, "", "card", "show", id, "--json")
	if shown := jsonOf[cardJSON](t, out); shown.Position != 2 {
		t.Fatalf("the first card must now be second, got %d", shown.Position)
	}

	// list: JSON com o estado, filtros por coluna e por status.
	out, _, _ = osamu(t, "", "card", "list", "--json")
	list := jsonOf[struct {
		Board refJSON   `json:"board"`
		Cards []cardRow `json:"cards"`
	}](t, out)
	if list.Board.Name != "Team" || len(list.Cards) != 2 {
		t.Fatalf("list = %+v", list)
	}
	if first := list.Cards[0]; first.Title != "Add search" || first.Column != "Done" || first.Project != "api" || first.Status == nil || *first.Status != "queued" || first.Review != nil {
		t.Fatalf("first row = %+v", first)
	}
	if second := list.Cards[1]; second.Status != nil || second.Project != "loja" {
		t.Fatalf("second row = %+v", second)
	}
	out, _, _ = osamu(t, "", "card", "list", "--status", "none", "--json")
	if filtered := jsonOf[struct{ Cards []cardRow }](t, out); len(filtered.Cards) != 1 || filtered.Cards[0].Title != "Fix login" {
		t.Fatalf("--status none = %s", out)
	}
	out, _, _ = osamu(t, "", "card", "list", "--status", "queued", "--column", "Done")
	if !strings.Contains(out, "Add search") || strings.Contains(out, "Fix login") || !strings.Contains(out, "STATUS") {
		t.Fatalf("filtered table = %q", out)
	}
	out, _, _ = osamu(t, "", "card", "list", "--column", "Todo")
	if !strings.Contains(out, "No cards on Team.") {
		t.Fatalf("empty list = %q", out)
	}
}

func TestCardUsesTheProjectOfTheCurrentClone(t *testing.T) {
	isolate(t)
	srv := newBoardServer(t)
	loggedInTo(t, srv)

	t.Chdir(gitRepo(t, "git@github.com:acme/api.git"))
	out, _, err := osamu(t, "", "card", "create", "From the clone", "--json")
	if err != nil || jsonOf[cardJSON](t, out).Project.Name != "api" {
		t.Fatalf("create = %q, %v", out, err)
	}

	// Um clone que o server não conhece manda cadastrar.
	t.Chdir(gitRepo(t, "git@github.com:acme/unknown.git"))
	_, _, err = osamu(t, "", "card", "create", "x")
	if err == nil || !strings.Contains(err.Error(), "osamu project add") {
		t.Fatalf("unregistered clone: %v", err)
	}
	// Fora de um repositório, pede --project.
	t.Chdir(t.TempDir())
	_, _, err = osamu(t, "", "card", "create", "x")
	if err == nil || !strings.Contains(err.Error(), "--project") {
		t.Fatalf("outside a repo: %v", err)
	}
}

func TestCardNamesAreClearWhenWrongOrAmbiguous(t *testing.T) {
	isolate(t)
	srv := newBoardServer(t)
	srv.boards = append(srv.boards, board{ID: 2, Name: "Team Two"}, board{ID: 3, Name: "Other"})
	srv.columns[2] = []*column{{ID: 20, Name: "Todo"}}
	srv.projects = append(srv.projects, project{ID: 3, Name: "loja", Origin: "github.com/other/loja"})
	loggedInTo(t, srv)

	fails := func(want string, args ...string) {
		t.Helper()
		_, _, err := osamu(t, "", args...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("osamu %s: err = %v, want %q", strings.Join(args, " "), err, want)
		}
	}
	// Vários quadros e nenhum citado: lista as opções (três páginas no server falso).
	fails(`"Other" (id 3)`, "card", "create", "x", "-p", "api")
	// "team" é nome inteiro de um quadro e pedaço de outro: o inteiro vence.
	if _, _, err := osamu(t, "", "card", "create", "x", "-p", "api", "-b", "team"); err != nil {
		t.Errorf("exact board name: %v", err)
	}
	// "t" casa com vários: ambíguo; o id resolve.
	fails("board \"t\" is ambiguous", "card", "list", "-b", "t")
	fails("no board matches", "card", "list", "-b", "nothing")
	fails("no column matches \"Waiting\"", "card", "create", "x", "-p", "api", "-b", "1", "-c", "Waiting")
	// Dois projetos com o mesmo nome: o origin ou o id desfazem.
	fails(`project "loja" is ambiguous`, "card", "create", "x", "-b", "1", "-p", "loja")
	if _, _, err := osamu(t, "", "card", "create", "x", "-b", "1", "-p", "github.com/other/loja"); err != nil {
		t.Errorf("project by origin: %v", err)
	}
	fails("is not a card id", "card", "show", "abc")
	fails("not found: card", "card", "show", "999")
}

func TestCardMoveRefusals(t *testing.T) {
	isolate(t)
	srv := newBoardServer(t)
	loggedInTo(t, srv)
	out, _, _ := osamu(t, "", "card", "create", "x", "-p", "loja", "--json")
	id := strconv.FormatInt(jsonOf[cardJSON](t, out).ID, 10)

	fails := func(want string, args ...string) {
		t.Helper()
		_, _, err := osamu(t, "", args...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("osamu %s: err = %v, want %q", strings.Join(args, " "), err, want)
		}
	}
	fails("--column is required", "card", "move", id)
	fails("--position starts at 1", "card", "move", id, "-c", "Done", "--position", "0")
	fails("no column matches \"Nowhere\"", "card", "move", id, "-c", "Nowhere")

	// O server recusa mudar de coluna com execução em andamento, e a CLI mostra o motivo.
	srv.busy[jsonOf[cardJSON](t, out).ID] = true
	fails("run in progress", "card", "move", id, "-c", "Done")
	// Dentro da mesma coluna, só a posição muda, e isso passa.
	if _, _, err := osamu(t, "", "card", "move", id, "-c", "Todo", "--position", "1"); err != nil {
		t.Errorf("same column: %v", err)
	}
}

func TestCardCommandsNeedALogin(t *testing.T) {
	isolate(t)
	for _, args := range [][]string{{"card", "list"}, {"card", "show", "1"}, {"card", "create", "x"}, {"card", "move", "1", "-c", "a"}} {
		if _, _, err := osamu(t, "", args...); err == nil || !strings.Contains(err.Error(), "osamu login") {
			t.Errorf("osamu %v without login: %v", args, err)
		}
	}
}

func TestCardReviewShowsInTheList(t *testing.T) {
	isolate(t)
	srv := newBoardServer(t)
	loggedInTo(t, srv)
	out, _, _ := osamu(t, "", "card", "create", "Needs review", "-p", "loja", "--json")
	created := jsonOf[cardJSON](t, out)
	srv.runs[created.ID] = run{ID: 7, CardID: created.ID, Kind: "agent", Status: "succeeded", Review: "pending"}

	out, _, _ = osamu(t, "", "card", "list")
	if !strings.Contains(out, "succeeded (review)") {
		t.Fatalf("list = %q", out)
	}
	out, _, _ = osamu(t, "", "card", "show", strconv.FormatInt(created.ID, 10))
	if !strings.Contains(out, "succeeded, waiting for your review") {
		t.Fatalf("show = %q", out)
	}
}
