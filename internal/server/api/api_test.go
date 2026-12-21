package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/server/api"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	st := storetest.Open(t)
	srv := httptest.NewServer(api.New(context.Background(), board.NewService(st), library.NewService(st), orchestrator.New(st), http.NotFoundHandler(), nil))
	t.Cleanup(srv.Close)
	return srv
}

// call faz a requisição, confere o status e decodifica a resposta em out.
func call(t *testing.T, srv *httptest.Server, method, path, body string, status int, out any) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != status {
		t.Fatalf("%s %s = %d, quero %d", method, path, res.StatusCode, status)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}

type id struct {
	ID int64 `json:"id"`
}

func TestKanbanFlow(t *testing.T) {
	srv := newServer(t)

	var board, other, backend, frontend, todo, done, foreign, first, second id
	call(t, srv, "POST", "/api/boards", `{"name":"team"}`, 201, &board)
	call(t, srv, "POST", "/api/boards", `{"name":"other"}`, 201, &other)
	call(t, srv, "POST", "/api/projects", `{"origin":"git@github.com:acme/backend.git"}`, 201, &backend)
	call(t, srv, "POST", "/api/projects", `{"origin":"https://github.com/acme/frontend"}`, 201, &frontend)
	// A mesma URL em outra forma é o mesmo projeto.
	call(t, srv, "POST", "/api/projects", `{"origin":"HTTPS://GitHub.com/acme/backend.git/"}`, 409, nil)

	cols := fmt.Sprintf("/api/boards/%d/columns", board.ID)
	call(t, srv, "POST", cols, `{"name":"A fazer"}`, 201, &todo)
	call(t, srv, "POST", cols, `{"name":"Feito"}`, 201, &done)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", other.ID), `{"name":"X"}`, 201, &foreign)

	cards := fmt.Sprintf("/api/columns/%d/cards", todo.ID)
	call(t, srv, "POST", cards, `{"title":"sem repo"}`, 400, nil)
	call(t, srv, "POST", cards, fmt.Sprintf(`{"title":"um","project_id":%d}`, backend.ID), 201, &first)
	call(t, srv, "POST", cards, fmt.Sprintf(`{"title":"dois","description":"d","project_id":%d}`, backend.ID), 201, &second)

	move := fmt.Sprintf("/api/cards/%d/move", second.ID)
	call(t, srv, "POST", move, fmt.Sprintf(`{"column_id":%d,"position":0}`, done.ID), 200, nil)
	call(t, srv, "POST", move, fmt.Sprintf(`{"column_id":%d,"position":0}`, foreign.ID), 400, nil)
	card := fmt.Sprintf("/api/cards/%d", second.ID)
	call(t, srv, "PATCH", card, fmt.Sprintf(`{"title":"dois!","project_id":%d}`, frontend.ID), 200, nil)
	call(t, srv, "PATCH", card, `{"project_id":999}`, 400, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/projects/%d", frontend.ID), "", 409, nil)
	call(t, srv, "POST", fmt.Sprintf("/api/columns/%d/move", done.ID), `{"position":0}`, 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/columns/%d", done.ID), "", 409, nil)

	var got struct {
		Columns []struct {
			Name  string `json:"name"`
			Cards []struct {
				Title     string `json:"title"`
				ProjectID int64  `json:"project_id"`
			} `json:"cards"`
		} `json:"columns"`
	}
	call(t, srv, "GET", fmt.Sprintf("/api/boards/%d", board.ID), "", 200, &got)
	summary, _ := json.Marshal(got.Columns)
	want := fmt.Sprintf(`[{"name":"Feito","cards":[{"title":"dois!","project_id":%d}]},{"name":"A fazer","cards":[{"title":"um","project_id":%d}]}]`, frontend.ID, backend.ID)
	if string(summary) != want {
		t.Errorf("board = %s\nquero   %s", summary, want)
	}

	call(t, srv, "DELETE", card, "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/columns/%d", done.ID), "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/projects/%d", frontend.ID), "", 204, nil)
	call(t, srv, "DELETE", "/api/projects/999", "", 404, nil)
}

func TestErrors(t *testing.T) {
	srv := newServer(t)
	call(t, srv, "POST", "/api/boards", `{"name":""}`, 400, nil)
	call(t, srv, "POST", "/api/projects", `{"origin":"relativo"}`, 400, nil)
	call(t, srv, "GET", "/api/boards/999", "", 404, nil)
	call(t, srv, "GET", "/api/boards/abc", "", 400, nil)

	res, err := srv.Client().Post(srv.URL+"/api/boards", "text/plain", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Errorf("Content-Type errado = %d, quero 400", res.StatusCode)
	}
}

func TestGetCard(t *testing.T) {
	srv := newServer(t)
	var b, p, col, card struct {
		ID      int64  `json:"id"`
		Title   string `json:"title"`
		BoardID int64  `json:"board_id"`
	}
	call(t, srv, "POST", "/api/boards", `{"name":"team"}`, 201, &b)
	call(t, srv, "POST", "/api/projects", `{"origin":"git@github.com:acme/backend.git"}`, 201, &p)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", b.ID), `{"name":"Todo"}`, 201, &col)
	call(t, srv, "POST", fmt.Sprintf("/api/columns/%d/cards", col.ID), fmt.Sprintf(`{"title":"Fix login","project_id":%d}`, p.ID), 201, &card)

	var got struct {
		ID      int64  `json:"id"`
		Title   string `json:"title"`
		BoardID int64  `json:"board_id"`
	}
	call(t, srv, "GET", fmt.Sprintf("/api/cards/%d", card.ID), "", 200, &got)
	if got.ID != card.ID || got.Title != "Fix login" || got.BoardID != b.ID {
		t.Fatalf("card = %+v", got)
	}
	call(t, srv, "GET", "/api/cards/999999", "", 404, nil)
}

// O card devolve o estado derivado, e quem já lê o card continua lendo o resto.
func TestGetCardHasStatus(t *testing.T) {
	srv := newServer(t)
	var b, p, col, card struct {
		ID int64 `json:"id"`
	}
	call(t, srv, "POST", "/api/boards", `{"name":"team"}`, 201, &b)
	call(t, srv, "POST", "/api/projects", `{"origin":"git@github.com:acme/backend.git"}`, 201, &p)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", b.ID), `{"name":"Todo"}`, 201, &col)
	call(t, srv, "POST", fmt.Sprintf("/api/columns/%d/cards", col.ID), fmt.Sprintf(`{"title":"Fix login","project_id":%d}`, p.ID), 201, &card)

	var got struct {
		Status    string `json:"status"`
		Error     string `json:"error"`
		LastRunID *int64 `json:"last_run_id"`
	}
	call(t, srv, "GET", fmt.Sprintf("/api/cards/%d", card.ID), "", 200, &got)
	if got.Status != "idle" || got.Error != "" || got.LastRunID != nil {
		t.Errorf("card = %+v, quero idle sem execução", got)
	}

	var view struct {
		Columns []struct {
			Cards []struct {
				Status string `json:"status"`
			} `json:"cards"`
		} `json:"columns"`
	}
	call(t, srv, "GET", fmt.Sprintf("/api/boards/%d", b.ID), "", 200, &view)
	if len(view.Columns) != 1 || len(view.Columns[0].Cards) != 1 || view.Columns[0].Cards[0].Status != "idle" {
		t.Errorf("view = %+v", view)
	}
}
