package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

// Server-Sent Events: uma resposta HTTP que não termina, onde o server escreve
// quando quer. O navegador reconecta sozinho se ela cair.

func startStream(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
}

// send escreve um evento e o empurra para a rede na hora.
func send(w http.ResponseWriter, event string, id int64, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	if id > 0 {
		// O navegador devolve o último id em Last-Event-ID ao reconectar.
		if _, err := fmt.Fprintf(w, "id: %d\n", id); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	return http.NewResponseController(w).Flush()
}

// streamState avisa quando uma execução muda de estado ou o runner entra e sai.
func (h *handler) streamState(w http.ResponseWriter, r *http.Request) {
	// Inscrever antes do primeiro envio: nenhuma mudança se perde no meio.
	changed, cancel := h.runs.Changes.Subscribe()
	defer cancel()
	startStream(w)

	for {
		state := map[string]bool{"runner_connected": h.runs.RunnerConnected()}
		if send(w, "state", 0, state) != nil {
			return
		}
		select {
		case <-changed:
		case <-r.Context().Done(): // o navegador saiu
			return
		case <-h.app.Done(): // o server está desligando
			return
		}
	}
}

// streamRun envia o log de uma execução: primeiro o que já existe, depois o que chegar.
func (h *handler) streamRun(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	logged, cancel := h.runs.Logs.Subscribe()
	defer cancel()
	if _, err := h.board.RunActive(r.Context(), id); err != nil {
		reply(w, 0, nil, err)
		return
	}
	startStream(w)

	// Vazio na primeira conexão: ParseInt devolve 0.
	last, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
	for {
		// O estado é lido antes dos eventos: se já terminou, o log está completo.
		active, err := h.board.RunActive(r.Context(), id)
		if err != nil {
			slog.Error("stream run", "run", id, "error", err)
			return
		}
		events, err := h.board.RunEventsAfter(r.Context(), id, last)
		if err != nil {
			slog.Error("stream run", "run", id, "error", err)
			return
		}
		for _, e := range events {
			if send(w, "log", e.ID, e) != nil {
				return
			}
			last = e.ID
		}
		if !active {
			// Sem este aviso o navegador reconectaria para sempre.
			_ = send(w, "end", 0, struct{}{})
			return
		}
		select {
		case <-logged:
		case <-r.Context().Done():
			return
		case <-h.app.Done():
			return
		}
	}
}
