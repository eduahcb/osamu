package board

import (
	"context"
	"fmt"
	"slices"

	"osamu/internal/server/store/db"
)

func (s *Service) CreateColumn(ctx context.Context, projectID int64, name string) (db.BoardColumn, error) {
	name, err := required("name", name)
	if err != nil {
		return db.BoardColumn{}, err
	}
	var out db.BoardColumn
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockProject(ctx, projectID); err != nil {
			return notFound(err, "project")
		}
		out, err = q.CreateColumn(ctx, db.CreateColumnParams{ProjectID: projectID, Name: name})
		return err
	})
	return out, err
}

func (s *Service) RenameColumn(ctx context.Context, id int64, name string) (db.BoardColumn, error) {
	name, err := required("name", name)
	if err != nil {
		return db.BoardColumn{}, err
	}
	out, err := s.store.Queries().RenameColumn(ctx, db.RenameColumnParams{ID: id, Name: name})
	if err != nil {
		return db.BoardColumn{}, notFound(err, "column")
	}
	return out, nil
}

// MoveColumn coloca a coluna na posição pedida (0 é a primeira).
func (s *Service) MoveColumn(ctx context.Context, id int64, position int) error {
	return s.withColumn(ctx, id, func(q *db.Queries, col db.BoardColumn) error {
		columns, err := q.ListColumns(ctx, col.ProjectID)
		if err != nil {
			return err
		}
		ids := make([]int64, len(columns))
		for i, c := range columns {
			ids[i] = c.ID
		}
		for i, colID := range placeAt(ids, id, position) {
			if err := q.SetColumnPosition(ctx, db.SetColumnPositionParams{ID: colID, Position: int32(i)}); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteColumn só apaga colunas vazias, para nenhum card sumir sem querer.
func (s *Service) DeleteColumn(ctx context.Context, id int64) error {
	return s.withColumn(ctx, id, func(q *db.Queries, _ db.BoardColumn) error {
		n, err := q.CountCardsInColumn(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: the column still has %d card(s)", ErrConflict, n)
		}
		_, err = q.DeleteColumn(ctx, id)
		return err
	})
}

// withColumn roda fn com o projeto da coluna travado.
func (s *Service) withColumn(ctx context.Context, id int64, fn func(*db.Queries, db.BoardColumn) error) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		col, err := q.GetColumn(ctx, id)
		if err != nil {
			return notFound(err, "column")
		}
		if _, err := q.LockProject(ctx, col.ProjectID); err != nil {
			return notFound(err, "project")
		}
		// Relê depois da trava: a coluna pode ter sido apagada enquanto esperávamos.
		if col, err = q.GetColumn(ctx, id); err != nil {
			return notFound(err, "column")
		}
		return fn(q, col)
	})
}

// placeAt devolve a lista com id na posição pedida, sem repetir.
func placeAt(ids []int64, id int64, position int) []int64 {
	ids = slices.DeleteFunc(slices.Clone(ids), func(v int64) bool { return v == id })
	position = max(0, min(position, len(ids)))
	return slices.Insert(ids, position, id)
}
