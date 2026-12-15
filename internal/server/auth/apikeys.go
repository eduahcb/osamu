package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

const (
	// KeyPrefix marca a chave de API e a distingue do token de sessão.
	KeyPrefix = "osu_"
	// touchEvery evita gravar o último uso a cada requisição.
	touchEvery = time.Minute
	maxKeyName = 80
)

var (
	// ErrInvalid: o pedido não passa nas regras (nome vazio, validade no passado).
	ErrInvalid = errors.New("invalid api key")
	// ErrKeyNotFound: a chave não existe, não é sua ou já foi revogada.
	ErrKeyNotFound = errors.New("api key not found")
)

// APIKey é o que se mostra de uma chave. Nunca tem a chave inteira.
type APIKey struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Last4      string     `json:"last4"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func keyOf(k db.ApiKey) APIKey {
	return APIKey{ID: k.ID, Name: k.Name, Last4: k.Last4, ExpiresAt: k.ExpiresAt,
		RevokedAt: k.RevokedAt, LastUsedAt: k.LastUsedAt, CreatedAt: k.CreatedAt}
}

// CreateKey cria uma chave para o usuário. A chave inteira (o segundo valor)
// só existe aqui: o banco guarda o hash. expiresAt nulo é "nunca vence".
func (s *Service) CreateKey(ctx context.Context, userID int64, name string, expiresAt *time.Time) (APIKey, string, error) {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return APIKey{}, "", fmt.Errorf("%w: name is required", ErrInvalid)
	case utf8.RuneCountInString(name) > maxKeyName:
		return APIKey{}, "", fmt.Errorf("%w: name has more than %d characters", ErrInvalid, maxKeyName)
	case expiresAt != nil && !expiresAt.After(s.now()):
		return APIKey{}, "", fmt.Errorf("%w: expiration must be in the future", ErrInvalid)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return APIKey{}, "", err
	}
	secret := KeyPrefix + base64.RawURLEncoding.EncodeToString(raw)
	row, err := s.store.Queries().CreateAPIKey(ctx, db.CreateAPIKeyParams{
		UserID: userID, Name: name, KeyHash: hash(secret), Last4: secret[len(secret)-4:], ExpiresAt: expiresAt,
	})
	if err != nil {
		return APIKey{}, "", err
	}
	return keyOf(row), secret, nil
}

// ListKeys devolve as chaves do usuário, das mais novas para as mais antigas.
func (s *Service) ListKeys(ctx context.Context, userID int64) ([]APIKey, error) {
	rows, err := s.store.Queries().ListAPIKeys(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]APIKey, len(rows))
	for i, r := range rows {
		out[i] = keyOf(r)
	}
	return out, nil
}

// RevokeKey revoga uma chave do usuário. Chave alheia ou já revogada não existe.
func (s *Service) RevokeKey(ctx context.Context, userID, id int64) error {
	n, err := s.store.Queries().RevokeAPIKey(ctx, db.RevokeAPIKeyParams{ID: id, UserID: userID})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrKeyNotFound
	}
	return nil
}

// AuthenticateKey devolve o dono da chave. Chave inexistente, revogada ou
// vencida é ErrUnauthenticated.
func (s *Service) AuthenticateKey(ctx context.Context, key string) (User, error) {
	if !strings.HasPrefix(key, KeyPrefix) {
		return User{}, ErrUnauthenticated
	}
	row, err := s.store.Queries().GetAPIKeyUser(ctx, hash(key))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, err
	}
	if row.LastUsedAt == nil || s.now().Sub(*row.LastUsedAt) >= touchEvery {
		if err := s.store.Queries().TouchAPIKey(ctx, row.KeyID); err != nil {
			return User{}, err
		}
	}
	return User{ID: row.ID, Name: row.Name, Email: row.Email, Image: row.Image}, nil
}
