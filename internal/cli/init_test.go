package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/eduahcb/osamu/internal/cli/tui"
)

var ansiCodes = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

func plainText(s string) string { return ansiCodes.ReplaceAllString(s, "") }

// quietBrowser troca o navegador por um registro, para os testes não abrirem nada.
func quietBrowser(t *testing.T) *[]string {
	t.Helper()
	var opened []string
	old := openBrowser
	openBrowser = func(link string) error { opened = append(opened, link); return nil }
	t.Cleanup(func() { openBrowser = old })
	return &opened
}

func initStreams() (streams, *bytes.Buffer) {
	var out bytes.Buffer
	return streams{in: strings.NewReader(""), out: &out, err: &out}, &out
}

func TestInitWithFlagsAsksNothing(t *testing.T) {
	home := isolate(t)
	srv := newFakeServer(t)
	model := fakeModel(t)

	out, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey,
		"--base-url", model.URL+"/v1", "--api-key", "k", "--model", "modelo-a", "--no-runner", "--json")
	if err != nil {
		t.Fatal(err)
	}
	res := jsonOf[initResult](t, out)
	if res.Server != srv.URL || res.User.Email != "ana@example.com" || res.Executor != "runtime" || res.Model != "modelo-a" || res.Runner != "skipped" {
		t.Fatalf("result = %+v", res)
	}
	creds, err := LoadCredentials()
	if err != nil || creds.Key != goodKey {
		t.Fatalf("credentials = %+v, %v", creds, err)
	}
	saved, _ := LoadSettings()
	if d := defaultOf(t); d.BaseURL != model.URL+"/v1" || d.APIKey != "k" || d.Model != "modelo-a" || d.Type != TypeAPI || len(saved.Providers) != 1 {
		t.Fatalf("settings = %+v", saved)
	}
	if info, err := os.Stat(home + "/config.json"); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %v, %v", info, err)
	}

	// Sem --model também vale: cada coluna do board escolhe o seu, e o runner fica sem padrão.
	out, _, err = osamu(t, "", "init", "--yes", "--no-runner", "--model", "", "--executor", "runtime", "--base-url", model.URL+"/v1", "--json")
	if err != nil || jsonOf[initResult](t, out).Model != "modelo-a" {
		t.Fatalf("a provider without --model keeps the saved default: %q, %v", out, err)
	}

	// Rodar de novo sem flags mantém tudo, sem perguntar.
	out, _, err = osamu(t, "", "init", "--yes", "--no-runner")
	if err != nil || !strings.Contains(plainText(out), "Signed in as Ana") || !strings.Contains(out, "default model modelo-a") {
		t.Fatalf("second init = %q, %v", out, err)
	}
	if saved2, _ := LoadSettings(); !reflect.DeepEqual(saved2, saved) {
		t.Fatalf("the settings changed on a plain rerun: %+v", saved2)
	}
}

func TestInitWithClaudeAsTheExecutor(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	out, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--executor", "claude", "--no-runner", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if res := jsonOf[initResult](t, out); res.Executor != "claude" || res.BaseURL != "" {
		t.Fatalf("result = %+v", res)
	}
	if d := defaultOf(t); !d.IsClaude() {
		t.Fatalf("default provider = %+v", d)
	}
}

func TestInitWithoutATerminalNeedsTheFlags(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)

	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--no-runner"); err == nil || !strings.Contains(err.Error(), "--key") {
		t.Fatalf("without a key: %v", err)
	}
	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", "osu_wrong", "--no-runner"); err == nil || !strings.Contains(err.Error(), "rejected this API key") {
		t.Fatalf("with a wrong key: %v", err)
	}
	if _, err := LoadCredentials(); err == nil {
		t.Fatal("a rejected key was saved")
	}
	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--no-runner"); err == nil || !strings.Contains(err.Error(), "no provider configured") {
		t.Fatalf("without a model: %v", err)
	}
	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--no-runner", "--model", "m"); err == nil || !strings.Contains(err.Error(), "--base-url") {
		t.Fatalf("a model without a provider: %v", err)
	}
	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--no-runner", "--executor", "gpt"); err == nil || !strings.Contains(err.Error(), "unknown executor") {
		t.Fatalf("a bad executor: %v", err)
	}
}

