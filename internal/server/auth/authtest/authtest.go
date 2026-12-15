// Package authtest é um emissor OIDC de mentira, para testar o login sem o Google.
package authtest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	ClientID     = "test-client"
	ClientSecret = "test-secret"
)

// Claims é o que o emissor afirma sobre a pessoa. Nonce vazio usa o do pedido.
type Claims struct {
	Subject       string
	Email         string
	Name          string
	Picture       string
	EmailVerified bool
	Nonce         string
}

type grant struct {
	claims    Claims
	challenge string
	nonce     string
}

type Issuer struct {
	URL string

	t      *testing.T
	key    *rsa.PrivateKey
	mu     sync.Mutex
	grants map[string]grant
}

// New sobe o emissor e o derruba no fim do teste.
func New(t *testing.T) *Issuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	i := &Issuer{t: t, key: key, grants: map[string]grant{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", i.discovery)
	mux.HandleFunc("GET /keys", i.keys)
	mux.HandleFunc("POST /token", i.token)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	i.URL = srv.URL
	return i
}

func (i *Issuer) discovery(w http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(w).Encode(map[string]any{
		"issuer":                                i.URL,
		"authorization_endpoint":                i.URL + "/authorize",
		"token_endpoint":                        i.URL + "/token",
		"jwks_uri":                              i.URL + "/keys",
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (i *Issuer) keys(w http.ResponseWriter, _ *http.Request) {
	json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{
		{Key: &i.key.PublicKey, KeyID: "k1", Algorithm: "RS256", Use: "sig"},
	}})
}

// Authorize faz o papel do navegador e do Google: recebe o endereço de
// autorização que o server montou e devolve o do callback, com código e state.
func (i *Issuer) Authorize(authURL string, c Claims) string {
	i.t.Helper()
	u, err := url.Parse(authURL)
	if err != nil {
		i.t.Fatal(err)
	}
	q := u.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		i.t.Fatalf("the authorization request has no PKCE: %s", authURL)
	}
	nonce := q.Get("nonce")
	if c.Nonce != "" {
		nonce = c.Nonce
	}
	code := rand.Text()
	i.mu.Lock()
	i.grants[code] = grant{claims: c, challenge: q.Get("code_challenge"), nonce: nonce}
	i.mu.Unlock()

	cb, err := url.Parse(q.Get("redirect_uri"))
	if err != nil {
		i.t.Fatal(err)
	}
	v := cb.Query()
	v.Set("code", code)
	v.Set("state", q.Get("state"))
	cb.RawQuery = v.Encode()
	return cb.String()
}

func (i *Issuer) token(w http.ResponseWriter, r *http.Request) {
	id, secret, ok := r.BasicAuth()
	if !ok {
		id, secret = r.FormValue("client_id"), r.FormValue("client_secret")
	}
	if id != ClientID || secret != ClientSecret {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
		return
	}
	i.mu.Lock()
	g, found := i.grants[r.FormValue("code")]
	delete(i.grants, r.FormValue("code")) // um código só vale uma vez
	i.mu.Unlock()
	sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	if !found || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
		return
	}

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: i.key, KeyID: "k1"}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	now := time.Now()
	idToken, err := jwt.Signed(signer).
		Claims(jwt.Claims{
			Issuer: i.URL, Subject: g.claims.Subject, Audience: jwt.Audience{ClientID},
			IssuedAt: jwt.NewNumericDate(now), Expiry: jwt.NewNumericDate(now.Add(time.Hour)),
		}).
		Claims(map[string]any{
			"nonce": g.nonce, "email": g.claims.Email, "email_verified": g.claims.EmailVerified,
			"name": g.claims.Name, "picture": g.claims.Picture,
		}).Serialize()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"access_token": rand.Text(), "token_type": "Bearer", "expires_in": 3600, "id_token": idToken,
	})
}
