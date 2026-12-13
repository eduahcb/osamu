// Comando runner: roda um pedido em um repositório e mostra os eventos.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"osamu/internal/runner/executor"
	"osamu/internal/runner/executor/claudecode"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run() error {
	repo := flag.String("repo", "", "pasta onde o agente vai trabalhar (obrigatório)")
	prompt := flag.String("prompt", "", "o que pedir ao agente (obrigatório)")
	model := flag.String("model", "sonnet", "modelo: haiku, sonnet, opus...")
	tools := flag.String("tools", "read,edit", "permissões: read, edit, terminal")
	timeout := flag.Duration("timeout", 5*time.Minute, "tempo máximo da execução")
	flag.Parse()

	if *repo == "" || *prompt == "" {
		flag.Usage()
		return errors.New("informe --repo e --prompt")
	}

	dir, err := filepath.Abs(*repo)
	if err != nil {
		return err
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return fmt.Errorf("repositório: %w", err)
	}

	task := executor.Task{Dir: dir, Prompt: *prompt, Model: *model}
	for _, t := range strings.Split(*tools, ",") {
		task.Tools = append(task.Tools, executor.Tool(strings.TrimSpace(t)))
		if strings.TrimSpace(t) == string(executor.ToolTerminal) {
			fmt.Fprintln(os.Stderr, "aviso: o terminal não fica preso à pasta do repositório")
		}
	}

	// O contexto é cancelado com Ctrl+C ou quando o tempo acaba.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	var ex executor.Executor = claudecode.Executor{}
	return ex.Run(ctx, task, func(e executor.Event) { printEvent(dir, e) })
}

func printEvent(dir string, e executor.Event) {
	switch e.Kind {
	case executor.KindStarted:
		fmt.Printf("[início]     modelo: %s | ferramentas: %s\n", e.Model, strings.Join(e.Tools, ", "))
	case executor.KindMessage:
		fmt.Printf("[agente]     %s\n", e.Text)
	case executor.KindToolCall:
		fmt.Printf("[ferramenta] %s %s\n", e.Tool, describeInput(dir, e.Input))
	case executor.KindToolResult:
		label := "[resultado] "
		if e.IsError {
			label = "[falhou]    "
		}
		fmt.Printf("%s %s\n", label, summarize(e.Text))
	case executor.KindDenied:
		fmt.Printf("[negado]     %s: %s\n", e.Tool, e.Text)
	case executor.KindFinished:
		fmt.Printf("[fim]        %d turnos · %s · US$ %.4f (estimado)\n",
			e.Turns, e.Duration.Round(100*time.Millisecond), e.CostUSD)
	}
}

// describeInput mostra o argumento mais útil de uma chamada de ferramenta.
func describeInput(dir string, input map[string]any) string {
	for _, key := range []string{"file_path", "command", "pattern"} {
		if v, ok := input[key].(string); ok {
			return summarize(strings.TrimPrefix(v, dir+string(filepath.Separator)))
		}
	}
	return ""
}

// summarize mantém cada evento em uma linha.
func summarize(s string) string {
	s = strings.TrimSpace(s)
	first, rest, more := strings.Cut(s, "\n")
	if r := []rune(first); len(r) > 100 {
		first = string(r[:100]) + "…"
	}
	if more {
		first += fmt.Sprintf(" (+%d linhas)", strings.Count(rest, "\n")+1)
	}
	return first
}
