package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
)

// settingKeys são os nomes aceitos, com o que cada um guarda.
var settingKeys = map[string]string{
	"base-url": "address of an OpenAI-compatible API (e.g. https://generativelanguage.googleapis.com/v1beta/openai)",
	"api-key":  "the model provider's API key",
	"model":    "the default model for agents",
	"executor": "who runs the agent loop: runtime (ours) or claude (Claude Code)",
}

func field(s *Settings, key string) (*string, error) {
	switch key {
	case "base-url":
		return &s.BaseURL, nil
	case "api-key":
		return &s.APIKey, nil
	case "model":
		return &s.Model, nil
	case "executor":
		return &s.Executor, nil
	}
	names := make([]string, 0, len(settingKeys))
	for k := range settingKeys {
		names = append(names, k)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("unknown setting %q: use one of %s", key, strings.Join(names, ", "))
}

// checkExecutor aceita os executores que existem (ou vazio, que é o runtime).
func checkExecutor(v string) error {
	if v != "" && v != "runtime" && v != "claude" {
		return fmt.Errorf("unknown executor %q: use runtime or claude", v)
	}
	return nil
}

// mask esconde a chave do modelo, deixando só o final.
func mask(key string) string {
	if key == "" {
		return ""
	}
	if len(key) <= 8 {
		return "…"
	}
	return "…" + key[len(key)-4:]
}

func configCmd(s streams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Runner settings: the model provider and key",
		Long: "Stores in ~/.osamu/config.json (mode 0600) what the runner uses to call the model.\n" +
			"Model keys stay on this machine: the server never sees them.\n" +
			"The variables OSAMU_BASE_URL, OSAMU_API_KEY, OSAMU_MODEL and OSAMU_EXECUTOR, when set, win over the file.",
	}

	var asJSON bool
	set := &cobra.Command{
		Use:   "set <base-url|api-key|model|executor> [value]",
		Short: "Set a setting (without the value, it is read from standard input)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(_ *cobra.Command, args []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			target, err := field(&cur, args[0])
			if err != nil {
				return err
			}
			value := ""
			if len(args) == 2 {
				value = args[1]
			} else {
				// A chave não precisa passar pelo histórico do terminal.
				fmt.Fprintf(s.err, "%s: ", args[0])
				line, _ := bufio.NewReader(s.in).ReadString('\n')
				value = line
			}
			*target = strings.TrimSpace(value)
			if args[0] == "executor" {
				if err := checkExecutor(*target); err != nil {
					return err
				}
			}
			if err := SaveSettings(cur); err != nil {
				return err
			}
			if asJSON {
				return s.json(map[string]string{"key": args[0]})
			}
			fmt.Fprintf(s.out, "Saved %s.\n", args[0])
			return nil
		},
	}

	get := &cobra.Command{
		Use:   "get <base-url|api-key|model|executor>",
		Short: "Show a setting (the key is masked)",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			target, err := field(&cur, args[0])
			if err != nil {
				return err
			}
			value := *target
			if args[0] == "api-key" {
				value = mask(value)
			}
			if asJSON {
				return s.json(map[string]string{args[0]: value})
			}
			fmt.Fprintln(s.out, value)
			return nil
		},
	}

	var models bool
	list := &cobra.Command{
		Use:   "list",
		Short: "Show every setting (or, with --models, the models of the configured provider)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			if models {
				return listProviderModels(cmd.Context(), s, cur.Effective(), asJSON)
			}
			values := map[string]string{"base-url": cur.BaseURL, "api-key": mask(cur.APIKey), "model": cur.Model, "executor": cur.Executor}
			if asJSON {
				return s.json(values)
			}
			for _, k := range []string{"base-url", "api-key", "model", "executor"} {
				fmt.Fprintf(s.out, "%s = %s\n", k, values[k])
			}
			return nil
		},
	}
	list.Flags().BoolVar(&models, "models", false, "ask the provider for its models, to check the key and see the names")
	for _, c := range []*cobra.Command{set, get, list} {
		c.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	}
	cmd.AddCommand(set, get, list)
	return cmd
}

// listProviderModels pede ao provedor configurado os nomes dos modelos. É a forma de conferir a
// chave e ver o que digitar na coluna; a escolha em si é feita na tela do board.
func listProviderModels(ctx context.Context, s streams, cfg Settings, asJSON bool) error {
	if cfg.BaseURL == "" {
		return errors.New("no provider configured: run `osamu init` or `osamu config set base-url <address>`")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	names, err := agentruntime.Client{BaseURL: cfg.BaseURL, APIKey: cfg.APIKey}.ListModels(ctx)
	if err != nil {
		return err
	}
	if asJSON {
		return s.json(map[string]any{"models": names, "default": cfg.Model})
	}
	fmt.Fprintln(s.out, strings.Join(names, "\n"))
	return nil
}