func TestInitFirstRunAsksEveryStep(t *testing.T) {
	home := isolate(t)
	srv := newFakeServer(t)
	model := fakeModel(t)
	opened := quietBrowser(t)
	asOsamu(t, 10*time.Second)
	s, out := initStreams()

	script := &tui.Script{Answers: []string{
		srv.URL, goodKey, // login
		"runtime", "custom", model.URL + "/v1", "model-key", "", "n", // provedores: o modelo não é perguntado
	}}
	res, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	var questions []string
	for _, q := range script.Asked {
		if !strings.HasPrefix(q, "run: ") { // as esperas também ficam no registro
			questions = append(questions, q)
		}
	}
	want := []string{"Server address", "API key", "Who runs the agents?", "Which provider serves your model?", "API address", "API key of", "Name of this provider", "Add another provider?"}
	if len(questions) != len(want) {
		t.Fatalf("questions = %v", questions)
	}
	for i, label := range want {
		if !strings.HasPrefix(questions[i], label) {
			t.Fatalf("question %d = %q, want %q", i, questions[i], label)
		}
	}
	if res.Runner != "connected" || res.PID == 0 || res.Model != "" || res.User.Name != "Ana" {
		t.Fatalf("result = %+v", res)
	}
	saved, _ := LoadSettings()
	if d := defaultOf(t); d.Name != "api" || d.Type != TypeAPI || d.Model != "" || d.APIKey != "model-key" || d.BaseURL != model.URL+"/v1" {
		t.Fatalf("settings = %+v", saved)
	}
	if pid, ok := runningPID(home); !ok || pid != res.PID {
		t.Fatalf("runner pid = %d %v", pid, ok)
	}
	text := plainText(out.String())
	for _, want := range []string{"Step 1 of 4 · Sign in", "Step 2 of 4 · Providers", "The provider offers 2 models", "pick its agent and the model it uses", "Step 3 of 4 · Runner", "Step 4 of 4 · Assistants", "All set", "osamu project add", "Signed in as Ana"} {
		if !strings.Contains(text, want) {
			t.Errorf("the output is missing %q:\n%s", want, text)
		}
	}
	// O server falso não diz onde fica a tela: não há link para abrir, só a instrução.
	if len(*opened) != 0 || !strings.Contains(text, "Settings → API keys") {
		t.Fatalf("browser %v; output:\n%s", *opened, text)
	}
}

