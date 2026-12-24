package store

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// TestColumnModelMigration confere o que a migration 10 faz com dados que já existiam:
// o modelo do agente vira o modelo das colunas que o usam, e o Down o devolve ao agente.
func TestColumnModelMigration(t *testing.T) {
	ctx := context.Background()
	base := os.Getenv("OSAMU_TEST_DATABASE_URL")
	if base == "" {
		base = "postgres://osamu:osamu@127.0.0.1:5432/osamu?sslmode=disable"
	}
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Skipf("PostgreSQL indisponível (rode make db): %v", err)
	}
	defer admin.Close(ctx)
	name := fmt.Sprintf("osamu_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)") })

	u, _ := url.Parse(base)
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	dir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, dir)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	scan := func(sql string) (out []string) {
		t.Helper()
		rows, err := pool.Query(ctx, sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return out
	}

	if _, err := provider.UpTo(ctx, 9); err != nil {
		t.Fatal(err)
	}
	// Um agente com duas versões (vale a última), usado em duas colunas de dois boards, mais uma
	// coluna sem agente e um segundo agente sem modelo.
	exec(`INSERT INTO boards (name) VALUES ('b1'), ('b2')`)
	exec(`INSERT INTO agents (name) VALUES ('plan'), ('impl')`)
	exec(`INSERT INTO agent_versions (agent_id, version, instructions, model, tools) VALUES
		(1, 1, 'i', 'velho', '{read}'), (1, 2, 'i', 'gemini-x', '{read}'), (2, 1, 'i', '', '{read}')`)
	exec(`INSERT INTO board_columns (board_id, name, position, agent_id) VALUES
		(1, 'c1', 0, 1), (2, 'c2', 0, 1), (2, 'c3', 1, NULL), (1, 'c4', 1, 2)`)

	if _, err := provider.UpTo(ctx, 10); err != nil {
		t.Fatal(err)
	}
	got := scan(`SELECT name || '=' || model FROM board_columns ORDER BY id`)
	want := []string{"c1=gemini-x", "c2=gemini-x", "c3=", "c4="}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("column models = %v, want %v", got, want)
	}
	if cols := scan(`SELECT column_name FROM information_schema.columns WHERE table_name = 'agent_versions' AND column_name = 'model'`); len(cols) != 0 {
		t.Errorf("agent_versions still has the model column")
	}
	// A tabela dos modelos do runner aceita só uma linha.
	exec(`INSERT INTO runner_models (executor, models) VALUES ('runtime', '{a,b}')`)
	if _, err := pool.Exec(ctx, `INSERT INTO runner_models (id, executor) VALUES (false, 'x')`); err == nil {
		t.Errorf("runner_models accepted a second row")
	}

	// A migration 11 acrescenta o provedor e desfaz sem perder o resto.
	hasColumn := func(table, column string) bool {
		return len(scan(`SELECT column_name FROM information_schema.columns WHERE table_name = '`+table+`' AND column_name = '`+column+`'`)) == 1
	}
	if _, err := provider.UpTo(ctx, 11); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"board_columns", "provider"}, {"runs", "provider"}, {"runner_models", "providers"}, {"runner_models", "default_provider"}} {
		if !hasColumn(c[0], c[1]) {
			t.Errorf("%s.%s is missing after migration 11", c[0], c[1])
		}
	}
	if got := scan(`SELECT providers::text || '|' || default_provider FROM runner_models`); fmt.Sprint(got) != "[[]|]" {
		t.Errorf("runner_models defaults = %v", got)
	}
	if _, err := provider.Down(ctx); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"board_columns", "provider"}, {"runs", "provider"}, {"runner_models", "providers"}, {"runner_models", "default_provider"}} {
		if hasColumn(c[0], c[1]) {
			t.Errorf("%s.%s is still there after Down of migration 11", c[0], c[1])
		}
	}

	// Desfazer devolve o modelo ao agente, vindo de uma das colunas que o usam.
	if _, err := provider.Down(ctx); err != nil {
		t.Fatal(err)
	}
	got = scan(`SELECT agent_id || ':' || version || '=' || model FROM agent_versions ORDER BY agent_id, version`)
	want = []string{"1:1=gemini-x", "1:2=gemini-x", "2:1="}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("agent models after Down = %v, want %v", got, want)
	}
}
