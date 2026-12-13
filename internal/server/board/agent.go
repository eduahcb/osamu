package board

import (
	"context"
	"fmt"

	"osamu/internal/server/store/db"
)

// SetColumnAgent escolhe o agente da coluna; nil deixa a coluna sem agente.
func (s *Service) SetColumnAgent(ctx context.Context, id int64, agentID *int64) (db.BoardColumn, error) {
	out, err := s.store.Queries().SetColumnAgent(ctx, db.SetColumnAgentParams{ID: id, AgentID: agentID})
	if hasCode(err, "23503") { // chave estrangeira: o agente não existe
		return db.BoardColumn{}, fmt.Errorf("%w: unknown agent", ErrInvalid)
	}
	if err != nil {
		return db.BoardColumn{}, notFound(err, "column")
	}
	return out, nil
}

// enqueue cria uma execução se a coluna tiver agente.
func enqueue(ctx context.Context, q *db.Queries, cardID int64, col db.BoardColumn) (bool, error) {
	if col.AgentID == nil {
		return false, nil
	}
	_, err := q.CreateRun(ctx, db.CreateRunParams{CardID: cardID, ColumnID: col.ID})
	return err == nil, err
}

// ensureIdle trava o card enquanto um agente trabalha nele.
func ensureIdle(ctx context.Context, q *db.Queries, cardID int64) error {
	busy, err := q.HasActiveRun(ctx, cardID)
	if err != nil {
		return err
	}
	if busy {
		return fmt.Errorf("%w: an agent is working on this card; wait or cancel the run", ErrConflict)
	}
	return nil
}

func (s *Service) wakeIf(queued bool) {
	if queued && s.OnQueued != nil {
		s.OnQueued()
	}
}

func (s *Service) CardRuns(ctx context.Context, cardID int64) ([]db.Run, error) {
	return s.store.Queries().ListCardRuns(ctx, cardID)
}

// RunActive diz se a execução ainda está na fila ou rodando.
func (s *Service) RunActive(ctx context.Context, runID int64) (bool, error) {
	status, err := s.store.Queries().GetRunStatus(ctx, runID)
	if err != nil {
		return false, notFound(err, "run")
	}
	return status == "queued" || status == "running", nil
}

func (s *Service) RunEventsAfter(ctx context.Context, runID, after int64) ([]db.RunEvent, error) {
	return s.store.Queries().ListRunEventsAfter(ctx, db.ListRunEventsAfterParams{RunID: runID, ID: after})
}

func (s *Service) RunEvents(ctx context.Context, runID int64) ([]db.RunEvent, error) {
	return s.store.Queries().ListRunEvents(ctx, runID)
}
