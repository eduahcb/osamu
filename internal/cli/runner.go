package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/envfile"
	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/client"
	"github.com/eduahcb/osamu/internal/runner/executor"
	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
	"github.com/eduahcb/osamu/internal/runner/executor/claudecode"
	"github.com/eduahcb/osamu/internal/runner/projects"
	"github.com/eduahcb/osamu/internal/runner/worker"
)

// agentFlags são as opções de quem roda um agente: o runner e o exec.
type agentFlags struct {
	engine   string
	model    string
	maxTurns int
	timeout  time.Duration
	envFile  string
}

func (f *agentFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.engine, "executor", "runtime", "quem roda o laço: runtime (o nosso) ou claude")
	cmd.Flags().StringVar(&f.model, "model", "", "modelo (padrão: o da configuração para runtime, sonnet para claude)")
	cmd.Flags().IntVar(&f.maxTurns, "max-turns", 20, "máximo de turnos do Agent Runtime")
	cmd.Flags().DurationVar(&f.timeout, "timeout", 10*time.Minute, "tempo máximo de cada execução")
	cmd.Flags().StringVar(&f.envFile, "env-file", "", "carrega as variáveis de um arquivo .env (para desenvolvimento)")
}

// executor monta o executor e devolve o modelo a usar.
func (f *agentFlags) executor() (executor.Executor, string, error) {
	if f.envFile != "" {
		if err := envfile.Load(f.envFile); err != nil {
			return nil, "", err
		}
	}
	saved, err := LoadSettings()
	if err != nil {
		return nil, "", err
	}
	cfg := saved.Effective()
	model := f.model
	switch f.engine {
	case "runtime":
		if model == "" {
			model = cfg.Model
		}
		return agentruntime.Runtime{
			Client:   agentruntime.Client{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey},
			MaxTurns: f.maxTurns,
		}, model, nil
	case "claude":
		if model == "" {
			model = "sonnet"
		}
		return claudecode.Executor{}, model, nil
	}
	return nil, "", fmt.Errorf("unknown executor: %q", f.engine)
}

func runnerCmd(s streams) *cobra.Command {
	var f agentFlags
	var foreground bool
	cmd := &cobra.Command{
		Use:   "runner",
		Short: "Liga o runner: conecta ao server e executa os agentes nesta máquina",
		Long: "O runner conecta ao server com a sua chave de API e executa os cards nos clones que você\n" +
			"registrou com `osamu project add`.\n\n" +
			"Por padrão ele conecta, avisa \"runner is connected\" e passa para segundo plano, devolvendo o terminal.\n" +
			"Se não conseguir conectar, diz o motivo e não fica tentando em silêncio. Veja `osamu runner status`,\n" +
			"`logs` e `stop`. Com --foreground ele fica neste terminal (para o systemd e para desenvolvimento):\n" +
			"sem rede, tenta de novo com espera crescente; com a chave recusada, para e pede um novo login.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			creds, err := LoadCredentials()
			if err != nil {
				return err
			}
			if !foreground {
				return startInBackground(cmd.Context(), s, creds, f)
			}
			ex, model, err := f.executor()
			if err != nil {
				return err
			}
			home, err := Home()
			if err != nil {
				return err
			}
			// SIGTERM é o que o `osamu runner stop` e o systemd enviam.
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			p := printer{w: s.out}
			w := worker.Worker{
				Executor: ex, Home: home, DefaultModel: model, Timeout: f.timeout,
				Folder: projects.Map{Home: home}.Folder,
			}
			fmt.Fprintf(s.out, "runner: connecting to %s\n", creds.Server)
			return client.Client{
				URL:   runnerURL(creds.Server),
				Token: creds.Key,
				// A linha que quem liga o runner espera (o modo em segundo plano a procura no log).
				OnConnect: func() {
					fmt.Fprintf(s.out, "%s%s. Waiting for cards (Ctrl+C to stop)\n", connectedMarker, creds.Server)
				},
				Handle: func(ctx context.Context, job protocol.Job, emit func(protocol.Event)) protocol.Done {
					fmt.Fprintf(s.out, "\n== run %d: card %d of %s\n", job.RunID, job.CardID, job.Origin)
					done := w.Run(ctx, job, func(e protocol.Event) {
						p.event("", executor.Event{Kind: executor.Kind(e.Kind), Text: e.Text, Tool: e.Tool, Input: e.Input, IsError: e.IsError})
						emit(e)
					})
					switch {
					case done.Error != "":
						fmt.Fprintln(s.out, "== failed:", done.Error)
					case done.Commit != "":
						fmt.Fprintf(s.out, "== committed %s on branch osamu/card-%d\n", done.Commit, job.CardID)
					default:
						fmt.Fprintln(s.out, "== finished with no file changes")
					}
					return done
				},
			}.Run(ctx)
		},
	}
	f.bind(cmd)
	cmd.Flags().BoolVar(&foreground, "foreground", false, "fica neste terminal em vez de ir para segundo plano")
	cmd.AddCommand(runnerStopCmd(s), runnerStatusCmd(s), runnerLogsCmd(s))
	return cmd
}

func execCmd(s streams) *cobra.Command {
	var f agentFlags
	var repo, prompt, tools string
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Roda um pedido em uma pasta, sem server (para experimentar um agente)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if repo == "" || prompt == "" {
				return errors.New("--repo and --prompt are required")
			}
			ex, model, err := f.executor()
			if err != nil {
				return err
			}
			dir, err := filepath.Abs(repo)
			if err != nil {
				return err
			}
			if dir, err = filepath.EvalSymlinks(dir); err != nil {
				return fmt.Errorf("repository: %w", err)
			}
			task := executor.Task{Dir: dir, Prompt: prompt, Model: model}
			for _, t := range strings.Split(tools, ",") {
				t = strings.TrimSpace(t)
				task.Tools = append(task.Tools, executor.Tool(t))
				if t == string(executor.ToolTerminal) {
					fmt.Fprintln(s.err, "warning: the terminal is not confined to the repository directory")
				}
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			ctx, cancel := context.WithTimeout(ctx, f.timeout)
			defer cancel()
			p := printer{w: s.out}
			return ex.Run(ctx, task, func(e executor.Event) { p.event(dir, e) })
		},
	}
	f.bind(cmd)
	cmd.Flags().StringVar(&repo, "repo", "", "pasta em que o agente trabalha")
	cmd.Flags().StringVar(&prompt, "prompt", "", "o que pedir ao agente")
	cmd.Flags().StringVar(&tools, "tools", "read,edit", "permissões: read, edit, terminal")
	return cmd
}

func modelsCmd(s streams) *cobra.Command {
	var f agentFlags
	cmd := &cobra.Command{
		Use:   "models",
		Short: "Lista os modelos do provedor configurado",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if f.envFile != "" {
				if err := envfile.Load(f.envFile); err != nil {
					return err
				}
			}
			saved, err := LoadSettings()
			if err != nil {
				return err
			}
			cfg := saved.Effective()
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			names, err := agentruntime.Client{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey}.ListModels(ctx)
			if err != nil {
				return err
			}
			fmt.Fprintln(s.out, strings.Join(names, "\n"))
			return nil
		},
	}
	cmd.Flags().StringVar(&f.envFile, "env-file", "", "carrega as variáveis de um arquivo .env (para desenvolvimento)")
	return cmd
}
