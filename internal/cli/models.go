package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/cli/tui"
	"github.com/eduahcb/osamu/internal/envfile"
	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
)

func modelsCmd(s streams) *cobra.Command {
	var envFile string
	var asJSON, list bool
	cmd := &cobra.Command{
		Use:   "models",
		Short: "Choose the model of the agents (or list the provider's models)",
		Long: "In a terminal it opens a picker with the models of your provider and saves the one you choose\n" +
			"(and asks for the provider and key first if none is configured).\n" +
			"With --list, --json or outside a terminal it only prints the provider's models.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if envFile != "" {
				if err := envfile.Load(envFile); err != nil {
					return err
				}
			}
			saved, err := LoadSettings()
			if err != nil {
				return err
			}
			ctx, stop := signalContext(cmd.Context())
			defer stop()
			if !list && !asJSON && tui.IsTerminal(s.in, s.out) {
				return pickModel(ctx, s, tui.Terminal{In: s.in, Out: s.out}, saved)
			}

			cfg := saved.Effective()
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			names, err := agentruntime.Client{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey}.ListModels(ctx)
			if err != nil {
				return err
			}
			if asJSON {
				return s.json(map[string]any{"models": names, "current": cfg.Model})
			}
			fmt.Fprintln(s.out, strings.Join(names, "\n"))
			return nil
		},
	}
	cmd.Flags().StringVar(&envFile, "env-file", "", "load variables from a .env file (for development)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	cmd.Flags().BoolVar(&list, "list", false, "only print the models, even in a terminal")
	return cmd
}

// pickModel é o `osamu models` interativo: sem provedor, começa por ele; termina salvando o modelo.
func pickModel(ctx context.Context, s streams, p tui.Prompter, saved Settings) error {
	if saved.BaseURL == "" {
		var err error
		if saved, err = askProvider(p, saved); err != nil {
			return cancelled(s, err)
		}
	}
	chosen, err := chooseModel(ctx, p, saved)
	if err != nil {
		return cancelled(s, err)
	}
	chosen.Executor = withDefault(chosen.Executor, "runtime")
	if err := SaveSettings(chosen); err != nil {
		return err
	}
	fmt.Fprintf(s.out, "Saved: the agents will use %s.\n", describeModel(chosen))
	for _, env := range []string{"OSAMU_MODEL", "OSAMU_BASE_URL", "OSAMU_API_KEY", "OSAMU_EXECUTOR"} {
		if os.Getenv(env) != "" {
			fmt.Fprintf(s.err, "note: %s is set in your environment and wins over the saved value.\n", env)
		}
	}
	return nil
}

func withDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// cancelled transforma Ctrl+C numa saída tranquila: o que já foi salvo fica.
func cancelled(s streams, err error) error {
	if errors.Is(err, tui.ErrCancelled) {
		fmt.Fprintln(s.err, "Cancelled. Nothing else was changed.")
		return nil
	}
	return err
}

// signalContext cancela o contexto no Ctrl+C e no SIGTERM (o que o stop e o systemd enviam).
func signalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}
