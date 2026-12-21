package mcp

import (
	"context"
	"errors"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxEvents é o teto de linhas de log que uma chamada devolve: o resto estoura o contexto.
const (
	defaultEvents = 50
	maxEvents     = 500
)

// instructions é o que o assistente lê ao conectar: o fluxo e as armadilhas, para ele não adivinhar.
const instructions = `Osamu runs coding agents on kanban cards. A board has columns; a column may have an agent and a model, and moving a card into such a column (or creating it there) queues a run.

- Boards, columns and projects can be given by name or id. When a name is wrong, the error lists the options.
- create_card puts the card in the project of the repository where you were opened, without being told. If that repository is not registered in Osamu, it refuses: tell the user to register it and never pick another project.
- A card's status is idle, queued, running, in_review, succeeded, failed or canceled. Read it with get_card before acting: a card that is queued or running cannot be moved.
- To advance a card, call move_card with column "next".
- An in_review card waits for a person. Its documents (such as the plan) come with get_card. Approve with approve_run, or send it back with request_changes and a comment, using the run id in last_run. Do this only when the user asks.
- If a run failed, the card's error says why; get_run_events shows the log (the last 50 lines by default).
- publish_card opens a pull request: only when the user asks.
- Deleting things and configuring boards, agents and models are done in the web app.`

// New monta o servidor MCP com todas as ferramentas, sobre o backend dado.
func New(b Backend, version string, options ...Option) *sdk.Server {
	s := sdk.NewServer(&sdk.Implementation{Name: "osamu", Version: version}, &sdk.ServerOptions{
		Instructions: instructions,
	})
	t := &tools{b: b}
	for _, o := range options {
		o(t)
	}
	t.register(s)
	return s
}

type tools struct {
	b Backend
	// folder diz qual repositório o assistente abriu: o origin normalizado, ou "" se não houver um.
	folder func(context.Context) string
}

// Option ajusta o servidor.
type Option func(*tools)

// WithFolder diz como achar o repositório onde o assistente foi aberto. Com ele, o card nasce no projeto
// desse repositório sem ninguém dizer qual.
func WithFolder(f func(context.Context) string) Option { return func(t *tools) { t.folder = f } }

func (t *tools) folderOrigin(ctx context.Context) string {
	if t.folder == nil {
		return ""
	}
	return t.folder(ctx)
}

func no() *bool  { v := false; return &v }
func yes() *bool { v := true; return &v }

var (
	read     = &sdk.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: no()}
	additive = &sdk.ToolAnnotations{DestructiveHint: no(), OpenWorldHint: no()}
	change   = &sdk.ToolAnnotations{DestructiveHint: yes(), OpenWorldHint: no()}
	external = &sdk.ToolAnnotations{DestructiveHint: no(), OpenWorldHint: yes()}
)

// Os nomes e as descrições também estão em docs/mcp-tools.json, que a tela de Settings lista;
// um teste confere que as duas listas dizem o mesmo.
func (t *tools) register(s *sdk.Server) {
	sdk.AddTool(s, &sdk.Tool{Name: "list_boards", Description: "List the boards.", Annotations: read}, t.listBoards)
	sdk.AddTool(s, &sdk.Tool{Name: "get_board", Description: "Show a board: its columns (agent, model, document produced) and the cards in each, with their status.", Annotations: read}, t.getBoard)
	sdk.AddTool(s, &sdk.Tool{Name: "list_projects", Description: "List the registered projects (git repositories).", Annotations: read}, t.listProjects)
	sdk.AddTool(s, &sdk.Tool{Name: "get_card", Description: "Show a card: board, column, project, status, last run and its documents. The status is idle, queued, running, in_review, succeeded, failed or canceled.", Annotations: read}, t.getCard)
	sdk.AddTool(s, &sdk.Tool{Name: "list_card_runs", Description: "List a card's runs, the newest first.", Annotations: read}, t.listCardRuns)
	sdk.AddTool(s, &sdk.Tool{Name: "get_run_events", Description: "Show the log of a run: the last events (50 by default).", Annotations: read}, t.getRunEvents)
	sdk.AddTool(s, &sdk.Tool{Name: "runner_status", Description: "Tell whether a runner is connected and which models it offers.", Annotations: read}, t.runnerStatus)
	sdk.AddTool(s, &sdk.Tool{Name: "list_agents", Description: "List the agents of the library.", Annotations: read}, t.listAgents)
	sdk.AddTool(s, &sdk.Tool{Name: "list_skills", Description: "List the skills of the library.", Annotations: read}, t.listSkills)

	sdk.AddTool(s, &sdk.Tool{Name: "create_card", Description: "Create a card in a column (the first one by default). Entering a column with an agent queues the card.", Annotations: additive}, t.createCard)
	sdk.AddTool(s, &sdk.Tool{Name: "update_card", Description: "Change a card's title, description or project.", Annotations: change}, t.updateCard)
	sdk.AddTool(s, &sdk.Tool{Name: "move_card", Description: "Move a card to a column of its board, by name, id or \"next\". Entering a column with an agent queues the card; a card with a run in progress cannot move.", Annotations: additive}, t.moveCard)
	sdk.AddTool(s, &sdk.Tool{Name: "approve_run", Description: "Approve a run that is waiting for review; the card moves on.", Annotations: change}, t.approveRun)
	sdk.AddTool(s, &sdk.Tool{Name: "request_changes", Description: "Reject a run that is waiting for review, with a comment; the agent tries again.", Annotations: change}, t.requestChanges)
	sdk.AddTool(s, &sdk.Tool{Name: "cancel_run", Description: "Cancel a queued or running run.", Annotations: change}, t.cancelRun)
	sdk.AddTool(s, &sdk.Tool{Name: "publish_card", Description: "Push the card's branch and open a pull request.", Annotations: external}, t.publishCard)
	sdk.AddTool(s, &sdk.Tool{Name: "edit_artifact", Description: "Replace the content of one of a card's documents, such as the plan.", Annotations: change}, t.editArtifact)
}

