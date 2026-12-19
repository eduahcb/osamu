package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/executor"
)

// recorder é um executor que só anota o modelo que recebeu.
type recorder struct{ models []string }

func (r *recorder) Run(_ context.Context, task executor.Task, _ func(executor.Event)) error {
	r.models = append(r.models, task.Model)
	return nil
}

func TestModelOfTheColumnWinsOverTheRunnerDefault(t *testing.T) {
	w, _, _, _ := setup(t)
	rec := &recorder{}
	w.Executor, w.DefaultModel = rec, "runner-default"

	for _, c := range []struct{ column, want string }{
		{"strong-model", "strong-model"},
		{"", "runner-default"},
	} {
		var announced []string
		job := protocol.Job{CardID: 7, Origin: "github.com/o/r", Title: "t", Model: c.column}
		done := w.Run(context.Background(), job, func(e protocol.Event) {
			if e.Kind == protocol.KindModel {
				announced = append(announced, e.Text)
			}
		})
		if done.Error != "" {
			t.Fatalf("column %q: %s", c.column, done.Error)
		}
		if got := rec.models[len(rec.models)-1]; got != c.want {
			t.Errorf("column %q: the executor got %q, want %q", c.column, got, c.want)
		}
		// O modelo efetivo é dito uma vez, para o server gravar na execução.
		if len(announced) != 1 || announced[0] != c.want {
			t.Errorf("column %q: announced %v, want [%s]", c.column, announced, c.want)
		}
	}
}

func TestRunWithoutAnyModelFailsBeforeTouchingTheRepository(t *testing.T) {
	rec := &recorder{}
	folder := false
	w := Worker{Executor: rec, Home: t.TempDir(), Timeout: time.Minute,
		Folder: func(context.Context, string) (string, error) { folder = true; return "", nil }}

	events := 0
	done := w.Run(context.Background(), protocol.Job{CardID: 1, Origin: "github.com/o/r"}, func(protocol.Event) { events++ })
	for _, want := range []string{"no model for this column", "column settings", "osamu config set model"} {
		if !strings.Contains(done.Error, want) {
			t.Errorf("error %q lacks %q", done.Error, want)
		}
	}
	if len(rec.models) != 0 || folder || events != 0 {
		t.Errorf("the run went on: executor %v, folder %v, events %d", rec.models, folder, events)
	}
}
