// Package orchestrator decide o que roda e quando, e muda os estados das execuções.
package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/notify"
	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// ErrRunnerBusy: no MVP há um runner por vez.
var ErrRunnerBusy = errors.New("another runner is already connected")

// Conn é a conexão com um runner. A interface permite testar sem WebSocket.
type Conn interface {
	Send(ctx context.Context, msg protocol.Message) error
	Receive(ctx context.Context) (protocol.Message, error)
}

type Orchestrator struct {
	// Changes avisa sobre estados e runner; Logs, sobre linhas novas de log.
	Changes notify.Broker
	Logs    notify.Broker

	store  *store.Store
	boards *board.Service // aplica as regras da coluna quando uma execução termina
	// wake tem capacidade 1: vários avisos seguidos viram um só.
	wake chan struct{}

	mu       sync.Mutex // protege os campos abaixo
	conn     Conn
	current  int64 // execução em andamento, ou 0
	canceled bool
}

func New(s *store.Store) *Orchestrator {
	return &Orchestrator{store: s, boards: board.NewService(s), wake: make(chan struct{}, 1)}
}

// Wake avisa que há trabalho novo, sem nunca bloquear quem chama.
func (o *Orchestrator) Wake() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

// Recover marca como falhas as execuções interrompidas por uma queda do server.
func (o *Orchestrator) Recover(ctx context.Context) error {
	n, err := o.store.Queries().FailRunningRuns(ctx, "the server restarted during the run")
	if n > 0 {
		slog.Warn("marked interrupted runs as failed", "count", n)
	}
	return err
}

