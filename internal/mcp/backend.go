// Package mcp é o servidor MCP do Osamu: dá a um assistente (Claude Code, Cursor...) as
// mesmas ações da tela, sobre o quadro. As ferramentas não sabem de onde vêm os dados:
// falam com um Backend, que hoje é a API HTTP do server (APIBackend).
package mcp

import (
	"context"
	"time"
)

// Os tipos abaixo têm o JSON da API do server, e são também o que as ferramentas devolvem.

type Board struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Project struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Origin string `json:"origin"`
}

// Card é o card com o estado derivado da última execução.
type Card struct {
	ID          int64     `json:"id"`
	BoardID     int64     `json:"board_id"`
	ColumnID    int64     `json:"column_id"`
	ProjectID   int64     `json:"project_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int       `json:"position"` // a partir de 0
	PRURL       string    `json:"pr_url"`
	Status      string    `json:"status"` // idle, queued, running, in_review, succeeded, failed ou canceled
	Error       string    `json:"error"`
	LastRunID   *int64    `json:"last_run_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Column struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
	AgentID  *int64 `json:"agent_id"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Produces string `json:"produces"`
	Advance  string `json:"advance"`
	Cards    []Card `json:"cards"`
}

type BoardView struct {
	Board   Board    `json:"board"`
	Columns []Column `json:"columns"`
}

type Run struct {
	ID         int64      `json:"id"`
	CardID     int64      `json:"card_id"`
	Kind       string     `json:"kind"`   // "" para o agente da coluna, ou publish
	Status     string     `json:"status"` // queued, running, succeeded, failed ou canceled
	Review     string     `json:"review"` // "", pending, approved ou rejected
	Feedback   string     `json:"feedback"`
	Error      string     `json:"error"`
	Turns      int        `json:"turns"`
	Tokens     int        `json:"tokens"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// Event é uma linha do log de uma execução.
type Event struct {
	ID        int64          `json:"id"`
	RunID     int64          `json:"run_id"`
	Data      map[string]any `json:"data"`
	CreatedAt time.Time      `json:"created_at"`
}

type Artifact struct {
	Name      string    `json:"name"`
	Version   int       `json:"version"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// Runner diz se há um runner conectado e quais modelos ele anunciou.
type Runner struct {
	Connected bool     `json:"connected"`
	Executor  string   `json:"executor"`
	Models    []string `json:"models"`
	Error     string   `json:"error"`
}

// Named serve para agentes e skills: o que importa a quem escolhe é o nome e para que servem.
type Named struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CardChanges são os campos editáveis de um card; nulo mantém o valor.
type CardChanges struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	ProjectID   *int64  `json:"project_id,omitempty"`
}

// Backend é tudo o que as ferramentas precisam do mundo. Só fala de ids: achar um quadro ou
// uma coluna pelo nome é trabalho das ferramentas, igual para qualquer backend.
type Backend interface {
	Boards(ctx context.Context) ([]Board, error)
	BoardView(ctx context.Context, boardID int64) (BoardView, error)
	Projects(ctx context.Context) ([]Project, error)
	Card(ctx context.Context, id int64) (Card, error)
	CreateCard(ctx context.Context, columnID, projectID int64, title, description string) (Card, error)
	UpdateCard(ctx context.Context, id int64, changes CardChanges) (Card, error)
	// MoveCard muda o card de coluna; position começa em 0 e o server a limita ao fim.
	MoveCard(ctx context.Context, id, columnID int64, position int) (Card, error)
	Runs(ctx context.Context, cardID int64) ([]Run, error) // a mais recente primeiro
	RunEvents(ctx context.Context, runID int64) ([]Event, error)
	Artifacts(ctx context.Context, cardID int64) ([]Artifact, error)
	EditArtifact(ctx context.Context, cardID int64, name, content string) (Artifact, error)
	Approve(ctx context.Context, runID int64) error
	RequestChanges(ctx context.Context, runID int64, comment string) error
	Cancel(ctx context.Context, runID int64) error
	Publish(ctx context.Context, cardID int64) error
	Runner(ctx context.Context) (Runner, error)
	Agents(ctx context.Context) ([]Named, error)
	Skills(ctx context.Context) ([]Named, error)
}