func TestInitRerunKeepsWhatWorksAndReloadsTheRunnerWhenTheProviderChangesAndRestartsItWhenTheLoginDoes(t *testing.T) {
	isolate(t)
	srv := loggedIn(t)
	model := fakeModel(t)
	quietBrowser(t)
	asOsamu(t, 10*time.Second)
	// O formato antigo, de um provedor só: vira a lista ao ler.
	if err := SaveSettings(Settings{LegacyBaseURL: model.URL + "/v1", LegacyAPIKey: "k", LegacyModel: "modelo-a", LegacyExecutor: "runtime"}); err != nil {
		t.Fatal(err)
	}

	// Primeira vez: tudo pronto, só liga o runner.
	s, _ := initStreams()
	first, err := runInit(context.Background(), s, &tui.Script{Answers: []string{"keep", "keep"}}, initOptions{interactive: true}, false)
	if err != nil || first.Runner != "connected" {
		t.Fatalf("first = %+v, %v", first, err)
	}

	// De novo, sem mudar nada: o runner fica como está.
	s, _ = initStreams()
	again, err := runInit(context.Background(), s, &tui.Script{Answers: []string{"keep", "keep"}}, initOptions{interactive: true}, false)
	if err != nil || again.Runner != "already-running" || again.PID != first.PID {
		t.Fatalf("again = %+v, %v", again, err)
	}

	// Acrescentando um provedor e fazendo dele o padrão: o runner recarrega, sem reiniciar (mesmo processo).
	s, out := initStreams()
	script := &tui.Script{Answers: []string{"keep", "add", "runtime", "custom", model.URL + "/v1", "chave-nova", "", "n", "api-2"}}
	changed, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil {
		t.Fatalf("change: %v\n%s", err, out)
	}
	if changed.Runner != "reloaded" || changed.PID != first.PID || changed.Default != "api-2" || len(changed.Providers) != 2 {
		t.Fatalf("changed = %+v (first pid %d)", changed, first.PID)
	}
	for _, q := range []string{"Which provider do columns without a model use?"} {
		if !contains(script.Asked, q) {
			t.Fatalf("asked = %v", script.Asked)
		}
	}
	if contains(script.Asked, "The login changed. Restart the runner to use it?") {
		t.Fatalf("a provider change must not ask to restart: %v", script.Asked)
	}
	// O runner de verdade recebeu o SIGHUP e continua de pé.
	waitLog(t, "runner: reloaded 2 providers")
	saved, _ := LoadSettings()
	if saved.Providers[0].Model != "modelo-a" || saved.Providers[0].APIKey != "k" || saved.Providers[1].APIKey != "chave-nova" {
		t.Fatalf("settings = %+v (the first provider keeps its key and model)", saved)
	}
	_ = srv

	// Entrar de novo (outra sessão) pergunta se reinicia; recusar deixa o runner antigo e avisa.
	s, out = initStreams()
	script = &tui.Script{Answers: []string{"again", srv.URL, goodKey, "keep", "n"}}
	kept, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil || kept.Runner != "already-running" || kept.PID != changed.PID || !strings.Contains(plainText(out.String()), "keeps the old settings") {
		t.Fatalf("kept = %+v, %v\n%s\n%v", kept, err, out, script.Asked)
	}

	// Aceitar reinicia, com outro processo.
	s, out = initStreams()
	script = &tui.Script{Answers: []string{"again", srv.URL, goodKey, "keep", "y"}}
	restarted, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil || restarted.Runner != "restarted" || restarted.PID == changed.PID {
		t.Fatalf("restarted = %+v, %v\n%s\n%v", restarted, err, out, script.Asked)
	}
}

// waitLog espera o log do runner em segundo plano ter a linha.
func waitLog(t *testing.T, line string) {
	t.Helper()
	home, _ := Home()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if data, _ := os.ReadFile(logPath(home)); strings.Contains(string(data), line) {
			return
		}
	}
	data, _ := os.ReadFile(logPath(home))
	t.Fatalf("the runner log never had %q:\n%s", line, data)
}

func contains(list []string, item string) bool {
	for _, x := range list {
		if x == item {
			return true
		}
	}
	return false
}

func TestInitWhenTheSavedKeyStoppedWorking(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	quietBrowser(t)
	if err := SaveCredentials(Credentials{Server: srv.URL, Key: "osu_revogada"}); err != nil {
		t.Fatal(err)
	}
	s, out := initStreams()
	// A chave guardada não vale mais: pergunta o server e a chave. A primeira digitada está errada, a segunda serve.
	script := &tui.Script{Answers: []string{srv.URL, "osu_errada", goodKey, "claude", "", "n"}}
	res, err := runInit(context.Background(), s, script, initOptions{interactive: true, noRunner: true}, false)
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	text := plainText(out.String())
	if !strings.Contains(text, "The saved key no longer works") || !strings.Contains(text, "rejected this API key") || res.User.Name != "Ana" {
		t.Fatalf("output:\n%s", text)
	}
	if creds, _ := LoadCredentials(); creds.Key != goodKey {
		t.Fatalf("saved key = %q", creds.Key)
	}
}

