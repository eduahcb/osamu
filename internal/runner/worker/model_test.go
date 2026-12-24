package worker

import (
	"context"
	"errors"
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
	for _, want := range []string{"no model for this column", "column settings", "osamu provider add <name> --model <model>"} {
		if !strings.Contains(done.Error, want) {
			t.Errorf("error %q lacks %q", done.Error, want)
		}
	}
	if len(rec.models) != 0 || folder || events != 0 {
		t.Errorf("the run went on: executor %v, folder %v, events %d", rec.models, folder, events)
	}
}

func TestChooseDecidesTheProviderAndTheEventComesBeforeTheModel(t *testing.T) {
	w, _, _, _ := setup(t)
	rec := &recorder{}
	w.Choose = func(provider, model string) (Choice, error) {
		return Choice{Provider: "p-" + provider, Model: "m-" + model, Executor: rec}, nil
	}
	var kinds []string
	var texts []string
	done := w.Run(context.Background(), protocol.Job{CardID: 7, Origin: "github.com/o/r", Title: "t", Provider: "x", Model: "y"}, func(e protocol.Event) {
		if e.Kind == protocol.KindProvider || e.Kind == protocol.KindModel {
			kinds, texts = append(kinds, e.Kind), append(texts, e.Text)
		}
	})
	if done.Error != "" {
		t.Fatal(done.Error)
	}
	if strings.Join(kinds, ",") != "provider,model" || strings.Join(texts, ",") != "p-x,m-y" {
		t.Errorf("events = %v %v", kinds, texts)
	}
	if len(rec.models) != 1 || rec.models[0] != "m-y" {
		t.Errorf("the executor got %v", rec.models)
	}
}

func TestAProviderThatCannotBeChosenFailsBeforeTheRepository(t *testing.T) {
	rec := &recorder{}
	folder := false
	w := Worker{Home: t.TempDir(), Timeout: time.Minute,
		Choose: func(string, string) (Choice, error) {
			return Choice{}, errors.New("provider \"x\" is not configured on this runner")
		},
		Folder: func(context.Context, string) (string, error) { folder = true; return "", nil }}
	events := 0
	done := w.Run(context.Background(), protocol.Job{CardID: 1, Origin: "github.com/o/r", Provider: "x"}, func(protocol.Event) { events++ })
	if !strings.Contains(done.Error, "not configured on this runner") || folder || events != 0 || len(rec.models) != 0 {
		t.Errorf("done = %q, folder %v, events %d", done.Error, folder, events)
	}
}
