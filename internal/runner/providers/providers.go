// Package providers guarda os provedores de modelos do runner e decide, para cada execução,
// qual deles usar. A lista pode ser trocada com o runner de pé (ele recarrega a configuração).
package providers

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/eduahcb/osamu/internal/protocol"
	"github.com/eduahcb/osamu/internal/runner/executor"
	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
	"github.com/eduahcb/osamu/internal/runner/executor/claudecode"
	"github.com/eduahcb/osamu/internal/runner/worker"
)

// Tipos de provedor, iguais aos do arquivo de configuração.
const (
	TypeAPI    = "openai-compatible"
	TypeClaude = "claude-code"
)

// listTimeout é quanto esperar cada provedor ao listar os modelos dele.
const listTimeout = 20 * time.Second

// defaultClaudeModel é o modelo do Claude Code quando nem a coluna nem o provedor escolhem um.
const defaultClaudeModel = "sonnet"

// Provider é um provedor configurado nesta máquina.
type Provider struct {
	Name    string
	Type    string
	BaseURL string
	APIKey  string
	Model   string // o padrão deste provedor, para colunas que não escolhem modelo
}

func (p Provider) isClaude() bool { return p.Type == TypeClaude }

// Set é a lista de provedores e o padrão. Com Force, todas as execuções usam o padrão, não importa
// o que a coluna pediu (é o que a flag --executor do runner faz).
type Set struct {
	Providers []Provider
	Default   string
	Force     bool
}

func (s Set) find(name string) (Provider, bool) {
	for _, p := range s.Providers {
		if p.Name == name {
			return p, true
		}
	}
	return Provider{}, false
}

// defaultProvider é o padrão marcado ou, sem ele, o primeiro.
func (s Set) defaultProvider() (Provider, bool) {
	if p, ok := s.find(s.Default); ok {
		return p, true
	}
	if len(s.Providers) > 0 {
		return s.Providers[0], true
	}
	return Provider{}, false
}

// Registry é o conjunto de provedores em uso. Trocar o Set não afeta uma execução em andamento:
// ela já recebeu o executor dela.
type Registry struct {
	MaxTurns int // limite de chamadas ao modelo do Agent Runtime
	// List lista os modelos de um provedor de API. Sem ele, pergunta ao provedor.
	List func(ctx context.Context, p Provider) ([]string, error)

	mu    sync.Mutex
	set   Set
	gen   int                 // muda a cada Swap, para um anúncio antigo não gravar sobre o novo
	lists map[string][]string // a última lista anunciada de cada provedor
}

// New cria o registro com o conjunto inicial.
func New(set Set, maxTurns int) *Registry {
	return &Registry{MaxTurns: maxTurns, set: set, lists: map[string][]string{}}
}

// Swap troca o conjunto inteiro, de uma vez. As listas anunciadas valem só até o próximo anúncio.
func (r *Registry) Swap(set Set) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.set, r.gen, r.lists = set, r.gen+1, map[string][]string{}
}

func (r *Registry) snapshot() (Set, map[string][]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.set, r.lists
}

// Choose resolve o provedor, o modelo e o executor de uma execução.
func (r *Registry) Choose(provider, model string) (worker.Choice, error) {
	set, lists := r.snapshot()
	p, err := pick(set, lists, provider, model)
	if err != nil {
		return worker.Choice{}, err
	}
	if model == "" {
		model = p.Model
	}
	if model == "" && p.isClaude() {
		model = defaultClaudeModel
	}
	if model == "" {
		return worker.Choice{}, errors.New(worker.ErrNoModel)
	}
	return worker.Choice{Provider: p.Name, Model: model, Executor: r.executor(p)}, nil
}

// pick escolhe o provedor: o que a coluna nomeou; sem nome, o único que anunciou o modelo; senão o padrão.
func pick(set Set, lists map[string][]string, provider, model string) (Provider, error) {
	if !set.Force {
		if provider != "" {
			p, ok := set.find(provider)
			if !ok {
				return Provider{}, fmt.Errorf("provider %q is not configured on this runner: add it with `osamu provider add %s` or choose another in the column settings", provider, provider)
			}
			return p, nil
		}
		if p, ok := owner(set, lists, model); ok {
			return p, nil
		}
	}
	p, ok := set.defaultProvider()
	if !ok {
		return Provider{}, errors.New("no provider is configured on this runner: run `osamu provider add` (or `osamu init`)")
	}
	return p, nil
}

// owner acha o provedor que tem o modelo na última lista, se for um só.
func owner(set Set, lists map[string][]string, model string) (Provider, bool) {
	if model == "" {
		return Provider{}, false
	}
	var found []Provider
	for _, p := range set.Providers {
		if slices.Contains(lists[p.Name], model) {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		return Provider{}, false
	}
	return found[0], true
}

func (r *Registry) executor(p Provider) executor.Executor {
	if p.isClaude() {
		return claudecode.Executor{}
	}
	return agentruntime.Runtime{Client: agentruntime.Client{BaseURL: p.BaseURL, APIKey: p.APIKey}, MaxTurns: r.MaxTurns}
}

func (r *Registry) list(ctx context.Context, p Provider) ([]string, error) {
	if r.List != nil {
		return r.List(ctx, p)
	}
	return agentruntime.Client{BaseURL: p.BaseURL, APIKey: p.APIKey}.ListModels(ctx)
}

// Announce lista os modelos de todos os provedores, cada um por si e ao mesmo tempo: um que falha
// só marca o próprio erro. Guarda as listas para escolher o provedor de quem só nomeia o modelo.
func (r *Registry) Announce(ctx context.Context) protocol.Models {
	r.mu.Lock()
	set, gen := r.set, r.gen
	r.mu.Unlock()

	out := protocol.Models{Executor: "runtime", Names: []string{}, Providers: []protocol.ProviderModels{}}
	if len(set.Providers) == 0 {
		out.Error = "the runner has no provider configured: run `osamu provider add` (or `osamu init`)"
		return out
	}
	entries := make([]protocol.ProviderModels, len(set.Providers))
	var wg sync.WaitGroup
	for i, p := range set.Providers {
		wg.Go(func() { entries[i] = r.entry(ctx, p) })
	}
	wg.Wait()

	lists := map[string][]string{}
	for _, e := range entries {
		if e.Error == "" {
			lists[e.Name] = e.Names
		}
	}
	r.mu.Lock()
	if r.gen == gen {
		r.lists = lists
	}
	r.mu.Unlock()

	out.Providers = entries
	d, _ := set.defaultProvider()
	out.Default = d.Name
	if d.isClaude() {
		out.Executor = "claude"
	}
	for _, e := range entries {
		if e.Name == d.Name {
			out.Names, out.Error = e.Names, e.Error
		}
	}
	return out
}

// entry lista os modelos de um provedor. O Claude Code não lista: a lista é fixa (os apelidos do `claude --model`).
func (r *Registry) entry(ctx context.Context, p Provider) protocol.ProviderModels {
	e := protocol.ProviderModels{Name: p.Name, Type: p.Type, Names: []string{}}
	switch {
	case p.isClaude():
		e.Names = slices.Clone(claudecode.Models)
	case p.BaseURL == "":
		e.Error = fmt.Sprintf("the provider has no address: run `osamu provider add %s --type ... --base-url ...`", p.Name)
	default:
		ctx, cancel := context.WithTimeout(ctx, listTimeout)
		defer cancel()
		names, err := r.list(ctx, p)
		if err != nil {
			e.Error = err.Error()
		} else if names != nil {
			e.Names = names
		}
	}
	return e
}
