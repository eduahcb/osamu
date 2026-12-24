package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"encoding/json"

	"github.com/eduahcb/osamu/internal/protocol"
)

const geminiURL = "https://generativelanguage.googleapis.com/v1beta/openai"

func migrated(s Settings) Settings {
	s.migrate()
	return s
}

func TestMigrateLegacyAPI(t *testing.T) {
	s := migrated(Settings{LegacyBaseURL: geminiURL, LegacyAPIKey: "k", LegacyModel: "m"})
	if len(s.Providers) != 1 {
		t.Fatalf("providers = %+v", s.Providers)
	}
	p := s.Providers[0]
	if p.Name != "gemini" || p.Type != TypeAPI || p.BaseURL != geminiURL || p.APIKey != "k" || p.Model != "m" || s.Default != "gemini" {
		t.Fatalf("provider = %+v, default %q", p, s.Default)
	}
	if s.LegacyBaseURL != "" || s.LegacyAPIKey != "" || s.LegacyModel != "" {
		t.Fatalf("legacy not cleared: %+v", s)
	}

	s = migrated(Settings{LegacyBaseURL: "http://example.test/v1", LegacyAPIKey: "k"})
	if s.Providers[0].Name != "api" {
		t.Fatalf("name = %q", s.Providers[0].Name)
	}
}

func TestMigrateLegacyClaude(t *testing.T) {
	s := migrated(Settings{LegacyExecutor: "claude", LegacyBaseURL: geminiURL, LegacyAPIKey: "k", LegacyModel: "m"})
	if len(s.Providers) != 2 {
		t.Fatalf("providers = %+v", s.Providers)
	}
	api, claude := s.Providers[0], s.Providers[1]
	if api.Name != "gemini" || api.APIKey != "k" || api.Model != "m" {
		t.Fatalf("api = %+v", api)
	}
	if claude.Name != "claude" || claude.Type != TypeClaude || s.Default != "claude" {
		t.Fatalf("claude = %+v, default %q", claude, s.Default)
	}
}

func TestMigrateOnlyModel(t *testing.T) {
	s := migrated(Settings{LegacyModel: "m"})
	if len(s.Providers) != 1 || s.Providers[0].Name != "api" || s.Providers[0].Model != "m" || s.Default != "api" {
		t.Fatalf("settings = %+v", s)
	}
}

func TestMigrateWritesNewFormat(t *testing.T) {
	home := isolate(t)
	old := `{"base_url":"` + geminiURL + `","api_key":"k","model":"m","executor":"claude"}`
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "config.json")
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"base_url", "api_key", "model", "executor"} {
		if _, ok := raw[k]; ok {
			t.Errorf("top-level %q still in the file: %s", k, data)
		}
	}
	if _, ok := raw["providers"]; !ok {
		t.Errorf("no providers in the file: %s", data)
	}
}

func TestEffectiveEnv(t *testing.T) {
	isolate(t)
	t.Setenv("OSAMU_EXECUTOR", "claude")
	saved := Settings{Providers: []Provider{{Name: "gemini", Type: TypeAPI, BaseURL: geminiURL}}, Default: "gemini"}
	eff := saved.Effective()
	if d, _ := eff.DefaultProvider(); !d.IsClaude() || len(eff.Providers) != 2 {
		t.Fatalf("effective = %+v", eff)
	}
	if len(saved.Providers) != 1 || saved.Default != "gemini" {
		t.Fatalf("saved was mutated: %+v", saved)
	}

	t.Setenv("OSAMU_EXECUTOR", "")
	t.Setenv("OSAMU_BASE_URL", "http://example.test/v1")
	eff = Settings{}.Effective()
	if d, ok := eff.DefaultProvider(); !ok || d.IsClaude() || d.BaseURL != "http://example.test/v1" {
		t.Fatalf("effective = %+v", eff)
	}

	t.Setenv("OSAMU_BASE_URL", "")
	t.Setenv("OSAMU_MODEL", "env-model")
	saved = Settings{Providers: []Provider{{Name: "a", Type: TypeAPI, BaseURL: "http://x/v1", Model: "old"}}, Default: "a"}
	eff = saved.Effective()
	if d, _ := eff.DefaultProvider(); d.Model != "env-model" {
		t.Fatalf("model = %q", d.Model)
	}
	if saved.Providers[0].Model != "old" {
		t.Fatalf("saved was mutated: %+v", saved)
	}
}

