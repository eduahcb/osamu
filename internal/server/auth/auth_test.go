package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

func newUser(t *testing.T, st *store.Store) (*Service, User) {
	t.Helper()
	s := NewService(st, Config{})
	u, err := s.signIn(context.Background(), "sub-1", "Ana", "ana@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, u
}

func TestSessionStoresOnlyTheHash(t *testing.T) {
	st := storetest.Open(t)
	s, u := newUser(t, st)
	ctx := context.Background()

	token, _, err := s.NewSession(ctx, u.ID, "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	q := st.Queries()
	if _, err := q.GetSessionUser(ctx, hash(token)); err != nil {
		t.Fatalf("the hash must find the session: %v", err)
	}
	if _, err := q.GetSessionUser(ctx, []byte(token)); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("the raw token must not be what the database keeps: %v", err)
	}
	got, _, err := s.Authenticate(ctx, token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("Authenticate = %+v, %v", got, err)
	}
}

func TestSessionExpiresAndRenews(t *testing.T) {
	st := storetest.Open(t)
	s, u := newUser(t, st)
	ctx := context.Background()
	token, _, err := s.NewSession(ctx, u.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}

	// Uso logo depois: nada é regravado.
	if _, renewed, err := s.Authenticate(ctx, token); err != nil || !renewed.IsZero() {
		t.Fatalf("early use renewed=%v err=%v", renewed, err)
	}

	// Dois dias depois, o uso renova a sessão por mais 30 dias.
	later := time.Now().Add(48 * time.Hour)
	s.now = func() time.Time { return later }
	_, renewed, err := s.Authenticate(ctx, token)
	if err != nil || renewed.Before(later.Add(SessionTTL-time.Minute)) {
		t.Fatalf("renewed=%v err=%v", renewed, err)
	}

	// Uma sessão aberta há 31 dias já nasce vencida.
	s.now = func() time.Time { return time.Now().Add(-31 * 24 * time.Hour) }
	old, _, err := s.NewSession(ctx, u.ID, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Authenticate(ctx, old); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expired session: %v", err)
	}
	if n, err := s.PurgeExpired(ctx); err != nil || n != 1 {
		t.Fatalf("PurgeExpired = %d, %v", n, err)
	}
}

func TestAuthenticateRejectsEmptyAndUnknownTokens(t *testing.T) {
	s := NewService(storetest.Open(t), Config{})
	for _, token := range []string{"", "nope"} {
		if _, _, err := s.Authenticate(context.Background(), token); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("token %q: %v", token, err)
		}
	}
}

func TestSameEmailIsTheSameUser(t *testing.T) {
	st := storetest.Open(t)
	s := NewService(st, Config{})
	ctx := context.Background()
	a, err := s.signIn(ctx, "sub-a", "Ana", "ana@example.com", "")
	if err != nil {
		t.Fatal(err)
	}
	// Outra conta (outro "sub") com o mesmo e-mail cai no mesmo usuário.
	b, err := s.signIn(ctx, "sub-b", "Ana", "ana@example.com", "")
	if err != nil || a.ID != b.ID {
		t.Fatalf("a=%+v b=%+v err=%v", a, b, err)
	}
}
