// Package auth cuida de quem é a pessoa: o login com o Google e as sessões.
// Não conhece HTTP: quem fala com o navegador é o pacote api.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"

	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

const (
	googleProvider = "google"

	// SessionTTL é quanto a sessão dura sem uso. Cada uso a renova.
	SessionTTL = 30 * 24 * time.Hour
	// renewAfter evita gravar no banco a cada requisição.
	renewAfter = 24 * time.Hour
)

var (
	// ErrNotConfigured: faltam as credenciais do Google.
	ErrNotConfigured = errors.New("google login is not configured: set OSAMU_GOOGLE_CLIENT_ID and OSAMU_GOOGLE_CLIENT_SECRET")
	// ErrUnauthenticated: não há sessão válida.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrDenied: o Google recusou ou a resposta não passou nas conferências.
	ErrDenied = errors.New("login denied")
)

// Config reúne o que muda de uma instalação para outra.
type Config struct {
	ClientID     string
	ClientSecret string
	// RedirectURL é o endereço público do callback, cadastrado no Google.
	RedirectURL string
	// Issuer é o emissor OIDC. Vazio é o Google; os testes apontam para um falso.
	Issuer string
}

// User é quem está logado.
type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Image string `json:"image"`
}

// Start é o que o navegador precisa guardar até o Google devolver o código.
type Start struct {
	URL      string
	State    string
	Verifier string
	Nonce    string
}

type Service struct {
	store *store.Store
	cfg   Config
	now   func() time.Time

	mu       sync.Mutex
	provider *oidc.Provider
}

func NewService(st *store.Store, cfg Config) *Service {
	if cfg.Issuer == "" {
		cfg.Issuer = "https://accounts.google.com"
	}
	return &Service{store: st, cfg: cfg, now: time.Now}
}

// Configured diz se o login com o Google pode ser usado.
func (s *Service) Configured() bool {
	return s.cfg.ClientID != "" && s.cfg.ClientSecret != "" && s.cfg.RedirectURL != ""
}

// oidcProvider descobre os endereços do emissor na primeira vez que precisa.
// Assim o server sobe mesmo sem rede ou sem credenciais.
func (s *Service) oidcProvider(ctx context.Context) (*oidc.Provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.provider != nil {
		return s.provider, nil
	}
	p, err := oidc.NewProvider(ctx, s.cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover oidc provider: %w", err)
	}
	s.provider = p
	return p, nil
}

func (s *Service) oauth(p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     s.cfg.ClientID,
		ClientSecret: s.cfg.ClientSecret,
		RedirectURL:  s.cfg.RedirectURL,
		Endpoint:     p.Endpoint(),
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

// Begin prepara o redirecionamento para o Google, com state e PKCE.
func (s *Service) Begin(ctx context.Context) (Start, error) {
	if !s.Configured() {
		return Start{}, ErrNotConfigured
	}
	p, err := s.oidcProvider(ctx)
	if err != nil {
		return Start{}, err
	}
	st := Start{State: rand.Text(), Nonce: rand.Text(), Verifier: oauth2.GenerateVerifier()}
	st.URL = s.oauth(p).AuthCodeURL(st.State,
		oauth2.S256ChallengeOption(st.Verifier),
		oidc.Nonce(st.Nonce),
		oauth2.SetAuthURLParam("prompt", "select_account"),
	)
	return st, nil
}

// Complete troca o código pelo id_token, confere tudo e devolve o usuário.
// No primeiro acesso a pessoa é cadastrada.
func (s *Service) Complete(ctx context.Context, code, verifier, nonce string) (User, error) {
	if !s.Configured() {
		return User{}, ErrNotConfigured
	}
	p, err := s.oidcProvider(ctx)
	if err != nil {
		return User{}, err
	}
	token, err := s.oauth(p).Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return User{}, fmt.Errorf("%w: exchange code: %v", ErrDenied, err)
	}
	raw, _ := token.Extra("id_token").(string)
	if raw == "" {
		return User{}, fmt.Errorf("%w: no id_token", ErrDenied)
	}
	// O Verify confere assinatura, emissor, audiência e validade.
	idToken, err := p.Verifier(&oidc.Config{ClientID: s.cfg.ClientID}).Verify(ctx, raw)
	if err != nil {
		return User{}, fmt.Errorf("%w: %v", ErrDenied, err)
	}
	if nonce == "" || idToken.Nonce != nonce {
		return User{}, fmt.Errorf("%w: nonce mismatch", ErrDenied)
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return User{}, fmt.Errorf("%w: claims: %v", ErrDenied, err)
	}
	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if email == "" || !claims.EmailVerified {
		return User{}, fmt.Errorf("%w: the google account has no verified email", ErrDenied)
	}
	name := strings.TrimSpace(claims.Name)
	if name == "" {
		name, _, _ = strings.Cut(email, "@")
	}
	return s.signIn(ctx, idToken.Subject, name, email, claims.Picture)
}

