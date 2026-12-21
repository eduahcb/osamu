package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// Doer envia uma requisição à API do server e lê a resposta JSON em out.
type Doer interface {
	Do(ctx context.Context, method, path string, body, out any) (int, error)
}

// APIBackend é o Backend que fala com a API HTTP do server, com a chave do usuário.
type APIBackend struct{ api Doer }

func NewAPIBackend(api Doer) *APIBackend { return &APIBackend{api: api} }

func (b *APIBackend) call(ctx context.Context, method, path string, body, out any) error {
	_, err := b.api.Do(ctx, method, path, body, out)
	return err
}

func (b *APIBackend) Boards(ctx context.Context) ([]Board, error) {
	var all []Board
	for page := 1; ; page++ {
		var out struct {
			Items []Board `json:"items"`
			Total int64   `json:"total"`
		}
		if err := b.call(ctx, http.MethodGet, fmt.Sprintf("/boards?page=%d", page), nil, &out); err != nil {
			return nil, err
		}
		all = append(all, out.Items...)
		if len(out.Items) == 0 || int64(len(all)) >= out.Total {
			return all, nil
		}
	}
}

func (b *APIBackend) BoardView(ctx context.Context, id int64) (BoardView, error) {
	var v BoardView
	err := b.call(ctx, http.MethodGet, fmt.Sprintf("/boards/%d", id), nil, &v)
	return v, err
}

func (b *APIBackend) Projects(ctx context.Context) ([]Project, error) {
	var all []Project
	err := b.call(ctx, http.MethodGet, "/projects", nil, &all)
	return all, err
}

func (b *APIBackend) Card(ctx context.Context, id int64) (Card, error) {
	var c Card
	err := b.call(ctx, http.MethodGet, fmt.Sprintf("/cards/%d", id), nil, &c)
	return c, err
}

// A criação e a edição respondem o card sem o estado: o GET o completa.
func (b *APIBackend) CreateCard(ctx context.Context, columnID, projectID int64, title, description string) (Card, error) {
	var c Card
	body := map[string]any{"title": title, "description": description, "project_id": projectID}
	if err := b.call(ctx, http.MethodPost, fmt.Sprintf("/columns/%d/cards", columnID), body, &c); err != nil {
		return Card{}, err
	}
	return b.Card(ctx, c.ID)
}

func (b *APIBackend) UpdateCard(ctx context.Context, id int64, changes CardChanges) (Card, error) {
	if err := b.call(ctx, http.MethodPatch, fmt.Sprintf("/cards/%d", id), changes, nil); err != nil {
		return Card{}, err
	}
	return b.Card(ctx, id)
}

func (b *APIBackend) MoveCard(ctx context.Context, id, columnID int64, position int) (Card, error) {
	body := map[string]any{"column_id": columnID, "position": position}
	if err := b.call(ctx, http.MethodPost, fmt.Sprintf("/cards/%d/move", id), body, nil); err != nil {
		return Card{}, err
	}
	return b.Card(ctx, id)
}

func (b *APIBackend) Runs(ctx context.Context, cardID int64) ([]Run, error) {
	var out []Run
	err := b.call(ctx, http.MethodGet, fmt.Sprintf("/cards/%d/runs", cardID), nil, &out)
	return out, err
}

func (b *APIBackend) RunEvents(ctx context.Context, runID int64) ([]Event, error) {
	var out []Event
	err := b.call(ctx, http.MethodGet, fmt.Sprintf("/runs/%d/events", runID), nil, &out)
	return out, err
}

func (b *APIBackend) Artifacts(ctx context.Context, cardID int64) ([]Artifact, error) {
	var out []Artifact
	err := b.call(ctx, http.MethodGet, fmt.Sprintf("/cards/%d/artifacts", cardID), nil, &out)
	return out, err
}

func (b *APIBackend) EditArtifact(ctx context.Context, cardID int64, name, content string) (Artifact, error) {
	var out Artifact
	path := fmt.Sprintf("/cards/%d/artifacts/%s", cardID, url.PathEscape(name))
	err := b.call(ctx, http.MethodPut, path, map[string]string{"content": content}, &out)
	return out, err
}

func (b *APIBackend) Approve(ctx context.Context, runID int64) error {
	return b.call(ctx, http.MethodPost, fmt.Sprintf("/runs/%d/approve", runID), struct{}{}, nil)
}

func (b *APIBackend) RequestChanges(ctx context.Context, runID int64, comment string) error {
	return b.call(ctx, http.MethodPost, fmt.Sprintf("/runs/%d/request-changes", runID), map[string]string{"comment": comment}, nil)
}

func (b *APIBackend) Cancel(ctx context.Context, runID int64) error {
	return b.call(ctx, http.MethodPost, fmt.Sprintf("/runs/%d/cancel", runID), struct{}{}, nil)
}

func (b *APIBackend) Publish(ctx context.Context, cardID int64) error {
	return b.call(ctx, http.MethodPost, fmt.Sprintf("/cards/%d/publish", cardID), struct{}{}, nil)
}

func (b *APIBackend) Runner(ctx context.Context) (Runner, error) {
	var out Runner
	err := b.call(ctx, http.MethodGet, "/runner/models", nil, &out)
	return out, err
}

func (b *APIBackend) Agents(ctx context.Context) ([]Named, error) {
	var out []Named
	err := b.call(ctx, http.MethodGet, "/agents", nil, &out)
	return out, err
}

func (b *APIBackend) Skills(ctx context.Context) ([]Named, error) {
	var out []Named
	err := b.call(ctx, http.MethodGet, "/skills", nil, &out)
	return out, err
}
