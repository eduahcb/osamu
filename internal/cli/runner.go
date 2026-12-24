package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	"github.com/eduahcb/osamu/internal/runner/projects"
	"github.com/eduahcb/osamu/internal/runner/providers"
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

// registry monta os provedores do runner e o registro que escolhe entre eles.
func (f *agentFlags) registry() (*providers.Registry, error) {
	if f.envFile != "" {
		if err := envfile.Load(f.envFile); err != nil {
			return nil, err
		}
	}
	set, err := f.providerSet()
	if err != nil {
		return nil, err
	}
	return providers.New(set, f.maxTurns), nil
}

// providerSet lê a configuração (com as variáveis OSAMU_*) e monta o conjunto de provedores.
// É também o que o runner refaz ao receber SIGHUP.
func (f *agentFlags) providerSet() (providers.Set, error) {
	saved, err := LoadSettings()
	if err != nil {
		return providers.Set{}, err
	}
	return f.setFrom(saved.Effective())
}

// setFrom converte a configuração no conjunto do runner. A flag --executor ainda vale, como antes:
// claude usa o Claude Code; runtime, o primeiro provedor de API; os dois para todas as execuções.
// A flag --model troca o modelo padrão do provedor escolhido.
func (f *agentFlags) setFrom(cfg Settings) (providers.Set, error) {
	set := providers.Set{}
	for _, p := range cfg.Providers {
		set.Providers = append(set.Providers, providers.Provider{Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, APIKey: p.APIKey, Model: p.Model})
	}
	if d, ok := cfg.DefaultProvider(); ok {
		set.Default = d.Name
	}
	switch f.engine {
	case "":
	case "claude":
		set.Force = true
		forceType(&set, providers.TypeClaude, "claude")
	case "runtime":
		set.Force = true
		forceType(&set, providers.TypeAPI, "api")
	default:
		return providers.Set{}, fmt.Errorf("unknown executor: %q", f.engine)
	}
	if f.model != "" {
		for i, p := range set.Providers {
			if p.Name == set.Default {
				set.Providers[i].Model = f.model
			}
		}
	}
	return set, nil
}

// forceType faz do primeiro provedor do tipo o padrão. Sem nenhum, entra um sem configuração:
// a execução explica o que falta.
func forceType(set *providers.Set, kind, name string) {
	for _, p := range set.Providers {
		if p.Type == kind {
			set.Default = p.Name
			return
		}
	}
	set.Providers = append(set.Providers, providers.Provider{Name: name, Type: kind})
	set.Default = name
}

// executor monta o executor e devolve o modelo a usar, para o exec.
func (f *agentFlags) executor() (executor.Executor, string, error) {
	reg, err := f.registry()
	if err != nil {
		return nil, "", err
	}
	c, err := reg.Choose("", "")
	if err != nil {
		return nil, "", err
	}
	return c.Executor, c.Model, nil
}

// signalContext cancela o contexto no Ctrl+C e no SIGTERM (o que o stop e o systemd enviam).
// O SIGHUP não para o runner: ele recarrega os provedores.
func signalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// reloadOnHangup recarrega os provedores a cada sinal em hup e pede um novo anúncio. Um erro ao ler
// a configuração mantém os provedores de antes. Volta quando ctx acaba.
func reloadOnHangup(ctx context.Context, hup <-chan os.Signal, reg *providers.Registry, load func() (providers.Set, error), announce func(), out io.Writer) {
	for {
		select {
		case <-hup:
			set, err := load()
			if err != nil {
				fmt.Fprintf(out, "runner: could not reload the providers, keeping the old ones: %v\n", err)
				continue
			}
			reg.Swap(set)
			fmt.Fprintf(out, "runner: reloaded %d provider%s\n", len(set.Providers), plural(len(set.Providers)))
			announce()
		case <-ctx.Done():
			return
		}
	}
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
			reg, err := f.registry()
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

			// SIGHUP recarrega os provedores sem derrubar nada: uma execução em andamento termina com o
			// executor que já tinha.
			hup := make(chan os.Signal, 1)
			signal.Notify(hup, syscall.SIGHUP)
			defer signal.Stop(hup)
			reannounce := make(chan struct{}, 1)
			go reloadOnHangup(ctx, hup, reg, f.providerSet, func() {
				select {
				case reannounce <- struct{}{}:
				default: // já há um pedido a caminho
				}
			}, s.out)

			p := printer{w: s.out}
			w := worker.Worker{Choose: reg.Choose, Home: home, Timeout: f.timeout, Folder: projects.Map{Home: home}.Folder}
			fmt.Fprintf(s.out, "runner: connecting to %s\n", creds.Server)
			return client.Client{
				URL:        runnerURL(creds.Server),
				Token:      creds.Key,
				Models:     reg.Announce,
				Reannounce: reannounce,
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
