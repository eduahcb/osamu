package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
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
	cmd.Flags().StringVar(&f.engine, "executor", "", "who runs the loop: runtime (ours) or claude (default: the executor setting, else runtime)")
	cmd.Flags().StringVar(&f.model, "model", "", "model (default: the configured one for runtime, sonnet for claude)")
	cmd.Flags().IntVar(&f.maxTurns, "max-turns", 20, "maximum turns of the Agent Runtime")
	cmd.Flags().DurationVar(&f.timeout, "timeout", 10*time.Minute, "maximum time of each run")
	cmd.Flags().StringVar(&f.envFile, "env-file", "", "load variables from a .env file (for development)")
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
	engine := f.engine
	if engine == "" {
		engine = cfg.Executor
	}
	if engine == "" {
		engine = "runtime"
	}
	switch engine {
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
	return nil, "", fmt.Errorf("unknown executor: %q", engine)
}

// signalContext cancela o contexto no Ctrl+C e no SIGTERM (o que o stop e o systemd enviam).
func signalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// modelLister devolve a função com que o runner anuncia ao server os modelos do provedor dele.
// No executor claude a lista é fixa (os apelidos do `claude --model`): o Claude Code não lista modelos.
func (f *agentFlags) modelLister() (func(ctx context.Context) protocol.Models, error) {
	saved, err := LoadSettings()
	if err != nil {
		return nil, err
	}
	cfg := saved.Effective()
	engine := withDefault(withDefault(f.engine, cfg.Executor), "runtime")
	if engine != "runtime" {
		return func(context.Context) protocol.Models {
			return protocol.Models{Executor: engine, Names: slices.Clone(claudecode.Models)}
		}, nil
	}
	return func(ctx context.Context) protocol.Models {
		out := protocol.Models{Executor: engine}
		if cfg.BaseURL == "" {
			out.Error = "the runner has no provider configured: run `osamu init`"
			return out
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		names, err := agentruntime.Client{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey}.ListModels(ctx)
		if err != nil {
			out.Error = err.Error()
			return out
		}
		out.Names = names
		return out
	}, nil
}

func runnerCmd(s streams) *cobra.Command {
	var f agentFlags
	var foreground bool
	cmd := &cobra.Command{
		Use:   "runner",
		Short: "Start the runner: connect to the server and run agents on this machine",
		Long: "The runner connects to the server with your API key and runs cards in the clones you\n" +
			"registered with `osamu project add`.\n\n" +
			"By default it connects, prints \"runner is connected\" and goes to the background, returning your terminal.\n" +
			"If it cannot connect it says why instead of retrying silently. See `osamu runner status`,\n" +
			"`logs` and `stop`. With --foreground it stays in this terminal (for systemd and development):\n" +
			"without a network it retries with growing waits; with a rejected key it stops and asks for a new login.",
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
			ctx, stop := signalContext(cmd.Context())
			defer stop()

			listModels, err := f.modelLister()
			if err != nil {
				return err
			}
			p := printer{w: s.out}
			w := worker.Worker{
				Executor: ex, Home: home, DefaultModel: model, Timeout: f.timeout,
				Folder: projects.Map{Home: home}.Folder,
			}
			fmt.Fprintf(s.out, "runner: connecting to %s\n", creds.Server)
			return client.Client{
				URL:    runnerURL(creds.Server),
				Token:  creds.Key,
				Models: listModels,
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
	cmd.Flags().BoolVar(&foreground, "foreground", false, "stay in this terminal instead of going to the background")
	cmd.AddCommand(runnerStopCmd(s), runnerStatusCmd(s), runnerLogsCmd(s))
	return cmd
}

func execCmd(s streams) *cobra.Command {
	var f agentFlags
	var repo, prompt, tools string
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Run a prompt in a folder, without a server (to try an agent)",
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
	cmd.Flags().StringVar(&repo, "repo", "", "folder the agent works in")
	cmd.Flags().StringVar(&prompt, "prompt", "", "what to ask the agent")
	cmd.Flags().StringVar(&tools, "tools", "read,edit", "permissions: read, edit, terminal")
	return cmd
}