func TestInitProviderStepRecoversFromAProviderThatCannotBeChecked(t *testing.T) {
	isolate(t)
	loggedIn(t)
	good := fakeModel(t)
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusUnauthorized)
	}))
	defer broken.Close()

	// "Save anyway": o provedor pode só estar fora do ar agora, e a configuração fica salva.
	s, out := initStreams()
	script := &tui.Script{Answers: []string{"keep", "runtime", "custom", broken.URL + "/v1", "bad-key", "save", "", "n"}}
	res, err := runInit(context.Background(), s, script, initOptions{interactive: true, noRunner: true}, false)
	if err != nil || res.BaseURL != broken.URL+"/v1" || res.Model != "" {
		t.Fatalf("res = %+v, %v\n%s", res, err, out)
	}
	if !strings.Contains(strings.Join(script.Asked, "\n"), "Could not check the provider") || !strings.Contains(plainText(out.String()), "Not checked") {
		t.Fatalf("asked = %v\n%s", script.Asked, out)
	}
	if d := defaultOf(t); d.BaseURL != broken.URL+"/v1" || d.APIKey != "bad-key" {
		t.Fatalf("settings = %+v", d)
	}

	// Trocar o provedor: pergunta tudo de novo e confere o novo; o que não passou não fica salvo.
	s, out = initStreams()
	script = &tui.Script{Answers: []string{"keep", "add", "runtime", "custom", broken.URL + "/v1", "bad-key", "provider", "custom", good.URL + "/v1", "k", "", "n", "api-2"}}
	res, err = runInit(context.Background(), s, script, initOptions{interactive: true, noRunner: true}, false)
	if err != nil || res.BaseURL != good.URL+"/v1" {
		t.Fatalf("res = %+v, %v\n%s", res, err, out)
	}
	if !strings.Contains(plainText(out.String()), "The provider offers 2 models") {
		t.Fatalf("output:\n%s", out)
	}
}

func TestInitCancelledKeepsWhatWasSaved(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	quietBrowser(t)
	s, _ := initStreams()
	// Entra, e desiste na escolha do executor.
	script := &tui.Script{Answers: []string{srv.URL, goodKey, tui.Cancel}}
	_, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if !errors.Is(err, tui.ErrCancelled) {
		t.Fatalf("err = %v", err)
	}
	if creds, err := LoadCredentials(); err != nil || creds.Key != goodKey {
		t.Fatalf("the login must stay: %+v, %v", creds, err)
	}
	if saved, _ := LoadSettings(); len(saved.Providers) != 0 || saved.Default != "" {
		t.Fatalf("nothing of the model step must be saved: %+v", saved)
	}
	// O comando trata o cancelamento como saída tranquila.
	var errOut bytes.Buffer
	if err := cancelled(streams{err: &errOut}, err); err != nil || !strings.Contains(errOut.String(), "Cancelled") {
		t.Fatalf("cancelled = %v, %q", err, errOut.String())
	}
}

func TestInitShowsTheKeysPageWhenTheServerKnowsTheWebApp(t *testing.T) {
	isolate(t)
	web := newFakeServer(t)
	web.listing = `{"files":[],"checksums":false,"web_url":"http://web.example"}`
	opened := quietBrowser(t)
	s, out := initStreams()
	script := &tui.Script{Answers: []string{web.URL, goodKey, "claude", "", "n"}}
	if _, err := runInit(context.Background(), s, script, initOptions{interactive: true, noRunner: true}, false); err != nil {
		t.Fatal(err)
	}
	if len(*opened) != 1 || (*opened)[0] != "http://web.example/settings/api-keys" {
		t.Fatalf("opened = %v", *opened)
	}
	if !strings.Contains(plainText(out.String()), "http://web.example/settings/api-keys") {
		t.Fatalf("the link is not on screen:\n%s", out)
	}
}

