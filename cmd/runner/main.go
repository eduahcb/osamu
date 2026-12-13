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
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func run() error {
	if err := loadEnv(".env"); err != nil {
		return err
	}

	engine := flag.String("executor", "runtime", "quem roda o loop: runtime (nosso) ou claude")
	listModels := flag.Bool("list-models", false, "lista os modelos do provedor e sai")
	maxTurns := flag.Int("max-turns", 20, "limite de voltas do Agent Runtime")
	repo := flag.String("repo", "", "pasta onde o agente vai trabalhar (obrigatório)")
	prompt := flag.String("prompt", "", "o que pedir ao agente (obrigatório)")
	model := flag.String("model", "", "modelo (padrão: OSAMU_MODEL no runtime, sonnet no claude)")
	tools := flag.String("tools", "read,edit", "permissões: read, edit, terminal")
	timeout := flag.Duration("timeout", 5*time.Minute, "tempo máximo da execução")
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
		return fmt.Errorf("executor desconhecido: %q", *engine)
	}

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
		fmt.Printf("[fim]        %d turnos · %s", e.Turns, e.Duration.Round(100*time.Millisecond))
		if e.Tokens > 0 {
			fmt.Printf(" · %d tokens", e.Tokens)
		}
		if e.CostUSD > 0 {
			fmt.Printf(" · US$ %.4f (estimado)", e.CostUSD)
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
		first += fmt.Sprintf(" (+%d linhas)", strings.Count(rest, "\n")+1)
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
