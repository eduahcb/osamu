package cli

import (
	"bufio"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// settingKeys são os nomes aceitos, com o que cada um guarda.
var settingKeys = map[string]string{
	"base-url": "endereço da API compatível com a da OpenAI (ex.: https://generativelanguage.googleapis.com/v1beta/openai)",
	"api-key":  "a chave do provedor do modelo",
	"model":    "o modelo padrão dos agentes",
}

func field(s *Settings, key string) (*string, error) {
	switch key {
	case "base-url":
		return &s.BaseURL, nil
	case "api-key":
		return &s.APIKey, nil
	case "model":
		return &s.Model, nil
	}
	names := make([]string, 0, len(settingKeys))
	for k := range settingKeys {
		names = append(names, k)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("unknown setting %q: use one of %s", key, strings.Join(names, ", "))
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
		Short: "Configuração do runner: o provedor e a chave do modelo",
		Long: "Guarda em ~/.osamu/config.json (permissão 0600) o que o runner usa para chamar o modelo.\n" +
			"As chaves do modelo ficam só nesta máquina: o server nunca as vê.\n" +
			"As variáveis OSAMU_BASE_URL, OSAMU_API_KEY e OSAMU_MODEL, se definidas, valem mais que o arquivo.",
	}

	var asJSON bool
	set := &cobra.Command{
		Use:   "set <base-url|api-key|model> [valor]",
		Short: "Define uma configuração (sem o valor, lê da entrada padrão)",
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
		Use:   "get <base-url|api-key|model>",
		Short: "Mostra uma configuração (a chave aparece mascarada)",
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

	list := &cobra.Command{
		Use:   "list",
		Short: "Mostra a configuração inteira",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			cur, err := LoadSettings()
			if err != nil {
				return err
			}
			values := map[string]string{"base-url": cur.BaseURL, "api-key": mask(cur.APIKey), "model": cur.Model}
			if asJSON {
				return s.json(values)
			}
			for _, k := range []string{"base-url", "api-key", "model"} {
				fmt.Fprintf(s.out, "%s = %s\n", k, values[k])
			}
			return nil
		},
	}
	for _, c := range []*cobra.Command{set, get, list} {
		c.Flags().BoolVar(&asJSON, "json", false, "saída em JSON")
	}
	cmd.AddCommand(set, get, list)
	return cmd
}
