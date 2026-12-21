// Package board contém as regras do kanban.
package board

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// Erros do domínio. A API os converte em status HTTP.
var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
	ErrConflict = errors.New("conflict")
)

type Service struct {
	store *store.Store
	// OnQueued avisa que há trabalho novo na fila. Pode ficar nil.
	OnQueued func()
}

func NewService(s *store.Store) *Service { return &Service{store: s} }

// View é o quadro com as colunas e os cards em ordem.
type View struct {
	Board   db.Board `json:"board"`
	Columns []Column `json:"columns"`
	Runs    []db.Run `json:"runs"` // a mais recente de cada card
	// Tokens gastos por card, somando todas as execuções.
	Usage []db.ListBoardUsageRow `json:"usage"`
}

type Column struct {
	db.BoardColumn
	Cards []Card `json:"cards"`
}

func (s *Service) CreateBoard(ctx context.Context, name string) (db.Board, error) {
	name, err := required("name", name)
	if err != nil {
		return db.Board{}, err
	}
	return s.store.Queries().CreateBoard(ctx, name)
}

// ListBoards devolve os quadros mais novos primeiro. A página começa em 1.
func (s *Service) ListBoards(ctx context.Context, search string, page int) (Page[db.Board], error) {
	search, skip, err := PageArgs(search, page)
	if err != nil {
		return Page[db.Board]{}, err
	}
	out := Page[db.Board]{Page: page, PageSize: PerPage}
	// Total e itens da mesma foto do banco.
	err = s.store.InSnapshot(ctx, func(q *db.Queries) error {
		var err error
		if out.Total, err = q.CountBoards(ctx, search); err != nil {
			return err
		}
		out.Items, err = q.ListBoards(ctx, db.ListBoardsParams{Search: search, PageSize: PerPage, Skip: skip})
		return err
	})
	return out, err
}

func (s *Service) View(ctx context.Context, boardID int64) (View, error) {
	var out View
	err := s.store.InSnapshot(ctx, func(q *db.Queries) error {
		board, err := q.GetBoard(ctx, boardID)
		if err != nil {
			return notFound(err, "board")
		}
		columns, err := q.ListColumns(ctx, boardID)
		if err != nil {
			return err
		}
		cards, err := q.ListCards(ctx, boardID)
		if err != nil {
			return err
		}

		runs, err := q.ListLatestRuns(ctx, boardID)
		if err != nil {
			return err
		}
		latest := make(map[int64]*db.Run, len(runs))
		for i := range runs {
			latest[runs[i].CardID] = &runs[i]
		}
		byColumn := map[int64][]Card{}
		for _, c := range cards {
			byColumn[c.ColumnID] = append(byColumn[c.ColumnID], withStatus(c, latest[c.ID]))
		}
		if runs == nil {
			runs = []db.Run{}
		}
		usage, err := q.ListBoardUsage(ctx, boardID)
		if err != nil {
			return err
		}
		out = View{Board: board, Columns: make([]Column, 0, len(columns)), Runs: runs, Usage: usage}
		for _, col := range columns {
			list := byColumn[col.ID]
			if list == nil {
				list = []Card{} // vira [] no JSON, e não null
			}
			out.Columns = append(out.Columns, Column{BoardColumn: col, Cards: list})
		}
		return nil
	})
	return out, err
}

func required(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("%w: %s is required", ErrInvalid, field)
	}
	return value, nil
}

// notFound troca o erro do banco por um erro do domínio.
func notFound(err error, what string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s", ErrNotFound, what)
	}
	return err
}

// hasCode confere o código de erro do PostgreSQL.
func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
