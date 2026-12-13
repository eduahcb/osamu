// Package agentruntime é o Agent Runtime do Osamu: o loop do agente, escrito por nós.
package agentruntime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"osamu/internal/runner/executor"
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
		return errors.New("configure OSAMU_BASE_URL e OSAMU_MODEL")
	}
	tools, err := toolsFor(task.Tools)
	if err != nil {
		return err
	}
	// os.Root só deixa abrir o que está dentro da pasta, mesmo com "../" ou links.
	root, err := os.OpenRoot(task.Dir)
	if err != nil {
		return fmt.Errorf("abrir repositório: %w", err)
	}
	defer root.Close()

	var specs []toolSpec
	var names []string
	for _, t := range allTools {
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
		map[string]any{"role": "system", "content": systemPrompt},
		map[string]any{"role": "user", "content": task.Prompt},
	}

	start := time.Now()
	tokens := 0
	emit(executor.Event{Kind: executor.KindStarted, Model: task.Model, Tools: names})

	for turn := 1; turn <= maxTurns; turn++ {
		// 1. envia o histórico ao modelo
		res, err := r.Client.chat(ctx, task.Model, messages, specs)
		if err != nil {
			return err
		}
		tokens += res.Tokens
		messages = append(messages, res.Raw)

		if text := strings.TrimSpace(res.Text); text != "" {
			emit(executor.Event{Kind: executor.KindMessage, Text: text})
		}

		// 2. sem pedido de ferramenta, o agente terminou
		if len(res.ToolCalls) == 0 {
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

	return fmt.Errorf("o agente não terminou em %d voltas", maxTurns)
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
		err = fmt.Errorf("%w: a ferramenta %s não está liberada", errDenied, name)
	case err == nil:
		if err = checkPath(args.Path); err == nil {
			out, err = t.run(root, args)
		}
	}

	if errors.Is(err, errDenied) {
		emit(executor.Event{Kind: executor.KindDenied, Tool: name, Text: err.Error()})
	}
	if err != nil {
		out = "erro: " + err.Error()
	}
	emit(executor.Event{Kind: executor.KindToolResult, Text: out, IsError: err != nil})
	return out
}
