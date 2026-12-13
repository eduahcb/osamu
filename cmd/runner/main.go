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
	"osamu/internal/runner/executor/agentruntime"
	"osamu/internal/runner/executor/claudecode"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if err := loadEnv(".env"); err != nil {
		return err
	}

	engine := flag.String("executor", "runtime", "who runs the loop: runtime (ours) or claude")
	listModels := flag.Bool("list-models", false, "list the provider models and exit")
	maxTurns := flag.Int("max-turns", 20, "maximum turns for the Agent Runtime")
	repo := flag.String("repo", "", "directory the agent will work in (required)")
	prompt := flag.String("prompt", "", "what to ask the agent (required)")
	model := flag.String("model", "", "model (default: OSAMU_MODEL for runtime, sonnet for claude)")
	tools := flag.String("tools", "read,edit", "permissions: read, edit, terminal")
	timeout := flag.Duration("timeout", 5*time.Minute, "maximum run time")
	flag.Parse()

	client := agentruntime.Client{BaseURL: os.Getenv("OSAMU_BASE_URL"), APIKey: os.Getenv("OSAMU_API_KEY")}
	if *listModels {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		names, err := client.ListModels(ctx)
		if err != nil {
			return err
		}
		fmt.Println(strings.Join(names, "\n"))
		return nil
	}

	var ex executor.Executor
	switch *engine {
	case "runtime":
		ex = agentruntime.Runtime{Client: client, MaxTurns: *maxTurns}
		if *model == "" {
			*model = os.Getenv("OSAMU_MODEL")
		}
	case "claude":
		ex = claudecode.Executor{}
		if *model == "" {
			*model = "sonnet"
		}
	default:
		return fmt.Errorf("unknown executor: %q", *engine)
	}

	if *repo == "" || *prompt == "" {
		flag.Usage()
		return errors.New("--repo and --prompt are required")
	}

	dir, err := filepath.Abs(*repo)
	if err != nil {
		return err
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return fmt.Errorf("repository: %w", err)
	}

	task := executor.Task{Dir: dir, Prompt: *prompt, Model: *model}
	for _, t := range strings.Split(*tools, ",") {
		task.Tools = append(task.Tools, executor.Tool(strings.TrimSpace(t)))
		if strings.TrimSpace(t) == string(executor.ToolTerminal) {
			fmt.Fprintln(os.Stderr, "warning: the terminal is not confined to the repository directory")
		}
	}

	// O contexto é cancelado com Ctrl+C ou quando o tempo acaba.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	return ex.Run(ctx, task, func(e executor.Event) { printEvent(dir, e) })
}

func printEvent(dir string, e executor.Event) {
	switch e.Kind {
	case executor.KindStarted:
		fmt.Printf("[start]       model: %s | tools: %s\n", e.Model, strings.Join(e.Tools, ", "))
	case executor.KindMessage:
		fmt.Printf("[agent]       %s\n", e.Text)
	case executor.KindToolCall:
		fmt.Printf("[tool]        %s %s\n", e.Tool, describeInput(dir, e.Input))
	case executor.KindToolResult:
		label := "[result]     "
		if e.IsError {
			label = "[failed]     "
		}
		fmt.Printf("%s %s\n", label, summarize(e.Text))
	case executor.KindDenied:
		fmt.Printf("[denied]      %s: %s\n", e.Tool, e.Text)
	case executor.KindFinished:
		fmt.Printf("[done]        %d turns · %s", e.Turns, e.Duration.Round(100*time.Millisecond))
		if e.Tokens > 0 {
			fmt.Printf(" · %d tokens", e.Tokens)
		}
		if e.CostUSD > 0 {
			fmt.Printf(" · US$ %.4f (estimated)", e.CostUSD)
		}
		fmt.Println()
	}
}

// describeInput mostra o argumento mais útil de uma chamada de ferramenta.
func describeInput(dir string, input map[string]any) string {
	for _, key := range []string{"file_path", "path", "command", "pattern"} {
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
		first += fmt.Sprintf(" (+%d lines)", strings.Count(rest, "\n")+1)
	}
	return first
}

// loadEnv lê linhas CHAVE=valor. Variáveis já definidas no terminal têm prioridade.
func loadEnv(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(key, "#") {
			continue
		}
		if _, set := os.LookupEnv(key); !set {
			if err := os.Setenv(key, strings.Trim(value, `"'`)); err != nil {
				return err
			}
		}
	}
	return nil
}
