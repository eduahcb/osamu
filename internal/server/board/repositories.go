package board

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

// Códigos de erro do PostgreSQL.
const (
	foreignKeyViolation = "23503"
	uniqueViolation     = "23505"
)

func (s *Service) CreateRepository(ctx context.Context, name, path string) (db.Repository, error) {
	name, err := required("name", name)
	if err != nil {
		return db.Repository{}, err
	}
	// O caminho é da máquina do runner, então o server só confere o formato.
	if !filepath.IsAbs(path) {
		return db.Repository{}, fmt.Errorf("%w: path must be an absolute path", ErrInvalid)
	}
	out, err := s.store.Queries().CreateRepository(ctx, db.CreateRepositoryParams{Name: name, Path: filepath.Clean(path)})
	if hasCode(err, uniqueViolation) {
		return db.Repository{}, fmt.Errorf("%w: this path is already registered", ErrConflict)
	}
	return out, err
}

func (s *Service) ListRepositories(ctx context.Context) ([]db.Repository, error) {
	return s.store.Queries().ListRepositories(ctx)
}

// RepositoriesPerPage é o tamanho da página da lista de repositórios.
const RepositoriesPerPage = 10

// RepositoryPage é uma página da lista, com o total que a busca encontrou.
type RepositoryPage struct {
	Items    []db.Repository `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// SearchRepositories procura no nome e na pasta, em ordem de nome. A página começa em 1.
func (s *Service) SearchRepositories(ctx context.Context, search string, page int) (RepositoryPage, error) {
	if page < 1 || page > maxPage {
		return RepositoryPage{}, fmt.Errorf("%w: invalid page", ErrInvalid)
	}
	search = likeEscaper.Replace(strings.TrimSpace(search))
	out := RepositoryPage{Page: page, PageSize: RepositoriesPerPage}
	// Total e itens da mesma foto do banco.
	err := s.store.InSnapshot(ctx, func(q *db.Queries) error {
		var err error
		if out.Total, err = q.CountRepositories(ctx, search); err != nil {
			return err
		}
		out.Items, err = q.SearchRepositories(ctx, db.SearchRepositoriesParams{
			Search: search, PageSize: RepositoriesPerPage, Skip: int32((page - 1) * RepositoriesPerPage),
		})
		return err
	})
	return out, err
}

// DeleteRepository recusa apagar um repositório que ainda tem cards.
func (s *Service) DeleteRepository(ctx context.Context, id int64) error {
	n, err := s.store.Queries().DeleteRepository(ctx, id)
	switch {
	case hasCode(err, foreignKeyViolation):
		return fmt.Errorf("%w: the repository still has cards", ErrConflict)
	case err != nil:
		return err
	case n == 0:
		return fmt.Errorf("%w: repository", ErrNotFound)
	}
	return nil
}
