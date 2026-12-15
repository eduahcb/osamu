package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/server/auth"
)

const (
	sessionCookie = "osamu_session"
	// O cookie do login só vive entre sair para o Google e voltar.
	flowCookie = "osamu_oauth"
	flowTTL    = 10 * time.Minute
)

// Auth liga o login à API.
type Auth struct {
	Service *auth.Service
	// WebURL é a tela, para onde o navegador volta depois do Google.
	WebURL string
	// Secure marca os cookies como "só por HTTPS". Ligue quando a URL for https.
	Secure bool
}

type (
	userKey   struct{}
	viaKeyKey struct{}
)

// viaKey diz se a requisição entrou com uma chave de API, e não com a sessão.
func viaKey(ctx context.Context) bool {
	v, _ := ctx.Value(viaKeyKey{}).(bool)
	return v
}

// userFrom devolve quem está logado numa rota atrás do requireUser.
func userFrom(ctx context.Context) (auth.User, bool) {
	u, ok := ctx.Value(userKey{}).(auth.User)
	return u, ok
}

// requireUser responde 401 a quem não tem sessão nem chave de API e passa o
// usuário adiante. Se vier "Authorization: Bearer", só a chave vale: uma chave
// ruim não cai para o cookie.
func (a *Auth) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if header := r.Header.Get("Authorization"); header != "" {
			key, ok := strings.CutPrefix(header, "Bearer ")
			if !ok {
				reply(w, 0, nil, auth.ErrUnauthenticated)
				return
			}
			user, err := a.Service.AuthenticateKey(ctx, strings.TrimSpace(key))
			if err != nil {
				reply(w, 0, nil, err)
				return
			}
			ctx = context.WithValue(context.WithValue(ctx, userKey{}, user), viaKeyKey{}, true)
			next(w, r.WithContext(ctx))
			return
		}

		var token string
		if c, err := r.Cookie(sessionCookie); err == nil {
			token = c.Value
		}
		user, renewed, err := a.Service.Authenticate(ctx, token)
		if err != nil {
			reply(w, 0, nil, err)
			return
		}
		if !renewed.IsZero() {
			a.setSession(w, token, renewed)
		}
		next(w, r.WithContext(context.WithValue(ctx, userKey{}, user)))
	}
}

func (a *Auth) setSession(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: a.Secure, SameSite: http.SameSiteLaxMode,
	})
}

func (a *Auth) clear(w http.ResponseWriter, name, path string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Path: path, MaxAge: -1,
		HttpOnly: true, Secure: a.Secure, SameSite: http.SameSiteLaxMode,
	})
}

// webRedirect leva o navegador de volta à tela, com o motivo quando algo falhou.
func (a *Auth) webRedirect(w http.ResponseWriter, r *http.Request, path, problem string) {
	target := strings.TrimRight(a.WebURL, "/") + path
	if problem != "" {
		target += "?" + url.Values{"error": {problem}}.Encode()
	}
	http.Redirect(w, r, target, http.StatusFound)
}

// login manda a pessoa para o Google, guardando num cookie o que o callback confere.
func (a *Auth) login(w http.ResponseWriter, r *http.Request) {
	start, err := a.Service.Begin(r.Context())
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: flowCookie, Value: start.State + "." + start.Verifier + "." + start.Nonce,
		Path: "/api/auth", MaxAge: int(flowTTL.Seconds()),
		HttpOnly: true, Secure: a.Secure, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, start.URL, http.StatusFound)
}

// callback recebe a pessoa de volta do Google.
func (a *Auth) callback(w http.ResponseWriter, r *http.Request) {
	a.clear(w, flowCookie, "/api/auth")

	if r.URL.Query().Get("error") != "" {
		a.webRedirect(w, r, "/", "login_denied")
		return
	}
	c, err := r.Cookie(flowCookie)
	if err != nil {
		a.webRedirect(w, r, "/", "login_expired")
		return
	}
	state, rest, _ := strings.Cut(c.Value, ".")
	verifier, nonce, _ := strings.Cut(rest, ".")
	got := r.URL.Query().Get("state")
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(got)) != 1 {
		a.webRedirect(w, r, "/", "login_denied")
		return
	}

	user, err := a.Service.Complete(r.Context(), r.URL.Query().Get("code"), verifier, nonce)
	switch {
	case errors.Is(err, auth.ErrDenied):
		slog.Warn("login denied", "error", err)
		a.webRedirect(w, r, "/", "login_denied")
		return
	case err != nil:
		slog.Error("login failed", "error", err)
		a.webRedirect(w, r, "/", "login_failed")
		return
	}

	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	token, expires, err := a.Service.NewSession(r.Context(), user.ID, host, r.UserAgent())
	if err != nil {
		slog.Error("create session", "error", err)
		a.webRedirect(w, r, "/", "login_failed")
		return
	}
	a.setSession(w, token, expires)
	a.webRedirect(w, r, "/dashboard", "")
}

func (a *Auth) me(w http.ResponseWriter, r *http.Request) {
	user, _ := userFrom(r.Context())
	respond(w, http.StatusOK, user)
}

func (a *Auth) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Service.Logout(r.Context(), c.Value); err != nil {
			reply(w, 0, nil, err)
			return
		}
	}
	a.clear(w, sessionCookie, "/")
	w.WriteHeader(http.StatusNoContent)
}
