// Package api recebe HTTP, chama o domínio e responde em JSON. Sem regra de negócio.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/eduahcb/osamu/internal/server/auth"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
)

type handler struct {
	app     context.Context // cancelado quando o server desliga
	board   *board.Service
	library *library.Service
	runs    *orchestrator.Orchestrator
}

// New monta as rotas. Os padrões "MÉTODO /caminho/{id}" são do próprio net/http.
// Com a autenticação nula, as rotas de login não existem.
func New(app context.Context, b *board.Service, lib *library.Service, o *orchestrator.Orchestrator, runner http.Handler, a *Auth) http.Handler {
	h := &handler{app: app, board: b, library: lib, runs: o}
	mux := http.NewServeMux()

	if a != nil {
		mux.HandleFunc("GET /api/auth/google", a.login)
		mux.HandleFunc("GET /api/auth/google/callback", a.callback)
		mux.HandleFunc("POST /api/auth/logout", a.logout)
		mux.HandleFunc("GET /api/me", a.requireUser(a.me))
	}

	mux.Handle("GET /api/runner/ws", runner)
	mux.HandleFunc("PUT /api/columns/{id}/agent", h.setColumnAgent)
	mux.HandleFunc("POST /api/cards/{id}/publish", h.publishCard)
	mux.HandleFunc("GET /api/cards/{id}/artifacts", h.listArtifacts)
	mux.HandleFunc("PUT /api/cards/{id}/artifacts/{name}", h.editArtifact)
	mux.HandleFunc("POST /api/runs/{id}/approve", h.approveRun)
	mux.HandleFunc("POST /api/runs/{id}/request-changes", h.requestChanges)
	mux.HandleFunc("GET /api/cards/{id}/runs", h.listRuns)
	mux.HandleFunc("GET /api/runs/{id}/events", h.listRunEvents)
	mux.HandleFunc("POST /api/runs/{id}/cancel", h.cancelRun)
	mux.HandleFunc("GET /api/runs/{id}/stream", h.streamRun)
	mux.HandleFunc("GET /api/stream", h.streamState)

	mux.HandleFunc("GET /api/skills", h.listSkills)
	mux.HandleFunc("GET /api/skills/search", h.searchSkills)
	mux.HandleFunc("POST /api/skills", h.createSkill)
	mux.HandleFunc("PUT /api/skills/{id}", h.updateSkill)
	mux.HandleFunc("DELETE /api/skills/{id}", deleteByID(lib.DeleteSkill))
	mux.HandleFunc("GET /api/agents", h.listAgents)
	mux.HandleFunc("GET /api/agents/search", h.searchAgents)
	mux.HandleFunc("POST /api/agents", h.createAgent)
	mux.HandleFunc("PUT /api/agents/{id}", h.updateAgent)
	mux.HandleFunc("DELETE /api/agents/{id}", deleteByID(lib.DeleteAgent))

	mux.HandleFunc("GET /api/boards", h.listBoards)
	mux.HandleFunc("POST /api/boards", h.createBoard)
	mux.HandleFunc("GET /api/boards/{id}", h.getBoard)

	mux.HandleFunc("GET /api/projects", h.listProjects)
	mux.HandleFunc("GET /api/projects/search", h.searchProjects)
	mux.HandleFunc("POST /api/projects", h.createProject)
	mux.HandleFunc("DELETE /api/projects/{id}", h.deleteProject)

	mux.HandleFunc("POST /api/boards/{id}/columns", h.createColumn)
	mux.HandleFunc("PATCH /api/columns/{id}", h.renameColumn)
	mux.HandleFunc("POST /api/columns/{id}/move", h.moveColumn)
	mux.HandleFunc("DELETE /api/columns/{id}", h.deleteColumn)

	mux.HandleFunc("POST /api/columns/{id}/cards", h.createCard)
	mux.HandleFunc("PATCH /api/cards/{id}", h.updateCard)
	mux.HandleFunc("POST /api/cards/{id}/move", h.moveCard)
	mux.HandleFunc("DELETE /api/cards/{id}", h.deleteCard)

	return mux
}

// pathID lê o {id} da rota.
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: id %q", board.ErrInvalid, r.PathValue("id"))
	}
	return id, nil
}

// decode lê o corpo JSON.
func decode(w http.ResponseWriter, r *http.Request, into any) error {
	// Exigir este Content-Type impede que um site qualquer, aberto no seu
	// navegador, envie comandos para o servidor local.
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct != "application/json" {
		return fmt.Errorf("%w: use Content-Type: application/json", board.ErrInvalid)
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%w: JSON: %v", board.ErrInvalid, err)
	}
	return nil
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}

// reply responde com o resultado ou traduz o erro do domínio para HTTP.
func reply(w http.ResponseWriter, status int, body any, err error) {
	switch {
	case err == nil && status == http.StatusNoContent:
		w.WriteHeader(status)
		return
	case err == nil:
		respond(w, status, body)
		return
	case errors.Is(err, board.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, board.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, board.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, auth.ErrUnauthenticated):
		status = http.StatusUnauthorized
	case errors.Is(err, auth.ErrNotConfigured):
		status = http.StatusServiceUnavailable
	default:
		// Erros internos vão para o log, não para quem chamou.
		slog.Error("internal error", "error", err)
		err, status = errors.New("internal error"), http.StatusInternalServerError
	}
	respond(w, status, map[string]string{"error": err.Error()})
}
