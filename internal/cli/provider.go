package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func providerCmd(s streams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "provider",
		Short: "The model providers of this runner: add, list, remove and choose the default",
		Long: "The runner can use several providers at the same time, each with a name of yours: Claude Code and\n" +
			"model APIs such as Gemini, OpenAI or Ollama. Each board column chooses a provider and a model; columns\n" +
			"that choose none use the default provider. Keys stay in ~/.osamu/config.json (mode 0600).",
	}
	cmd.AddCommand(providerListCmd(s), providerAddCmd(s), providerRemoveCmd(s), providerDefaultCmd(s), providerModelsCmd(s))
	return cmd
}

type providerJSON struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	BaseURL string `json:"base_url,omitempty"`
	APIKey  string `json:"api_key,omitempty"` // mascarada
	Model   string `json:"model,omitempty"`
	Default bool   `json:"default"`
}

// printProviders mostra a lista, com a chave mascarada e o padrão marcado.
func printProviders(s streams, cur Settings, asJSON bool) error {
	d, _ := cur.DefaultProvider()
	list := make([]providerJSON, len(cur.Providers))
	for i, p := range cur.Providers {
		list[i] = providerJSON{Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, APIKey: mask(p.APIKey), Model: p.Model, Default: p.Name == d.Name}
	}
	if asJSON {
		return s.json(map[string]any{"default": d.Name, "providers": list})
	}
	if len(list) == 0 {
		fmt.Fprintln(s.out, "No providers yet: run `osamu init` or `osamu provider add`.")
		return nil
	}
	w := tabwriter.NewWriter(s.out, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "\tNAME\tTYPE\tADDRESS\tKEY\tDEFAULT MODEL")
	for _, p := range list {
		mark := ""
		if p.Default {
			mark = "*"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", mark, p.Name, p.Type, host(p.BaseURL), p.APIKey, p.Model)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(s.out, "\n* the default: columns that choose no provider use it.")
	return nil
}

func providerListCmd(s streams) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Show the providers (keys masked)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			return printProviders(s, cur, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func providerAddCmd(s streams) *cobra.Command {
	var kind, baseURL, apiKey, model string
	var makeDefault, noCheck, asJSON bool
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a provider, or change one with the same name",
		Long: "--type is claude-code, or a model API: gemini, openai, ollama (which fill in the address) or\n" +
			"openai-compatible with --base-url. Without --api-key the key is read from standard input, so it stays\n" +
			"out of your shell history; changing a provider keeps its key unless you give a new one.\n" +
			"A model API is checked by listing its models; --no-check saves it anyway.\n\n" +
			"Examples:\n" +
			"  osamu provider add gemini --type gemini\n" +
			"  osamu provider add claude --type claude-code\n" +
			"  osamu provider add local --type openai-compatible --base-url http://localhost:8000/v1",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if err := checkProviderName(name); err != nil {
				return err
			}
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			p := Provider{Name: name}
			old, existed := Provider{}, false
			if i, ok := cur.find(name); ok {
				old, existed = cur.Providers[i], true
				p = old
			}

			needsKey := false
			switch kind {
			case "":
				if !existed {
					return errors.New("--type is required: claude-code, gemini, openai, ollama or openai-compatible")
				}
				needsKey = !p.IsClaude() && presetByKey(presetOf(p.BaseURL)).needsKey
			case TypeClaude:
				p = Provider{Name: name, Type: TypeClaude}
			case TypeAPI:
				p.Type = TypeAPI
				needsKey = true
			default:
				pr := presetByKey(kind)
				if pr.key == "" || pr.key == "custom" {
					return fmt.Errorf("unknown type %q: use claude-code, gemini, openai, ollama or openai-compatible", kind)
				}
				p.Type, p.BaseURL, needsKey = TypeAPI, pr.baseURL, pr.needsKey
			}
			if p.IsClaude() && (baseURL != "" || apiKey != "") {
				return errors.New("Claude Code takes no --base-url or --api-key: it signs in by itself")
			}
			if baseURL != "" {
				p.BaseURL = baseURL
			}
			if !p.IsClaude() {
				if p.BaseURL == "" {
					return errors.New("--base-url is required for an openai-compatible provider")
				}
				if err := validateBaseURL(p.BaseURL); err != nil {
					return fmt.Errorf("--base-url: %w", err)
				}
				// A chave antiga só vale para o mesmo endereço.
				if p.BaseURL != old.BaseURL {
					p.APIKey = ""
				}
				if apiKey != "" {
					p.APIKey = apiKey
				}
				if needsKey && p.APIKey == "" {
					fmt.Fprintf(s.err, "API key of %s: ", name)
					line, _ := bufio.NewReader(s.in).ReadString('\n')
					if p.APIKey = strings.TrimSpace(line); p.APIKey == "" {
						return errors.New("this provider needs a key: pass --api-key or type it")
					}
				}
			}
			if cmd.Flags().Changed("model") {
				p.Model = strings.TrimSpace(model)
			}

			checked := ""
			switch {
			case p.IsClaude():
				if !claudeInstalled() {
					fmt.Fprintln(s.err, "warning: the claude command was not found in your PATH. Install Claude Code before running cards.")
				}
			case !noCheck:
				names, err := listModels(cmd.Context(), p)
				if err != nil {
					return fmt.Errorf("could not check the provider: %w (pass --no-check to save it anyway)", err)
				}
				checked = fmt.Sprintf("it offers %d model%s", len(names), plural(len(names)))
			}

			cur.put(p)
			if makeDefault {
				cur.Default = name
			}
			if err := SaveSettings(cur); err != nil {
				return err
			}
			d, _ := cur.DefaultProvider()
			if asJSON {
				return s.json(providerJSON{Name: p.Name, Type: p.Type, BaseURL: p.BaseURL, APIKey: mask(p.APIKey), Model: p.Model, Default: d.Name == p.Name})
			}
			verb := "Added"
			if existed {
				verb = "Updated"
			}
			fmt.Fprintf(s.out, "%s %s: %s", verb, name, describeProvider(p))
			if checked != "" {
				fmt.Fprintf(s.out, "; %s", checked)
			}
			fmt.Fprintln(s.out, ".")
			if d.Name == name {
				fmt.Fprintln(s.out, "It is the default provider.")
			}
			fmt.Fprintln(s.out, "A running runner keeps the old list until you restart it (`osamu runner stop`, then `osamu runner`).")
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&kind, "type", "", "claude-code, gemini, openai, ollama or openai-compatible")
	f.StringVar(&baseURL, "base-url", "", "address of the OpenAI-compatible API")
	f.StringVar(&apiKey, "api-key", "", "the provider's API key (default: read from standard input)")
	f.StringVar(&model, "model", "", "this provider's default model, for columns that choose none (optional)")
	f.BoolVar(&makeDefault, "default", false, "make it the default provider")
	f.BoolVar(&noCheck, "no-check", false, "do not list the models to check the address and the key")
	f.BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func providerRemoveCmd(s streams) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a provider (and its key) from this machine",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			if !cur.remove(args[0]) {
				return unknownProvider(cur, args[0])
			}
			if err := SaveSettings(cur); err != nil {
				return err
			}
			fmt.Fprintf(s.out, "Removed %s.\n", args[0])
			if d, ok := cur.DefaultProvider(); ok {
				fmt.Fprintf(s.out, "The default provider is %s.\n", d.Name)
			}
			return nil
		},
	}
}