func ok(err error) (*sdk.CallToolResult, struct{}, error) { return nil, struct{}{}, err }

// ---- leitura ----

type noInput struct{}

func (t *tools) listBoards(ctx context.Context, _ *sdk.CallToolRequest, _ noInput) (*sdk.CallToolResult, struct {
	Boards []Board `json:"boards"`
}, error) {
	all, err := t.b.Boards(ctx)
	return nil, struct {
		Boards []Board `json:"boards"`
	}{nonNil(all)}, err
}

type boardInput struct {
	Board string `json:"board,omitempty" jsonschema:"board name or id; optional when there is only one board"`
}

func (t *tools) getBoard(ctx context.Context, _ *sdk.CallToolRequest, in boardInput) (*sdk.CallToolResult, BoardView, error) {
	v, err := resolveBoard(ctx, t.b, in.Board)
	for i := range v.Columns {
		v.Columns[i].Cards = nonNil(v.Columns[i].Cards)
	}
	v.Columns = nonNil(v.Columns)
	return nil, v, err
}

type projectsOutput struct {
	Projects []Project `json:"projects"`
	// Folder é o repositório onde o assistente foi aberto, e Current o projeto cadastrado para ele
	// (nulo se o repositório não está cadastrado). Sem repositório, os dois ficam vazios.
	Folder  string   `json:"folder"`
	Current *Project `json:"current"`
}

func (t *tools) listProjects(ctx context.Context, _ *sdk.CallToolRequest, _ noInput) (*sdk.CallToolResult, projectsOutput, error) {
	all, err := t.b.Projects(ctx)
	out := projectsOutput{Projects: nonNil(all), Folder: t.folderOrigin(ctx)}
	if p, ok := projectOf(all, out.Folder); ok && out.Folder != "" {
		out.Current = &p
	}
	return nil, out, err
}

type cardInput struct {
	CardID int64 `json:"card_id" jsonschema:"the card id"`
}

type cardDetail struct {
	Card      Card       `json:"card"`
	Board     Board      `json:"board"`
	Column    NamedRef   `json:"column"`
	Project   Project    `json:"project"`
	LastRun   *Run       `json:"last_run"`
	Artifacts []Artifact `json:"artifacts"`
}

// NamedRef é um id com o nome, para o card dizer em que coluna está.
type NamedRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (t *tools) getCard(ctx context.Context, _ *sdk.CallToolRequest, in cardInput) (*sdk.CallToolResult, cardDetail, error) {
	d, err := t.describe(ctx, in.CardID)
	return nil, d, err
}

// describe monta o card com os nomes, a última execução e os documentos.
func (t *tools) describe(ctx context.Context, id int64) (cardDetail, error) {
	c, err := t.b.Card(ctx, id)
	if err != nil {
		return cardDetail{}, err
	}
	v, err := t.b.BoardView(ctx, c.BoardID)
	if err != nil {
		return cardDetail{}, err
	}
	col := v.column(c.ColumnID)
	out := cardDetail{Card: c, Board: v.Board, Column: NamedRef{ID: col.ID, Name: col.Name}}
	projects, err := t.b.Projects(ctx)
	if err != nil {
		return cardDetail{}, err
	}
	for _, p := range projects {
		if p.ID == c.ProjectID {
			out.Project = p
		}
	}
	runs, err := t.b.Runs(ctx, id)
	if err != nil {
		return cardDetail{}, err
	}
	if len(runs) > 0 {
		out.LastRun = &runs[0]
	}
	arts, err := t.b.Artifacts(ctx, id)
	if err != nil {
		return cardDetail{}, err
	}
	out.Artifacts = nonNil(arts)
	return out, nil
}

