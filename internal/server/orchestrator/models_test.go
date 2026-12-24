package orchestrator_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

// pipe é um runner falso: o que o server envia sai por out, e o que o runner "envia" entra por in.
type pipe struct {
	in  chan protocol.Message
	out chan protocol.Message
}

func newPipe() *pipe {
	return &pipe{in: make(chan protocol.Message, 8), out: make(chan protocol.Message, 8)}
}

func (p *pipe) Send(ctx context.Context, m protocol.Message) error {
	select {
	case p.out <- m:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *pipe) Receive(ctx context.Context) (protocol.Message, error) {
	select {
	case m := <-p.in:
		return m, nil
	case <-ctx.Done():
		return protocol.Message{}, ctx.Err()
	}
}

func (p *pipe) next(t *testing.T) protocol.Message {
	t.Helper()
	select {
	case m := <-p.out:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("the server sent nothing")
		return protocol.Message{}
	}
}

// serve liga o runner falso e devolve o orquestrador e uma função que o desliga.
func serve(t *testing.T, st *store.Store) (*orchestrator.Orchestrator, *pipe) {
	t.Helper()
	o := orchestrator.New(st)
	p := newPipe()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = o.Serve(ctx, p) }()
	t.Cleanup(func() { cancel(); <-done })
	waitFor(t, o.RunnerConnected)
	return o, p
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatal("the condition never became true")
}

func TestEachColumnRunsTheAgentWithItsOwnModel(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
	boards, lib := board.NewService(st), library.NewService(st)

	repo, _ := boards.CreateProject(ctx, "git@github.com:o/r.git")
	b, _ := boards.CreateBoard(ctx, "b")
	agent, err := lib.SaveAgent(ctx, 0, library.AgentInput{Name: "a", Instructions: "i", Tools: []string{"read"}})
	if err != nil {
		t.Fatal(err)
	}
	strong, weak, none := "strong-model", "weak-model", ""
	var cards [3]int64
	for i, model := range []*string{&strong, &weak, &none} {
		col, err := boards.CreateColumn(ctx, b.ID, "c")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := boards.SetColumnConfig(ctx, col.ID, board.ColumnConfig{AgentID: &agent.ID, Model: model}); err != nil {
			t.Fatal(err)
		}
		card, err := boards.CreateCard(ctx, col.ID, repo.ID, "t", "")
		if err != nil {
			t.Fatal(err)
		}
		cards[i] = card.ID
	}

	o, p := serve(t, st)
	o.Wake()
	for i, want := range []string{strong, weak, ""} {
		msg := p.next(t)
		if msg.Type != protocol.TypeJob || msg.Job.Model != want {
			t.Fatalf("job %d: %s model = %q, want %q", i, msg.Type, msg.Job.Model, want)
		}
		// O runner diz que modelo usou de fato (o da coluna ou o padrão dele) e termina.
		used := want
		if used == "" {
			used = "runner-default"
		}
		p.in <- protocol.Message{Type: protocol.TypeEvent, RunID: msg.RunID, Event: &protocol.Event{Kind: protocol.KindModel, Text: used}}
		p.in <- protocol.Message{Type: protocol.TypeDone, RunID: msg.RunID, Done: &protocol.Done{Result: "ok"}}
		waitFor(t, func() bool {
			runs, _ := boards.CardRuns(ctx, msg.Job.CardID)
			return len(runs) == 1 && runs[0].Status == "succeeded"
		})
		runs, _ := boards.CardRuns(ctx, msg.Job.CardID)
		var context struct {
			Model string `json:"model"`
			Agent struct{ Name string }
		}
		if err := json.Unmarshal(runs[0].Context, &context); err != nil || context.Model != used || context.Agent.Name != "a" {
			t.Errorf("run context = %s, want model %q", runs[0].Context, used)
		}
		events, _ := st.Queries().ListRunEvents(ctx, msg.RunID)
		for _, e := range events {
			if string(e.Data) != "" && json.Valid(e.Data) {
				var ev protocol.Event
				_ = json.Unmarshal(e.Data, &ev)
				if ev.Kind == protocol.KindModel {
					t.Errorf("the model event must not go to the log")
				}
			}
		}
	}
}

func TestRunnerModelsAreSavedAndCanBeRequestedAgain(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)

	// Antes de qualquer anúncio e sem runner: lista vazia, nada de erro.
	o := orchestrator.New(st)
	got, err := o.RunnerModels(ctx)
	if err != nil || got.Connected || got.UpdatedAt != nil || got.Models == nil || len(got.Models) != 0 {
		t.Fatalf("empty = %+v, %v", got, err)
	}
	if err := o.RequestModels(ctx); !errors.Is(err, board.ErrConflict) {
		t.Fatalf("request without a runner: %v", err)
	}

	o, p := serve(t, st)
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{Executor: "runtime", Names: []string{"m1", "m2"}}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return len(m.Models) == 2 })
	got, _ = o.RunnerModels(ctx)
	if !got.Connected || got.Executor != "runtime" || got.Models[1] != "m2" || got.Error != "" || got.UpdatedAt == nil {
		t.Fatalf("announced = %+v", got)
	}

	// O pedido de nova lista chega ao runner.
	if err := o.RequestModels(ctx); err != nil {
		t.Fatal(err)
	}
	if msg := p.next(t); msg.Type != protocol.TypeModelsRequest {
		t.Fatalf("message = %+v", msg)
	}

	// Um anúncio com erro (provedor fora do ar) troca a lista e guarda o motivo.
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{Executor: "runtime", Error: "provider returned 401"}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return m.Error != "" })
	if got, _ = o.RunnerModels(ctx); len(got.Models) != 0 || got.Error != "provider returned 401" {
		t.Fatalf("with an error = %+v", got)
	}

	// Um server que reiniciou, sem runner conectado, ainda mostra o último anúncio.
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{Executor: "runtime", Names: []string{"kept"}}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return len(m.Models) == 1 })
	if after, _ := orchestrator.New(st).RunnerModels(ctx); after.Connected || len(after.Models) != 1 || after.Models[0] != "kept" {
		t.Fatalf("after a restart = %+v", after)
	}
}

