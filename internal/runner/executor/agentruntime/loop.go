// Package agentruntime é o Agent Runtime do Osamu: o loop do agente, escrito por nós.
package agentruntime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

const systemPrompt = `Você é um agente de programação trabalhando em um repositório.
Use as ferramentas para ver os arquivos antes de afirmar qualquer coisa sobre eles.
Os caminhos são relativos à raiz do repositório.
Quando terminar, responda em poucas linhas o que fez e o que não conseguiu fazer.`

// Runtime implementa executor.Executor falando direto com um modelo.
type Runtime struct {
	Client   Client
	MaxTurns int // limite de chamadas ao modelo
}

func (r Runtime) Run(ctx context.Context, task executor.Task, emit func(executor.Event)) error {
	if r.Client.BaseURL == "" || task.Model == "" {
		return errors.New("set OSAMU_BASE_URL and OSAMU_MODEL")
	}
	tools, err := toolsFor(task.Tools)
	if err != nil {
		return err
	}
	// os.Root só deixa abrir o que está dentro da pasta, mesmo com "../" ou links.
	root, err := os.OpenRoot(task.Dir)
	if err != nil {
		return fmt.Errorf("open repository: %w", err)
	}
	defer root.Close()

	var specs []toolSpec
	var names []string
	written := false
	if task.Produces != "" {
		t := artifactTool(task.Produces, func(content string) {
			written = true
			emit(executor.Event{Kind: executor.KindArtifact, Text: content})
		})
		tools[t.spec.Function.Name] = t
		specs, names = append(specs, t.spec), append(names, t.spec.Function.Name)
	}
	skills := skillTools(task.Skills)
	for _, t := range skills {
		tools[t.spec.Function.Name] = t
	}
	for _, t := range append(skills, allTools...) {
		if _, ok := tools[t.spec.Function.Name]; ok {
			specs = append(specs, t.spec)
			names = append(names, t.spec.Function.Name)
		}
	}

	maxTurns := r.MaxTurns
	if maxTurns <= 0 {
		maxTurns = 20
	}

	// O modelo não tem memória: a cada volta enviamos o histórico inteiro.
	messages := []any{
		map[string]any{"role": "system", "content": buildSystem(task)},
		map[string]any{"role": "user", "content": task.Prompt},
	}

	start := time.Now()
	tokens, reminders := 0, 0
	emit(executor.Event{Kind: executor.KindStarted, Model: task.Model, Tools: names})

	for turn := 1; turn <= maxTurns; turn++ {
		// 1. envia o histórico ao modelo
		res, err := r.chat(ctx, task.Model, messages, specs, emit)
		if err != nil {
			return err
		}
		tokens += res.InputTokens + res.OutputTokens
		// Na hora, e não só no fim: uma execução que falha ou é cancelada também gastou.
		if res.InputTokens+res.OutputTokens > 0 {
			emit(executor.Event{Kind: executor.KindUsage, InputTokens: res.InputTokens, OutputTokens: res.OutputTokens})
		}
		messages = append(messages, res.Raw)

		if text := strings.TrimSpace(res.Text); text != "" {
			emit(executor.Event{Kind: executor.KindMessage, Text: text})
		}

		// 2. sem pedido de ferramenta, o agente terminou
		if len(res.ToolCalls) == 0 {
			// Terminar sem o documento não vale: o harness cobra antes de desistir.
			if task.Produces != "" && !written {
				if reminders == maxReminders {
					return fmt.Errorf("the agent finished without writing %s", task.Produces)
				}
				reminders++
				reminder := fmt.Sprintf("Você ainda não gravou o documento %s. Grave-o agora com write_artifact.", task.Produces)
				emit(executor.Event{Kind: executor.KindWaiting, Text: "asking the agent to write " + task.Produces})
				messages = append(messages, map[string]any{"role": "user", "content": reminder})
				continue
			}
			emit(executor.Event{
				Kind: executor.KindFinished, Text: res.Text,
				Turns: turn, Duration: time.Since(start), Tokens: tokens,
			})
			return nil
		}

		// 3. executa cada pedido e devolve o resultado ao modelo
		for _, call := range res.ToolCalls {
			result := runTool(root, tools, call, emit)
			messages = append(messages, map[string]any{
				"role": "tool", "tool_call_id": call.ID, "content": result,
			})
		}
	}

	return fmt.Errorf("the agent did not finish within %d turns", maxTurns)
}

// runTool nunca interrompe o loop: o erro vira resultado, e o modelo pode corrigir.
func runTool(root *os.Root, tools map[string]tool, call toolCall, emit func(executor.Event)) string {
	name := call.Function.Name
	args, input, err := parseArgs(call.Function.Arguments)
	emit(executor.Event{Kind: executor.KindToolCall, Tool: name, Input: input})

	var out string
	t, allowed := tools[name]
	switch {
	case !allowed:
		err = fmt.Errorf("%w: tool %s is not allowed", errDenied, name)
	case err == nil:
		if t.permission != "" { // só as ferramentas de arquivo recebem um caminho
			err = checkPath(args.Path)
		}
		if err == nil {
			out, err = t.run(root, args)
		}
	}

	if errors.Is(err, errDenied) {
		emit(executor.Event{Kind: executor.KindDenied, Tool: name, Text: err.Error()})
	}
	if err != nil {
		out = "error: " + err.Error()
	}
	emit(executor.Event{Kind: executor.KindToolResult, Text: out, IsError: err != nil})
	return out
}
