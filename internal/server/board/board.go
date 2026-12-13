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
}

type Column struct {
	db.BoardColumn
	Cards []db.Card `json:"cards"`
}

func (s *Service) CreateBoard(ctx context.Context, name string) (db.Board, error) {
	name, err := required("name", name)
	if err != nil {
		return db.Board{}, err
	}
	return s.store.Queries().CreateBoard(ctx, name)
}

// BoardsPerPage é o tamanho de uma página da lista de quadros.
const BoardsPerPage = 10

// Com isto o deslocamento cabe em um int32.
const maxPage = 1_000_000

// BoardPage é uma página da lista, com o total de quadros que a busca encontrou.
type BoardPage struct {
	Items    []db.Board `json:"items"`
	Total    int64      `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
}

// Sem isto, "%" e "_" digitados na busca seriam curingas do ILIKE.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListBoards devolve os quadros mais novos primeiro. A página começa em 1.
func (s *Service) ListBoards(ctx context.Context, search string, page int) (BoardPage, error) {
	if page < 1 || page > maxPage {
		return BoardPage{}, fmt.Errorf("%w: invalid page", ErrInvalid)
	}
	search = likeEscaper.Replace(strings.TrimSpace(search))
	out := BoardPage{Page: page, PageSize: BoardsPerPage}
	// Total e itens da mesma foto do banco.
	err := s.store.InSnapshot(ctx, func(q *db.Queries) error {
		var err error
		if out.Total, err = q.CountBoards(ctx, search); err != nil {
			return err
		}
		out.Items, err = q.ListBoards(ctx, db.ListBoardsParams{
			Search: search, PageSize: BoardsPerPage, Skip: int32((page - 1) * BoardsPerPage),
		})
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

		byColumn := map[int64][]db.Card{}
		for _, c := range cards {
			byColumn[c.ColumnID] = append(byColumn[c.ColumnID], c)
		}
		runs, err := q.ListLatestRuns(ctx, boardID)
		if err != nil {
			return err
		}
		if runs == nil {
			runs = []db.Run{}
		}
		out = View{Board: board, Columns: make([]Column, 0, len(columns)), Runs: runs}
		for _, col := range columns {
			list := byColumn[col.ID]
			if list == nil {
				list = []db.Card{} // vira [] no JSON, e não null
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