func (t *tools) listCardRuns(ctx context.Context, _ *sdk.CallToolRequest, in cardInput) (*sdk.CallToolResult, struct {
	Runs []Run `json:"runs"`
}, error) {
	runs, err := t.b.Runs(ctx, in.CardID)
	return nil, struct {
		Runs []Run `json:"runs"`
	}{nonNil(runs)}, err
}

type eventsInput struct {
	RunID int64 `json:"run_id" jsonschema:"the run id"`
	Limit int   `json:"limit,omitempty" jsonschema:"how many of the last events to return (default 50, at most 500)"`
}

type eventsOutput struct {
	RunID  int64   `json:"run_id"`
	Total  int     `json:"total"`
	Events []Event `json:"events"`
}

func (t *tools) getRunEvents(ctx context.Context, _ *sdk.CallToolRequest, in eventsInput) (*sdk.CallToolResult, eventsOutput, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = defaultEvents
	}
	limit = min(limit, maxEvents)
	events, err := t.b.RunEvents(ctx, in.RunID)
	if err != nil {
		return nil, eventsOutput{}, err
	}
	out := eventsOutput{RunID: in.RunID, Total: len(events), Events: nonNil(events)}
	if len(events) > limit {
		out.Events = events[len(events)-limit:]
	}
	return nil, out, nil
}

func (t *tools) runnerStatus(ctx context.Context, _ *sdk.CallToolRequest, _ noInput) (*sdk.CallToolResult, Runner, error) {
	r, err := t.b.Runner(ctx)
	r.Models = nonNil(r.Models)
	return nil, r, err
}

func (t *tools) listAgents(ctx context.Context, _ *sdk.CallToolRequest, _ noInput) (*sdk.CallToolResult, struct {
	Agents []Named `json:"agents"`
}, error) {
	all, err := t.b.Agents(ctx)
	return nil, struct {
		Agents []Named `json:"agents"`
	}{nonNil(all)}, err
}

func (t *tools) listSkills(ctx context.Context, _ *sdk.CallToolRequest, _ noInput) (*sdk.CallToolResult, struct {
	Skills []Named `json:"skills"`
}, error) {
	all, err := t.b.Skills(ctx)
	return nil, struct {
		Skills []Named `json:"skills"`
	}{nonNil(all)}, err
}

// ---- ações ----

type createInput struct {
	Title       string `json:"title" jsonschema:"the card title"`
	Description string `json:"description,omitempty" jsonschema:"what the agent should do; markdown"`
	Board       string `json:"board,omitempty" jsonschema:"board name or id; optional when there is only one board"`
	Column      string `json:"column,omitempty" jsonschema:"column name or id; default: the first column"`
	Project     string `json:"project,omitempty" jsonschema:"project name, origin or id; default: the project of the repository you were opened in"`
}

func (t *tools) createCard(ctx context.Context, _ *sdk.CallToolRequest, in createInput) (*sdk.CallToolResult, cardDetail, error) {
	if strings.TrimSpace(in.Title) == "" {
		return nil, cardDetail{}, errors.New("title is required")
	}
	v, err := resolveBoard(ctx, t.b, in.Board)
	if err != nil {
		return nil, cardDetail{}, err
	}
	if len(v.Columns) == 0 {
		return nil, cardDetail{}, errors.New("the board has no columns: create one on the web app")
	}
	col := v.Columns[0]
	if strings.TrimSpace(in.Column) != "" {
		if col, err = v.pickColumn(in.Column); err != nil {
			return nil, cardDetail{}, err
		}
	}
	proj, err := resolveProject(ctx, t.b, in.Project, t.folderOrigin(ctx))
	if err != nil {
		return nil, cardDetail{}, err
	}
	c, err := t.b.CreateCard(ctx, col.ID, proj.ID, in.Title, in.Description)
	if err != nil {
		return nil, cardDetail{}, err
	}
	d, err := t.describe(ctx, c.ID)
	return nil, d, err
}

type updateInput struct {
	CardID      int64   `json:"card_id" jsonschema:"the card id"`
	Title       *string `json:"title,omitempty" jsonschema:"new title"`
	Description *string `json:"description,omitempty" jsonschema:"new description"`
	Project     string  `json:"project,omitempty" jsonschema:"new project (name, origin or id)"`
}

