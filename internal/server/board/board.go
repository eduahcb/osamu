// Package board contém as regras do kanban.
package board

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"

	"osamu/internal/server/store"
	"osamu/internal/server/store/db"
)

// Erros do domínio. A API os converte em status HTTP.
var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid input")
	ErrConflict = errors.New("conflict")
)

type Service struct {
	store *store.Store
}

func NewService(s *store.Store) *Service { return &Service{store: s} }

// Board é o projeto com as colunas e os cards em ordem.
type Board struct {
	Project db.Project `json:"project"`
	Columns []Column   `json:"columns"`
}

type Column struct {
	db.BoardColumn
	Cards []db.Card `json:"cards"`
}

func (s *Service) CreateProject(ctx context.Context, name, repoPath string) (db.Project, error) {
	name, err := required("name", name)
	if err != nil {
		return db.Project{}, err
	}
	// O caminho é da máquina do runner, então o server só confere o formato.
	if !filepath.IsAbs(repoPath) {
		return db.Project{}, fmt.Errorf("%w: repo_path must be an absolute path", ErrInvalid)
	}
	return s.store.Queries().CreateProject(ctx, db.CreateProjectParams{Name: name, RepoPath: filepath.Clean(repoPath)})
}

func (s *Service) ListProjects(ctx context.Context) ([]db.Project, error) {
	return s.store.Queries().ListProjects(ctx)
}

func (s *Service) Board(ctx context.Context, projectID int64) (Board, error) {
	var out Board
	err := s.store.InSnapshot(ctx, func(q *db.Queries) error {
		project, err := q.GetProject(ctx, projectID)
		if err != nil {
			return notFound(err, "project")
		}
		columns, err := q.ListColumns(ctx, projectID)
		if err != nil {
			return err
		}
		cards, err := q.ListCards(ctx, projectID)
		if err != nil {
			return err
		}

		byColumn := map[int64][]db.Card{}
		for _, c := range cards {
			byColumn[c.ColumnID] = append(byColumn[c.ColumnID], c)
		}
		out = Board{Project: project, Columns: make([]Column, 0, len(columns))}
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
