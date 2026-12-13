package api_test

import (
	"fmt"
	"testing"
	"time"
)

func TestSearchSkills(t *testing.T) {
	srv := newServer(t)
	skill := func(name, description string) string {
		return fmt.Sprintf(`{"name":%q,"description":%q,"body":"passos","references":[{"name":"m.md","content":"x"}]}`, name, description)
	}
	var first id
	for i := 1; i <= 11; i++ {
		call(t, srv, "POST", "/api/skills", skill(fmt.Sprintf("plano %02d", i), "como planejar"), 201, &first)
	}
	// Uma versão nova não vira um segundo item na lista.
	call(t, srv, "PUT", fmt.Sprintf("/api/skills/%d", first.ID), skill("plano 11", "novo texto"), 200, nil)

	var out struct {
		Items []struct {
			Name        string     `json:"name"`
			Description string     `json:"description"`
			Version     int        `json:"version"`
			CreatedAt   time.Time  `json:"created_at"`
			References  []struct{} `json:"references"`
		} `json:"items"`
		Total int `json:"total"`
	}
	call(t, srv, "GET", "/api/skills/search?q=PLANO&page=2", "", 200, &out)
	if out.Total != 11 || len(out.Items) != 1 {
		t.Fatalf("segunda página = %+v", out)
	}
	if got := out.Items[0]; got.Version != 2 || got.Description != "novo texto" || got.CreatedAt.IsZero() || len(got.References) != 1 {
		t.Errorf("skill = %+v", got)
	}
	call(t, srv, "GET", "/api/skills/search?page=x", "", 400, nil)
}
