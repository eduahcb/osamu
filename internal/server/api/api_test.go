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
	srv := httptest.NewServer(api.New(context.Background(), board.NewService(st), library.NewService(st), orchestrator.New(st), http.NotFoundHandler()))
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
	call(t, srv, "POST", "/api/repositories", `{"name":"backend","path":"/tmp/backend"}`, 201, &backend)
	call(t, srv, "POST", "/api/repositories", `{"name":"frontend","path":"/tmp/frontend"}`, 201, &frontend)
	call(t, srv, "POST", "/api/repositories", `{"name":"again","path":"/tmp/backend/"}`, 409, nil)

	cols := fmt.Sprintf("/api/boards/%d/columns", board.ID)
	call(t, srv, "POST", cols, `{"name":"A fazer"}`, 201, &todo)
	call(t, srv, "POST", cols, `{"name":"Feito"}`, 201, &done)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", other.ID), `{"name":"X"}`, 201, &foreign)

	cards := fmt.Sprintf("/api/columns/%d/cards", todo.ID)
	call(t, srv, "POST", cards, `{"title":"sem repo"}`, 400, nil)
	call(t, srv, "POST", cards, fmt.Sprintf(`{"title":"um","repository_id":%d}`, backend.ID), 201, &first)
	call(t, srv, "POST", cards, fmt.Sprintf(`{"title":"dois","description":"d","repository_id":%d}`, backend.ID), 201, &second)

	move := fmt.Sprintf("/api/cards/%d/move", second.ID)
	call(t, srv, "POST", move, fmt.Sprintf(`{"column_id":%d,"position":0}`, done.ID), 200, nil)
	call(t, srv, "POST", move, fmt.Sprintf(`{"column_id":%d,"position":0}`, foreign.ID), 400, nil)
	card := fmt.Sprintf("/api/cards/%d", second.ID)
	call(t, srv, "PATCH", card, fmt.Sprintf(`{"title":"dois!","repository_id":%d}`, frontend.ID), 200, nil)
	call(t, srv, "PATCH", card, `{"repository_id":999}`, 400, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/repositories/%d", frontend.ID), "", 409, nil)
	call(t, srv, "POST", fmt.Sprintf("/api/columns/%d/move", done.ID), `{"position":0}`, 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/columns/%d", done.ID), "", 409, nil)

	var got struct {
		Columns []struct {
			Name  string `json:"name"`
			Cards []struct {
				Title        string `json:"title"`
				RepositoryID int64  `json:"repository_id"`
			} `json:"cards"`
		} `json:"columns"`
	}
	call(t, srv, "GET", fmt.Sprintf("/api/boards/%d", board.ID), "", 200, &got)
	summary, _ := json.Marshal(got.Columns)
	want := fmt.Sprintf(`[{"name":"Feito","cards":[{"title":"dois!","repository_id":%d}]},{"name":"A fazer","cards":[{"title":"um","repository_id":%d}]}]`, frontend.ID, backend.ID)
	if string(summary) != want {
		t.Errorf("board = %s\nquero   %s", summary, want)
	}

	call(t, srv, "DELETE", card, "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/columns/%d", done.ID), "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/repositories/%d", frontend.ID), "", 204, nil)
	call(t, srv, "DELETE", "/api/repositories/999", "", 404, nil)
}

func TestErrors(t *testing.T) {
	srv := newServer(t)
	call(t, srv, "POST", "/api/boards", `{"name":""}`, 400, nil)
	call(t, srv, "POST", "/api/repositories", `{"name":"x","path":"relativo"}`, 400, nil)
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
