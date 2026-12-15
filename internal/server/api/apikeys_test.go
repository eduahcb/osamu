package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"net/http/cookiejar"

	"github.com/coder/websocket"

	"github.com/eduahcb/osamu/internal/server/auth/authtest"
)

// call faz uma chamada JSON com o navegador (cookie) ou, se bearer não for vazio, só com a chave.
func (r *loginRig) call(method, path, bearer, body string) (int, map[string]any) {
	r.t.Helper()
	req, err := http.NewRequest(method, r.srv.URL+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	client := r.browser
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// newKey cria uma chave pela sessão do navegador.
func (r *loginRig) newKey(name string, days any) (id int64, secret string) {
	r.t.Helper()
	body, _ := json.Marshal(map[string]any{"name": name, "expires_in_days": days})
	status, out := r.call("POST", "/api/api-keys", "", string(body))
	if status != http.StatusCreated {
		r.t.Fatalf("create key = %d %v", status, out)
	}
	return int64(out["id"].(float64)), out["key"].(string)
}

func TestAPIKeyLifecycle(t *testing.T) {
	r := newLoginRig(t, true)
	if status, _ := r.call("GET", "/api/api-keys", "", ""); status != http.StatusUnauthorized {
		t.Fatalf("list without login = %d", status)
	}
	r.signIn(ana)

	id, secret := r.newKey("laptop", 90)
	if !strings.HasPrefix(secret, "osu_") || len(secret) < 40 {
		t.Fatalf("key = %q", secret)
	}

	// A chave inteira só aparece na criação.
	status, _ := r.call("GET", "/api/api-keys", "", "")
	resp := r.do("GET", r.srv.URL+"/api/api-keys")
	var list []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil || status != http.StatusOK {
		t.Fatalf("list = %d %v", status, err)
	}
	if len(list) != 1 || list[0]["name"] != "laptop" || list[0]["last4"] != secret[len(secret)-4:] || list[0]["expires_at"] == nil {
		t.Fatalf("list = %v", list)
	}
	if _, has := list[0]["key"]; has {
		t.Fatal("the list exposes the key")
	}

	// O banco guarda só o hash.
	rows, err := r.st.Queries().ListAPIKeys(context.Background(), int64(r.meID()))
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %v %v", rows, err)
	}
	if bytes.Contains(rows[0].KeyHash, []byte(secret)) || rows[0].Last4 != secret[len(secret)-4:] || len(rows[0].KeyHash) != 32 {
		t.Fatalf("the database must keep only the hash: %+v", rows[0])
	}

	// Sem cookie, a chave autentica.
	status, me := r.call("GET", "/api/me", secret, "")
	if status != http.StatusOK || me["email"] != "ana@example.com" {
		t.Fatalf("/api/me with the key = %d %v", status, me)
	}
	rows, _ = r.st.Queries().ListAPIKeys(context.Background(), int64(r.meID()))
	if rows[0].LastUsedAt == nil {
		t.Fatal("last use was not recorded")
	}

	// Revogada, deixa de valer.
	if status, _ := r.call("DELETE", "/api/api-keys/"+strconv.FormatInt(id, 10), "", ""); status != http.StatusNoContent {
		t.Fatalf("revoke = %d", status)
	}
	if status, _ := r.call("GET", "/api/me", secret, ""); status != http.StatusUnauthorized {
		t.Fatalf("revoked key = %d, want 401", status)
	}
	if status, _ := r.call("DELETE", "/api/api-keys/"+strconv.FormatInt(id, 10), "", ""); status != http.StatusNotFound {
		t.Fatalf("revoke twice = %d, want 404", status)
	}
}

// newLoginRigOn é outro navegador (outro jar de cookies) no mesmo server.
func newLoginRigOn(t *testing.T, r *loginRig) *loginRig {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	other := *r
	other.t = t
	other.browser = &http.Client{Jar: jar, CheckRedirect: r.browser.CheckRedirect}
	return &other
}

func authClaims(sub, email, name string) authtest.Claims {
	return authtest.Claims{Subject: sub, Email: email, Name: name, EmailVerified: true}
}

func (r *loginRig) meID() float64 {
	_, me := r.me()
	return me["id"].(float64)
}

func TestAPIKeyRefusals(t *testing.T) {
	r := newLoginRig(t, true)
	r.signIn(ana)
	_, secret := r.newKey("ci", nil)

	if status, _ := r.call("GET", "/api/me", secret, ""); status != http.StatusOK {
		t.Fatalf("a key that never expires = %d", status)
	}

	// Vencida.
	soon := time.Now().Add(300 * time.Millisecond)
	_, expired, err := r.service.CreateKey(context.Background(), int64(r.meID()), "old", &soon)
	if err != nil {
		t.Fatal(err)
	}
	if status, _ := r.call("GET", "/api/me", expired, ""); status != http.StatusOK {
		t.Fatalf("a key before its expiration = %d", status)
	}
	time.Sleep(400 * time.Millisecond)
	for name, bearer := range map[string]string{
		"expired":   expired,
		"unknown":   "osu_" + strings.Repeat("a", 43),
		"no prefix": "not-a-key",
	} {
		if status, _ := r.call("GET", "/api/me", bearer, ""); status != http.StatusUnauthorized {
			t.Errorf("%s key = %d, want 401", name, status)
		}
	}

	// Uma chave ruim não cai para o cookie, que está válido neste navegador.
	req, _ := http.NewRequest("GET", r.srv.URL+"/api/me", nil)
	req.Header.Set("Authorization", "Bearer osu_nope")
	resp, err := r.browser.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad key with a valid cookie = %d, want 401", resp.StatusCode)
	}

	// Chave não gerencia chaves.
	if status, _ := r.call("POST", "/api/api-keys", secret, `{"name":"x"}`); status != http.StatusForbidden {
		t.Fatalf("a key creating keys = %d, want 403", status)
	}
	if status, _ := r.call("GET", "/api/api-keys", secret, ""); status != http.StatusForbidden {
		t.Fatalf("a key listing keys = %d, want 403", status)
	}
}

