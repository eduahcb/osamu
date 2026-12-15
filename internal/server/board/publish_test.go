package board_test

import (
	"context"
	"testing"

	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

func TestPublishWithoutPullRequestFails(t *testing.T) {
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
	card, err := boards.CreateCard(ctx, col.ID, repo.ID, "t", "")
	if err != nil {
		t.Fatal(err)
	}
	// Como um runner antigo responderia: terminou, mas sem endereço de PR.
	run, err := st.Queries().CreatePublishRun(ctx, card.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Queries().ClaimRun(ctx); err != nil {
		t.Fatal(err)
	}
	if err := boards.FinishRun(ctx, run.ID, board.Outcome{Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}

	runs, err := boards.CardRuns(ctx, card.ID)
	if err != nil || len(runs) != 1 || runs[0].Status != "failed" || runs[0].Error == "" {
		t.Errorf("runs = %+v, %v", runs, err)
	}
}
