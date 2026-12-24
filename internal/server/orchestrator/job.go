package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/server/store/db"
)

// used é o registro do que uma execução recebeu.
type used struct {
	Agent  item   `json:"agent"`
	Skills []item `json:"skills"`
}

type item struct {
	Name    string `json:"name"`
	Version int32  `json:"version"`
}

// buildJob junta o card com a última versão do agente e das skills dele,
// e grava na execução quais versões foram.
func buildJob(ctx context.Context, q *db.Queries, row db.GetJobRow) (*protocol.Job, error) {
	agent, err := q.GetAgent(ctx, row.AgentID)
	if err != nil {
		return nil, fmt.Errorf("load agent %d: %w", row.AgentID, err)
	}
	rows, err := q.ListSkillsByID(ctx, agent.SkillIds)
	if err != nil {
		return nil, fmt.Errorf("load skills: %w", err)
	}
	byID := map[int64]db.ListSkillsByIDRow{}
	for _, s := range rows {
		byID[s.ID] = s
	}

	docs, err := q.ListLatestArtifacts(ctx, row.CardID)
	if err != nil {
		return nil, fmt.Errorf("load artifacts: %w", err)
	}

	job := &protocol.Job{
		Produces: row.Produces, Feedback: row.Feedback,
		RunID: row.RunID, CardID: row.CardID, Origin: row.Origin,
		Title: row.Title, Description: row.Description,
		Instructions: agent.Instructions, Provider: row.Provider, Model: row.Model, Tools: agent.Tools,
	}
	for _, d := range docs {
		job.Artifacts = append(job.Artifacts, protocol.Artifact{Name: d.Name, Content: d.Content})
	}
	record := used{Agent: item{agent.Name, agent.Version}, Skills: []item{}}
	for _, id := range agent.SkillIds { // a ordem é a do agente, não a do banco
		s, ok := byID[id]
		if !ok {
			continue
		}
		skill := protocol.Skill{Name: s.Name, Description: s.Description, Body: s.Body}
		if err := json.Unmarshal(s.Refs, &skill.References); err != nil {
			return nil, fmt.Errorf("skill %q references: %w", s.Name, err)
		}
		job.Skills = append(job.Skills, skill)
		record.Skills = append(record.Skills, item{s.Name, s.Version})
	}

	data, err := json.Marshal(record)
	if err != nil {
		return nil, err
	}
	return job, q.SetRunContext(ctx, db.SetRunContextParams{ID: row.RunID, Context: data})
}

// buildPublishJob não precisa de agente: só do card e do projeto.
func buildPublishJob(ctx context.Context, q *db.Queries, runID int64) (*protocol.Job, error) {
	row, err := q.GetPublishJob(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("load publish job %d: %w", runID, err)
	}
	return &protocol.Job{
		RunID: row.RunID, Kind: protocol.KindPublish, CardID: row.CardID,
		Origin: row.Origin, Title: row.Title, Description: row.Description,
	}, nil
}