func TestConfigListModels(t *testing.T) {
	isolate(t)
	model := fakeModel(t)

	if _, _, err := osamu(t, "", "config", "list", "--models"); err == nil || !strings.Contains(err.Error(), "no provider configured") {
		t.Fatalf("without a provider: %v", err)
	}
	t.Setenv("OSAMU_BASE_URL", model.URL+"/v1")
	t.Setenv("OSAMU_API_KEY", "k")
	t.Setenv("OSAMU_MODEL", "modelo-a")

	out, _, err := osamu(t, "", "config", "list", "--models")
	if err != nil || out != "modelo-a\nmodelo-b\n" {
		t.Fatalf("list --models = %q, %v", out, err)
	}
	out, _, err = osamu(t, "", "config", "list", "--models", "--json")
	body := jsonOf[struct {
		Models  []string
		Default string
	}](t, out)
	if err != nil || len(body.Models) != 2 || body.Default != "modelo-a" {
		t.Fatalf("list --models --json = %q, %v", out, err)
	}
	// Sem a flag, é a lista dos provedores salvos (o ambiente só vale ao usar).
	if out, _, _ := osamu(t, "", "config", "list"); !strings.Contains(out, "No providers yet") {
		t.Fatalf("list = %q", out)
	}
}

// O comando `models` saiu: o modelo é escolhido na coluna do board.
func TestModelsCommandIsGone(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "models"); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("models: %v", err)
	}
}

func TestConfigExecutor(t *testing.T) {
	isolate(t)
	if _, _, err := osamu(t, "", "config", "set", "executor", "gpt"); err == nil || !strings.Contains(err.Error(), "unknown executor") {
		t.Fatalf("a bad executor: %v", err)
	}
	if out, _, err := osamu(t, "", "config", "set", "executor", "claude"); err != nil || !strings.Contains(out, "Saved executor") {
		t.Fatalf("set = %q, %v", out, err)
	}
	if out, _, _ := osamu(t, "", "config", "get", "executor"); strings.TrimSpace(out) != "claude" {
		t.Fatalf("get = %q", out)
	}
	if out, _, _ := osamu(t, "", "config", "list"); !strings.Contains(out, "claude-code") {
		t.Fatalf("list = %q", out)
	}
	t.Setenv("OSAMU_EXECUTOR", "runtime")
	if got, _ := (Settings{Providers: []Provider{{Name: "claude", Type: TypeClaude}}}).Effective().DefaultProvider(); got.IsClaude() {
		t.Fatalf("the environment must win, got %+v", got)
	}
}

func TestExecutorSettingFeedsTheRunnerFlag(t *testing.T) {
	isolate(t)
	if err := SaveSettings(Settings{LegacyExecutor: "claude"}); err != nil {
		t.Fatal(err)
	}
	ex, model, err := (&agentFlags{}).executor()
	if err != nil || model != "sonnet" || ex == nil {
		t.Fatalf("executor = %v, model %q, err %v", ex, model, err)
	}
	// A flag vale mais que o arquivo.
	if _, model, _ := (&agentFlags{engine: "runtime", model: "m"}).executor(); model != "m" {
		t.Fatalf("model = %q", model)
	}
}

