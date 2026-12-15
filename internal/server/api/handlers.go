package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/eduahcb/osamu/internal/server/board"
)

// pageParam lê "?page="; sem ele, a primeira.
func pageParam(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("page")
	if raw == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid page", board.ErrInvalid)
	}
	return page, nil
}

func (h *handler) listBoards(w http.ResponseWriter, r *http.Request) {
	page, err := pageParam(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.ListBoards(r.Context(), r.URL.Query().Get("q"), page)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) searchProjects(w http.ResponseWriter, r *http.Request) {
	page, err := pageParam(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.SearchProjects(r.Context(), r.URL.Query().Get("q"), page)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) createBoard(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.CreateBoard(r.Context(), in.Name)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) getBoard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.View(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) listProjects(w http.ResponseWriter, r *http.Request) {
	out, err := h.board.ListProjects(r.Context())
	reply(w, http.StatusOK, out, err)
}

func (h *handler) createProject(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Origin string `json:"origin"`
	}
	if err := decode(w, r, &in); err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.CreateProject(r.Context(), in.Origin)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = h.board.DeleteProject(r.Context(), id)
	}
	reply(w, http.StatusNoContent, nil, err)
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
		ProjectID   int64  `json:"project_id"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.CreateCard(r.Context(), id, in.ProjectID, in.Title, in.Description)
	reply(w, http.StatusCreated, out, err)
}

func (h *handler) getCard(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.GetCard(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) updateCard(w http.ResponseWriter, r *http.Request) {
	// Os campos são ponteiros para distinguir "não enviado" de "enviado vazio".
	var in board.CardChanges
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.UpdateCard(r.Context(), id, in)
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

func (h *handler) setColumnAgent(w http.ResponseWriter, r *http.Request) {
	var in board.ColumnConfig
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.SetColumnConfig(r.Context(), id, in)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) listRuns(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.CardRuns(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) listRunEvents(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.RunEvents(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) cancelRun(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		// Exige o mesmo Content-Type das outras escritas.
		err = decode(w, r, &struct{}{})
	}
	if err == nil {
		err = h.runs.Cancel(r.Context(), id)
	}
	reply(w, http.StatusNoContent, nil, err)
}

func (h *handler) listArtifacts(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		reply(w, 0, nil, err)
		return
	}
	out, err := h.board.Artifacts(r.Context(), id)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) editArtifact(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Content string `json:"content"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	out, err := h.board.EditArtifact(r.Context(), id, r.PathValue("name"), in.Content)
	reply(w, http.StatusOK, out, err)
}

func (h *handler) approveRun(w http.ResponseWriter, r *http.Request) {
	id, ok := idAndBody(w, r, &struct{}{})
	if !ok {
		return
	}
	err := h.board.Approve(r.Context(), id)
	h.reviewed(w, err)
}

func (h *handler) requestChanges(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Comment string `json:"comment"`
	}
	id, ok := idAndBody(w, r, &in)
	if !ok {
		return
	}
	err := h.board.RequestChanges(r.Context(), id, in.Comment)
	h.reviewed(w, err)
}

// reviewed avisa as outras abas e responde.
func (h *handler) reviewed(w http.ResponseWriter, err error) {
	if err == nil {
		h.runs.Changes.Publish()
	}
	reply(w, http.StatusNoContent, nil, err)
}

func (h *handler) publishCard(w http.ResponseWriter, r *http.Request) {
	id, ok := idAndBody(w, r, &struct{}{})
	if !ok {
		return
	}
	h.reviewed(w, h.board.Publish(r.Context(), id))
}
