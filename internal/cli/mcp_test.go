package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPNeedsALogin(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "mcp"); err != ErrNotLoggedIn {
		t.Errorf("err = %v, want ErrNotLoggedIn", err)
	}
}

func TestCardCommandsAreGone(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "card", "list"); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("err = %v, want unknown command", err)
	}
}

// O comando de verdade, como um assistente o inicia: processo filho, protocolo no stdin e stdout,
// e a API do server do outro lado.
func TestMCPServesTheBoardsOverStdio(t *testing.T) {
	var gotAuth string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/api/me":
			json.NewEncoder(w).Encode(map[string]any{"id": 1, "name": "Ana", "email": "ana@example.com"})
		case "/api/boards":
			json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": 1, "name": "Team"}}, "total": 1, "page_size": 20})
		case "/api/boards/1":
			json.NewEncoder(w).Encode(map[string]any{
				"board": map[string]any{"id": 1, "name": "Team"},
				"columns": []map[string]any{{"id": 10, "name": "Todo", "cards": []map[string]any{
					{"id": 100, "title": "Fix login", "status": "idle"},
				}}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)

	bin := filepath.Join(t.TempDir(), "osamu")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/osamu").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := isolate(t)
	if _, _, err := osamu(t, "", "login", "--server", api.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.Command(bin, "mcp")
	cmd.Env = append(cmd.Environ(), "OSAMU_HOME="+home)
	session, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) < 10 {
		t.Fatalf("tools = %d, %v", len(tools.Tools), err)
	}
	res, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "get_board"})
	if err != nil || res.IsError {
		t.Fatalf("get_board: %v, %+v", err, res)
	}
	data, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(data), "Fix login") {
		t.Errorf("board = %s", data)
	}
	if gotAuth != "Bearer "+goodKey {
		t.Errorf("the server received %q, want the saved key", gotAuth)
	}
}

func TestMCPCheckTellsWhatIsMissing(t *testing.T) {
	// Sem login: diz como entrar e falha.
	isolate(t)
	out, _, err := osamu(t, "", "mcp", "--check")
	if err == nil || !strings.Contains(plainText(out), "Not signed in: run `osamu init`") {
		t.Fatalf("without login: err %v\n%s", err, out)
	}

	// Com login e o Claude Code já ligado: tudo certo, e nada foi mudado.
	srv := newFakeServer(t)
	if _, _, err := osamu(t, "", "login", "--server", srv.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}
	calls := fakeClaude(t, true, nil)
	out, _, err = osamu(t, "", "mcp", "--check")
	text := plainText(out)
	if err != nil || !strings.Contains(text, "Signed in as Ana at "+srv.URL) || !strings.Contains(text, "The server answers") ||
		!strings.Contains(text, "Claude Code has the osamu MCP server") {
		t.Fatalf("all good: err %v\n%s", err, out)
	}
	for _, c := range *calls {
		if c[0] != "get" {
			t.Errorf("--check changed something: claude %v", c)
		}
	}

	// Claude Code sem o servidor: avisa e mostra o comando, sem falhar nem registrar.
	calls = fakeClaude(t, false, nil)
	out, _, err = osamu(t, "", "mcp", "--check")
	if err != nil || !strings.Contains(plainText(out), "Run: claude mcp add --scope user osamu -- osamu mcp") || len(*calls) != 1 {
		t.Fatalf("not registered: err %v, calls %v\n%s", err, *calls, out)
	}

	// Sem o Claude Code: é um aviso, não um erro.
	isolateClaude := func() { claudeInstalled = func() bool { return false } }
	isolateClaude()
	out, _, err = osamu(t, "", "mcp", "--check")
	if err != nil || !strings.Contains(plainText(out), "Claude Code was not found") {
		t.Fatalf("no claude: err %v\n%s", err, out)
	}
}

func TestMCPCheckFailsWhenTheServerIsGoneOrRejectsTheKey(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	if _, _, err := osamu(t, "", "login", "--server", srv.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}
	if err := SaveCredentials(Credentials{Server: srv.URL, Key: "osu_revogada"}); err != nil {
		t.Fatal(err)
	}
	out, _, err := osamu(t, "", "mcp", "--check")
	if err == nil || !strings.Contains(plainText(out), "rejected your key") {
		t.Fatalf("rejected: err %v\n%s", err, out)
	}

	if err := SaveCredentials(Credentials{Server: srv.URL, Key: goodKey}); err != nil {
		t.Fatal(err)
	}
	srv.Close()
	out, _, err = osamu(t, "", "mcp", "--check")
	if err == nil || !strings.Contains(plainText(out), "The server does not answer") {
		t.Fatalf("gone: err %v\n%s", err, out)
	}
}

func TestMCPCheckJSON(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	if _, _, err := osamu(t, "", "login", "--server", srv.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}
	fakeClaude(t, false, nil)
	out, _, err := osamu(t, "", "mcp", "--json")
	if err != nil {
		t.Fatal(err)
	}
	got := jsonOf[mcpCheck](t, out)
	if !got.SignedIn || !got.Reachable || got.User != "Ana" || got.Claude != "not-registered" ||
		got.Fix != "claude mcp add --scope user osamu -- osamu mcp" || got.Error != "" {
		t.Fatalf("check = %+v", got)
	}
}

// O Claude Code inicia o servidor na pasta em que foi aberto: o repositório dela vira o projeto padrão.
func TestMCPKnowsTheProjectOfTheFolderItStartsIn(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/me":
			json.NewEncoder(w).Encode(map[string]any{"id": 1, "name": "Ana", "email": "ana@example.com"})
		case "/api/projects":
			json.NewEncoder(w).Encode([]map[string]any{
				{"id": 7, "name": "shop", "origin": "github.com/acme/shop"},
				{"id": 8, "name": "blog", "origin": "github.com/acme/blog"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(api.Close)

	bin := filepath.Join(t.TempDir(), "osamu")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/osamu").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := isolate(t)
	if _, _, err := osamu(t, "", "login", "--server", api.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}

	current := func(dir string) any {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.Command(bin, "mcp")
		cmd.Dir, cmd.Env = dir, append(cmd.Environ(), "OSAMU_HOME="+home)
		session, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer session.Close()
		res, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "list_projects"})
		if err != nil || res.IsError {
			t.Fatalf("list_projects: %v, %+v", err, res)
		}
		out := res.StructuredContent.(map[string]any)
		if cur, ok := out["current"].(map[string]any); ok {
			return cur["name"]
		}
		return nil
	}
	repo := func(origin string) string {
		dir := t.TempDir()
		for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", origin}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		return dir
	}

	if got := current(repo("git@github.com:acme/blog.git")); got != "blog" {
		t.Errorf("a registered repository: current = %v, want blog", got)
	}
	if got := current(repo("https://github.com/acme/new-repo")); got != nil {
		t.Errorf("an unregistered repository: current = %v, want none", got)
	}
	if got := current(t.TempDir()); got != nil {
		t.Errorf("a folder that is not a repository: current = %v, want none", got)
	}
}