func TestAPIKeyValidation(t *testing.T) {
	r := newLoginRig(t, true)
	r.signIn(ana)
	for name, body := range map[string]string{
		"empty name":    `{"name":"  "}`,
		"long name":     `{"name":"` + strings.Repeat("a", 81) + `"}`,
		"negative":      `{"name":"x","expires_in_days":-1}`,
		"too far":       `{"name":"x","expires_in_days":99999}`,
		"unknown field": `{"name":"x","scope":"all"}`,
	} {
		if status, out := r.call("POST", "/api/api-keys", "", body); status != http.StatusBadRequest {
			t.Errorf("%s = %d %v, want 400", name, status, out)
		}
	}
}

func TestAPIKeysBelongToTheirOwner(t *testing.T) {
	r := newLoginRig(t, true)
	r.signIn(ana)
	id, secret := r.newKey("mine", nil)

	// Outra pessoa, outro navegador.
	bia := newLoginRigOn(t, r)
	bia.signIn(authClaims("g-2", "bia@example.com", "Bia"))
	status, _ := bia.call("DELETE", "/api/api-keys/"+strconv.FormatInt(id, 10), "", "")
	if status != http.StatusNotFound {
		t.Fatalf("revoking someone else's key = %d, want 404", status)
	}
	if status, _ := r.call("GET", "/api/me", secret, ""); status != http.StatusOK {
		t.Fatalf("the key was revoked by someone else: %d", status)
	}
}

func TestRunnerAcceptsAPIKeys(t *testing.T) {
	r := newLoginRig(t, true)
	r.signIn(ana)
	id, secret := r.newKey("runner", nil)
	wsURL := "ws" + strings.TrimPrefix(r.srv.URL, "http") + "/api/runner/ws"

	dial := func(key string) (*http.Response, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		opts := &websocket.DialOptions{}
		if key != "" {
			opts.HTTPHeader = http.Header{"Authorization": {"Bearer " + key}}
		}
		c, resp, err := websocket.Dial(ctx, wsURL, opts)
		if err == nil {
			c.CloseNow()
		}
		return resp, err
	}

	if _, err := dial(secret); err != nil {
		t.Fatalf("runner with a valid key: %v", err)
	}
	if resp, err := dial(""); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("runner without credentials: %v %v", resp, err)
	}
	if resp, err := dial("osu_nope"); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("runner with an unknown key: %v %v", resp, err)
	}
	r.call("DELETE", "/api/api-keys/"+strconv.FormatInt(id, 10), "", "")
	if resp, err := dial(secret); err == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("runner with a revoked key: %v %v", resp, err)
	}
}