// Tudo que a CLI mostra está em inglês: nenhum texto de ajuda pode ter português.
func TestHelpIsInEnglish(t *testing.T) {
	portuguese := regexp.MustCompile(`(?i)[ãõçáéíóúâêô]|\b(para|uma|não|você|pasta|chave|saída|sem|mostra|lista os|cria)\b`)
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		texts := []string{c.Use, c.Short, c.Long}
		c.Flags().VisitAll(func(f *pflag.Flag) { texts = append(texts, f.Usage) })
		for _, text := range texts {
			if m := portuguese.FindString(text); m != "" {
				t.Errorf("%q has Portuguese (%q): %q", c.CommandPath(), m, text)
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(NewRoot(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}))
}

// O runner anuncia ao server os modelos do provedor configurado, ou o motivo de não conseguir.
func TestRunnerModelLister(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	ctx := context.Background()

	// Sem provedor configurado: o motivo vai no anúncio, e o runner continua conectado.
	list, err := announcer(&agentFlags{})
	if err != nil {
		t.Fatal(err)
	}
	if got := list(ctx); got.Executor != "runtime" || len(got.Names) != 0 || !strings.Contains(got.Error, "osamu init") {
		t.Errorf("without a provider = %+v", got)
	}

	if err := SaveSettings(Settings{LegacyBaseURL: model.URL + "/v1", LegacyAPIKey: "k"}); err != nil {
		t.Fatal(err)
	}
	list, _ = announcer(&agentFlags{})
	if got := list(ctx); got.Error != "" || strings.Join(got.Names, ",") != "modelo-a,modelo-b" {
		t.Errorf("with a provider = %+v", got)
	}

	// Provedor recusando a chave: o erro do provedor aparece.
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusUnauthorized)
	}))
	defer broken.Close()
	if err := SaveSettings(Settings{Providers: []Provider{{Name: "api", Type: TypeAPI, BaseURL: broken.URL + "/v1", APIKey: "k"}}}); err != nil {
		t.Fatal(err)
	}
	list, _ = announcer(&agentFlags{})
	if got := list(ctx); got.Error == "" || len(got.Names) != 0 {
		t.Errorf("with a broken provider = %+v", got)
	}

	// No executor claude a lista é fixa, e o provedor configurado não conta.
	list, _ = announcer(&agentFlags{engine: "claude"})
	got := list(ctx)
	if got.Executor != "claude" || strings.Join(got.Names, ",") != "sonnet,opus,haiku" || got.Error != "" {
		t.Errorf("claude = %+v", got)
	}
	got.Names[0] = "mexido" // quem recebe a lista não estraga a do runner
	if again := list(ctx); again.Names[0] != "sonnet" {
		t.Errorf("the fixed list was changed by a caller: %v", again.Names)
	}

	// Pelo executor salvo na configuração, sem a flag, dá no mesmo: foi assim que o runner subiu.
	if err := SaveSettings(Settings{LegacyExecutor: "claude", LegacyBaseURL: model.URL + "/v1", LegacyAPIKey: "k"}); err != nil {
		t.Fatal(err)
	}
	list, _ = announcer(&agentFlags{})
	if got := list(ctx); got.Executor != "claude" || strings.Join(got.Names, ",") != "sonnet,opus,haiku" {
		t.Errorf("claude from the settings = %+v", got)
	}
}

// fakeClaude simula o `claude` com o osamu já registrado ou não, e guarda o que foi pedido.
func fakeClaude(t *testing.T, registered bool, addErr error) *[][]string {
	t.Helper()
	var calls [][]string
	claudeInstalled = func() bool { return true }
	claudeMCP = func(_ context.Context, args ...string) error {
		calls = append(calls, args)
		switch args[0] {
		case "get":
			if registered {
				return nil
			}
			return errors.New("no such server")
		case "add":
			return addErr
		}
		return errors.New("unexpected")
	}
	oldPath := osamuPath
	osamuPath = func() string { return "osamu" }
	t.Cleanup(func() { osamuPath = oldPath })
	return &calls
}

func TestInitConnectsClaudeCodeWhenYouAgree(t *testing.T) {
	isolate(t)
	calls := fakeClaude(t, false, nil)
	var out bytes.Buffer
	script := &tui.Script{Answers: []string{"y"}}
	got := mcpStep(context.Background(), script, reporter{out: &out}, initOptions{interactive: true})
	if got != "connected" {
		t.Fatalf("mcp = %q\n%s", got, out.String())
	}
	if want := []string{"add", "--scope", "user", "osamu", "--", "osamu", "mcp"}; !equalStrings((*calls)[1], want) {
		t.Errorf("claude was asked %q, want %q", (*calls)[1], want)
	}
	if !contains(script.Asked, "Connect Claude Code to your boards over MCP? It adds the osamu server for all your projects.") {
		t.Errorf("asked = %v", script.Asked)
	}
}

