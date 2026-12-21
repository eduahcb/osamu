package board_test

import (
	"context"
	"testing"

	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

// O estado do card segue a execução mais recente, do GetCard e do quadro.
func TestCardStatusFollowsTheLatestRun(t *testing.T) {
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

	check := func(step, status, errText string, hasRun bool) {
		t.Helper()
		got, err := boards.GetCard(ctx, card.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != status || got.Error != errText || (got.LastRunID != nil) != hasRun {
			t.Errorf("%s: GetCard = status %q, error %q, last run %v; quero %q, %q, %v",
				step, got.Status, got.Error, got.LastRunID, status, errText, hasRun)
		}
		view, err := boards.View(ctx, b.ID)
		if err != nil {
			t.Fatal(err)
		}
		if in := view.Columns[0].Cards[0]; in.Status != status || in.Error != errText {
			t.Errorf("%s: View = status %q, error %q", step, in.Status, in.Error)
		}
	}

	check("sem execução", board.StatusIdle, "", false)

	run, err := st.Queries().CreatePublishRun(ctx, card.ID)
	if err != nil {
		t.Fatal(err)
	}
	check("na fila", board.StatusQueued, "", true)

	if _, err := st.Queries().ClaimRun(ctx); err != nil {
		t.Fatal(err)
	}
	check("rodando", board.StatusRunning, "", true)

	if err := boards.FinishRun(ctx, run.ID, board.Outcome{Status: "failed", Error: "boom"}); err != nil {
		t.Fatal(err)
	}
	check("falhou", board.StatusFailed, "boom", true)

	if _, err := boards.GetCard(ctx, card.ID+999); err == nil {
		t.Error("GetCard de um card que não existe devia falhar")
	}
}
