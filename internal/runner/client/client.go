// Package client conecta o runner ao server e executa os trabalhos recebidos.
package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/eduahcb/osamu/internal/protocol"
)

// Handler executa um trabalho, chamando emit a cada evento.
type Handler func(ctx context.Context, job protocol.Job, emit func(protocol.Event)) protocol.Done

// ErrUnauthorized: o server recusou a chave do runner. Tentar de novo não adianta.
var ErrUnauthorized = errors.New("the server rejected the runner's API key: run `osamu login` with a valid key")

type Client struct {
	URL    string // ex.: ws://127.0.0.1:8080/api/runner/ws
	Token  string
	Handle Handler
	// OnConnect é chamado a cada conexão feita. Sem ele, a conexão vai para o log.
	OnConnect func()
	// Models lista os modelos do provedor. Sem ele, o runner não anuncia nenhum.
	// Falhar não derruba a conexão: o motivo vai no próprio anúncio.
	Models func(ctx context.Context) protocol.Models
	// Reannounce pede um novo anúncio na hora (o runner recarregou os provedores). Pode ser nulo.
	Reannounce <-chan struct{}
	// AnnounceEvery é de quanto em quanto tempo o runner anuncia de novo, para o server ver os
	// modelos que o provedor passou a oferecer. Zero usa DefaultAnnounceEvery.
	AnnounceEvery time.Duration
}

// DefaultAnnounceEvery é o intervalo do anúncio periódico dos modelos.
const DefaultAnnounceEvery = 6 * time.Hour

// Run mantém o runner conectado até o contexto acabar, reconectando quando cair.
func (c Client) Run(ctx context.Context) error {
	wait := time.Second
	for ctx.Err() == nil {
		connected, err := c.session(ctx)
		if errors.Is(err, ErrUnauthorized) {
			return err
		}
		if ctx.Err() != nil {
			break
		}
		if connected {
			wait = time.Second
		}
		slog.Warn("not connected, retrying", "in", wait, "error", err)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
		}
		wait = min(wait*2, 30*time.Second) // espera cada vez mais, até 30s
	}
	return nil
}

func (c Client) session(ctx context.Context) (bool, error) {
	opts := &websocket.DialOptions{HTTPHeader: http.Header{}}
	if c.Token != "" {
		opts.HTTPHeader.Set("Authorization", "Bearer "+c.Token)
	}
	ws, resp, err := websocket.Dial(ctx, c.URL, opts)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusUnauthorized {
			return false, ErrUnauthorized
		}
		return false, fmt.Errorf("connect: %w", err)
	}
	defer ws.CloseNow()
	ws.SetReadLimit(4 << 20)
	if c.OnConnect != nil {
		c.OnConnect()
	} else {
		slog.Info("connected", "server", c.URL)
	}

	// Se a conexão cair, o trabalho em andamento é cancelado junto.
	ctx, cancelSession := context.WithCancel(ctx)
	var jobs sync.WaitGroup
	defer jobs.Wait()
	defer cancelSession()

	// Listar pode demorar (é uma chamada ao provedor), então roda à parte e o loop segue ouvindo.
	announce := func() {
		if c.Models == nil {
			return
		}
		jobs.Go(func() {
			models := c.Models(ctx)
			if models.Names == nil {
				models.Names = []string{}
			}
			if models.Providers == nil {
				models.Providers = []protocol.ProviderModels{}
			}
			if err := wsjson.Write(ctx, ws, protocol.Message{Type: protocol.TypeModels, Models: &models}); err != nil {
				slog.Warn("send models", "error", err)
			}
		})
	}
	announce()
	jobs.Go(func() { c.reannounceLoop(ctx, announce) })

	var running int64
	cancelJob := context.CancelFunc(func() {})
	for {
		var msg protocol.Message
		if err := wsjson.Read(ctx, ws, &msg); err != nil {
			return true, err
		}
		switch {
		case msg.Type == protocol.TypeModelsRequest:
			announce()
		case msg.Type == protocol.TypeCancel && msg.RunID == running:
			cancelJob()
		case msg.Type == protocol.TypeJob && msg.Job != nil:
			job := *msg.Job
			cancelJob() // libera o contexto do trabalho anterior
			jobCtx, cancel := context.WithCancel(ctx)
			cancelJob = cancel // guardado para o "cancel" e liberado no próximo trabalho
			running = job.RunID
			// Em outra goroutine, para continuarmos ouvindo um "cancel".
			jobs.Go(func() {
				send := func(m protocol.Message) {
					m.RunID = job.RunID
					if err := wsjson.Write(ctx, ws, m); err != nil {
						slog.Warn("send", "error", err)
					}
				}
				done := c.Handle(jobCtx, job, func(e protocol.Event) {
					send(protocol.Message{Type: protocol.TypeEvent, Event: &e})
				})
				send(protocol.Message{Type: protocol.TypeDone, Done: &done})
			})
		}
	}
}

// reannounceLoop anuncia de novo a cada AnnounceEvery e sempre que o runner pede, até a sessão acabar.
func (c Client) reannounceLoop(ctx context.Context, announce func()) {
	every := c.AnnounceEvery
	if every <= 0 {
		every = DefaultAnnounceEvery
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			announce()
		case <-c.Reannounce:
			announce()
		case <-ctx.Done():
			return
		}
	}
}
