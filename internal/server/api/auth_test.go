package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/server/api"
	"github.com/eduahcb/osamu/internal/server/auth"
	"github.com/eduahcb/osamu/internal/server/auth/authtest"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/hub"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

const webURL = "http://web.test"

// loginRig é um server com login, um emissor falso e um "navegador" com cookies.
type loginRig struct {
	t       *testing.T
	srv     *httptest.Server
	st      *store.Store
	service *auth.Service
	issuer  *authtest.Issuer
	browser *http.Client
}

func newLoginRig(t *testing.T, configured bool) *loginRig {
	t.Helper()
	st := storetest.Open(t)
	issuer := authtest.New(t)

	var handler http.Handler
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	t.Cleanup(srv.Close)

	cfg := auth.Config{Issuer: issuer.URL}
	if configured {
		cfg.ClientID, cfg.ClientSecret = authtest.ClientID, authtest.ClientSecret
		cfg.RedirectURL = srv.URL + "/api/auth/google/callback"
	}
	service := auth.NewService(st, cfg)
	runs := orchestrator.New(st)
	runner := hub.Handler(context.Background(), runs, "", func(ctx context.Context, key string) (string, error) {
		u, err := service.AuthenticateKey(ctx, key)
		return u.Email, err
	})
	handler = api.New(context.Background(), board.NewService(st), library.NewService(st), runs,
		runner, &api.Auth{Service: service, WebURL: webURL})

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &loginRig{t: t, srv: srv, st: st, service: service, issuer: issuer, browser: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (r *loginRig) do(method, target string) *http.Response {
	r.t.Helper()
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	resp, err := r.browser.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// start abre o login e devolve o endereço do Google para onde o server mandou.
func (r *loginRig) start() string {
	r.t.Helper()
	resp := r.do("GET", r.srv.URL+"/api/auth/google")
	if resp.StatusCode != http.StatusFound {
		r.t.Fatalf("login status = %d", resp.StatusCode)
	}
	return resp.Header.Get("Location")
}

// signIn faz o caminho todo e devolve a resposta do callback.
func (r *loginRig) signIn(c authtest.Claims) *http.Response {
	r.t.Helper()
	return r.do("GET", r.issuer.Authorize(r.start(), c))
}

func (r *loginRig) me() (int, map[string]any) {
	r.t.Helper()
	resp := r.do("GET", r.srv.URL+"/api/me")
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

var ana = authtest.Claims{Subject: "g-1", Email: "Ana@Example.com", Name: "Ana", Picture: "http://img/ana", EmailVerified: true}

func TestLoginFlow(t *testing.T) {
	r := newLoginRig(t, true)

	if status, _ := r.me(); status != http.StatusUnauthorized {
		t.Fatalf("/api/me without a session = %d, want 401", status)
	}

	auth := r.start()
	if !strings.HasPrefix(auth, r.issuer.URL+"/authorize") {
		t.Fatalf("redirected to %s", auth)
	}
	q := func() url.Values { u, _ := url.Parse(auth); return u.Query() }()
	if q.Get("code_challenge_method") != "S256" || q.Get("state") == "" || q.Get("nonce") == "" {
		t.Fatalf("the authorization request misses PKCE, state or nonce: %s", auth)
	}

	resp := r.do("GET", r.issuer.Authorize(auth, ana))
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != webURL+"/dashboard" {
		t.Fatalf("callback = %d to %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	var session *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "osamu_session" {
			session = c
		}
	}
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteLaxMode || session.Value == "" {
		t.Fatalf("session cookie = %+v", session)
	}

	status, body := r.me()
	if status != http.StatusOK || body["email"] != "ana@example.com" || body["name"] != "Ana" {
		t.Fatalf("/api/me = %d %v", status, body)
	}
	firstID := body["id"]

	// Sair apaga a sessão no server, não só o cookie do navegador.
	stale := &http.Cookie{Name: "osamu_session", Value: session.Value}
	if resp := r.do("POST", r.srv.URL+"/api/auth/logout"); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout = %d", resp.StatusCode)
	}
	if status, _ := r.me(); status != http.StatusUnauthorized {
		t.Fatalf("/api/me after logout = %d, want 401", status)
	}
	req, _ := http.NewRequest("GET", r.srv.URL+"/api/me", nil)
	req.AddCookie(stale)
	replay, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer replay.Body.Close()
	if replay.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a logged out token still works: %d", replay.StatusCode)
	}

	// Entrar de novo é a mesma pessoa; o perfil acompanha o Google.
	again := ana
	again.Name = "Ana Maria"
	if resp := r.signIn(again); resp.Header.Get("Location") != webURL+"/dashboard" {
		t.Fatalf("second login = %s", resp.Header.Get("Location"))
	}
	status, body = r.me()
	if status != http.StatusOK || body["id"] != firstID || body["name"] != "Ana Maria" {
		t.Fatalf("second login /api/me = %d %v", status, body)
	}
}

func TestLoginKeepsTheUserWhenTheEmailChanges(t *testing.T) {
	r := newLoginRig(t, true)
	r.signIn(ana)
	_, first := r.me()

	moved := ana
	moved.Email = "ana@new.example.com"
	r.signIn(moved)
	status, second := r.me()
	if status != http.StatusOK || second["id"] != first["id"] || second["email"] != "ana@new.example.com" {
		t.Fatalf("the account (sub) must identify the user, got %v then %v", first, second)
	}
}

func TestLoginRefusals(t *testing.T) {
	denied := webURL + "/?error=login_denied"
	cases := []struct {
		name   string
		claims authtest.Claims
		want   string
	}{
		{"email not verified", authtest.Claims{Subject: "g-2", Email: "x@example.com", Name: "X"}, denied},
		{"wrong nonce", func() authtest.Claims { c := ana; c.Nonce = "forged"; return c }(), denied},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newLoginRig(t, true)
			resp := r.signIn(tc.claims)
			if got := resp.Header.Get("Location"); got != tc.want {
				t.Fatalf("redirected to %q, want %q", got, tc.want)
			}
			if status, _ := r.me(); status != http.StatusUnauthorized {
				t.Fatalf("a refused login created a session: %d", status)
			}
		})
	}
}

