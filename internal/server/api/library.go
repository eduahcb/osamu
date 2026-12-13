package api

import (
	"context"
	"net/http"

	"github.com/eduahcb/osamu/internal/server/library"
)

func (h *handler) listSkills(w http.ResponseWriter, r *http.Request) {
	out, err := h.library.Skills(r.Context())
	reply(w, http.StatusOK, out, err)
}

func (h *handler) searchSkills(w http.ResponseWriter, r *http.Request) {
	page, err := pageParam(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.library.SearchSkills(r.Context(), r.URL.Query().Get("q"), page)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) createSkill(w http.ResponseWriter, r *http.Request) {
	var in library.SkillInput
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.library.SaveSkill(r.Context(), 0, in)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) updateSkill(w http.ResponseWriter, r *http.Request) {
	var in library.SkillInput
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.library.SaveSkill(r.Context(), id, in)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) listAgents(w http.ResponseWriter, r *http.Request) {
	out, err := h.library.Agents(r.Context())
	reply(w, http.StatusOK, out, err)
}

func (h *handler) searchAgents(w http.ResponseWriter, r *http.Request) {
	page, err := pageParam(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.library.SearchAgents(r.Context(), r.URL.Query().Get("q"), page)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) createAgent(w http.ResponseWriter, r *http.Request) {
	var in library.AgentInput
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.library.SaveAgent(r.Context(), 0, in)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) updateAgent(w http.ResponseWriter, r *http.Request) {
	var in library.AgentInput
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.library.SaveAgent(r.Context(), id, in)
	reply(w, http.StatusOK, out, err)
}

// deleteByID serve as rotas que só precisam do {id}.
func deleteByID(remove func(context.Context, int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err == nil {
			err = remove(r.Context(), id)
		}
		reply(w, http.StatusNoContent, nil, err)
	}
}
