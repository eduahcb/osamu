// Package store é o único lugar que fala com o PostgreSQL.
// O SQL fica em queries/, e o sqlc gera o código Go em db/.
package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

// As migrações vão dentro do binário.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Store agrupa a conexão e as queries.
type Store struct {
	pool *pgxpool.Pool
}

// Open conecta e aplica as migrações pendentes.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("configure database: %w", err)
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// Queries executa fora de transação.
func (s *Store) Queries() *db.Queries { return db.New(s.pool) }

// InTx roda fn em uma transação: se fn devolver erro, nada é gravado.
func (s *Store) InTx(ctx context.Context, fn func(*db.Queries) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(db.New(tx))
	})
}

// InSnapshot lê várias tabelas enxergando o mesmo instante do banco.
func (s *Store) InSnapshot(ctx context.Context, fn func(*db.Queries) error) error {
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	return pgx.BeginTxFunc(ctx, s.pool, opts, func(tx pgx.Tx) error {
		return fn(db.New(tx))
	})
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	dir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	// O goose usa database/sql; OpenDBFromPool faz a ponte com o pgx.
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, dir)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
