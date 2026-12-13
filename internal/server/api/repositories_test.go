package api_test

import (
	"fmt"
	"net/url"
	"testing"
)

func TestSearchRepositories(t *testing.T) {
	srv := newServer(t)
	for i := 1; i <= 11; i++ {
		body := fmt.Sprintf(`{"name":"repo %02d","path":"/srv/loja/%02d"}`, i, i)
		call(t, srv, "POST", "/api/repositories", body, 201, nil)
	}
	call(t, srv, "POST", "/api/repositories", `{"name":"api_go","path":"/home/eu/backend"}`, 201, nil)

	type page struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
		Total    int `json:"total"`
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
	}
	search := func(query string) page {
		var out page
		call(t, srv, "GET", "/api/repositories/search"+query, "", 200, &out)
		return out
	}

	first := search("")
	if first.Total != 12 || first.Page != 1 || first.PageSize != 10 || len(first.Items) != 10 {
		t.Fatalf("primeira página = %+v", first)
	}
	if first.Items[0].Name != "api_go" || first.Items[1].Name != "repo 01" {
		t.Errorf("quero em ordem de nome: %+v", first.Items[:2])
	}
	if second := search("?page=2"); len(second.Items) != 2 {
		t.Errorf("segunda página = %+v", second)
	}
	// Pelo nome ou pela pasta, sem diferenciar maiúsculas; "_" é texto comum.
	for query, want := range map[string]int{"REPO": 11, "backend": 1, "/loja/1": 2, "_": 1, "%": 0} {
		if found := search("?q=" + url.QueryEscape(query)); found.Total != want {
			t.Errorf("busca por %q = %d, quero %d", query, found.Total, want)
		}
	}
	for _, bad := range []string{"0", "x"} {
		call(t, srv, "GET", "/api/repositories/search?page="+bad, "", 400, nil)
	}

	// A lista completa continua como era, para o campo de escolha dos cards.
	var all []struct{}
	call(t, srv, "GET", "/api/repositories", "", 200, &all)
	if len(all) != 12 {
		t.Errorf("lista completa = %d", len(all))
	}
}
