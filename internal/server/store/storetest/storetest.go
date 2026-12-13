// Package storetest cria bancos descartáveis para os testes.
package storetest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/server/store"
)

// Open cria um banco novo e o apaga no fim do teste. Os seus dados não são tocados.
func Open(t *testing.T) *store.Store {
	t.Helper()
	base := os.Getenv("OSAMU_TEST_DATABASE_URL")
	if base == "" {
		base = "postgres://osamu:osamu@127.0.0.1:5432/osamu?sslmode=disable"
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Skipf("PostgreSQL indisponível (rode make db): %v", err)
	}
	name := fmt.Sprintf("osamu_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		admin.Close(ctx)
	})

	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	st, err := store.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	return st
}
