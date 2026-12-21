package mcp_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/mcp"
)

type directDoer struct {
	base string
	http *http.Client
}

func (d directDoer) Do(ctx context.Context, method, path string, body, out any) (int, error) {
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req, _ := http.NewRequestWithContext(ctx, method, d.base+"/api"+path, r)
	resp, err := d.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if out != nil && resp.StatusCode != http.StatusNoContent {
		json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode, nil
}

// O APIBackend fala os caminhos e os corpos que a API do server espera.
func TestAPIBackendSpeaksTheServerAPI(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.RequestURI()+" "+strings.TrimSpace(string(body)))
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/boards" && r.URL.Query().Get("page") == "1":
			w.Write([]byte(`{"items":[{"id":1,"name":"A"}],"total":2}`))
		case r.Method == "GET" && r.URL.Path == "/api/boards":
			w.Write([]byte(`{"items":[{"id":2,"name":"B"}],"total":2}`))
		case r.Method == "GET" && r.URL.Path == "/api/cards/5":
			w.Write([]byte(`{"id":5,"title":"t","status":"running"}`))
		case r.Method == "POST" && r.URL.Path == "/api/columns/10/cards":
			w.WriteHeader(201)
			w.Write([]byte(`{"id":5}`))
		default:
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(srv.Close)
	b := mcp.NewAPIBackend(directDoer{srv.URL, srv.Client()})
	ctx := context.Background()

	if boards, err := b.Boards(ctx); err != nil || len(boards) != 2 || boards[1].Name != "B" {
		t.Errorf("boards = %v, %v", boards, err)
	}
	if c, err := b.CreateCard(ctx, 10, 7, "t", "d"); err != nil || c.Status != "running" {
		t.Errorf("create = %+v, %v", c, err)
	}
	title := "new"
	if _, err := b.UpdateCard(ctx, 5, mcp.CardChanges{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.MoveCard(ctx, 5, 11, 0); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		b.Approve(ctx, 3), b.RequestChanges(ctx, 3, "more"), b.Cancel(ctx, 3), b.Publish(ctx, 5),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.EditArtifact(ctx, 5, "plan v2.md", "x"); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		`GET /api/boards?page=1 `,
		`GET /api/boards?page=2 `,
		`POST /api/columns/10/cards {"description":"d","project_id":7,"title":"t"}`,
		`PATCH /api/cards/5 {"title":"new"}`,
		`POST /api/cards/5/move {"column_id":11,"position":0}`,
		`POST /api/runs/3/approve {}`,
		`POST /api/runs/3/request-changes {"comment":"more"}`,
		`POST /api/runs/3/cancel {}`,
		`POST /api/cards/5/publish {}`,
		`PUT /api/cards/5/artifacts/plan%20v2.md {"content":"x"}`,
	} {
		if !contains(seen, want) {
			t.Errorf("the server never saw %q; saw %q", want, seen)
		}
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
