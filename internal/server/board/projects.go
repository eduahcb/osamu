package board

import (
	"context"
	"fmt"

	"github.com/eduahcb/osamu/internal/gitorigin"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// Códigos de erro do PostgreSQL.
const (
	foreignKeyViolation = "23503"
	uniqueViolation     = "23505"
)

// CreateProject cadastra o repositório pela URL do origin. As formas ssh e https
// da mesma URL dão um projeto só, e o nome vem do repositório.
func (s *Service) CreateProject(ctx context.Context, origin string) (db.Project, error) {
	normalized, err := gitorigin.Normalize(origin)
	if err != nil {
		return db.Project{}, fmt.Errorf("%w: origin: %v", ErrInvalid, err)
	}
	out, err := s.store.Queries().CreateProject(ctx, db.CreateProjectParams{Name: gitorigin.Name(normalized), Origin: normalized})
	if hasCode(err, uniqueViolation) {
		return db.Project{}, fmt.Errorf("%w: this repository is already registered", ErrConflict)
	}
	return out, err
}

func (s *Service) ListProjects(ctx context.Context) ([]db.Project, error) {
	return s.store.Queries().ListProjects(ctx)
}

// SearchProjects procura no nome e na URL, em ordem de nome. A página começa em 1.
func (s *Service) SearchProjects(ctx context.Context, search string, page int) (Page[db.Project], error) {
	search, skip, err := PageArgs(search, page)
	if err != nil {
		return Page[db.Project]{}, err
	}
	out := Page[db.Project]{Page: page, PageSize: PerPage}
	// Total e itens da mesma foto do banco.
	err = s.store.InSnapshot(ctx, func(q *db.Queries) error {
		var err error
		if out.Total, err = q.CountProjects(ctx, search); err != nil {
			return err
		}
		out.Items, err = q.SearchProjects(ctx, db.SearchProjectsParams{Search: search, PageSize: PerPage, Skip: skip})
		return err
	})
	return out, err
}

// DeleteProject recusa apagar um projeto que ainda tem cards.
func (s *Service) DeleteProject(ctx context.Context, id int64) error {
	n, err := s.store.Queries().DeleteProject(ctx, id)
	switch {
	case hasCode(err, foreignKeyViolation):
		return fmt.Errorf("%w: the project still has cards", ErrConflict)
	case err != nil:
		return err
	case n == 0:
		return fmt.Errorf("%w: project", ErrNotFound)
	}
	return nil
}
