package api

import (
	"net/http"
)

func (h *handler) listProjects(w http.ResponseWriter, r *http.Request) {
	out, err := h.board.ListProjects(r.Context())
	reply(w, http.StatusOK, out, err)
}

func (h *handler) createProject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		RepoPath string `json:"repo_path"`
	}
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.CreateProject(r.Context(), in.Name, in.RepoPath)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) getBoard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.Board(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

// idAndBody cobre o começo comum das rotas com {id} e corpo JSON.
func idAndBody(w http.ResponseWriter, r *http.Request, into any) (int64, bool) {
	id, err := pathID(r)
	if err == nil {
		err = decode(w, r, into)
	}
	if err != nil {
		reply(w, 0, nil, err)
		return 0, false
	}
	return id, true
}

func (h *handler) createColumn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.CreateColumn(r.Context(), id, in.Name)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) renameColumn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.RenameColumn(r.Context(), id, in.Name)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) moveColumn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Position int `json:"position"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	reply(w, http.StatusNoContent, nil, h.board.MoveColumn(r.Context(), id, in.Position))
}

func (h *handler) deleteColumn(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = h.board.DeleteColumn(r.Context(), id)
	}
	reply(w, http.StatusNoContent, nil, err)
}

func (h *handler) createCard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.CreateCard(r.Context(), id, in.Title, in.Description)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) updateCard(w http.ResponseWriter, r *http.Request) {
	// Ponteiros distinguem "não enviado" de "enviado vazio".
	var in struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.UpdateCard(r.Context(), id, in.Title, in.Description)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) moveCard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ColumnID int64 `json:"column_id"`
		Position int   `json:"position"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.MoveCard(r.Context(), id, in.ColumnID, in.Position)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) deleteCard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = h.board.DeleteCard(r.Context(), id)
	}
	reply(w, http.StatusNoContent, nil, err)
}
