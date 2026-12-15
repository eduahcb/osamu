package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eduahcb/osamu/internal/server/api"
)

func TestCORS(t *testing.T) {
	const allowed = "http://localhost:5173"
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	handler, err := api.WithCORS(ok, []string{allowed})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name, method, origin string
		status               int
		allowOrigin          string
	}{
		{"preflight permitido", "OPTIONS", allowed, 204, allowed},
		{"escrita permitida", "POST", allowed, 200, allowed},
		{"escrita de outro site", "POST", "https://evil.example", 403, ""},
		{"leitura de outro site sem permissão", "GET", "https://evil.example", 200, ""},
		{"fora do navegador", "POST", "", 200, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(c.method, "http://127.0.0.1:8080/api/x", nil)
			if c.origin != "" {
				req.Header.Set("Origin", c.origin)
			}
			if c.method == "OPTIONS" {
				req.Header.Set("Access-Control-Request-Method", "PATCH")
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)

			if res.Code != c.status {
				t.Errorf("status = %d, quero %d", res.Code, c.status)
			}
			if got := res.Header().Get("Access-Control-Allow-Origin"); got != c.allowOrigin {
				t.Errorf("Allow-Origin = %q, quero %q", got, c.allowOrigin)
			}
			// Credenciais (o cookie de sessão) só para a origem permitida.
			wantCreds := ""
			if c.allowOrigin != "" {
				wantCreds = "true"
			}
			if got := res.Header().Get("Access-Control-Allow-Credentials"); got != wantCreds {
				t.Errorf("Allow-Credentials = %q, quero %q", got, wantCreds)
			}
		})
	}

	if _, err := api.WithCORS(ok, []string{"*"}); err == nil {
		t.Error(`"*" deveria ser recusado`)
	}
}
