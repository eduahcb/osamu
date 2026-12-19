package api

import "net/http"

// runnerModels diz quais modelos o runner anunciou por último, para a tela escolher o da coluna.
func (h *handler) runnerModels(w http.ResponseWriter, r *http.Request) {
	out, err := h.runs.RunnerModels(r.Context())
	reply(w, http.StatusOK, out, err)
}

// refreshRunnerModels pede ao runner que busque os modelos de novo. Responde na hora (202);
// a lista nova chega pelo stream de estado e por GET /api/runner/models.
func (h *handler) refreshRunnerModels(w http.ResponseWriter, r *http.Request) {
	reply(w, http.StatusAccepted, map[string]bool{"requested": true}, h.runs.RequestModels(r.Context()))
}