func TestCallbackChecksState(t *testing.T) {
	r := newLoginRig(t, true)
	callback := r.issuer.Authorize(r.start(), ana)
	u, _ := url.Parse(callback)
	q := u.Query()
	q.Set("state", "forged")
	u.RawQuery = q.Encode()

	resp := r.do("GET", u.String())
	if got := resp.Header.Get("Location"); got != webURL+"/?error=login_denied" {
		t.Fatalf("forged state redirected to %q", got)
	}
	if status, _ := r.me(); status != http.StatusUnauthorized {
		t.Fatalf("forged state created a session: %d", status)
	}
}

func TestCallbackWithoutTheFlowCookie(t *testing.T) {
	r := newLoginRig(t, true)
	callback := r.issuer.Authorize(r.start(), ana)

	// Outro navegador, sem o cookie que o login deixou no primeiro.
	other := newLoginRig(t, true)
	other.browser.Jar, _ = cookiejar.New(nil)
	u, _ := url.Parse(callback)
	resp := other.do("GET", r.srv.URL+u.RequestURI())
	if got := resp.Header.Get("Location"); got != webURL+"/?error=login_expired" {
		t.Fatalf("redirected to %q", got)
	}
}

func TestUserCanceledAtGoogle(t *testing.T) {
	r := newLoginRig(t, true)
	r.start()
	resp := r.do("GET", r.srv.URL+"/api/auth/google/callback?error=access_denied")
	if got := resp.Header.Get("Location"); got != webURL+"/?error=login_denied" {
		t.Fatalf("redirected to %q", got)
	}
}

func TestLoginNotConfigured(t *testing.T) {
	r := newLoginRig(t, false)
	resp := r.do("GET", r.srv.URL+"/api/auth/google")
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if resp.StatusCode != http.StatusServiceUnavailable || !strings.Contains(body["error"], "OSAMU_GOOGLE_CLIENT_ID") {
		t.Fatalf("status %d, body %v", resp.StatusCode, body)
	}
}

func TestForgedSessionCookie(t *testing.T) {
	r := newLoginRig(t, true)
	req, _ := http.NewRequest("GET", r.srv.URL+"/api/me", nil)
	req.AddCookie(&http.Cookie{Name: "osamu_session", Value: "not-a-real-token"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestAPIRequiresASession(t *testing.T) {
	r := newLoginRig(t, true)
	// Cada rota da API que o app usa: sem sessão, 401; com, passa.
	paths := []string{"/api/boards", "/api/projects", "/api/agents", "/api/skills", "/api/stream"}
	for _, path := range paths {
		if resp := r.do("GET", r.srv.URL+path); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("GET %s without a session = %d, want 401", path, resp.StatusCode)
		}
	}
	if resp := r.do("POST", r.srv.URL+"/api/cards/1/publish"); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("POST without a session = %d, want 401", resp.StatusCode)
	}
	// O runner não usa a sessão: ele confere a própria chave, com a própria resposta.
	resp := r.do("GET", r.srv.URL+"/api/runner/ws")
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(body), "runner credentials") {
		t.Errorf("runner route = %d %q, want its own 401", resp.StatusCode, body)
	}

	r.signIn(ana)
	if resp := r.do("GET", r.srv.URL+"/api/boards"); resp.StatusCode != http.StatusOK {
		t.Errorf("GET /api/boards with a session = %d, want 200", resp.StatusCode)
	}
}