func TestProviderAddClaude(t *testing.T) {
	isolate(t)
	out, _, err := osamu(t, "", "provider", "add", "claude", "--type", "claude-code")
	if err != nil || !strings.Contains(out, "Added claude") || !strings.Contains(out, "default provider") {
		t.Fatalf("out = %q, %v", out, err)
	}
	if d := defaultOf(t); d.Name != "claude" || !d.IsClaude() {
		t.Fatalf("default = %+v", d)
	}
	if _, _, err := osamu(t, "", "provider", "add", "c2", "--type", "claude-code", "--base-url", "http://x/v1"); err == nil {
		t.Fatal("claude-code with --base-url should fail")
	}
}

func TestProviderAddAPI(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	out, _, err := osamu(t, "", "provider", "add", "local", "--type", "openai-compatible", "--base-url", model.URL+"/v1", "--api-key", "k")
	if err != nil || !strings.Contains(out, "offers 2 models") {
		t.Fatalf("out = %q, %v", out, err)
	}
	if d := defaultOf(t); d.Name != "local" || d.APIKey != "k" {
		t.Fatalf("default = %+v", d)
	}

	// A chave vem da entrada padrão quando falta --api-key.
	if _, _, err := osamu(t, "outra-chave\n", "provider", "add", "second", "--type", "openai-compatible", "--base-url", model.URL+"/v1"); err != nil {
		t.Fatal(err)
	}
	s, _ := LoadSettings()
	i, _ := s.find("second")
	if s.Providers[i].APIKey != "outra-chave" {
		t.Fatalf("key = %q", s.Providers[i].APIKey)
	}
	if s.Default != "local" {
		t.Fatalf("default = %q, want local (first stays)", s.Default)
	}

	// --default troca o padrão.
	if _, _, err := osamu(t, "", "provider", "add", "second", "--default"); err != nil {
		t.Fatal(err)
	}
	if defaultOf(t).Name != "second" {
		t.Fatalf("default = %q", defaultOf(t).Name)
	}
}

func TestProviderAddUpdateKeepsKey(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	if _, _, err := osamu(t, "", "provider", "add", "local", "--type", "openai-compatible", "--base-url", model.URL+"/v1", "--api-key", "segredo"); err != nil {
		t.Fatal(err)
	}
	out, _, err := osamu(t, "", "provider", "add", "local", "--type", "openai-compatible", "--base-url", model.URL+"/v1", "--model", "modelo-b")
	if err != nil || !strings.Contains(out, "Updated local") {
		t.Fatalf("out = %q, %v", out, err)
	}
	if d := defaultOf(t); d.APIKey != "segredo" || d.Model != "modelo-b" {
		t.Fatalf("provider = %+v", d)
	}
}

func TestProviderAddCheckFails(t *testing.T) {
	isolate(t)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no", http.StatusUnauthorized)
	}))
	t.Cleanup(bad.Close)
	args := []string{"provider", "add", "bad", "--type", "openai-compatible", "--base-url", bad.URL + "/v1", "--api-key", "k"}
	if _, _, err := osamu(t, "", args...); err == nil {
		t.Fatal("a failing check should be an error")
	}
	if s, _ := LoadSettings(); len(s.Providers) != 0 {
		t.Fatalf("saved despite failing: %+v", s.Providers)
	}
	if _, _, err := osamu(t, "", append(args, "--no-check")...); err != nil {
		t.Fatal(err)
	}
	if s, _ := LoadSettings(); len(s.Providers) != 1 {
		t.Fatalf("--no-check did not save: %+v", s.Providers)
	}
}

func TestProviderAddInvalid(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "provider", "add", "Bad Name", "--type", "claude-code"); err == nil {
		t.Fatal("invalid name accepted")
	}
	if _, _, err := osamu(t, "", "provider", "add", "x", "--type", "banana"); err == nil {
		t.Fatal("unknown type accepted")
	}
	if s, _ := LoadSettings(); len(s.Providers) != 0 {
		t.Fatalf("saved: %+v", s.Providers)
	}
}

