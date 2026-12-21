package mcp_test

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/eduahcb/osamu/internal/mcp"
)

// fake é um Backend em memória, com um quadro de três colunas.
type fake struct {
	boards    []mcp.Board
	projects  []mcp.Project
	columns   map[int64][]mcp.Column // por quadro
	cards     map[int64]*mcp.Card
	runs      map[int64][]mcp.Run
	events    map[int64][]mcp.Event
	artifacts map[int64][]mcp.Artifact
	calls     []string
}

func newFake() *fake {
	f := &fake{
		boards:   []mcp.Board{{ID: 1, Name: "Team"}},
		projects: []mcp.Project{{ID: 7, Name: "shop", Origin: "github.com/acme/shop"}},
		columns: map[int64][]mcp.Column{1: {
			{ID: 10, Name: "Todo"}, {ID: 11, Name: "Doing", Model: "forte"}, {ID: 12, Name: "Done"},
		}},
		cards:     map[int64]*mcp.Card{},
		runs:      map[int64][]mcp.Run{},
		events:    map[int64][]mcp.Event{},
		artifacts: map[int64][]mcp.Artifact{},
	}
	f.add(100, 10, "Fix login")
	return f
}

func (f *fake) add(id, column int64, title string) *mcp.Card {
	c := &mcp.Card{ID: id, BoardID: 1, ColumnID: column, ProjectID: 7, Title: title, Status: "idle", CreatedAt: time.Now()}
	f.cards[id] = c
	return c
}

func (f *fake) record(format string, args ...any) {
	f.calls = append(f.calls, fmt.Sprintf(format, args...))
}

func (f *fake) Boards(context.Context) ([]mcp.Board, error)     { return f.boards, nil }
func (f *fake) Projects(context.Context) ([]mcp.Project, error) { return f.projects, nil }

func (f *fake) BoardView(_ context.Context, id int64) (mcp.BoardView, error) {
	for _, b := range f.boards {
		if b.ID != id {
			continue
		}
		cols := slices.Clone(f.columns[id])
		for i := range cols {
			cols[i].Position = i
			for _, c := range f.cards {
				if c.ColumnID == cols[i].ID {
					cols[i].Cards = append(cols[i].Cards, *c)
				}
			}
		}
		return mcp.BoardView{Board: b, Columns: cols}, nil
	}
	return mcp.BoardView{}, fmt.Errorf("board %d not found", id)
}

func (f *fake) Card(_ context.Context, id int64) (mcp.Card, error) {
	c, ok := f.cards[id]
	if !ok {
		return mcp.Card{}, fmt.Errorf("card %d not found", id)
	}
	return *c, nil
}

func (f *fake) CreateCard(_ context.Context, columnID, projectID int64, title, description string) (mcp.Card, error) {
	f.record("create column=%d project=%d title=%q description=%q", columnID, projectID, title, description)
	c := f.add(int64(100+len(f.cards)), columnID, title)
	c.ProjectID, c.Description = projectID, description
	return *c, nil
}

func (f *fake) UpdateCard(_ context.Context, id int64, ch mcp.CardChanges) (mcp.Card, error) {
	c, err := f.Card(context.Background(), id)
	if err != nil {
		return c, err
	}
	f.record("update %d title=%v description=%v project=%v", id, deref(ch.Title), deref(ch.Description), ch.ProjectID != nil)
	if ch.Title != nil {
		f.cards[id].Title = *ch.Title
	}
	return *f.cards[id], nil
}

func (f *fake) MoveCard(_ context.Context, id, columnID int64, position int) (mcp.Card, error) {
	f.record("move %d column=%d position=%d", id, columnID, position)
	f.cards[id].ColumnID = columnID
	return *f.cards[id], nil
}

func (f *fake) Runs(_ context.Context, cardID int64) ([]mcp.Run, error) { return f.runs[cardID], nil }
func (f *fake) RunEvents(_ context.Context, runID int64) ([]mcp.Event, error) {
	return f.events[runID], nil
}
func (f *fake) Artifacts(_ context.Context, cardID int64) ([]mcp.Artifact, error) {
	return f.artifacts[cardID], nil
}

func (f *fake) EditArtifact(_ context.Context, cardID int64, name, content string) (mcp.Artifact, error) {
	f.record("edit %d %s %q", cardID, name, content)
	return mcp.Artifact{Name: name, Version: 2, Content: content}, nil
}

func (f *fake) Approve(_ context.Context, runID int64) error {
	f.record("approve %d", runID)
	return nil
}

func (f *fake) RequestChanges(_ context.Context, runID int64, comment string) error {
	f.record("changes %d %q", runID, comment)
	return nil
}

func (f *fake) Cancel(_ context.Context, runID int64) error {
	f.record("cancel %d", runID)
	return fmt.Errorf("run %d is not active", runID)
}

func (f *fake) Publish(_ context.Context, cardID int64) error {
	f.record("publish %d", cardID)
	return nil
}

func (f *fake) Runner(context.Context) (mcp.Runner, error) {
	return mcp.Runner{Connected: true, Executor: "runtime", Models: []string{"falso", "forte"}}, nil
}

func (f *fake) Agents(context.Context) ([]mcp.Named, error) {
	return []mcp.Named{{ID: 1, Name: "dev-plan", Description: "plans"}}, nil
}
func (f *fake) Skills(context.Context) ([]mcp.Named, error) { return nil, nil }

func deref(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}
