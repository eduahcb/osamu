// Package worker executa um trabalho: prepara o worktree, roda o agente e grava o resultado.
package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"osamu/internal/protocol"
	"osamu/internal/runner/executor"
	"osamu/internal/runner/worktree"
)

type Worker struct {
	Executor     executor.Executor
	Home         string // onde ficam os worktrees
	DefaultModel string
	Timeout      time.Duration
}

// Run nunca devolve erro: a falha vai dentro do Done, para chegar ao server.
func (w Worker) Run(ctx context.Context, job protocol.Job, emit func(protocol.Event)) protocol.Done {
	ctx, cancel := context.WithTimeout(ctx, w.Timeout)
	defer cancel()

	tree, err := worktree.Prepare(ctx, w.Home, job.RepoPath, job.CardID)
	if err != nil {
		return protocol.Done{Error: err.Error()}
	}

	task := executor.Task{Dir: tree.Path, Prompt: prompt(job), Model: job.Model}
	if task.Model == "" {
		task.Model = w.DefaultModel
	}
	for _, t := range job.Tools {
		task.Tools = append(task.Tools, executor.Tool(t))
	}

	var done protocol.Done
	err = w.Executor.Run(ctx, task, func(e executor.Event) {
		if e.Kind == executor.KindFinished {
			done.Result, done.Turns, done.Tokens = e.Text, e.Turns, e.Tokens
		}
		emit(protocol.Event{Kind: string(e.Kind), Text: e.Text, Tool: e.Tool, Input: e.Input, IsError: e.IsError})
	})
	if err != nil {
		done.Error = err.Error()
		return done
	}

	// Só há commit quando o agente termina bem.
	done.Commit, err = tree.Commit(ctx, fmt.Sprintf("chore: %s (osamu card %d, run %d)", oneLine(job.Title), job.CardID, job.RunID))
	if err != nil {
		done.Error = err.Error()
	}
	return done
}

// prompt monta o contexto do agente. Na fatia 4, isto vira o Context Builder.
func prompt(job protocol.Job) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Instruções desta etapa:\n%s\n\nCard: %s\n", job.Instructions, job.Title)
	if job.Description != "" {
		fmt.Fprintf(&b, "\nDescrição:\n%s\n", job.Description)
	}
	return b.String()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
