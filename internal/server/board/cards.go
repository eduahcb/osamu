package board

import (
	"context"
	"fmt"

	"osamu/internal/server/store/db"
)

func (s *Service) CreateCard(ctx context.Context, columnID, repositoryID int64, title, description string) (db.Card, error) {
	title, err := required("title", title)
	if err != nil {
		return db.Card{}, err
	}
	var out db.Card
	err = s.withColumn(ctx, columnID, func(q *db.Queries, col db.BoardColumn) error {
		out, err = q.CreateCard(ctx, db.CreateCardParams{
			BoardID: col.BoardID, ColumnID: col.ID, RepositoryID: repositoryID,
			Title: title, Description: description,
		})
		return unknownRepository(err)
	})
	return out, err
}

// CardChanges são os campos editáveis; nil mantém o valor atual.
type CardChanges struct {
	Title        *string `json:"title"`
	Description  *string `json:"description"`
	RepositoryID *int64  `json:"repository_id"`
}

func (s *Service) UpdateCard(ctx context.Context, id int64, changes CardChanges) (db.Card, error) {
	var out db.Card
	err := s.withCard(ctx, id, func(q *db.Queries, card db.Card) error {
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
		if changes.RepositoryID != nil {
			card.RepositoryID = *changes.RepositoryID
		}
		var err error
		out, err = q.UpdateCard(ctx, db.UpdateCardParams{
			ID: id, Title: card.Title, Description: card.Description, RepositoryID: card.RepositoryID,
		})
		return unknownRepository(err)
	})
	return out, err
}

// unknownRepository traduz a chave estrangeira violada num erro de quem chamou.
func unknownRepository(err error) error {
	if hasCode(err, foreignKeyViolation) {
		return fmt.Errorf("%w: unknown repository_id", ErrInvalid)
	}
	return err
}

// MoveCard leva o card para a coluna e a posição pedidas (0 é o topo).
//
// Na fatia 2, é aqui que entrar numa coluna com agente vai disparar uma execução.
func (s *Service) MoveCard(ctx context.Context, id, columnID int64, position int) (db.Card, error) {
	var out db.Card
	err := s.withCard(ctx, id, func(q *db.Queries, card db.Card) error {
		col, err := q.GetColumn(ctx, columnID)
		if err != nil {
			return notFound(err, "column")
		}
		if col.BoardID != card.BoardID {
			return fmt.Errorf("%w: the column belongs to another board", ErrInvalid)
		}

		ids, err := q.ListCardIDs(ctx, columnID)
		if err != nil {
			return err
		}
		if err := q.SetCardColumn(ctx, db.SetCardColumnParams{ID: id, ColumnID: columnID}); err != nil {
			return err
		}
		for i, cardID := range placeAt(ids, id, position) {
			if err := q.SetCardPosition(ctx, db.SetCardPositionParams{ID: cardID, Position: int32(i)}); err != nil {
				return err
			}
		}
		out, err = q.GetCard(ctx, id)
		return err
	})
	return out, err
}

func (s *Service) DeleteCard(ctx context.Context, id int64) error {
	return s.withCard(ctx, id, func(q *db.Queries, _ db.Card) error {
		_, err := q.DeleteCard(ctx, id)
		return err
	})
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