func providerDefaultCmd(s streams) *cobra.Command {
	return &cobra.Command{
		Use:   "default <name>",
		Short: "Choose the provider of the columns that choose none",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			if _, ok := cur.find(args[0]); !ok {
				return unknownProvider(cur, args[0])
			}
			cur.Default = args[0]
			if err := SaveSettings(cur); err != nil {
				return err
			}
			fmt.Fprintf(s.out, "The default provider is %s.\n", args[0])
			return nil
		},
	}
}

func providerModelsCmd(s streams) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "models [name]",
		Short: "List the models of a provider (the default one without a name)",
		Long:  "Asks a model API for its models, which also checks the key. Claude Code has a fixed list.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			cur = cur.Effective()
			p, _ := cur.DefaultProvider()
			if len(args) == 1 {
				i, ok := cur.find(args[0])
				if !ok {
					return unknownProvider(cur, args[0])
				}
				p = cur.Providers[i]
			}
			return listProviderModels(cmd.Context(), s, p, asJSON)
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func unknownProvider(cur Settings, name string) error {
	if len(cur.Providers) == 0 {
		return fmt.Errorf("there is no provider %q: there are no providers yet", name)
	}
	names := make([]string, len(cur.Providers))
	for i, p := range cur.Providers {
		names[i] = p.Name
	}
	return fmt.Errorf("there is no provider %q: the providers are %s", name, strings.Join(names, ", "))
}
