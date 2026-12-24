package cli

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/cli/tui"
	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
)

// preset é um atalho para um provedor com API compatível com a da OpenAI.
type preset struct {
	key      string
	label    string
	baseURL  string // vazio: a pessoa digita
	needsKey bool
}

var presets = []preset{
	{"gemini", "Google Gemini", "https://generativelanguage.googleapis.com/v1beta/openai", true},
	{"openai", "OpenAI", "https://api.openai.com/v1", true},
	{"ollama", "Ollama (on this machine)", "http://localhost:11434/v1", false},
	{"custom", "Other OpenAI-compatible API", "", true},
}

func presetByKey(key string) preset {
	for _, p := range presets {
		if p.key == key {
			return p
		}
	}
	return preset{}
}

// presetOf diz qual atalho corresponde a um endereço; "custom" se nenhum.
func presetOf(baseURL string) string {
	for _, p := range presets {
		if p.baseURL != "" && p.baseURL == baseURL {
			return p.key
		}
	}
	return "custom"
}

func validateBaseURL(v string) error {
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("use an address like https://host/v1")
	}
	return nil
}

// askAPI pergunta o endereço e a chave de um provedor de API e devolve o provedor preenchido.
func askAPI(p tui.Prompter, cur Provider) (Provider, error) {
	options := make([]tui.Option, len(presets))
	for i, pr := range presets {
		options[i] = tui.Option{Label: pr.label, Value: pr.key, Hint: pr.baseURL}
	}
	selected := ""
	if cur.BaseURL != "" {
		selected = presetOf(cur.BaseURL)
	}
	choice, err := p.Select("Which provider serves your model?", options, tui.SelectOptions{Selected: selected})
	if err != nil {
		return cur, err
	}
	pr := presetByKey(choice)
	baseURL := pr.baseURL
	if baseURL == "" {
		baseURL, err = p.Input("API address", tui.InputOptions{
			Default: cur.BaseURL, Placeholder: "https://host/v1", Validate: validateBaseURL,
			Help: "The address that serves /models and /chat/completions",
		})
		if err != nil {
			return cur, err
		}
	}
	// A chave de antes só vale para o mesmo endereço.
	oldKey := ""
	if cur.BaseURL == baseURL {
		oldKey = cur.APIKey
	}
	key := ""
	if pr.needsKey {
		o := tui.InputOptions{Secret: true, Default: oldKey}
		if oldKey != "" {
			o.Help = "Press enter to keep the current key (" + mask(oldKey) + ")"
		} else {
			o.Validate = func(v string) error {
				if v == "" {
					return errors.New("the key is required for this provider")
				}
				return nil
			}
		}
		if key, err = p.Input("API key of "+pr.label, o); err != nil {
			return cur, err
		}
	}
	cur.Type, cur.BaseURL, cur.APIKey = TypeAPI, baseURL, key
	return cur, nil
}

// listModels pergunta ao provedor de API os nomes dos modelos.
func listModels(ctx context.Context, p Provider) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return agentruntime.Client{BaseURL: p.BaseURL, APIKey: p.APIKey}.ListModels(ctx)
}

// checkProvider confere o provedor e a chave listando os modelos, para você saber na hora se digitou
// algo errado. O modelo em si é escolhido em cada coluna do board, não aqui. Se a conferência falhar
// (chave errada, provedor fora do ar), mostra o motivo e oferece tentar de novo, trocar o provedor
// ou salvar assim mesmo. Devolve o provedor e uma frase sobre o que a conferência achou.
func checkProvider(ctx context.Context, p tui.Prompter, cur Provider) (Provider, string, error) {
	for {
		var names []string
		err := p.Run(ctx, "Checking the provider "+host(cur.BaseURL), func(ctx context.Context) error {
			var err error
			names, err = listModels(ctx, cur)
			return err
		})
		if errors.Is(err, tui.ErrCancelled) {
			return cur, "", err
		}
		if err == nil {
			if len(names) == 0 {
				return cur, "the provider answered but listed no models", nil
			}
			return cur, fmt.Sprintf("the provider offers %d model%s", len(names), plural(len(names))), nil
		}

		choice, serr := p.Select("Could not check the provider: "+firstLine(err.Error()), []tui.Option{
			{Label: "Try again", Value: "retry"},
			{Label: "Change the provider or the key", Value: "provider"},
			{Label: "Save anyway", Value: "save", Hint: "the provider may just be offline"},
		}, tui.SelectOptions{Selected: "retry"})
		if serr != nil {
			return cur, "", serr
		}
		switch choice {
		case "provider":
			if cur, err = askAPI(p, cur); err != nil {
				return cur, "", err
			}
		case "save":
			return cur, "not checked: " + firstLine(err.Error()), nil
		}
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// withDefault devolve def quando v é vazio.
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

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
