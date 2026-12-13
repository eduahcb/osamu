package board

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/eduahcb/osamu/internal/server/store/db"
)

// ColumnConfig diz o que acontece quando um card entra na coluna.
type ColumnConfig struct {
	AgentID  *int64 `json:"agent_id"` // nil: coluna sem agente
	Produces string `json:"produces"` // documento que a etapa entrega; vazio: nenhum
	Advance  string `json:"advance"`  // manual, approval ou auto
}

// O nome é um título, como "Plano". Ele vai para a URL e para o contexto do modelo.
var artifactName = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} _.-]{0,63}$`)

func (s *Service) SetColumnConfig(ctx context.Context, id int64, config ColumnConfig) (db.BoardColumn, error) {
	config.Produces = strings.TrimSpace(config.Produces)
	if config.Advance == "" {
		config.Advance = "manual"
	}
	if config.Produces != "" && !artifactName.MatchString(config.Produces) {
		return db.BoardColumn{}, fmt.Errorf("%w: use a short title such as Plan", ErrInvalid)
	}
	if !slices.Contains([]string{"manual", "approval", "auto"}, config.Advance) {
		return db.BoardColumn{}, fmt.Errorf("%w: advance must be manual, approval or auto", ErrInvalid)
	}
	out, err := s.store.Queries().SetColumnAgent(ctx, db.SetColumnAgentParams{
		ID: id, AgentID: config.AgentID, Produces: config.Produces, Advance: config.Advance,
	})
	if hasCode(err, foreignKeyViolation) {
		return db.BoardColumn{}, fmt.Errorf("%w: unknown agent", ErrInvalid)
	}
	if err != nil {
		return db.BoardColumn{}, notFound(err, "column")
	}
	return out, nil
}

// enqueue cria uma execução se a coluna tiver agente.
func enqueue(ctx context.Context, q *db.Queries, cardID int64, col db.BoardColumn, feedback string) (bool, error) {
	if col.AgentID == nil {
		return false, nil
	}
	_, err := q.CreateRun(ctx, db.CreateRunParams{CardID: cardID, ColumnID: col.ID, Feedback: feedback})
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