func TestRunnerModelsArriveDuringARun(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
	boards, lib := board.NewService(st), library.NewService(st)
	repo, _ := boards.CreateProject(ctx, "git@github.com:o/r.git")
	b, _ := boards.CreateBoard(ctx, "b")
	col, _ := boards.CreateColumn(ctx, b.ID, "c")
	agent, _ := lib.SaveAgent(ctx, 0, library.AgentInput{Name: "a", Instructions: "i", Tools: []string{"read"}})
	if _, err := boards.SetColumnConfig(ctx, col.ID, board.ColumnConfig{AgentID: &agent.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := boards.CreateCard(ctx, col.ID, repo.ID, "t", ""); err != nil {
		t.Fatal(err)
	}

	o, p := serve(t, st)
	o.Wake()
	job := p.next(t)
	// O anúncio chega no meio da execução e não atrapalha: é gravado, e a execução segue.
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{Executor: "runtime", Names: []string{"during"}}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return len(m.Models) == 1 })
	p.in <- protocol.Message{Type: protocol.TypeDone, RunID: job.RunID, Done: &protocol.Done{Result: "ok"}}
	waitFor(t, func() bool {
		runs, _ := boards.CardRuns(ctx, job.Job.CardID)
		return len(runs) == 1 && runs[0].Status == "succeeded"
	})
}

func TestRunnerAnnouncesAllProviders(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
	o, p := serve(t, st)
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{
		Executor: "runtime", Names: []string{"m1"}, Default: "gemini",
		Providers: []protocol.ProviderModels{
			{Name: "gemini", Type: "openai-compatible", Names: []string{"m1"}},
			{Name: "claude", Type: "claude-code", Names: []string{"sonnet", "opus"}},
			{Name: "broken", Type: "openai-compatible", Error: "provider returned 401"},
		},
	}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return len(m.Providers) == 3 })
	got, _ := o.RunnerModels(ctx)
	if got.Default != "gemini" || got.Executor != "runtime" || len(got.Models) != 1 {
		t.Fatalf("legacy fields = %+v", got)
	}
	if c := got.Providers[1]; c.Name != "claude" || c.Type != "claude-code" || len(c.Models) != 2 {
		t.Errorf("claude = %+v", c)
	}
	if b := got.Providers[2]; b.Error == "" || b.Models == nil || len(b.Models) != 0 {
		t.Errorf("broken = %+v (models must be [] and the error kept)", b)
	}
	// Um anúncio no formato antigo (sem provedores) deixa a lista vazia, nunca nula.
	p.in <- protocol.Message{Type: protocol.TypeModels, Models: &protocol.Models{Executor: "runtime", Names: []string{"old"}}}
	waitFor(t, func() bool { m, _ := o.RunnerModels(ctx); return len(m.Providers) == 0 && len(m.Models) == 1 })
	if m, _ := o.RunnerModels(ctx); m.Providers == nil {
		t.Error("providers must never be nil")
	}
}

func TestJobCarriesTheColumnProviderAndTheRunKeepsTheChosenOne(t *testing.T) {
	ctx := context.Background()
	st := storetest.Open(t)
	boards, lib := board.NewService(st), library.NewService(st)
	repo, _ := boards.CreateProject(ctx, "git@github.com:o/r.git")
	b, _ := boards.CreateBoard(ctx, "b")
	col, _ := boards.CreateColumn(ctx, b.ID, "c")
	agent, _ := lib.SaveAgent(ctx, 0, library.AgentInput{Name: "a", Instructions: "i", Tools: []string{"read"}})
	provider := "gemini"
	if _, err := boards.SetColumnConfig(ctx, col.ID, board.ColumnConfig{AgentID: &agent.ID, Provider: &provider}); err != nil {
		t.Fatal(err)
	}
	card, err := boards.CreateCard(ctx, col.ID, repo.ID, "t", "")
	if err != nil {
		t.Fatal(err)
	}

	o, p := serve(t, st)
	o.Wake()
	msg := p.next(t)
	if msg.Job.Provider != "gemini" {
		t.Fatalf("job provider = %q", msg.Job.Provider)
	}
	p.in <- protocol.Message{Type: protocol.TypeEvent, RunID: msg.RunID, Event: &protocol.Event{Kind: protocol.KindProvider, Text: "gemini"}}
	p.in <- protocol.Message{Type: protocol.TypeDone, RunID: msg.RunID, Done: &protocol.Done{Result: "ok"}}
	waitFor(t, func() bool {
		runs, _ := boards.CardRuns(ctx, card.ID)
		return len(runs) == 1 && runs[0].Status == "succeeded"
	})
	runs, _ := boards.CardRuns(ctx, card.ID)
	if runs[0].Provider != "gemini" {
		t.Errorf("run provider = %q", runs[0].Provider)
	}
	events, _ := st.Queries().ListRunEvents(ctx, msg.RunID)
	for _, e := range events {
		var ev protocol.Event
		if json.Unmarshal(e.Data, &ev) == nil && ev.Kind == protocol.KindProvider {
			t.Errorf("the provider event must not go to the log")
		}
	}
}