// Serve atende um runner até ele desconectar: pega um trabalho, envia e espera o fim.
func (o *Orchestrator) Serve(ctx context.Context, conn Conn) error {
	if err := o.attach(conn); err != nil {
		return err
	}
	defer o.detach()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Uma goroutine lê o tempo todo, para percebermos a queda mesmo sem trabalho.
	incoming := make(chan protocol.Message)
	failed := make(chan error, 1)
	go func() {
		for {
			msg, err := conn.Receive(ctx)
			if err != nil {
				failed <- err
				return
			}
			select {
			case incoming <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		job, err := o.claim(ctx)
		if err != nil {
			return err
		}
		if job == nil { // fila vazia: esperar
			select {
			case <-o.wake:
			case msg := <-incoming:
				o.control(ctx, msg) // nada esperado agora, só o anúncio de modelos
			case err := <-failed:
				return err
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}
		if err := o.execute(ctx, conn, *job, incoming, failed); err != nil {
			return err
		}
	}
}

// execute envia o trabalho e consome as mensagens até o "done".
func (o *Orchestrator) execute(ctx context.Context, conn Conn, job protocol.Job, incoming <-chan protocol.Message, failed <-chan error) error {
	// As gravações finais precisam acontecer mesmo se ctx já foi cancelado.
	dbCtx := context.WithoutCancel(ctx)
	abort := func(cause error) error {
		o.finish(dbCtx, job.RunID, protocol.Done{Error: "runner disconnected: " + cause.Error()})
		return cause
	}

	slog.Info("run started", "run", job.RunID, "card", job.CardID)
	if err := conn.Send(ctx, protocol.Message{Type: protocol.TypeJob, RunID: job.RunID, Job: &job}); err != nil {
		return abort(err)
	}
	for {
		select {
		case msg := <-incoming:
			if o.control(dbCtx, msg) {
				continue
			}
			if msg.RunID != job.RunID {
				continue
			}
			switch {
			case msg.Type == protocol.TypeEvent && msg.Event != nil:
				o.record(dbCtx, job.RunID, *msg.Event)
			case msg.Type == protocol.TypeDone && msg.Done != nil:
				o.finish(dbCtx, job.RunID, *msg.Done)
				return nil
			}
		case err := <-failed:
			return abort(err)
		case <-ctx.Done():
			return abort(ctx.Err())
		}
	}
}

// claim tira o próximo da fila. Devolve nil se não houver nada.
func (o *Orchestrator) claim(ctx context.Context) (*protocol.Job, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	var job *protocol.Job
	err := o.store.InTx(ctx, func(q *db.Queries) error {
		for {
			claimed, err := q.ClaimRun(ctx)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			id := claimed.ID
			if claimed.Kind == protocol.KindPublish {
				job, err = buildPublishJob(ctx, q, id)
				return err
			}
			row, err := q.GetJob(ctx, id)
			if errors.Is(err, pgx.ErrNoRows) { // a coluna perdeu o agente: falha e segue a fila
				_, err = q.FinishRun(ctx, db.FinishRunParams{ID: id, Status: "failed", Error: "the column has no agent anymore"})
				if err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return fmt.Errorf("load job %d: %w", id, err)
			}
			job, err = buildJob(ctx, q, row)
			return err
		}
	})
	if err != nil {
		return nil, err
	}
	if job != nil {
		o.current, o.canceled = job.RunID, false
		o.Changes.Publish()
	}
	return job, nil
}

// Cancel cancela uma execução na fila ou em andamento.
func (o *Orchestrator) Cancel(ctx context.Context, runID int64) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	n, err := o.store.Queries().CancelQueuedRun(ctx, runID)
	if err != nil {
		return err
	}
	if n > 0 {
		o.publishEnd()
		return nil
	}
	if runID != o.current || o.conn == nil {
		return fmt.Errorf("%w: the run is not active", board.ErrConflict)
	}
	// O estado só muda quando o runner confirmar com "done".
	o.canceled = true
	return o.conn.Send(ctx, protocol.Message{Type: protocol.TypeCancel, RunID: runID})
}

// control trata as mensagens que não pertencem a uma execução. Devolve true se era uma delas.
func (o *Orchestrator) control(ctx context.Context, msg protocol.Message) bool {
	if msg.Type != protocol.TypeModels {
		return false
	}
	if msg.Models == nil {
		return true
	}
	names := msg.Models.Names
	if names == nil {
		names = []string{}
	}
	providers := msg.Models.Providers
	if providers == nil {
		providers = []protocol.ProviderModels{}
	}
	for i := range providers {
		if providers[i].Names == nil {
			providers[i].Names = []string{}
		}
	}
	list, err := json.Marshal(providers)
	if err == nil {
		err = o.store.Queries().SaveRunnerModels(context.WithoutCancel(ctx), db.SaveRunnerModelsParams{
			Executor: msg.Models.Executor, Models: names, Error: msg.Models.Error,
			Providers: list, DefaultProvider: msg.Models.Default,
		})
	}
	if err != nil {
		slog.Error("save runner models", "error", err)
		return true
	}
	o.Changes.Publish()
	return true
}

// RequestModels pede ao runner conectado que anuncie os modelos de novo. A resposta chega
// pelo próprio WebSocket e é gravada por control.
func (o *Orchestrator) RequestModels(ctx context.Context) error {
	o.mu.Lock()
	conn := o.conn
	o.mu.Unlock()
	if conn == nil {
		return fmt.Errorf("%w: no runner is connected", board.ErrConflict)
	}
	return conn.Send(ctx, protocol.Message{Type: protocol.TypeModelsRequest})
}

// RunnerModels devolve o que o runner anunciou por último, mesmo que ele tenha caído.
func (o *Orchestrator) RunnerModels(ctx context.Context) (RunnerModels, error) {
	out := RunnerModels{Connected: o.RunnerConnected(), Models: []string{}, Providers: []ProviderModels{}}
	row, err := o.store.Queries().GetRunnerModels(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Executor, out.Models, out.Error, out.UpdatedAt = row.Executor, row.Models, row.Error, &row.UpdatedAt
	out.Default = row.DefaultProvider
	var stored []protocol.ProviderModels // guardado como o runner anunciou
	if err := json.Unmarshal(row.Providers, &stored); err != nil {
		return out, fmt.Errorf("read announced providers: %w", err)
	}
	for _, p := range stored {
		out.Providers = append(out.Providers, ProviderModels{Name: p.Name, Type: p.Type, Models: nonNil(p.Names), Error: p.Error})
	}
	return out, nil
}

// RunnerModels é a resposta de GET /api/runner/models. Executor, Models e Error são os do provedor
// padrão e existem para telas mais antigas; Providers tem todos.
type RunnerModels struct {
	Connected bool             `json:"connected"`
	Executor  string           `json:"executor"`
	Models    []string         `json:"models"`
	Error     string           `json:"error"`
	Providers []ProviderModels `json:"providers"`
	Default   string           `json:"default"`    // nome do provedor padrão do runner
	UpdatedAt *time.Time       `json:"updated_at"` // nulo: o runner nunca anunciou
}

// ProviderModels são os modelos de um provedor do runner.
type ProviderModels struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Models []string `json:"models"`
	Error  string   `json:"error"`
}

func nonNil(names []string) []string {
	if names == nil {
		return []string{}
	}
	return names
}

func (o *Orchestrator) record(ctx context.Context, runID int64, event protocol.Event) {
	// O provedor e o modelo efetivos vão para o registro da execução, não para o log.
	if event.Kind == protocol.KindProvider {
		if err := o.store.Queries().SetRunProvider(ctx, db.SetRunProviderParams{ID: runID, Provider: event.Text}); err != nil {
			slog.Error("record provider", "run", runID, "error", err)
		}
		o.Changes.Publish()
		return
	}
	if event.Kind == protocol.KindModel {
		if err := o.store.Queries().SetRunModel(ctx, db.SetRunModelParams{ID: runID, Model: event.Text}); err != nil {
			slog.Error("record model", "run", runID, "error", err)
		}
		o.Changes.Publish()
		return
	}
	// Consumo não entra no log: soma na execução e atualiza o quadro.
	if event.Kind == "usage" {
		err := o.store.Queries().AddRunUsage(ctx, db.AddRunUsageParams{
			ID: runID, InputTokens: int32(event.InputTokens), OutputTokens: int32(event.OutputTokens),
		})
		if err != nil {
			slog.Error("record usage", "run", runID, "error", err)
		}
		o.Changes.Publish()
		return
	}
	data, err := json.Marshal(event)
	if err == nil {
		err = o.store.Queries().CreateRunEvent(ctx, db.CreateRunEventParams{RunID: runID, Data: data})
	}
	if err != nil {
		slog.Error("record event", "run", runID, "error", err)
	}
	o.Logs.Publish()
}

func (o *Orchestrator) finish(ctx context.Context, runID int64, done protocol.Done) {
	o.mu.Lock()
	defer o.mu.Unlock()

	status := "succeeded"
	switch {
	case o.canceled:
		// O erro que chega é só o efeito do cancelamento, não uma falha.
		status, done.Error = "canceled", ""
	case done.Error != "":
		status = "failed"
	}
	artifact := ""
	if done.Artifact != nil {
		artifact = done.Artifact.Content
	}
	err := o.boards.FinishRun(ctx, runID, board.Outcome{
		Status: status, Error: done.Error, Result: done.Result, Commit: done.Commit,
		Turns: done.Turns, Artifact: artifact, PRURL: done.PRURL,
	})
	if err != nil {
		slog.Error("finish run", "run", runID, "error", err)
	}
	o.current = 0
	o.publishEnd()
	slog.Info("run finished", "run", runID, "status", status)
}

func (o *Orchestrator) attach(conn Conn) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.conn != nil {
		return ErrRunnerBusy
	}
	o.conn = conn
	o.Changes.Publish()
	return nil
}

func (o *Orchestrator) detach() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.conn = nil
	o.Changes.Publish()
}

// publishEnd avisa os dois lados de que uma execução acabou.
func (o *Orchestrator) publishEnd() {
	o.Changes.Publish()
	o.Logs.Publish()
}

func (o *Orchestrator) RunnerConnected() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.conn != nil
}
