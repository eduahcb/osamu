// Package library guarda as skills e os agentes. Cada gravação cria uma versão nova.
package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/store"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// Permissões que um agente pode ter. O terminal só entra quando houver sandbox.
var allowedTools = []string{"read", "edit"}

type Service struct{ store *store.Store }

func NewService(s *store.Store) *Service { return &Service{store: s} }

type Reference struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// SkillInput é o que se grava.
type SkillInput struct {
	Name        string      `json:"name"`
	Description string      `json:"description"` // é por ela que o modelo sabe quando usar
	Body        string      `json:"body"`
	References  []Reference `json:"references"`
}

type Skill struct {
	ID        int64     `json:"id"`
	Version   int32     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	SkillInput
}

type AgentInput struct {
	Name         string `json:"name"`
	Description  string `json:"description"` // para as pessoas; o modelo não a recebe
	Instructions string `json:"instructions"`
	// Model é aceito e ignorado, e sai sempre vazio: o modelo agora é da coluna. A web antiga
	// ainda o lê e o envia; o campo some quando ela deixar de usá-lo.
	Model    string   `json:"model"`
	Tools    []string `json:"tools"`
	SkillIDs []int64  `json:"skill_ids"` // na ordem de execução
}

type Agent struct {
	ID        int64     `json:"id"`
	Version   int32     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	AgentInput
}

func (s *Service) Skills(ctx context.Context) ([]Skill, error) {
	rows, err := s.store.Queries().ListSkills(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Skill, 0, len(rows))
	for _, r := range rows {
		skill, err := skillFrom(r)
		if err != nil {
			return nil, err
		}
		out = append(out, skill)
	}
	return out, nil
}

// SearchSkills procura pelo nome, em ordem de nome. A página começa em 1.
func (s *Service) SearchSkills(ctx context.Context, search string, page int) (board.Page[Skill], error) {
	search, skip, err := board.PageArgs(search, page)
	if err != nil {
		return board.Page[Skill]{}, err
	}
	out := board.Page[Skill]{Items: []Skill{}, Page: page, PageSize: board.PerPage}
	// Total e itens da mesma foto do banco.
	err = s.store.InSnapshot(ctx, func(q *db.Queries) error {
		if out.Total, err = q.CountSkills(ctx, search); err != nil {
			return err
		}
		rows, err := q.SearchSkills(ctx, db.SearchSkillsParams{Search: search, PageSize: board.PerPage, Skip: skip})
		if err != nil {
			return err
		}
		for _, r := range rows {
			skill, err := skillFrom(db.ListSkillsRow(r))
			if err != nil {
				return err
			}
			out.Items = append(out.Items, skill)
		}
		return nil
	})
	return out, err
}

func skillFrom(r db.ListSkillsRow) (Skill, error) {
	skill := Skill{ID: r.ID, Version: r.Version, CreatedAt: r.CreatedAt, SkillInput: SkillInput{
		Name: r.Name, Description: r.Description, Body: r.Body,
	}}
	if err := json.Unmarshal(r.Refs, &skill.References); err != nil {
		return Skill{}, fmt.Errorf("skill %q references: %w", r.Name, err)
	}
	return skill, nil
}

// SaveSkill cria a skill (id 0) ou grava uma versão nova dela.
func (s *Service) SaveSkill(ctx context.Context, id int64, in SkillInput) (Skill, error) {
	if err := in.validate(); err != nil {
		return Skill{}, err
	}
	refs, err := json.Marshal(in.References)
	if err != nil {
		return Skill{}, err
	}
	out := Skill{SkillInput: in}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		var item db.Skill
		if id == 0 {
			item, err = q.CreateSkill(ctx, in.Name)
		} else {
			item, err = q.RenameSkill(ctx, db.RenameSkillParams{ID: id, Name: in.Name})
		}
		if err != nil {
			return translate(err, "skill")
		}
		v, err := q.CreateSkillVersion(ctx, db.CreateSkillVersionParams{
			SkillID: item.ID, Description: in.Description, Body: in.Body, Refs: refs,
		})
		out.ID, out.Version, out.CreatedAt = item.ID, v.Version, item.CreatedAt
		return err
	})
	return out, err
}

func (s *Service) DeleteSkill(ctx context.Context, id int64) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockSkill(ctx, id); err != nil {
			return translate(err, "skill")
		}
		agents, err := q.ListAgentsUsingSkill(ctx, id)
		if err != nil {
			return err
		}
		if len(agents) > 0 {
			return fmt.Errorf("%w: the skill is used by %s", board.ErrConflict, strings.Join(agents, ", "))
		}
		_, err = q.DeleteSkill(ctx, id)
		return err
	})
}

func (s *Service) Agents(ctx context.Context) ([]Agent, error) {
	rows, err := s.store.Queries().ListAgents(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Agent, 0, len(rows))
	for _, r := range rows {
		out = append(out, agentFrom(r))
	}
	return out, nil
}