// signIn acha a pessoa pela conta do Google (o "sub"), e não pelo e-mail,
// que pode mudar. Sem conta, cria o usuário e liga a conta a ele.
func (s *Service) signIn(ctx context.Context, subject, name, email, image string) (User, error) {
	var out db.User
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		u, err := q.GetAccountUser(ctx, db.GetAccountUserParams{ProviderID: googleProvider, AccountID: subject})
		switch {
		case err == nil:
			out, err = q.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
				ID: u.ID, Name: name, Email: email, EmailVerified: true, Image: image,
			})
			return err
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		out, err = q.UpsertUserByEmail(ctx, db.UpsertUserByEmailParams{
			Name: name, Email: email, EmailVerified: true, Image: image,
		})
		if err != nil {
			return err
		}
		return q.CreateAccount(ctx, db.CreateAccountParams{UserID: out.ID, ProviderID: googleProvider, AccountID: subject})
	})
	if err != nil {
		return User{}, err
	}
	return userOf(out), nil
}

func userOf(u db.User) User {
	return User{ID: u.ID, Name: u.Name, Email: u.Email, Image: u.Image}
}

// hash é o que vai para o banco no lugar do token.
func hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// NewSession abre uma sessão e devolve o token, que só existe aqui e no cookie.
func (s *Service) NewSession(ctx context.Context, userID int64, ip, userAgent string) (token string, expires time.Time, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	expires = s.now().Add(SessionTTL)
	_, err = s.store.Queries().CreateSession(ctx, db.CreateSessionParams{
		UserID: userID, TokenHash: hash(token), ExpiresAt: expires, IpAddress: ip, UserAgent: userAgent,
	})
	return token, expires, err
}

// Authenticate devolve o dono do token. Quando a sessão já tem um dia de uso,
// ela é renovada, e o novo vencimento vem no segundo valor (zero se não mudou).
func (s *Service) Authenticate(ctx context.Context, token string) (User, time.Time, error) {
	if token == "" {
		return User{}, time.Time{}, ErrUnauthenticated
	}
	row, err := s.store.Queries().GetSessionUser(ctx, hash(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, time.Time{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, time.Time{}, err
	}
	user := User{ID: row.ID, Name: row.Name, Email: row.Email, Image: row.Image}
	if s.now().Sub(row.SessionUpdatedAt) < renewAfter {
		return user, time.Time{}, nil
	}
	expires := s.now().Add(SessionTTL)
	err = s.store.Queries().RenewSession(ctx, db.RenewSessionParams{ID: row.SessionID, ExpiresAt: expires})
	return user, expires, err
}

// Logout apaga a sessão. Token desconhecido não é erro.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.Queries().DeleteSession(ctx, hash(token))
}

// PurgeExpired apaga as sessões vencidas.
func (s *Service) PurgeExpired(ctx context.Context) (int64, error) {
	return s.store.Queries().DeleteExpiredSessions(ctx)
}
