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

// provider é um atalho para um provedor com API compatível com a da OpenAI.
type provider struct {
	key      string
	label    string
	baseURL  string // vazio: a pessoa digita
	needsKey bool
}

var providers = []provider{
	{"gemini", "Google Gemini", "https://generativelanguage.googleapis.com/v1beta/openai", true},
	{"openai", "OpenAI", "https://api.openai.com/v1", true},
	{"ollama", "Ollama (on this machine)", "http://localhost:11434/v1", false},
	{"custom", "Other OpenAI-compatible API", "", true},
}

func providerByKey(key string) provider {
	for _, p := range providers {
		if p.key == key {
			return p
		}
	}
	return provider{}
}

// providerOf diz qual atalho corresponde a um endereço; "custom" se nenhum.
func providerOf(baseURL string) string {
	for _, p := range providers {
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

// askProvider pergunta o provedor e a chave e devolve a configuração com os dois preenchidos.
func askProvider(p tui.Prompter, cur Settings) (Settings, error) {
	options := make([]tui.Option, len(providers))
	for i, pr := range providers {
		options[i] = tui.Option{Label: pr.label, Value: pr.key, Hint: pr.baseURL}
	}
	selected := ""
	if cur.BaseURL != "" {
		selected = providerOf(cur.BaseURL)
	}
	choice, err := p.Select("Which provider serves your model?", options, tui.SelectOptions{Selected: selected})
	if err != nil {
		return cur, err
	}
	pr := providerByKey(choice)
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
	cur.BaseURL, cur.APIKey = baseURL, key
	return cur, nil
}

// chooseModel busca os modelos do provedor e deixa escolher um. Se a busca falhar (chave errada,
// provedor sem /models), mostra o motivo e oferece tentar de novo, trocar o provedor ou digitar o nome.
func chooseModel(ctx context.Context, p tui.Prompter, cur Settings) (Settings, error) {
	for {
		var names []string
		host := cur.BaseURL
		if u, err := url.Parse(cur.BaseURL); err == nil && u.Host != "" {
			host = u.Host
		}
		err := p.Run(ctx, "Fetching the models of "+host, func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			var err error
			names, err = agentruntime.Client{BaseURL: cur.BaseURL, APIKey: cur.APIKey}.ListModels(ctx)
			return err
		})
		if errors.Is(err, tui.ErrCancelled) {
			return cur, err
		}
		if err == nil && len(names) == 0 {
			err = errors.New("the provider listed no models")
		}
		if err == nil {
			options := make([]tui.Option, len(names))
			for i, n := range names {
				options[i] = tui.Option{Label: n, Value: n}
			}
			model, err := p.Select("Which model should the agents use?", options, tui.SelectOptions{Selected: cur.Model, Filter: true})
			if err != nil {
				return cur, err
			}
			cur.Model = model
			return cur, nil
		}

		choice, serr := p.Select("Could not list the models: "+firstLine(err.Error()), []tui.Option{
			{Label: "Try again", Value: "retry"},
			{Label: "Change the provider or the key", Value: "provider"},
			{Label: "Type the model name myself", Value: "manual"},
		}, tui.SelectOptions{Selected: "retry"})
		if serr != nil {
			if errors.Is(serr, tui.ErrNoTerminal) {
				return cur, err
			}
			return cur, serr
		}
		switch choice {
		case "provider":
			if cur, err = askProvider(p, cur); err != nil {
				return cur, err
			}
		case "manual":
			model, err := p.Input("Model name", tui.InputOptions{Default: cur.Model, Validate: func(v string) error {
				if v == "" {
					return errors.New("the model name is required")
				}
				return nil
			}})
			if err != nil {
				return cur, err
			}
			cur.Model = model
			return cur, nil
		}
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}

// describeModel resume em uma linha quem roda os agentes.
func describeModel(s Settings) string {
	if s.Executor == "claude" {
		return "Claude Code"
	}
	host := s.BaseURL
	if u, err := url.Parse(s.BaseURL); err == nil && u.Host != "" {
		host = u.Host
	}
	if s.Model == "" {
		return fmt.Sprintf("no model chosen yet (%s)", host)
	}
	return fmt.Sprintf("%s via %s", s.Model, host)
}
