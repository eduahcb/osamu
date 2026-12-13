package api_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"
)

func TestSearchAgents(t *testing.T) {
	srv := newServer(t)
	agent := func(name, description string) string {
		return fmt.Sprintf(`{"name":%q,"description":%q,"instructions":"faça","tools":["read"]}`, name, description)
	}
	var first id
	for i := 1; i <= 11; i++ {
		call(t, srv, "POST", "/api/agents", agent(fmt.Sprintf("revisor %02d", i), ""), 201, &first)
	}
	call(t, srv, "POST", "/api/agents", agent("arquiteto", "  desenha a solução  "), 201, nil)
	// Uma versão nova não vira um segundo item na lista.
	call(t, srv, "PUT", fmt.Sprintf("/api/agents/%d", first.ID), agent("revisor 11", "lê o diff"), 200, nil)

	type page struct {
		Items []struct {
			Name        string    `json:"name"`
			Description string    `json:"description"`
			Version     int       `json:"version"`
			CreatedAt   time.Time `json:"created_at"`
		} `json:"items"`
		Total    int `json:"total"`
		PageSize int `json:"page_size"`
	}
	search := func(query string) page {
		var out page
		call(t, srv, "GET", "/api/agents/search"+query, "", 200, &out)
		return out
	}

	one := search("")
	if one.Total != 12 || one.PageSize != 10 || len(one.Items) != 10 {
		t.Fatalf("primeira página = %+v", one)
	}
	if got := one.Items[0]; got.Name != "arquiteto" || got.Description != "desenha a solução" || got.CreatedAt.IsZero() {
		t.Errorf("primeiro = %+v", got)
	}
	if two := search("?page=2"); len(two.Items) != 2 || two.Items[1].Version != 2 || two.Items[1].Description != "lê o diff" {
		t.Errorf("segunda página = %+v", two)
	}
	for query, want := range map[string]int{"ARQ": 1, "revisor": 11, "%": 0, "solução": 0} {
		if found := search("?q=" + url.QueryEscape(query)); found.Total != want {
			t.Errorf("busca por %q = %d, quero %d", query, found.Total, want)
		}
	}
	call(t, srv, "GET", "/api/agents/search?page=0", "", 400, nil)
}
