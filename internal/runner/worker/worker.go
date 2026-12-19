// Package worker executa um trabalho: prepara o worktree, roda o agente e grava o resultado.
package worker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/executor"
	"github.com/eduahcb/osamu/internal/runner/worktree"
)

// ErrNoModel é a mensagem da execução que não tem modelo na coluna nem padrão no runner.
const ErrNoModel = "no model for this column: choose one in the column settings, or run `osamu config set model <name>` on the runner"

type Worker struct {
	Executor     executor.Executor
	Home         string // onde ficam os worktrees
	DefaultModel string
	Timeout      time.Duration
	GH           string // o "gh" do GitHub; vazio usa o do PATH
	// Folder acha, nesta máquina, a pasta do clone de um origin (URL normalizada).
	Folder func(ctx context.Context, origin string) (string, error)
}

// repo devolve a pasta do clone do projeto do job.
func (w Worker) repo(ctx context.Context, job protocol.Job) (string, error) {
	if w.Folder == nil {
		return "", errors.New("this runner has no projects configured")
	}
	return w.Folder(ctx, job.Origin)
}

// Run nunca devolve erro: a falha vai dentro do Done, para chegar ao server.
func (w Worker) Run(ctx context.Context, job protocol.Job, emit func(protocol.Event)) protocol.Done {
	ctx, cancel := context.WithTimeout(ctx, w.Timeout)
	defer cancel()

	if job.Kind == protocol.KindPublish {
		return w.publish(ctx, job, emit)
	}

	// O modelo da coluna vale mais que o padrão do runner. Sem nenhum dos dois, falha aqui,
	// antes de preparar o worktree e de chamar o provedor com um nome vazio.
	model := job.Model
	if model == "" {
		model = w.DefaultModel
	}
	if model == "" {
		return protocol.Done{Error: ErrNoModel}
	}
	emit(protocol.Event{Kind: protocol.KindModel, Text: model})

	repo, err := w.repo(ctx, job)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}
	tree, err := worktree.Prepare(ctx, w.Home, repo, job.CardID)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}

	task := executor.Task{
		Dir: tree.Path, System: job.Instructions, Skills: skills(job.Skills),
		Prompt: prompt(job), Model: model, Produces: job.Produces,
	}
	for _, t := range job.Tools {
		task.Tools = append(task.Tools, executor.Tool(t))
	}

	// O que já mudou neste card, para uma etapa de revisão saber o que olhar.
	diff, err := tree.Diff(ctx, repo)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}
	if diff != "" {
		task.Prompt += "\nMudanças já feitas neste card (git diff):\n```diff\n" + diff + "\n```\n"
	}

	var done protocol.Done
	document := ""
	err = w.Executor.Run(ctx, task, func(e executor.Event) {
		if e.Kind == executor.KindArtifact {
			document = e.Text // vai no Done; no log já aparece a chamada da ferramenta
			return
		}
		if e.Kind == executor.KindFinished {
			done.Result, done.Turns = e.Text, e.Turns
		}
		emit(protocol.Event{
			Kind: string(e.Kind), Text: e.Text, Tool: e.Tool, Input: e.Input, IsError: e.IsError,
			InputTokens: e.InputTokens, OutputTokens: e.OutputTokens,
		})
	})
	if err != nil {
		done.Error = err.Error()
		return done
	}

	if job.Produces != "" {
		// Um executor sem write_artifact entrega o documento na resposta final.
		if document == "" {
			document = done.Result
		}
		done.Artifact = &protocol.Artifact{Name: job.Produces, Content: document}
	}

	// Só há commit quando o agente termina bem.
	done.Commit, err = tree.Commit(ctx, fmt.Sprintf("chore: %s (osamu card %d, run %d)", oneLine(job.Title), job.CardID, job.RunID))
	if err != nil {
		done.Error = err.Error()
	}
	return done
}

// prompt é o pedido: o card. O papel e as skills vão separados.
func prompt(job protocol.Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Card: %s\n", job.Title)
	if job.Description != "" {
		fmt.Fprintf(&b, "\nDescrição:\n%s\n", job.Description)
	}
	// Os documentos vão inteiros: são a entrada do trabalho desta etapa.
	for _, a := range job.Artifacts {
		fmt.Fprintf(&b, "\n## Documento %s\n%s\n", a.Name, a.Content)
	}
	if job.Feedback != "" {
		fmt.Fprintf(&b, "\nA versão anterior foi recusada. Refaça atendendo a este pedido:\n%s\n", job.Feedback)
	}
	return b.String()
}

func skills(in []protocol.Skill) []executor.Skill {
	var out []executor.Skill
	for _, s := range in {
		skill := executor.Skill{Name: s.Name, Description: s.Description, Body: s.Body}
		for _, r := range s.References {
			skill.References = append(skill.References, executor.Reference(r))
		}
		out = append(out, skill)
	}
	return out
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
