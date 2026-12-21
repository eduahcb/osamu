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