func TestProviderJSONMasksKey(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	out, _, err := osamu(t, "", "provider", "add", "local", "--type", "openai-compatible", "--base-url", model.URL+"/v1", "--api-key", "chave-secreta-123", "--json")
	if err != nil || strings.Contains(out, "chave-secreta-123") {
		t.Fatalf("out = %q, %v", out, err)
	}
	if got := jsonOf[providerJSON](t, out); got.Name != "local" || !got.Default {
		t.Fatalf("got = %+v", got)
	}

	out, _, err = osamu(t, "", "provider", "list", "--json")
	if err != nil || strings.Contains(out, "chave-secreta-123") {
		t.Fatalf("out = %q, %v", out, err)
	}
	list := jsonOf[struct {
		Default   string         `json:"default"`
		Providers []providerJSON `json:"providers"`
	}](t, out)
	if list.Default != "local" || len(list.Providers) != 1 || list.Providers[0].APIKey == "" {
		t.Fatalf("list = %+v", list)
	}
}

func TestProviderRemoveAndDefault(t *testing.T) {
	isolate(t)
	for _, n := range []string{"one", "two"} {
		if _, _, err := osamu(t, "", "provider", "add", n, "--type", "claude-code"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := osamu(t, "", "provider", "remove", "nope"); err == nil || !strings.Contains(err.Error(), "one, two") {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := osamu(t, "", "provider", "remove", "one"); err != nil {
		t.Fatal(err)
	}
	if defaultOf(t).Name != "two" {
		t.Fatalf("default = %q", defaultOf(t).Name)
	}
	if _, _, err := osamu(t, "", "provider", "add", "three", "--type", "claude-code"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := osamu(t, "", "provider", "default", "three"); err != nil {
		t.Fatal(err)
	}
	if defaultOf(t).Name != "three" {
		t.Fatalf("default = %q", defaultOf(t).Name)
	}
	if _, _, err := osamu(t, "", "provider", "default", "nope"); err == nil {
		t.Fatal("unknown default accepted")
	}
}

func TestProviderModels(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	osamu(t, "", "provider", "add", "claude", "--type", "claude-code")
	if _, _, err := osamu(t, "", "provider", "add", "local", "--type", "openai-compatible", "--base-url", model.URL+"/v1", "--api-key", "k"); err != nil {
		t.Fatal(err)
	}
	out, _, err := osamu(t, "", "provider", "models", "claude")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"sonnet", "opus", "haiku"} {
		if !strings.Contains(out, m) {
			t.Errorf("claude models lack %s: %q", m, out)
		}
	}
	out, _, err = osamu(t, "", "provider", "models", "local")
	if err != nil || !strings.Contains(out, "modelo-a") || !strings.Contains(out, "modelo-b") {
		t.Fatalf("out = %q, %v", out, err)
	}
}

func TestRunnerUsesDefaultProvider(t *testing.T) {
	isolate(t)
	t.Setenv("OSAMU_EXECUTOR", "")
	model := fakeModel(t)
	s := Settings{Providers: []Provider{
		{Name: "api", Type: TypeAPI, BaseURL: model.URL + "/v1", APIKey: "k", Model: "modelo-b"},
		{Name: "claude", Type: TypeClaude},
	}, Default: "claude"}
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	_, m, err := (&agentFlags{}).executor()
	if err != nil || m != "sonnet" {
		t.Fatalf("model = %q, %v", m, err)
	}
	lister, err := announcer(&agentFlags{})
	if err != nil {
		t.Fatal(err)
	}
	if got := lister(context.Background()); got.Executor != "claude" || !equalStrings(got.Names, []string{"sonnet", "opus", "haiku"}) {
		t.Fatalf("models = %+v", got)
	}

	s.Default = "api"
	if err := SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	_, m, err = (&agentFlags{}).executor()
	if err != nil || m != "modelo-b" {
		t.Fatalf("model = %q, %v", m, err)
	}
	lister, _ = announcer(&agentFlags{})
	if got := lister(context.Background()); got.Executor != "runtime" || !equalStrings(got.Names, []string{"modelo-a", "modelo-b"}) {
		t.Fatalf("models = %+v", got)
	}
}

func TestConfigSetBaseURLOnClaudeDefault(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "provider", "add", "claude", "--type", "claude-code"); err != nil {
		t.Fatal(err)
	}
	_, _, err := osamu(t, "", "config", "set", "base-url", "http://x/v1")
	if err == nil || !strings.Contains(err.Error(), "osamu provider add") {
		t.Fatalf("err = %v", err)
	}
}

// announcer é o que o runner anuncia ao server, para os testes olharem sem subir um runner.
func announcer(f *agentFlags) (func(context.Context) protocol.Models, error) {
	reg, err := f.registry()
	if err != nil {
		return nil, err
	}
	return reg.Announce, nil
}
