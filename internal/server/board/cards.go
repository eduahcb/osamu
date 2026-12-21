package board

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

func (s *Service) CreateCard(ctx context.Context, columnID, projectID int64, title, description string) (db.Card, error) {
	title, err := required("title", title)
	if err != nil {
		return db.Card{}, err
	}
	var out db.Card
	queued := false
	err = s.withColumn(ctx, columnID, func(q *db.Queries, col db.BoardColumn) error {
		out, err = q.CreateCard(ctx, db.CreateCardParams{
			BoardID: col.BoardID, ColumnID: col.ID, ProjectID: projectID,
			Title: title, Description: description,
		})
		if err != nil {
			return unknownProject(err)
		}
		queued, err = enqueue(ctx, q, out.ID, col, "")
		return err
	})
	s.wakeIf(queued && err == nil)
	return out, err
}

// GetCard devolve um card pelo id, com o estado da última execução.
func (s *Service) GetCard(ctx context.Context, id int64) (Card, error) {
	var out Card
	err := s.store.InSnapshot(ctx, func(q *db.Queries) error {
		card, err := q.GetCard(ctx, id)
		if err != nil {
			return notFound(err, "card")
		}
		var last *db.Run
		run, err := q.GetLatestCardRun(ctx, id)
		switch {
		case err == nil:
			last = &run
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		out = withStatus(card, last)
		return nil
	})
	return out, err
}

// CardChanges são os campos editáveis; nil mantém o valor atual.
type CardChanges struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	ProjectID   *int64  `json:"project_id"`
}

func (s *Service) UpdateCard(ctx context.Context, id int64, changes CardChanges) (db.Card, error) {
	var out db.Card
	err := s.withCard(ctx, id, func(q *db.Queries, card db.Card) error {
		if err := ensureIdle(ctx, q, id); err != nil {
			return err
		}
		if changes.Title != nil {
			t, err := required("title", *changes.Title)
			if err != nil {
				return err
			}
			card.Title = t
		}
		if changes.Description != nil {
			card.Description = *changes.Description
		}
		if changes.ProjectID != nil {
			card.ProjectID = *changes.ProjectID
		}
		var err error
		out, err = q.UpdateCard(ctx, db.UpdateCardParams{
			ID: id, Title: card.Title, Description: card.Description, ProjectID: card.ProjectID,
		})
		return unknownProject(err)
	})
	return out, err
}

// unknownProject traduz a chave estrangeira violada num erro de quem chamou.
func unknownProject(err error) error {
	if hasCode(err, foreignKeyViolation) {
		return fmt.Errorf("%w: unknown project_id", ErrInvalid)
	}
	return err
}

// MoveCard leva o card para a coluna e a posição pedidas (0 é o topo).
// Entrar numa coluna com agente coloca uma execução na fila.
func (s *Service) MoveCard(ctx context.Context, id, columnID int64, position int) (db.Card, error) {
	var out db.Card
	queued := false
	err := s.withCard(ctx, id, func(q *db.Queries, card db.Card) error {
		col, err := q.GetColumn(ctx, columnID)
		if err != nil {
			return notFound(err, "column")
		}
		if col.BoardID != card.BoardID {
			return fmt.Errorf("%w: the column belongs to another board", ErrInvalid)
		}

		if columnID != card.ColumnID {
			if err := ensureIdle(ctx, q, id); err != nil {
				return err
			}
		}
		if queued, err = move(ctx, q, card, col, position); err != nil {
			return err
		}
		out, err = q.GetCard(ctx, id)
		return err
	})
	s.wakeIf(queued && err == nil)
	return out, err
}

func (s *Service) DeleteCard(ctx context.Context, id int64) error {
	return s.withCard(ctx, id, func(q *db.Queries, _ db.Card) error {
		if err := ensureIdle(ctx, q, id); err != nil {
			return err
		}
		_, err := q.DeleteCard(ctx, id)
		return err
	})
}

// move põe o card na coluna. Entrar em uma coluna com agente coloca uma execução na fila.
func move(ctx context.Context, q *db.Queries, card db.Card, col db.BoardColumn, position int) (bool, error) {
	ids, err := q.ListCardIDs(ctx, col.ID)
	if err != nil {
		return false, err
	}
	if err := q.SetCardColumn(ctx, db.SetCardColumnParams{ID: card.ID, ColumnID: col.ID}); err != nil {
		return false, err
	}
	for i, cardID := range placeAt(ids, card.ID, position) {
		if err := q.SetCardPosition(ctx, db.SetCardPositionParams{ID: cardID, Position: int32(i)}); err != nil {
			return false, err
		}
	}
	if col.ID == card.ColumnID {
		return false, nil // só mudou de posição
	}
	if err := q.ClearPendingReview(ctx, card.ID); err != nil {
		return false, err
	}
	return enqueue(ctx, q, card.ID, col, "")
}

// withCard roda fn com o quadro do card travado.
func (s *Service) withCard(ctx context.Context, id int64, fn func(*db.Queries, db.Card) error) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		card, err := q.GetCard(ctx, id)
		if err != nil {
			return notFound(err, "card")
		}
		if _, err := q.LockBoard(ctx, card.BoardID); err != nil {
			return notFound(err, "board")
		}
		if card, err = q.GetCard(ctx, id); err != nil {
			return notFound(err, "card")
		}
		return fn(q, card)
	})
}
