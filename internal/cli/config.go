package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/runner/executor/claudecode"
)

// settingKeys são os nomes aceitos, com o que cada um guarda. Eles valem sobre o provedor padrão:
// são o jeito antigo, de um provedor só. Para vários, use `osamu provider`.
var settingKeys = map[string]string{
	"base-url": "address of the default provider's OpenAI-compatible API (e.g. https://generativelanguage.googleapis.com/v1beta/openai)",
	"api-key":  "the default provider's API key",
	"model":    "the default provider's default model",
	"executor": "runtime (the default is a model API) or claude (the default is Claude Code)",
}

func unknownSetting(key string) error {
	names := make([]string, 0, len(settingKeys))
	for k := range settingKeys {
		names = append(names, k)
	}
	sort.Strings(names)
	return fmt.Errorf("unknown setting %q: use one of %s", key, strings.Join(names, ", "))
}

// getSetting lê uma chave antiga a partir do provedor padrão.
func getSetting(s Settings, key string) (string, error) {
	d, ok := s.DefaultProvider()
	switch key {
	case "base-url":
		return d.BaseURL, nil
	case "api-key":
		return mask(d.APIKey), nil
	case "model":
		return d.Model, nil
	case "executor":
		switch {
		case !ok:
			return "", nil
		case d.IsClaude():
			return "claude", nil
		}
		return "runtime", nil
	}
	return "", unknownSetting(key)
}

// setSetting grava uma chave antiga no provedor padrão, criando um provedor de API se não houver.
func setSetting(s *Settings, key, value string) error {
	if _, ok := settingKeys[key]; !ok {
		return unknownSetting(key)
	}
	if key == "executor" {
		if err := checkExecutor(value); err != nil {
			return err
		}
		if value == "claude" {
			i := slices.IndexFunc(s.Providers, Provider.IsClaude)
			if i < 0 {
				s.put(Provider{Name: s.freeName("claude"), Type: TypeClaude})
				i = len(s.Providers) - 1
			}
			s.Default = s.Providers[i].Name
			return nil
		}
		i := slices.IndexFunc(s.Providers, func(p Provider) bool { return !p.IsClaude() })
		if i < 0 {
			return errors.New("there is no model API provider yet: add one with `osamu provider add <name> --type gemini`")
		}
		s.Default = s.Providers[i].Name
		return nil
	}

	d, ok := s.DefaultProvider()
	if !ok {
		name := "api"
		if key == "base-url" {
			name = nameFor(value)
		}
		d = Provider{Name: name, Type: TypeAPI}
	}
	if d.IsClaude() && key != "model" {
		return fmt.Errorf("the default provider %q is Claude Code, which has no %s: add a model API with `osamu provider add`", d.Name, key)
	}
	switch key {
	case "base-url":
		if value != "" {
			if err := validateBaseURL(value); err != nil {
				return err
			}
		}
		d.BaseURL = value
	case "api-key":
		d.APIKey = value
	case "model":
		d.Model = value
	}
	s.put(d)
	return nil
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
		Short: "Runner settings: the default provider (see `osamu provider` for several)",
		Long: "Stores in ~/.osamu/config.json (mode 0600) the providers the runner uses to call models.\n" +
			"Model keys stay on this machine: the server never sees them.\n" +
			"set and get work on the default provider; `osamu provider` manages several.\n" +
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
			if _, ok := settingKeys[args[0]]; !ok {
				return unknownSetting(args[0])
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
			if err := setSetting(&cur, args[0], strings.TrimSpace(value)); err != nil {
				return err
			}
			if err := SaveSettings(cur); err != nil {
				return err
			}
			if asJSON {
				reloadRunner(s, true)
				return s.json(map[string]string{"key": args[0]})
			}
			fmt.Fprintf(s.out, "Saved %s.\n", args[0])
			reloadRunner(s, false)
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
			value, err := getSetting(cur, args[0])
			if err != nil {
				return err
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
		Short: "Show the providers (or, with --models, the models of the default provider)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			if models {
				d, _ := cur.Effective().DefaultProvider()
				return listProviderModels(cmd.Context(), s, d, asJSON)
			}
			return printProviders(s, cur, asJSON)
		},
	}
	list.Flags().BoolVar(&models, "models", false, "ask the provider for its models, to check the key and see the names")
	for _, c := range []*cobra.Command{set, get, list} {
		c.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	}
	cmd.AddCommand(set, get, list)
	return cmd
}

// listProviderModels pede ao provedor os nomes dos modelos. É a forma de conferir a chave e ver o
// que escolher na coluna; a escolha em si é feita na tela do board.
func listProviderModels(ctx context.Context, s streams, p Provider, asJSON bool) error {
	var names []string
	switch {
	case p.Name == "":
		return errors.New("no provider configured: run `osamu init` or `osamu provider add`")
	case p.IsClaude():
		names = slices.Clone(claudecode.Models)
	case p.BaseURL == "":
		return fmt.Errorf("the provider %q has no address: run `osamu provider add %s --type ... --base-url ...`", p.Name, p.Name)
	default:
		var err error
		if names, err = listModels(ctx, p); err != nil {
			return err
		}
	}
	if asJSON {
		return s.json(map[string]any{"provider": p.Name, "models": names, "default": p.Model})
	}
	fmt.Fprintln(s.out, strings.Join(names, "\n"))
	return nil
}
