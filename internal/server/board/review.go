package board

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// Outcome é como uma execução terminou.
type Outcome struct {
	Status, Error, Result, Commit string
	Turns, Tokens                 int
	Artifact                      string // conteúdo do documento da etapa, se houver
	PRURL                         string // endereço do PR, quando a execução publicou
}

// FinishRun grava o fim da execução e aplica as regras da coluna: guardar o
// documento, pedir aprovação ou avançar o card. Tudo ou nada.
func (s *Service) FinishRun(ctx context.Context, runID int64, out Outcome) error {
	run, err := s.store.Queries().GetRun(ctx, runID)
	if err != nil {
		return notFound(err, "run")
	}
	// Um runner antigo não conhece "publish" e rodaria um agente: isso não é sucesso.
	if run.Kind == protocol.KindPublish && out.Status == "succeeded" && out.PRURL == "" {
		out.Status, out.Error = "failed", "the runner did not open a pull request: restart it, it may be an old version"
	}
	queued := false
	err = s.withCard(ctx, run.CardID, func(q *db.Queries, card db.Card) error {
		n, err := q.FinishRun(ctx, db.FinishRunParams{
			ID: runID, Status: out.Status, Error: out.Error, Result: out.Result,
			CommitHash: out.Commit, Turns: int32(out.Turns), Tokens: int32(out.Tokens),
		})
		if err != nil || n == 0 || out.Status != "succeeded" {
			return err
		}
		if run.Kind == protocol.KindPublish {
			return q.SetCardPR(ctx, db.SetCardPRParams{ID: card.ID, PrUrl: out.PRURL})
		}
		if run.ColumnID == nil {
			return nil
		}
		col, err := q.GetColumn(ctx, *run.ColumnID)
		if err != nil {
			return err
		}
		if col.Produces != "" && out.Artifact != "" {
			if _, err := q.CreateArtifact(ctx, db.CreateArtifactParams{
				CardID: card.ID, RunID: &runID, Name: col.Produces, Content: out.Artifact,
			}); err != nil {
				return err
			}
		}
		switch col.Advance {
		case "approval":
			return q.SetRunReview(ctx, db.SetRunReviewParams{ID: runID, Review: "pending"})
		case "auto":
			queued, err = advance(ctx, q, card, col)
			return err
		}
		return nil
	})
	s.wakeIf(queued && err == nil)
	return err
}

// advance leva o card para a coluna à direita. Na última, ele fica.
func advance(ctx context.Context, q *db.Queries, card db.Card, from db.BoardColumn) (bool, error) {
	columns, err := q.ListColumns(ctx, from.BoardID)
	if err != nil {
		return false, err
	}
	for i, col := range columns {
		if col.ID == from.ID && i+1 < len(columns) {
			ids, err := q.ListCardIDs(ctx, columns[i+1].ID)
			if err != nil {
				return false, err
			}
			return move(ctx, q, card, columns[i+1], len(ids)) // no fim da fila
		}
	}
	return false, nil
}

// Approve aceita o resultado e avança o card.
func (s *Service) Approve(ctx context.Context, runID int64) error {
	return s.review(ctx, runID, func(q *db.Queries, card db.Card, col db.BoardColumn) (bool, error) {
		if err := q.SetRunReview(ctx, db.SetRunReviewParams{ID: runID, Review: "approved"}); err != nil {
			return false, err
		}
		return advance(ctx, q, card, col)
	})
}

// RequestChanges recusa o resultado e roda a etapa de novo com o seu comentário.
func (s *Service) RequestChanges(ctx context.Context, runID int64, comment string) error {
	comment, err := required("comment", strings.TrimSpace(comment))
	if err != nil {
		return err
	}
	return s.review(ctx, runID, func(q *db.Queries, card db.Card, col db.BoardColumn) (bool, error) {
		if err := q.SetRunReview(ctx, db.SetRunReviewParams{ID: runID, Review: "rejected"}); err != nil {
			return false, err
		}
		if col.AgentID == nil {
			return false, fmt.Errorf("%w: the column has no agent anymore", ErrConflict)
		}
		return enqueue(ctx, q, card.ID, col, comment)
	})
}

// review roda fn só se a execução ainda estiver esperando você.
func (s *Service) review(ctx context.Context, runID int64, fn func(*db.Queries, db.Card, db.BoardColumn) (bool, error)) error {
	run, err := s.store.Queries().GetRun(ctx, runID)
	if err != nil {
		return notFound(err, "run")
	}
	queued := false
	err = s.withCard(ctx, run.CardID, func(q *db.Queries, card db.Card) error {
		// Relê com o quadro travado: dois cliques não aprovam duas vezes.
		current, err := q.GetRun(ctx, runID)
		if err != nil {
			return err
		}
		if current.Review != "pending" || current.ColumnID == nil {
			return fmt.Errorf("%w: this run is not waiting for approval", ErrConflict)
		}
		col, err := q.GetColumn(ctx, *current.ColumnID)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("%w: the column was deleted", ErrConflict)
		}
		if err != nil {
			return err
		}
		queued, err = fn(q, card, col)
		return err
	})
	s.wakeIf(queued && err == nil)
	return err
}

func (s *Service) Artifacts(ctx context.Context, cardID int64) ([]db.Artifact, error) {
	return s.store.Queries().ListLatestArtifacts(ctx, cardID)
}

// EditArtifact grava a sua versão de um documento que o card já tem.
func (s *Service) EditArtifact(ctx context.Context, cardID int64, name, content string) (db.Artifact, error) {
	content, err := required("content", content)
	if err != nil {
		return db.Artifact{}, err
	}
	var out db.Artifact
	err = s.withCard(ctx, cardID, func(q *db.Queries, _ db.Card) error {
		if err := ensureIdle(ctx, q, cardID); err != nil {
			return err
		}
		exists, err := q.ArtifactExists(ctx, db.ArtifactExistsParams{CardID: cardID, Name: name})
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: artifact", ErrNotFound)
		}
		out, err = q.CreateArtifact(ctx, db.CreateArtifactParams{CardID: cardID, Name: name, Content: content})
		return err
	})
	return out, err
}

// Publish coloca na fila o envio da branch do card e a abertura do PR.
func (s *Service) Publish(ctx context.Context, cardID int64) error {
	err := s.withCard(ctx, cardID, func(q *db.Queries, _ db.Card) error {
		if err := ensureIdle(ctx, q, cardID); err != nil {
			return err
		}
		committed, err := q.HasCommit(ctx, cardID)
		if err != nil {
			return err
		}
		if !committed {
			return fmt.Errorf("%w: the card has no commit to publish", ErrConflict)
		}
		pending, err := q.HasPendingReview(ctx, cardID)
		if err != nil {
			return err
		}
		if pending {
			return fmt.Errorf("%w: approve or reject the pending run first", ErrConflict)
		}
		_, err = q.CreatePublishRun(ctx, cardID)
		return err
	})
	s.wakeIf(err == nil)
	return err
}
