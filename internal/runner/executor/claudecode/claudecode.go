// Package claudecode roda o agente usando o Claude Code em modo headless.
package claudecode

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

// Models são os apelidos que o `claude --model` aceita. O Claude Code não tem um comando que liste os
// modelos, então esta lista fixa é o que o runner oferece à tela; um nome completo também vale, digitado.
var Models = []string{"sonnet", "opus", "haiku"}

// toolNames traduz as nossas permissões para as ferramentas do Claude Code.
var toolNames = map[executor.Tool][]string{
	executor.ToolRead:     {"Read", "Glob", "Grep"},
	executor.ToolEdit:     {"Write", "Edit"},
	executor.ToolTerminal: {"Bash"},
}

// Executor implementa executor.Executor.
type Executor struct {
	Bin string // caminho do binário; vazio usa "claude" do PATH
}

func buildArgs(task executor.Task) ([]string, error) {
	var names []string
	for _, t := range task.Tools {
		n, ok := toolNames[t]
		if !ok {
			return nil, fmt.Errorf("unknown tool: %q", t)
		}
		names = append(names, n...)
	}
	list := strings.Join(names, ",")

	args := []string{
		"--print",
		"--output-format", "stream-json", "--verbose",
		// Isolamento do harness: nada da sua configuração pessoal entra no contexto.
		"--safe-mode",
		"--strict-mcp-config",
		"--restricted", // ferramentas de arquivo presas à pasta de trabalho
		// Permissões: só existe o que foi listado, e o resto é negado sem perguntar.
		"--permission-mode", "dontAsk",
		"--tools=" + list,
		"--allowedTools=" + list,
	}
	if task.Model != "" {
		args = append(args, "--model", task.Model)
	}
	return args, nil
}

// Run inicia o processo e lê a saída linha a linha, enquanto ele ainda roda.
func (e Executor) Run(ctx context.Context, task executor.Task, emit func(executor.Event)) error {
	args, err := buildArgs(task)
	if err != nil {
		return err
	}

	bin := e.Bin
	if bin == "" {
		bin = "claude"
	}

	// CommandContext mata o processo se o ctx for cancelado (Ctrl+C ou tempo esgotado).
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = task.Dir
	cmd.Stdin = strings.NewReader(fullPrompt(task))
	cmd.WaitDelay = 5 * time.Second

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open claude output: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start claude: %w", err)
	}

	finished, readErr := readStream(stdout, emit)
	if readErr != nil {
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()

	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("run interrupted: %w", ctx.Err())
	case readErr != nil:
		return readErr
	case finished != nil && finished.IsError:
		return fmt.Errorf("the agent finished with an error: %s", finished.Text)
	case waitErr != nil:
		return fmt.Errorf("claude failed: %w: %s", waitErr, strings.TrimSpace(stderr.String()))
	case finished == nil:
		return errors.New("claude exited without reporting a result")
	}
	return nil
}

// readStream emite os eventos e devolve o evento final, se ele chegou.
func readStream(r io.Reader, emit func(executor.Event)) (*executor.Event, error) {
	// ReadBytes aceita linhas de qualquer tamanho; um arquivo lido vem inteiro numa linha.
	br := bufio.NewReader(r)
	var finished *executor.Event
	for {
		data, err := br.ReadBytes('\n')
		if len(bytes.TrimSpace(data)) > 0 {
			events, perr := parseLine(data)
			if perr != nil {
				return finished, perr
			}
			for _, ev := range events {
				if ev.Kind == executor.KindFinished {
					finished = &ev
				}
				emit(ev)
			}
		}
		if errors.Is(err, io.EOF) {
			return finished, nil
		}
		if err != nil {
			return finished, fmt.Errorf("read claude output: %w", err)
		}
	}
}

// fullPrompt coloca papel e skills direto no texto: aqui não temos como oferecer
// ao Claude Code a ferramenta que abre skills sob demanda.
func fullPrompt(task executor.Task) string {
	var b strings.Builder
	if task.System != "" {
		fmt.Fprintf(&b, "%s\n\n", task.System)
	}
	for i, s := range task.Skills {
		fmt.Fprintf(&b, "## Passo %d: %s\n%s\n\n", i+1, s.Name, s.Body)
		for _, r := range s.References {
			fmt.Fprintf(&b, "### Reference %s\n%s\n\n", r.Name, r.Content)
		}
	}
	b.WriteString(task.Prompt)
	if task.Produces != "" {
		fmt.Fprintf(&b, "\n\nSua resposta final deve ser o conteúdo completo do documento %s, sem mais nada.", task.Produces)
	}
	return b.String()
}
