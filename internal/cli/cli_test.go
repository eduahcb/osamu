package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const goodKey = "osu_good-key-0123456789"

// fakeServer imita a parte da API que a CLI usa.
type fakeServer struct {
	*httptest.Server
	mu       sync.Mutex
	projects []project
	posted   []string
	listing  string // resposta de GET /api/cli; vazio: o server não tem builds nem sabe da tela
}

func newFakeServer(t *testing.T) *fakeServer {
	t.Helper()
	f := &fakeServer{}
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+goodKey {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthenticated"}`))
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/me", auth(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":1,"name":"Ana","email":"ana@example.com"}`))
	}))
	mux.HandleFunc("GET /api/cli", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		listing := f.listing
		if listing == "" {
			listing = `{"files":[],"checksums":false,"web_url":""}`
		}
		_, _ = w.Write([]byte(listing))
	})
	mux.HandleFunc("GET /api/projects", auth(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(append([]project{}, f.projects...))
	}))
	mux.HandleFunc("POST /api/projects", auth(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Origin string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.posted = append(f.posted, in.Origin)
		// O server de verdade normaliza; aqui basta reconhecer as duas formas do teste.
		norm := strings.NewReplacer("git@github.com:", "github.com/", "https://github.com/", "github.com/", ".git", "").Replace(in.Origin)
		for _, p := range f.projects {
			if p.Origin == norm {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"error":"conflict: this repository is already registered"}`))
				return
			}
		}
		p := project{ID: int64(len(f.projects) + 1), Name: filepath.Base(norm), Origin: norm}
		f.projects = append(f.projects, p)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(p)
	}))
	mux.HandleFunc("GET /api/runner/ws", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+goodKey {
			http.Error(w, "invalid runner credentials", http.StatusUnauthorized)
			return
		}
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer ws.CloseNow()
		<-r.Context().Done()
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

// osamu roda um comando com a pasta do Osamu isolada e devolve a saída.
func osamu(t *testing.T, stdin string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err = Execute(strings.NewReader(stdin), &out, &errOut, args)
	return out.String(), errOut.String(), err
}

func isolate(t *testing.T) string {
	t.Helper()
	home := filepath.Join(t.TempDir(), "osamu-home")
	t.Setenv("OSAMU_HOME", home)
	for _, k := range []string{"OSAMU_BASE_URL", "OSAMU_API_KEY", "OSAMU_MODEL", "OSAMU_EXECUTOR"} {
		t.Setenv(k, "")
	}
	// O init oferece ligar o Claude Code: nos testes ele não existe, e nada mexe no de quem testa.
	oldInstalled, oldMCP := claudeInstalled, claudeMCP
	claudeInstalled = func() bool { return false }
	claudeMCP = func(context.Context, ...string) error { return errors.New("claude is not available in tests") }
	t.Cleanup(func() { claudeInstalled, claudeMCP = oldInstalled, oldMCP })
	return home
}

func loggedIn(t *testing.T) *fakeServer {
	t.Helper()
	srv := newFakeServer(t)
	if _, _, err := osamu(t, "", "login", "--server", srv.URL, "--key", goodKey); err != nil {
		t.Fatal(err)
	}
	return srv
}

func TestLoginAndLogout(t *testing.T) {
	home := isolate(t)
	srv := newFakeServer(t)

	out, _, err := osamu(t, "", "login", "--server", srv.URL+"/", "--key", goodKey)
	if err != nil || !strings.Contains(out, "Ana <ana@example.com>") {
		t.Fatalf("login = %q, %v", out, err)
	}
	info, err := os.Stat(filepath.Join(home, "credentials"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credentials = %v, %v (want 0600)", info, err)
	}
	dir, _ := os.Stat(home)
	if dir.Mode().Perm() != 0o700 {
		t.Errorf("home mode = %v, want 0700", dir.Mode().Perm())
	}
	creds, err := LoadCredentials()
	if err != nil || creds.Server != srv.URL || creds.Key != goodKey {
		t.Fatalf("credentials = %+v, %v", creds, err)
	}

	// A chave pode vir da entrada padrão, e --json devolve dados.
	out, errOut, err := osamu(t, " "+goodKey+" \n", "login", "--server", srv.URL, "--json")
	var body struct {
		Server string
		User   me
	}
	if err != nil || json.Unmarshal([]byte(out), &body) != nil || body.User.Email != "ana@example.com" || !strings.Contains(errOut, "API key:") {
		t.Fatalf("login --json = %q %q, %v", out, errOut, err)
	}

	out, _, err = osamu(t, "", "logout")
	if err != nil || !strings.Contains(out, "Logged out") {
		t.Fatalf("logout = %q, %v", out, err)
	}
	if _, err := LoadCredentials(); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("after logout: %v", err)
	}
	out, _, _ = osamu(t, "", "logout", "--json")
	if !strings.Contains(out, `"removed": false`) {
		t.Fatalf("second logout = %q", out)
	}
	if out, _, _ = osamu(t, "", "logout"); !strings.Contains(out, "not logged in") {
		t.Fatalf("second logout = %q", out)
	}
}

func TestLoginRefusals(t *testing.T) {
	home := isolate(t)
	srv := newFakeServer(t)

	if _, _, err := osamu(t, "", "login", "--server", srv.URL, "--key", "osu_wrong"); !errors.Is(err, ErrRejected) {
		t.Fatalf("a wrong key: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "credentials")); err == nil {
		t.Fatal("a rejected key was saved")
	}
	for name, args := range map[string][]string{
		"bad server":    {"login", "--server", "localhost:8080", "--key", goodKey},
		"no key":        {"login", "--server", srv.URL},
		"blank key":     {"login", "--server", srv.URL, "--key", "  "},
		"unreachable":   {"login", "--server", "http://127.0.0.1:1", "--key", goodKey},
		"extra args":    {"login", "x"},
		"unknown flags": {"login", "--nope"},
	} {
		if _, _, err := osamu(t, "", args...); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestCommandsNeedALogin(t *testing.T) {
	isolate(t)
	for _, args := range [][]string{{"project", "add"}, {"runner"}, {"runner", "--foreground"}} {
		_, _, err := osamu(t, "", args...)
		if !errors.Is(err, ErrNotLoggedIn) || !strings.Contains(err.Error(), "osamu login") {
			t.Errorf("%v without a login: %v", args, err)
		}
	}
}

func TestConfig(t *testing.T) {
	home := isolate(t)

	if out, _, err := osamu(t, "", "config", "set", "model", "gemini-x"); err != nil || !strings.Contains(out, "Saved model") {
		t.Fatalf("set = %q, %v", out, err)
	}
	// A chave vem da entrada padrão, longe do histórico do terminal.
	if _, _, err := osamu(t, "AIzaSyABCDEFGH1234\n", "config", "set", "api-key"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := osamu(t, "", "config", "set", "base-url", "https://example.test/v1"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(home, "config.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config.json = %v, %v", info, err)
	}

	out, _, _ := osamu(t, "", "config", "get", "api-key")
	if strings.TrimSpace(out) != "…1234" {
		t.Errorf("the api key must be masked: %q", out)
	}
	out, _, _ = osamu(t, "", "config", "list")
	if strings.Contains(out, "AIzaSy") || !strings.Contains(out, "gemini-x") || !strings.Contains(out, "example.test") || !strings.Contains(out, "…1234") {
		t.Errorf("list = %q", out)
	}
	out, _, _ = osamu(t, "", "config", "list", "--json")
	var values struct {
		Default   string         `json:"default"`
		Providers []providerJSON `json:"providers"`
	}
	if json.Unmarshal([]byte(out), &values) != nil || len(values.Providers) != 1 || values.Providers[0].APIKey != "…1234" ||
		values.Providers[0].Model != "gemini-x" || values.Default != values.Providers[0].Name {
		t.Errorf("list --json = %q", out)
	}
	if out, _, _ = osamu(t, "", "config", "get", "model", "--json"); !strings.Contains(out, `"model": "gemini-x"`) {
		t.Errorf("get --json = %q", out)
	}
	if out, _, _ = osamu(t, "", "config", "set", "model", "m2", "--json"); !strings.Contains(out, `"key": "model"`) {
		t.Errorf("set --json = %q", out)
	}
	if _, _, err := osamu(t, "", "config", "get", "colour"); err == nil || !strings.Contains(err.Error(), "base-url") {
		t.Errorf("an unknown setting: %v", err)
	}
	if _, _, err := osamu(t, "", "config", "set", "colour", "x"); err == nil {
		t.Error("an unknown setting was saved")
	}
	// Chave curta demais para mostrar o final.
	if mask("short") != "…" || mask("") != "" {
		t.Error("mask")
	}

	// O ambiente vence o arquivo.
	saved, _ := LoadSettings()
	t.Setenv("OSAMU_MODEL", "do-ambiente")
	if got, _ := saved.Effective().DefaultProvider(); got.Model != "do-ambiente" || got.BaseURL != "https://example.test/v1" {
		t.Errorf("effective = %+v", got)
	}

	if err := os.WriteFile(filepath.Join(home, "config.json"), []byte("{quebrado"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := osamu(t, "", "config", "list"); err == nil {
		t.Error("a broken config.json was accepted")
	}
}

func gitRepo(t *testing.T, origin string) string {
	t.Helper()
	dir := t.TempDir()
	cmds := [][]string{{"init", "-q"}}
	if origin != "" {
		cmds = append(cmds, []string{"remote", "add", "origin", origin})
	}
	for _, args := range cmds {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestProjectAdd(t *testing.T) {
	home := isolate(t)
	srv := loggedIn(t)
	clone := gitRepo(t, "git@github.com:acme/loja.git")

	out, _, err := osamu(t, "", "project", "add", clone)
	if err != nil || !strings.Contains(out, "Registered loja (github.com/acme/loja)") {
		t.Fatalf("add = %q, %v", out, err)
	}
	if len(srv.posted) != 1 || srv.posted[0] != "git@github.com:acme/loja.git" {
		t.Fatalf("the server must get the origin as git has it: %v", srv.posted)
	}
	var mapped map[string]string
	data, _ := os.ReadFile(filepath.Join(home, "projects.json"))
	if json.Unmarshal(data, &mapped) != nil || mapped["github.com/acme/loja"] != clone {
		t.Fatalf("projects.json = %s", data)
	}

	// De novo: o projeto já existe no server e é reaproveitado.
	out, _, err = osamu(t, "", "project", "add", clone, "--json")
	var body struct {
		ID      int64
		Name    string
		Folder  string
		Created bool
	}
	if err != nil || json.Unmarshal([]byte(out), &body) != nil || body.Created || body.ID != 1 || body.Folder != clone {
		t.Fatalf("second add = %q, %v", out, err)
	}

	// Outro clone, com a mesma URL em https: é o mesmo projeto, mas a pasta já é outra.
	other := gitRepo(t, "https://github.com/acme/loja")
	_, _, err = osamu(t, "", "project", "add", other)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("a second clone without --force: %v", err)
	}
	out, _, err = osamu(t, "", "project", "add", other, "--force")
	if err != nil || !strings.Contains(out, "Already registered") {
		t.Fatalf("--force = %q, %v", out, err)
	}
	data, _ = os.ReadFile(filepath.Join(home, "projects.json"))
	json.Unmarshal(data, &mapped)
	if mapped["github.com/acme/loja"] != other {
		t.Fatalf("the folder was not replaced: %s", data)
	}

	// A pasta atual é o padrão.
	t.Chdir(gitRepo(t, "git@github.com:acme/api.git"))
	if out, _, err = osamu(t, "", "project", "add"); err != nil || !strings.Contains(out, "(github.com/acme/api)") {
		t.Fatalf("add in the current folder = %q, %v", out, err)
	}
}

func TestProjectAddRefusals(t *testing.T) {
	isolate(t)
	loggedIn(t)
	if _, _, err := osamu(t, "", "project", "add", gitRepo(t, "")); err == nil || !strings.Contains(err.Error(), "origin") {
		t.Errorf("a repository without origin: %v", err)
	}
	if _, _, err := osamu(t, "", "project", "add", t.TempDir()); err == nil {
		t.Error("a folder that is not a repository was accepted")
	}
	if _, _, err := osamu(t, "", "project", "add", filepath.Join(t.TempDir(), "nada")); err == nil {
		t.Error("a missing folder was accepted")
	}
	if _, _, err := osamu(t, "", "project", "add", gitRepo(t, "nao-e-url")); err == nil {
		t.Error("an origin that is not a URL was accepted")
	}
	// Chave revogada depois do login.
	srv := newFakeServer(t)
	if err := SaveCredentials(Credentials{Server: srv.URL, Key: "osu_revogada"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := osamu(t, "", "project", "add", gitRepo(t, "git@github.com:a/b.git")); !errors.Is(err, ErrRejected) {
		t.Errorf("a revoked key: %v", err)
	}
}

func TestRunnerStopsWhenTheKeyIsRejected(t *testing.T) {
	isolate(t)
	srv := newFakeServer(t)
	if err := SaveCredentials(Credentials{Server: srv.URL, Key: "osu_revogada"}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := osamu(t, "", "runner", "--foreground")
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "osamu login") {
			t.Fatalf("runner = %v, want a hint to run osamu login", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the runner kept retrying with a rejected key")
	}
}

// syncBuffer deixa o teste ler a saída enquanto o comando ainda escreve nela.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestRunnerConnectsAndStops(t *testing.T) {
	isolate(t)
	srv := loggedIn(t)
	var out, errOut syncBuffer
	root := NewRoot(strings.NewReader(""), &out, &errOut)
	root.SetArgs([]string{"runner", "--foreground", "--executor", "claude"})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- root.ExecuteContext(ctx) }()

	// Espera a conexão: o fake guarda o handler aberto até o contexto acabar.
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "connecting to "+srv.URL) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	for !strings.Contains(out.String(), "runner is connected to "+srv.URL) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !strings.Contains(out.String(), "runner is connected to "+srv.URL+". Waiting for cards") {
		t.Fatalf("no \"runner is connected\" message:\n%s", out.String())
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runner = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the runner did not stop")
	}
}

func fakeModel(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			fmt.Fprint(w, `{"data":[{"id":"modelo-a"},{"id":"modelo-b"}]}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Olá do modelo."}}],"usage":{"total_tokens":5}}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestExecUsesTheConfiguration(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	for _, kv := range [][2]string{{"base-url", model.URL + "/v1"}, {"api-key", "chave-do-modelo"}, {"model", "modelo-a"}} {
		if _, _, err := osamu(t, "", "config", "set", kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	out, _, err := osamu(t, "", "exec", "--repo", t.TempDir(), "--prompt", "oi")
	if err != nil || !strings.Contains(out, "Olá do modelo.") {
		t.Fatalf("exec = %q, %v", out, err)
	}
	_, errOut, err := osamu(t, "", "exec", "--repo", t.TempDir(), "--prompt", "oi", "--tools", "read,terminal")
	// O aviso sai antes de o runtime recusar a permissão, que ele ainda não tem.
	if err == nil || !strings.Contains(errOut, "not confined") {
		t.Fatalf("exec with terminal: %q, %v", errOut, err)
	}
}

func TestExecRefusals(t *testing.T) {
	isolate(t)
	for name, args := range map[string][]string{
		"no prompt":      {"exec", "--repo", "."},
		"no repo":        {"exec", "--prompt", "x"},
		"unknown":        {"exec", "--repo", ".", "--prompt", "x", "--executor", "outro"},
		"missing folder": {"exec", "--repo", "/nao/existe", "--prompt", "x"},
		"models, no url": {"models"},
		"bad env file":   {"models", "--env-file", t.TempDir()},
		"exec bad env":   {"exec", "--repo", ".", "--prompt", "x", "--env-file", t.TempDir()},
		"runner bad env": {"runner", "--foreground", "--env-file", t.TempDir()},
	} {
		if _, _, err := osamu(t, "", args...); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestEnvFileFeedsTheRunnerSettings(t *testing.T) {
	isolate(t)
	model := fakeModel(t)
	env := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(env, []byte("OSAMU_BASE_URL="+model.URL+"/v1\nOSAMU_API_KEY=k\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Unsetenv("OSAMU_BASE_URL"); os.Unsetenv("OSAMU_API_KEY") })
	os.Unsetenv("OSAMU_BASE_URL")
	os.Unsetenv("OSAMU_API_KEY")
	// Só o arquivo diz onde está o provedor: a resposta do modelo falso prova que ele foi lido.
	out, _, err := osamu(t, "", "exec", "--env-file", env, "--repo", t.TempDir(), "--prompt", "oi", "--model", "m")
	if err != nil || !strings.Contains(out, "Olá do modelo.") {
		t.Fatalf("exec --env-file = %q, %v", out, err)
	}
}

func TestEventPrinting(t *testing.T) {
	var buf bytes.Buffer
	p := printer{w: &buf}
	p.event("/r", executorEvent("message", "olá"))
	if !strings.Contains(buf.String(), "[agent]       olá") {
		t.Fatalf("printed %q", buf.String())
	}
	if got := summarize("a\nb\nc"); got != "a (+2 lines)" {
		t.Errorf("summarize = %q", got)
	}
	if got := summarize(strings.Repeat("x", 120)); !strings.HasSuffix(got, "…") {
		t.Errorf("summarize long = %q", got)
	}
	if got := describeInput("/r", map[string]any{"path": "/r/a.go"}); got != "a.go" {
		t.Errorf("describeInput = %q", got)
	}
	if describeInput("/r", map[string]any{}) != "" {
		t.Error("describeInput of nothing")
	}
}

func TestVersion(t *testing.T) {
	out, _, err := osamu(t, "", "--version")
	if err != nil || !strings.Contains(out, "osamu version "+Version) {
		t.Fatalf("--version = %q, %v", out, err)
	}
}

func jsonOf[T any](t *testing.T, text string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("not json: %q: %v", text, err)
	}
	return v
}