func (t *tools) updateCard(ctx context.Context, _ *sdk.CallToolRequest, in updateInput) (*sdk.CallToolResult, cardDetail, error) {
	changes := CardChanges{Title: in.Title, Description: in.Description}
	if strings.TrimSpace(in.Project) != "" {
		proj, err := resolveProject(ctx, t.b, in.Project, t.folderOrigin(ctx))
		if err != nil {
			return nil, cardDetail{}, err
		}
		changes.ProjectID = &proj.ID
	}
	if changes.Title == nil && changes.Description == nil && changes.ProjectID == nil {
		return nil, cardDetail{}, errors.New("nothing to change: give a title, a description or a project")
	}
	if _, err := t.b.UpdateCard(ctx, in.CardID, changes); err != nil {
		return nil, cardDetail{}, err
	}
	d, err := t.describe(ctx, in.CardID)
	return nil, d, err
}

type moveInput struct {
	CardID   int64  `json:"card_id" jsonschema:"the card id"`
	Column   string `json:"column" jsonschema:"destination column of the card's board: name, id or \"next\" for the column after the current one"`
	Position int    `json:"position,omitempty" jsonschema:"position in the column, from 1 (the top); default: the end"`
}

func (t *tools) moveCard(ctx context.Context, _ *sdk.CallToolRequest, in moveInput) (*sdk.CallToolResult, cardDetail, error) {
	if strings.TrimSpace(in.Column) == "" {
		return nil, cardDetail{}, errors.New("column is required: a name, an id or \"next\"")
	}
	if in.Position < 0 {
		return nil, cardDetail{}, errors.New("position starts at 1")
	}
	c, err := t.b.Card(ctx, in.CardID)
	if err != nil {
		return nil, cardDetail{}, err
	}
	v, err := t.b.BoardView(ctx, c.BoardID)
	if err != nil {
		return nil, cardDetail{}, err
	}
	col, err := v.pickColumn(in.Column)
	if err != nil && strings.EqualFold(strings.TrimSpace(in.Column), "next") {
		col, err = v.nextColumn(c.ColumnID)
	}
	if err != nil {
		return nil, cardDetail{}, err
	}
	at := 1 << 30 // o server limita a posição ao fim da coluna
	if in.Position > 0 {
		at = in.Position - 1
	}
	if _, err := t.b.MoveCard(ctx, in.CardID, col.ID, at); err != nil {
		return nil, cardDetail{}, err
	}
	d, err := t.describe(ctx, in.CardID)
	return nil, d, err
}

type runInput struct {
	RunID int64 `json:"run_id" jsonschema:"the run id; get_card shows it as last_run"`
}

func (t *tools) approveRun(ctx context.Context, _ *sdk.CallToolRequest, in runInput) (*sdk.CallToolResult, struct{}, error) {
	return ok(t.b.Approve(ctx, in.RunID))
}

type changesInput struct {
	RunID   int64  `json:"run_id" jsonschema:"the run id; get_card shows it as last_run"`
	Comment string `json:"comment" jsonschema:"what the agent must change"`
}

func (t *tools) requestChanges(ctx context.Context, _ *sdk.CallToolRequest, in changesInput) (*sdk.CallToolResult, struct{}, error) {
	if strings.TrimSpace(in.Comment) == "" {
		return ok(errors.New("comment is required: say what the agent must change"))
	}
	return ok(t.b.RequestChanges(ctx, in.RunID, in.Comment))
}

func (t *tools) cancelRun(ctx context.Context, _ *sdk.CallToolRequest, in runInput) (*sdk.CallToolResult, struct{}, error) {
	return ok(t.b.Cancel(ctx, in.RunID))
}

func (t *tools) publishCard(ctx context.Context, _ *sdk.CallToolRequest, in cardInput) (*sdk.CallToolResult, struct{}, error) {
	return ok(t.b.Publish(ctx, in.CardID))
}

type artifactInput struct {
	CardID  int64  `json:"card_id" jsonschema:"the card id"`
	Name    string `json:"name" jsonschema:"the document name, as in get_card (for example plan.md)"`
	Content string `json:"content" jsonschema:"the new content, replacing the old one"`
}

func (t *tools) editArtifact(ctx context.Context, _ *sdk.CallToolRequest, in artifactInput) (*sdk.CallToolResult, Artifact, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, Artifact{}, errors.New("name is required")
	}
	a, err := t.b.EditArtifact(ctx, in.CardID, in.Name, in.Content)
	return nil, a, err
}

// nonNil troca a lista nula por vazia, para o JSON ser [] e não null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
