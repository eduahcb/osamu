package api_test

import (
	"fmt"
	"net/url"
	"testing"
)

type boardPage struct {
	Items []struct {
		Name string `json:"name"`
	} `json:"items"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

func TestListBoards(t *testing.T) {
	srv := newServer(t)
	for i := 1; i <= 12; i++ {
		call(t, srv, "POST", "/api/boards", fmt.Sprintf(`{"name":"Loja %02d"}`, i), 201, nil)
	}
	call(t, srv, "POST", "/api/boards", `{"name":"100% pronto"}`, 201, nil)

	list := func(query string) boardPage {
		var out boardPage
		call(t, srv, "GET", "/api/boards"+query, "", 200, &out)
		return out
	}

	first := list("")
	if first.Total != 13 || first.Page != 1 || first.PageSize != 10 || len(first.Items) != 10 {
		t.Fatalf("primeira página = %+v", first)
	}
	if first.Items[0].Name != "100% pronto" || first.Items[1].Name != "Loja 12" {
		t.Errorf("quero os mais novos primeiro: %+v", first.Items[:2])
	}
	if second := list("?page=2"); len(second.Items) != 3 || second.Items[2].Name != "Loja 01" {
		t.Errorf("segunda página = %+v", second)
	}
	if past := list("?page=9"); past.Total != 13 || past.Items == nil || len(past.Items) != 0 {
		t.Errorf("além do fim = %+v", past)
	}

	// Parte do nome, sem diferenciar maiúsculas.
	if found := list("?q=" + url.QueryEscape("  loja 1")); found.Total != 3 {
		t.Errorf("busca = %+v", found)
	}
	// Os curingas do ILIKE são texto comum.
	for query, want := range map[string]int{"%": 1, "_": 0, `\`: 0} {
		if found := list("?q=" + url.QueryEscape(query)); found.Total != want {
			t.Errorf("busca por %q = %d, quero %d", query, found.Total, want)
		}
	}

	for _, page := range []string{"0", "-1", "x", "99999999"} {
		call(t, srv, "GET", "/api/boards?page="+page, "", 400, nil)
	}
}
