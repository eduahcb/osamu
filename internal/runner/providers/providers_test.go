package providers

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
	"github.com/eduahcb/osamu/internal/runner/executor/claudecode"
	"github.com/eduahcb/osamu/internal/runner/worker"
)

func sample() Set {
	return Set{
		Default: "gemini",
		Providers: []Provider{
			{Name: "gemini", Type: TypeAPI, BaseURL: "http://gemini", APIKey: "k1", Model: "gem-default"},
			{Name: "local", Type: TypeAPI, BaseURL: "http://local"},
			{Name: "claude", Type: TypeClaude},
		},
	}
}

// withLists faz de conta que o runner já anunciou estas listas.
func withLists(set Set, lists map[string][]string) *Registry {
	r := New(set, 7)
	r.lists = lists
	return r
}

func TestChooseTheNamedProvider(t *testing.T) {
	r := New(sample(), 7)
	c, err := r.Choose("local", "m1")
	if err != nil || c.Provider != "local" || c.Model != "m1" {
		t.Fatalf("choice = %+v, %v", c, err)
	}
	rt, ok := c.Executor.(agentruntime.Runtime)
	if !ok || rt.Client.BaseURL != "http://local" || rt.MaxTurns != 7 {
		t.Errorf("executor = %#v", c.Executor)
	}
	c, err = r.Choose("claude", "opus")
	if err != nil || c.Provider != "claude" {
		t.Fatalf("claude = %+v, %v", c, err)
	}
	if _, ok := c.Executor.(claudecode.Executor); !ok {
		t.Errorf("executor = %#v", c.Executor)
	}
}

func TestAMissingNamedProviderFails(t *testing.T) {
	_, err := New(sample(), 7).Choose("ghost", "m")
	want := "provider \"ghost\" is not configured on this runner: add it with `osamu provider add ghost` or choose another in the column settings"
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestWithoutAProviderTheModelFindsItsOwner(t *testing.T) {
	r := withLists(sample(), map[string][]string{
		"gemini": {"shared", "only-gemini"},
		"local":  {"shared", "only-local"},
		"claude": {"sonnet"},
	})
	for _, c := range []struct{ model, want string }{
		{"only-local", "local"},   // em uma lista só
		{"only-gemini", "gemini"}, //
		{"sonnet", "claude"},
		{"shared", "gemini"},  // em duas: o padrão
		{"unknown", "gemini"}, // em nenhuma: o padrão
	} {
		got, err := r.Choose("", c.model)
		if err != nil || got.Provider != c.want || got.Model != c.model {
			t.Errorf("model %q: %+v, %v; want provider %s", c.model, got, err, c.want)
		}
	}
}

func TestModelFallbacks(t *testing.T) {
	r := New(sample(), 7)
	if c, err := r.Choose("", ""); err != nil || c.Provider != "gemini" || c.Model != "gem-default" {
		t.Errorf("the default provider's default model: %+v, %v", c, err)
	}
	if c, err := r.Choose("claude", ""); err != nil || c.Model != "sonnet" {
		t.Errorf("claude falls back to sonnet: %+v, %v", c, err)
	}
	// Uma API sem modelo padrão e sem modelo na coluna não tem o que rodar.
	_, err := r.Choose("local", "")
	if err == nil || err.Error() != worker.ErrNoModel {
		t.Errorf("error = %v, want ErrNoModel", err)
	}
	// Sem nenhum provedor, o erro manda adicionar um.
	if _, err := New(Set{}, 1).Choose("", "m"); err == nil || !strings.Contains(err.Error(), "osamu provider add") {
		t.Errorf("no providers: %v", err)
	}
}

func TestForceIgnoresTheColumn(t *testing.T) {
	set := sample()
	set.Default, set.Force = "claude", true
	c, err := New(set, 1).Choose("local", "")
	if err != nil || c.Provider != "claude" || c.Model != "sonnet" {
		t.Errorf("forced = %+v, %v", c, err)
	}
}

func TestSwapReplacesTheSetForNextChoices(t *testing.T) {
	r := New(sample(), 1)
	before, _ := r.Choose("local", "m")
	r.Swap(Set{Providers: []Provider{{Name: "only", Type: TypeAPI, BaseURL: "http://x", Model: "m"}}})
	if _, err := r.Choose("local", "m"); err == nil {
		t.Error("the removed provider must fail after Swap")
	}
	if c, err := r.Choose("", ""); err != nil || c.Provider != "only" {
		t.Errorf("after swap: %+v, %v", c, err)
	}
	// A escolha anterior segue com o executor que já tinha.
	if _, ok := before.Executor.(agentruntime.Runtime); !ok {
		t.Errorf("earlier choice lost its executor")
	}
}

func TestAnnounceListsEveryProviderAndOneFailureIsOnlyItsOwn(t *testing.T) {
	r := New(sample(), 1)
	r.List = func(_ context.Context, p Provider) ([]string, error) {
		if p.Name == "local" {
			return nil, errors.New("connection refused")
		}
		return []string{"g1", "g2"}, nil
	}
	m := r.Announce(context.Background())
	if m.Default != "gemini" || m.Executor != "runtime" || len(m.Names) != 2 || m.Error != "" {
		t.Fatalf("legacy fields = %+v", m)
	}
	if len(m.Providers) != 3 {
		t.Fatalf("providers = %+v", m.Providers)
	}
	if p := m.Providers[1]; p.Name != "local" || p.Error != "connection refused" || p.Names == nil || len(p.Names) != 0 {
		t.Errorf("local = %+v", p)
	}
	if p := m.Providers[2]; p.Type != TypeClaude || len(p.Names) == 0 || p.Error != "" {
		t.Errorf("claude = %+v", p)
	}
	// O que foi anunciado passa a servir para achar o dono de um modelo.
	if c, _ := r.Choose("", "g2"); c.Provider != "gemini" {
		t.Errorf("owner of g2 = %+v", c)
	}
	if c, _ := r.Choose("", "sonnet"); c.Provider != "claude" {
		t.Errorf("owner of sonnet = %+v", c)
	}
}

func TestAnnounceWithTheClaudeDefaultMirrorsItInTheOldFields(t *testing.T) {
	set := sample()
	set.Default = "claude"
	m := New(set, 1).Announce(context.Background())
	if m.Executor != "claude" || len(m.Names) == 0 || m.Default != "claude" {
		t.Errorf("announce = %+v", m)
	}
}

func TestAnnounceWithoutProviders(t *testing.T) {
	m := New(Set{}, 1).Announce(context.Background())
	if !strings.Contains(m.Error, "osamu provider add") || !strings.Contains(m.Error, "osamu init") || m.Providers == nil || m.Names == nil {
		t.Errorf("announce = %+v", m)
	}
}

func TestAProviderWithoutAnAddressReportsIt(t *testing.T) {
	m := New(Set{Providers: []Provider{{Name: "api", Type: TypeAPI}}}, 1).Announce(context.Background())
	if m.Error == "" || m.Providers[0].Error == "" {
		t.Errorf("announce = %+v", m)
	}
}