func TestInitLeavesClaudeCodeAloneWhenYouRefuse(t *testing.T) {
	isolate(t)
	calls := fakeClaude(t, false, nil)
	var out bytes.Buffer
	got := mcpStep(context.Background(), &tui.Script{Answers: []string{"n"}}, reporter{out: &out}, initOptions{interactive: true})
	if got != "skipped" || len(*calls) != 1 || !strings.Contains(plainText(out.String()), "claude mcp add --scope user osamu -- osamu mcp") {
		t.Fatalf("mcp = %q, calls %v\n%s", got, *calls, out.String())
	}
}

func TestInitDoesNotAskWhenClaudeCodeAlreadyHasTheServer(t *testing.T) {
	isolate(t)
	fakeClaude(t, true, nil)
	script := &tui.Script{}
	if got := mcpStep(context.Background(), script, reporter{out: io.Discard}, initOptions{interactive: true}); got != "already-connected" || len(script.Asked) != 0 {
		t.Fatalf("mcp = %q, asked %v", got, script.Asked)
	}
}

func TestInitNeverTouchesClaudeCodeWithoutAnAnswer(t *testing.T) {
	isolate(t)
	calls := fakeClaude(t, false, nil)
	var out bytes.Buffer
	// --yes, --json e sem terminal: só diz o comando.
	if got := mcpStep(context.Background(), tui.Never{}, reporter{out: &out}, initOptions{}); got != "skipped" || len(*calls) != 1 {
		t.Fatalf("mcp = %q, calls %v", got, *calls)
	}
	if !strings.Contains(plainText(out.String()), "claude mcp add --scope user osamu -- osamu mcp") {
		t.Errorf("the command is not shown:\n%s", out.String())
	}
	// --no-mcp nem pergunta nem olha o claude.
	*calls = nil
	if got := mcpStep(context.Background(), &tui.Script{}, reporter{out: io.Discard}, initOptions{interactive: true, noMCP: true}); got != "skipped" || len(*calls) != 0 {
		t.Fatalf("--no-mcp: mcp = %q, calls %v", got, *calls)
	}
}

func TestInitExplainsWhenThereIsNoClaudeCodeOrItFails(t *testing.T) {
	isolate(t) // sem claude
	var out bytes.Buffer
	if got := mcpStep(context.Background(), &tui.Script{}, reporter{out: &out}, initOptions{interactive: true}); got != "manual" || !strings.Contains(plainText(out.String()), "Settings → MCP") {
		t.Fatalf("without claude: mcp = %q\n%s", got, out.String())
	}

	fakeClaude(t, false, errors.New("boom"))
	out.Reset()
	if got := mcpStep(context.Background(), &tui.Script{Answers: []string{"y"}}, reporter{out: &out}, initOptions{interactive: true}); got != "manual" || !strings.Contains(plainText(out.String()), "Run it by hand") {
		t.Fatalf("failing add: mcp = %q\n%s", got, out.String())
	}
}

func TestInitReportsTheMCPStepInTheResult(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	out, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--executor", "claude", "--no-runner", "--no-mcp", "--json")
	if err != nil || jsonOf[initResult](t, out).MCP != "skipped" {
		t.Fatalf("out = %q, %v", out, err)
	}
}

func equalStrings(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") }

// defaultOf é o provedor padrão salvo.
func defaultOf(t *testing.T) Provider {
	t.Helper()
	s, err := LoadSettings()
	if err != nil {
		t.Fatal(err)
	}
	d, _ := s.DefaultProvider()
	return d
}
