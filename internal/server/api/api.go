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

	// Com login, toda rota da API exige sessão, menos as de login e a do runner
	// (o runner é um processo, e se identifica com o próprio token).
	route := mux.HandleFunc
	if a != nil {
		route = func(pattern string, handler func(http.ResponseWriter, *http.Request)) {
			mux.HandleFunc(pattern, a.requireUser(handler))
		}
		mux.HandleFunc("GET /api/auth/google", a.login)
		mux.HandleFunc("GET /api/auth/google/callback", a.callback)
		mux.HandleFunc("POST /api/auth/logout", a.logout)
		mux.HandleFunc("GET /api/me", a.requireUser(a.me))
		mux.HandleFunc("GET /api/api-keys", a.requireUser(a.listKeys))
		mux.HandleFunc("POST /api/api-keys", a.requireUser(a.createKey))
		mux.HandleFunc("DELETE /api/api-keys/{id}", a.requireUser(a.revokeKey))
	}

	mux.Handle("GET /api/runner/ws", runner)
	route("PUT /api/columns/{id}/agent", h.setColumnAgent)
	route("POST /api/cards/{id}/publish", h.publishCard)
	route("GET /api/cards/{id}/artifacts", h.listArtifacts)
	route("PUT /api/cards/{id}/artifacts/{name}", h.editArtifact)
	route("POST /api/runs/{id}/approve", h.approveRun)
	route("POST /api/runs/{id}/request-changes", h.requestChanges)
	route("GET /api/cards/{id}/runs", h.listRuns)
	route("GET /api/runs/{id}/events", h.listRunEvents)
	route("POST /api/runs/{id}/cancel", h.cancelRun)
	route("GET /api/runs/{id}/stream", h.streamRun)
	route("GET /api/stream", h.streamState)
	route("GET /api/runner/models", h.runnerModels)
	route("POST /api/runner/models/refresh", h.refreshRunnerModels)

	route("GET /api/skills", h.listSkills)
	route("GET /api/skills/search", h.searchSkills)
	route("POST /api/skills", h.createSkill)
	route("PUT /api/skills/{id}", h.updateSkill)
	route("DELETE /api/skills/{id}", deleteByID(lib.DeleteSkill))
	route("GET /api/agents", h.listAgents)
	route("GET /api/agents/search", h.searchAgents)
	route("POST /api/agents", h.createAgent)
	route("PUT /api/agents/{id}", h.updateAgent)
	route("DELETE /api/agents/{id}", deleteByID(lib.DeleteAgent))

	route("GET /api/boards", h.listBoards)
	route("POST /api/boards", h.createBoard)
	route("GET /api/boards/{id}", h.getBoard)

	route("GET /api/projects", h.listProjects)
	route("GET /api/projects/search", h.searchProjects)
	route("POST /api/projects", h.createProject)
	route("DELETE /api/projects/{id}", h.deleteProject)

	route("POST /api/boards/{id}/columns", h.createColumn)
	route("PATCH /api/columns/{id}", h.renameColumn)
	route("POST /api/columns/{id}/move", h.moveColumn)
	route("DELETE /api/columns/{id}", h.deleteColumn)

	route("POST /api/columns/{id}/cards", h.createCard)
	route("GET /api/cards/{id}", h.getCard)
	route("PATCH /api/cards/{id}", h.updateCard)
	route("POST /api/cards/{id}/move", h.moveCard)
	route("DELETE /api/cards/{id}", h.deleteCard)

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
	case errors.Is(err, board.ErrInvalid), errors.Is(err, auth.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, board.ErrNotFound), errors.Is(err, auth.ErrKeyNotFound):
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
