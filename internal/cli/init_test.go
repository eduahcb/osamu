package cli

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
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
	if saved.BaseURL != model.URL+"/v1" || saved.APIKey != "k" || saved.Model != "modelo-a" || saved.Executor != "runtime" {
		t.Fatalf("settings = %+v", saved)
	}
	if info, err := os.Stat(home + "/config.json"); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %v, %v", info, err)
	}

	// Rodar de novo sem flags mantém tudo, sem perguntar.
	out, _, err = osamu(t, "", "init", "--yes", "--no-runner")
	if err != nil || !strings.Contains(plainText(out), "Signed in as Ana") || !strings.Contains(out, "modelo-a via") {
		t.Fatalf("second init = %q, %v", out, err)
	}
	if saved2, _ := LoadSettings(); saved2 != saved {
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
	if saved, _ := LoadSettings(); saved.Executor != "claude" {
		t.Fatalf("settings = %+v", saved)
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
	if _, _, err := osamu(t, "", "init", "--server", srv.URL, "--key", goodKey, "--no-runner"); err == nil || !strings.Contains(err.Error(), "no model configured") {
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
		"runtime", "custom", model.URL + "/v1", "model-key", "modelo-b", // model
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
	want := []string{"Server address", "API key", "Who runs the agents?", "Which provider serves your model?", "API address", "API key of", "Which model"}
	if len(questions) != len(want) {
		t.Fatalf("questions = %v", questions)
	}
	for i, label := range want {
		if !strings.HasPrefix(questions[i], label) {
			t.Fatalf("question %d = %q, want %q", i, questions[i], label)
		}
	}
	if res.Runner != "connected" || res.PID == 0 || res.Model != "modelo-b" || res.User.Name != "Ana" {
		t.Fatalf("result = %+v", res)
	}
	saved, _ := LoadSettings()
	if saved.Executor != "runtime" || saved.Model != "modelo-b" || saved.APIKey != "model-key" || saved.BaseURL != model.URL+"/v1" {
		t.Fatalf("settings = %+v", saved)
	}
	if pid, ok := runningPID(home); !ok || pid != res.PID {
		t.Fatalf("runner pid = %d %v", pid, ok)
	}
	text := plainText(out.String())
	for _, want := range []string{"Step 1 of 3 · Sign in", "Step 2 of 3 · Model", "Step 3 of 3 · Runner", "All set", "osamu project add", "Signed in as Ana"} {
		if !strings.Contains(text, want) {
			t.Errorf("the output is missing %q:\n%s", want, text)
		}
	}
	// O server falso não diz onde fica a tela: não há link para abrir, só a instrução.
	if len(*opened) != 0 || !strings.Contains(text, "Settings → API keys") {
		t.Fatalf("browser %v; output:\n%s", *opened, text)
	}
}

func TestInitRerunKeepsWhatWorksAndRestartsTheRunnerWhenTheModelChanges(t *testing.T) {
	isolate(t)
	srv := loggedIn(t)
	model := fakeModel(t)
	quietBrowser(t)
	asOsamu(t, 10*time.Second)
	if err := SaveSettings(Settings{BaseURL: model.URL + "/v1", APIKey: "k", Model: "modelo-a", Executor: "runtime"}); err != nil {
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

	// Trocando o modelo: pergunta se reinicia, e reinicia com outro processo.
	s, out := initStreams()
	script := &tui.Script{Answers: []string{"keep", "change", "runtime", "custom", model.URL + "/v1", "", "modelo-b", "y"}}
	changed, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil {
		t.Fatalf("change: %v\n%s", err, out)
	}
	if changed.Runner != "restarted" || changed.PID == first.PID || changed.Model != "modelo-b" {
		t.Fatalf("changed = %+v (first pid %d)", changed, first.PID)
	}
	if !contains(script.Asked, "The settings changed. Restart the runner to use them?") {
		t.Fatalf("asked = %v", script.Asked)
	}
	if saved, _ := LoadSettings(); saved.Model != "modelo-b" || saved.APIKey != "k" {
		t.Fatalf("settings = %+v (an empty answer keeps the key of the same address)", saved)
	}
	_ = srv

	// Recusar o reinício deixa o runner antigo e avisa.
	s, out = initStreams()
	script = &tui.Script{Answers: []string{"keep", "change", "claude", "n"}}
	kept, err := runInit(context.Background(), s, script, initOptions{interactive: true}, false)
	if err != nil || kept.Runner != "already-running" || kept.PID != changed.PID || !strings.Contains(plainText(out.String()), "keeps the old settings") {
		t.Fatalf("kept = %+v, %v\n%s", kept, err, out)
	}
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
	script := &tui.Script{Answers: []string{srv.URL, "osu_errada", goodKey, "claude"}}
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

func TestInitModelStepRecoversFromAProviderThatCannotListModels(t *testing.T) {
	isolate(t)
	srv := loggedIn(t)
	_ = srv
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusUnauthorized)
	}))
	defer broken.Close()
	s, out := initStreams()

	// Falha ao listar: oferece digitar o nome, e o nome digitado é o que vale.
	script := &tui.Script{Answers: []string{"keep", "runtime", "custom", broken.URL + "/v1", "bad-key", "manual", "my-own-model"}}
	res, err := runInit(context.Background(), s, script, initOptions{interactive: true, noRunner: true}, false)
	if err != nil || res.Model != "my-own-model" {
		t.Fatalf("res = %+v, %v\n%s", res, err, out)
	}
	if !strings.Contains(strings.Join(script.Asked, "\n"), "Could not list the models") {
		t.Fatalf("asked = %v", script.Asked)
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
	if saved, _ := LoadSettings(); saved != (Settings{}) {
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
	script := &tui.Script{Answers: []string{web.URL, goodKey, "claude"}}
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

func TestModelsPickerSavesTheChoice(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	s, out := initStreams()

	// Sem provedor: começa por ele e termina escolhendo o modelo.
	script := &tui.Script{Answers: []string{"custom", model.URL + "/v1", "k", "modelo-b"}}
	if err := pickModel(context.Background(), s, script, Settings{}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	saved, _ := LoadSettings()
	if saved.Model != "modelo-b" || saved.BaseURL != model.URL+"/v1" || saved.Executor != "runtime" {
		t.Fatalf("settings = %+v", saved)
	}
	if !strings.Contains(out.String(), "Saved: the agents will use modelo-b") {
		t.Fatalf("output = %q", out)
	}

	// Com provedor configurado, só escolhe o modelo, com o atual já marcado.
	script = &tui.Script{Answers: []string{""}}
	if err := pickModel(context.Background(), s, script, saved); err != nil {
		t.Fatal(err)
	}
	if again, _ := LoadSettings(); again.Model != "modelo-b" || len(script.Asked) != 2 {
		t.Fatalf("settings = %+v, asked = %v", again, script.Asked)
	}

	// Desistir não muda nada.
	if err := pickModel(context.Background(), s, &tui.Script{Answers: []string{tui.Cancel}}, saved); err != nil {
		t.Fatalf("cancel = %v", err)
	}
}

func TestModelsOutsideATerminalStillLists(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	t.Setenv("OSAMU_BASE_URL", model.URL+"/v1")
	t.Setenv("OSAMU_API_KEY", "k")
	t.Setenv("OSAMU_MODEL", "modelo-a")

	out, _, err := osamu(t, "", "models")
	if err != nil || out != "modelo-a\nmodelo-b\n" {
		t.Fatalf("models = %q, %v", out, err)
	}
	out, _, err = osamu(t, "", "models", "--json")
	body := jsonOf[struct {
		Models  []string
		Current string
	}](t, out)
	if err != nil || len(body.Models) != 2 || body.Current != "modelo-a" {
		t.Fatalf("models --json = %q, %v", out, err)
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
	if out, _, _ := osamu(t, "", "config", "list"); !strings.Contains(out, "executor = claude") {
		t.Fatalf("list = %q", out)
	}
	t.Setenv("OSAMU_EXECUTOR", "runtime")
	if got := (Settings{Executor: "claude"}).Effective().Executor; got != "runtime" {
		t.Fatalf("the environment must win, got %q", got)
	}
}

func TestExecutorSettingFeedsTheRunnerFlag(t *testing.T) {
	isolate(t)
	if err := SaveSettings(Settings{Executor: "claude"}); err != nil {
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
	list, err := (&agentFlags{}).modelLister()
	if err != nil {
		t.Fatal(err)
	}
	if got := list(ctx); got.Executor != "runtime" || len(got.Names) != 0 || !strings.Contains(got.Error, "osamu init") {
		t.Errorf("without a provider = %+v", got)
	}

	if err := SaveSettings(Settings{BaseURL: model.URL + "/v1", APIKey: "k"}); err != nil {
		t.Fatal(err)
	}
	list, _ = (&agentFlags{}).modelLister()
	if got := list(ctx); got.Error != "" || strings.Join(got.Names, ",") != "modelo-a,modelo-b" {
		t.Errorf("with a provider = %+v", got)
	}

	// Provedor recusando a chave: o erro do provedor aparece.
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"invalid key"}`, http.StatusUnauthorized)
	}))
	defer broken.Close()
	if err := SaveSettings(Settings{BaseURL: broken.URL + "/v1", APIKey: "k"}); err != nil {
		t.Fatal(err)
	}
	list, _ = (&agentFlags{}).modelLister()
	if got := list(ctx); got.Error == "" || len(got.Names) != 0 {
		t.Errorf("with a broken provider = %+v", got)
	}

	// No executor claude não há lista, só quem executa.
	list, _ = (&agentFlags{engine: "claude"}).modelLister()
	if got := list(ctx); got.Executor != "claude" || len(got.Names) != 0 || got.Error != "" {
		t.Errorf("claude = %+v", got)
	}
}
