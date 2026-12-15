package api

import (
	"fmt"
	"net/http"
	"slices"
)

// WithCORS deixa o navegador chamar a API só a partir das origens listadas.
// Isso não é autenticação: quem chama sem navegador, como o curl, não é afetado.
func WithCORS(next http.Handler, origins []string) (http.Handler, error) {
	// CORS controla quem LÊ a resposta. Esta proteção recusa a ESCRITA vinda de
	// outra origem antes que ela chegue às rotas.
	protection := http.NewCrossOriginProtection()
	for _, origin := range origins {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("allowed origin %q: %w", origin, err)
		}
	}
	protected := protection.Handler(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A resposta muda conforme a origem, e caches precisam saber disso.
		w.Header().Add("Vary", "Origin")

		if origin := r.Header.Get("Origin"); slices.Contains(origins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			// A sessão é um cookie: sem isto o navegador não o envia nem o guarda.
			w.Header().Set("Access-Control-Allow-Credentials", "true")

			// Preflight: o navegador pergunta antes de enviar JSON, PATCH ou DELETE.
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		protected.ServeHTTP(w, r)
	}), nil
}