// SearchAgents procura pelo nome, em ordem de nome. A página começa em 1.
func (s *Service) SearchAgents(ctx context.Context, search string, page int) (board.Page[Agent], error) {
	search, skip, err := board.PageArgs(search, page)
	if err != nil {
		return board.Page[Agent]{}, err
	}
	out := board.Page[Agent]{Items: []Agent{}, Page: page, PageSize: board.PerPage}
	// Total e itens da mesma foto do banco.
	err = s.store.InSnapshot(ctx, func(q *db.Queries) error {
		if out.Total, err = q.CountAgents(ctx, search); err != nil {
			return err
		}
		rows, err := q.SearchAgents(ctx, db.SearchAgentsParams{Search: search, PageSize: board.PerPage, Skip: skip})
		for _, r := range rows {
			out.Items = append(out.Items, agentFrom(db.ListAgentsRow(r)))
		}
		return err
	})
	return out, err
}

func agentFrom(r db.ListAgentsRow) Agent {
	return Agent{ID: r.ID, Version: r.Version, CreatedAt: r.CreatedAt, AgentInput: AgentInput{
		Name: r.Name, Description: r.Description, Instructions: r.Instructions,
		Tools: r.Tools, SkillIDs: r.SkillIds,
	}}
}

// SaveAgent cria o agente (id 0) ou grava uma versão nova dele.
func (s *Service) SaveAgent(ctx context.Context, id int64, in AgentInput) (Agent, error) {
	if err := in.validate(); err != nil {
		return Agent{}, err
	}
	out := Agent{AgentInput: in}
	err := s.store.InTx(ctx, func(q *db.Queries) error {
		found, err := q.LockSkills(ctx, in.SkillIDs)
		if err != nil {
			return err
		}
		if len(found) != len(in.SkillIDs) {
			return fmt.Errorf("%w: unknown or repeated skill", board.ErrInvalid)
		}
		var item db.Agent
		if id == 0 {
			item, err = q.CreateAgent(ctx, in.Name)
		} else {
			item, err = q.RenameAgent(ctx, db.RenameAgentParams{ID: id, Name: in.Name})
		}
		if err != nil {
			return translate(err, "agent")
		}
		v, err := q.CreateAgentVersion(ctx, db.CreateAgentVersionParams{
			AgentID: item.ID, Description: in.Description, Instructions: in.Instructions, Tools: in.Tools, SkillIds: in.SkillIDs,
		})
		out.ID, out.Version, out.CreatedAt = item.ID, v.Version, item.CreatedAt
		return err
	})
	return out, err
}

func (s *Service) DeleteAgent(ctx context.Context, id int64) error {
	n, err := s.store.Queries().DeleteAgent(ctx, id)
	if err != nil {
		return translate(err, "agent")
	}
	if n == 0 {
		return fmt.Errorf("%w: agent", board.ErrNotFound)
	}
	return nil
}

func (in *SkillInput) validate() error {
	in.Name, in.Description, in.Body = strings.TrimSpace(in.Name), strings.TrimSpace(in.Description), strings.TrimSpace(in.Body)
	if in.Name == "" || in.Description == "" || in.Body == "" {
		return fmt.Errorf("%w: name, description and content are required", board.ErrInvalid)
	}
	if in.References == nil {
		in.References = []Reference{}
	}
	seen := map[string]bool{}
	for i := range in.References {
		name := strings.TrimSpace(in.References[i].Name)
		if name == "" || seen[name] {
			return fmt.Errorf("%w: each reference needs a unique name", board.ErrInvalid)
		}
		seen[name], in.References[i].Name = true, name
	}
	return nil
}

func (in *AgentInput) validate() error {
	in.Name, in.Instructions, in.Model = strings.TrimSpace(in.Name), strings.TrimSpace(in.Instructions), ""
	in.Description = strings.TrimSpace(in.Description)
	if in.SkillIDs == nil {
		in.SkillIDs = []int64{}
	}
	switch {
	case in.Name == "":
		return fmt.Errorf("%w: name is required", board.ErrInvalid)
	case in.Instructions == "" && len(in.SkillIDs) == 0:
		return fmt.Errorf("%w: give the agent instructions or at least one skill", board.ErrInvalid)
	case len(in.Tools) == 0:
		return fmt.Errorf("%w: choose at least one tool", board.ErrInvalid)
	}
	for _, t := range in.Tools {
		if !slices.Contains(allowedTools, t) {
			return fmt.Errorf("%w: unknown tool %q", board.ErrInvalid, t)
		}
	}
	return nil
}

// translate troca erros do banco por erros do domínio.
func translate(err error, what string) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("%w: %s", board.ErrNotFound, what)
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return fmt.Errorf("%w: there is already a %s with this name", board.ErrConflict, what)
	case errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23001"):
		return fmt.Errorf("%w: a column still uses this %s", board.ErrConflict, what)
	}
	return err
}
