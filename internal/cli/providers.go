package cli

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
)

// Tipos de provedor: quem roda o agente e como.
const (
	// TypeAPI é uma API compatível com a da OpenAI (Gemini, OpenAI, Ollama...), rodada pelo nosso Agent Runtime.
	TypeAPI = "openai-compatible"
	// TypeClaude é o Claude Code, que tem o próprio harness e entra com a conta dele.
	TypeClaude = "claude-code"
)

// Provider é um provedor de modelos que o runner sabe usar. O nome é seu, e é por ele que as
// colunas do board escolhem.
type Provider struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	BaseURL string `json:"base_url,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
	// Model é o padrão deste provedor, para colunas que não escolhem modelo.
	Model string `json:"model,omitempty"`
}

func (p Provider) IsClaude() bool { return p.Type == TypeClaude }

var providerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

func checkProviderName(name string) error {
	if !providerName.MatchString(name) {
		return fmt.Errorf("invalid provider name %q: use lowercase letters, digits and dashes, up to 32 characters", name)
	}
	return nil
}

func checkProviderType(t string) error {
	if t != TypeAPI && t != TypeClaude {
		return fmt.Errorf("unknown provider type %q: use %s or %s", t, TypeAPI, TypeClaude)
	}
	return nil
}

// host é o endereço sem o caminho, para mostrar.
func host(baseURL string) string {
	if u, err := url.Parse(baseURL); err == nil && u.Host != "" {
		return u.Host
	}
	return baseURL
}

// describeProvider resume em poucas palavras o que o provedor é.
func describeProvider(p Provider) string {
	text := "Claude Code"
	if !p.IsClaude() {
		text = "a model API at " + host(p.BaseURL)
	}
	if p.Model != "" {
		text += " (default model " + p.Model + ")"
	}
	return text
}

// ---- a lista de provedores, na Settings ----

func (s Settings) find(name string) (int, bool) {
	for i, p := range s.Providers {
		if p.Name == name {
			return i, true
		}
	}
	return -1, false
}

// DefaultProvider é o provedor das colunas que não escolhem um. Sem padrão marcado, é o primeiro.
func (s Settings) DefaultProvider() (Provider, bool) {
	if i, ok := s.find(s.Default); ok {
		return s.Providers[i], true
	}
	if len(s.Providers) > 0 {
		return s.Providers[0], true
	}
	return Provider{}, false
}

// put acrescenta ou troca o provedor com o mesmo nome. O primeiro vira o padrão.
func (s *Settings) put(p Provider) {
	if i, ok := s.find(p.Name); ok {
		s.Providers[i] = p
	} else {
		s.Providers = append(s.Providers, p)
	}
	if _, ok := s.find(s.Default); !ok {
		s.Default = p.Name
	}
}

// remove tira o provedor; se era o padrão, o primeiro que sobrar passa a ser.
func (s *Settings) remove(name string) bool {
	i, ok := s.find(name)
	if !ok {
		return false
	}
	s.Providers = slices.Delete(s.Providers, i, i+1)
	if s.Default == name {
		s.Default = ""
		if len(s.Providers) > 0 {
			s.Default = s.Providers[0].Name
		}
	}
	return true
}

// freeName devolve o nome sugerido, ou com um número no fim se ele já existe.
func (s Settings) freeName(base string) string {
	if _, taken := s.find(base); !taken {
		return base
	}
	for n := 2; ; n++ {
		name := fmt.Sprintf("%s-%d", base, n)
		if _, taken := s.find(name); !taken {
			return name
		}
	}
}

// nameFor sugere um nome a partir do endereço: gemini, openai, ollama, ou api.
func nameFor(baseURL string) string {
	if key := presetOf(baseURL); key != "custom" {
		return key
	}
	return "api"
}

func (s Settings) clone() Settings {
	s.Providers = slices.Clone(s.Providers)
	return s
}

// migrate converte o formato antigo (um provedor só, com executor) na lista. A chave e o modelo
// de antes ficam no provedor da API; com o executor claude, o Claude Code vira o padrão.
func (s *Settings) migrate() {
	legacy := s.LegacyBaseURL != "" || s.LegacyAPIKey != "" || s.LegacyModel != "" || s.LegacyExecutor != ""
	if !legacy {
		return
	}
	if len(s.Providers) == 0 {
		if s.LegacyBaseURL != "" || s.LegacyAPIKey != "" {
			s.put(Provider{Name: nameFor(s.LegacyBaseURL), Type: TypeAPI, BaseURL: s.LegacyBaseURL, APIKey: s.LegacyAPIKey, Model: s.LegacyModel})
		}
		if s.LegacyExecutor == "claude" {
			s.put(Provider{Name: s.freeName("claude"), Type: TypeClaude})
			s.Default = s.Providers[len(s.Providers)-1].Name
		} else if len(s.Providers) == 0 && s.LegacyModel != "" {
			// Só o modelo, sem endereço: um provedor de API ainda incompleto, para não perder o nome.
			s.put(Provider{Name: "api", Type: TypeAPI, Model: s.LegacyModel})
		}
	}
	s.LegacyBaseURL, s.LegacyAPIKey, s.LegacyModel, s.LegacyExecutor = "", "", "", ""
}

// Effective junta o arquivo e o ambiente. As variáveis valem sobre o provedor padrão:
// OSAMU_EXECUTOR=claude usa o Claude Code; OSAMU_BASE_URL e OSAMU_API_KEY, uma API; OSAMU_MODEL,
// o modelo padrão. É o que o `make runner` e os testes de ponta a ponta usam.
func (s Settings) Effective() Settings {
	out := s.clone()
	executor, base, key, model := os.Getenv("OSAMU_EXECUTOR"), os.Getenv("OSAMU_BASE_URL"), os.Getenv("OSAMU_API_KEY"), os.Getenv("OSAMU_MODEL")

	if executor == "claude" {
		i := slices.IndexFunc(out.Providers, Provider.IsClaude)
		if i < 0 {
			out.Providers = append(out.Providers, Provider{Name: out.freeName("claude"), Type: TypeClaude})
			i = len(out.Providers) - 1
		}
		out.Default = out.Providers[i].Name
	}
	if base != "" || key != "" || executor == "runtime" {
		i := -1
		if d, ok := out.DefaultProvider(); ok && !d.IsClaude() && executor != "claude" {
			i, _ = out.find(d.Name)
		}
		if i < 0 {
			i = slices.IndexFunc(out.Providers, func(p Provider) bool { return !p.IsClaude() })
		}
		if i < 0 {
			out.Providers = append(out.Providers, Provider{Name: out.freeName(nameFor(base)), Type: TypeAPI})
			i = len(out.Providers) - 1
		}
		if base != "" {
			out.Providers[i].BaseURL = base
		}
		if key != "" {
			out.Providers[i].APIKey = key
		}
		if executor != "claude" && (base != "" || executor == "runtime") {
			out.Default = out.Providers[i].Name
		}
	}
	if model != "" {
		if d, ok := out.DefaultProvider(); ok {
			i, _ := out.find(d.Name)
			out.Providers[i].Model = model
		}
	}
	return out
}

// describeProviders resume a lista em uma linha.
func describeProviders(s Settings) string {
	if len(s.Providers) == 0 {
		return "no provider"
	}
	if len(s.Providers) == 1 {
		p := s.Providers[0]
		return p.Name + ": " + describeProvider(p)
	}
	parts := make([]string, len(s.Providers))
	for i, p := range s.Providers {
		parts[i] = p.Name + ": " + describeProvider(p)
	}
	d, _ := s.DefaultProvider()
	return strings.Join(parts, "; ") + "; default " + d.Name
}
