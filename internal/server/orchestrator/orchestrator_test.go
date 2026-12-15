package orchestrator_test

import (
	"context"
	"testing"

	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

func TestRecoverFailsInterruptedRuns(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
	boards := board.NewService(st)

	repo, err := boards.CreateProject(ctx, "git@github.com:o/r.git")
	if err != nil {
		t.Fatal(err)
	}
	b, err := boards.CreateBoard(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	col, err := boards.CreateColumn(ctx, b.ID, "c")
	if err != nil {
		t.Fatal(err)
	}
	agent, err := library.NewService(st).SaveAgent(ctx, 0, library.AgentInput{Name: "a", Instructions: "i", Tools: []string{"read"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := boards.SetColumnConfig(ctx, col.ID, board.ColumnConfig{AgentID: &agent.ID}); err != nil {
		t.Fatal(err)
	}
	card, err := boards.CreateCard(ctx, col.ID, repo.ID, "t", "")
	if err != nil {
		t.Fatal(err)
	}
	// O server "cai" com a execução em andamento.
	if _, err := st.Queries().ClaimRun(ctx); err != nil {
		t.Fatal(err)
	}

	if err := orchestrator.New(st).Recover(ctx); err != nil {
		t.Fatal(err)
	}
	runs, err := boards.CardRuns(ctx, card.ID)
	if err != nil || len(runs) != 1 || runs[0].Status != "failed" || runs[0].Error == "" {
		t.Errorf("runs = %+v, %v", runs, err)
	}
}
