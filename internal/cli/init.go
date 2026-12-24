package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/cli/tui"
)

// initOptions são os valores que vêm das flags. Com eles, o init não precisa perguntar.
type initOptions struct {
	server, key                      string
	executor, baseURL, apiKey, model string
	noRunner, noMCP                  bool
	interactive                      bool
}

// initResult é o resumo do que ficou configurado.
type initResult struct {
	Server string `json:"server"`
	User   me     `json:"user"`
	// Executor, BaseURL e Model são os do provedor padrão (o formato de antes, de um provedor só).
	Executor  string         `json:"executor"`
	BaseURL   string         `json:"base_url,omitempty"`
	Model     string         `json:"model,omitempty"`
	Providers []providerJSON `json:"providers"`
	Default   string         `json:"default"`
	Runner    string         `json:"runner"` // connected, already-running, restarted, reloaded, skipped
	PID       int            `json:"pid,omitempty"`
	// MCP: connected, already-connected, manual (Claude Code ausente ou falhou) ou skipped
	MCP string `json:"mcp"`
}

// Trocáveis nos testes: abrir o navegador e perguntar à tela onde ficam as chaves.
var (
	openBrowser = func(link string) error {
		switch runtime.GOOS {
		case "darwin":
			return exec.Command("open", link).Start()
		case "linux":
			if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
				return errors.New("no display")
			}
			return exec.Command("xdg-open", link).Start()
		}
		return errors.New("unsupported system")
	}
	claudeInstalled = func() bool { _, err := exec.LookPath("claude"); return err == nil }
	// claudeMCP roda `claude mcp ...`. Trocável nos testes, para não mexer no Claude Code de quem testa.
	claudeMCP = func(ctx context.Context, args ...string) error {
		return exec.CommandContext(ctx, "claude", append([]string{"mcp"}, args...)...).Run()
	}
	// osamuPath é como o Claude Code deve chamar este binário: pelo nome, se ele está no PATH.
	osamuPath = func() string {
		if _, err := exec.LookPath("osamu"); err == nil {
			return "osamu"
		}
		if self, err := os.Executable(); err == nil {
			return self
		}
		return "osamu"
	}
)

// initSteps é quantos passos o init tem.
const initSteps = 4

func initCmd(s streams) *cobra.Command {
	var o initOptions
	var yes, asJSON bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set up Osamu once: sign in, choose who runs the agents, start the runner and connect Claude Code",
		Long: "Walks you through the four steps that make Osamu work on this machine:\n" +
			"  1. sign in with an API key (created in Settings on the web app);\n" +
			"  2. add the providers that run the agents: model APIs (Gemini, OpenAI, Ollama...) and Claude Code;\n" +
			"  3. start the runner in the background;\n" +
			"  4. connect Claude Code to your boards over MCP (asks first; see `osamu mcp`).\n" +
			"A step that is already done is shown and kept unless you choose to redo it.\n" +
			"Afterwards, run `osamu project add` inside the clone of each project.\n\n" +
			"With --yes, --json or outside a terminal nothing is asked: pass the values as flags.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			o.interactive = !yes && !asJSON && tui.IsTerminal(s.in, s.out)
			var p tui.Prompter = tui.Never{}
			if o.interactive {
				p = tui.Terminal{In: s.in, Out: s.out}
			}
			ctx, stop := signalContext(cmd.Context())
			defer stop()
			res, err := runInit(ctx, s, p, o, asJSON)
			if err != nil {
				return cancelled(s, err)
			}
			if asJSON {
				return s.json(res)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&o.server, "server", "", "server address (default: the saved one, else "+DefaultServer+")")
	f.StringVar(&o.key, "key", "", "API key (osu_...); without it the key is asked or kept")
	f.StringVar(&o.executor, "executor", "", "the default provider: claude (Claude Code) or runtime (a model API)")
	f.StringVar(&o.baseURL, "base-url", "", "add a model API provider at this OpenAI-compatible address (it becomes the default)")
	f.StringVar(&o.apiKey, "api-key", "", "the model API provider's key")
	f.StringVar(&o.model, "model", "", "the default provider's default model, for columns that choose none (optional)")
	f.BoolVar(&o.noRunner, "no-runner", false, "do not start the runner")
	f.BoolVar(&o.noMCP, "no-mcp", false, "do not offer to connect Claude Code over MCP")
	f.BoolVarP(&yes, "yes", "y", false, "do not ask anything: use the flags and what is already saved")
	f.BoolVar(&asJSON, "json", false, "output as JSON (implies --yes)")
	return cmd
}

// reporter escreve as linhas de andamento do init. Em --json fica mudo.
type reporter struct {
	out   io.Writer
	quiet bool
}

var (
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#C084FC")).Bold(true)
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B8B9A"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80"))
	warnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FACC15"))
)

func (r reporter) print(text string) {
	if !r.quiet {
		_, _ = lipgloss.Fprintln(r.out, text)
	}
}
func (r reporter) step(n int, title string) {
	r.print("")
	r.print(titleStyle.Render(fmt.Sprintf("Step %d of %d · %s", n, initSteps, title)))
}
func (r reporter) ok(format string, args ...any) {
	r.print(okStyle.Render("✔") + " " + fmt.Sprintf(format, args...))
}
func (r reporter) note(format string, args ...any) {
	r.print(dimStyle.Render(fmt.Sprintf(format, args...)))
}
func (r reporter) warn(format string, args ...any) {
	r.print(warnStyle.Render("!") + " " + fmt.Sprintf(format, args...))
}

// runInit roda os passos. Cada passo grava o que decidiu ao terminar, então desistir no meio
// mantém o que já foi feito.
func runInit(ctx context.Context, s streams, p tui.Prompter, o initOptions, quiet bool) (initResult, error) {
	rep := reporter{out: s.out, quiet: quiet}
	var res initResult
	if !quiet {
		rep.print(titleStyle.Render("Osamu setup"))
	}

	rep.step(1, "Sign in")
	creds, who, loginChanged, err := loginStep(ctx, p, rep, o)
	if err != nil {
		return res, err
	}
	res.Server, res.User = creds.Server, who

	rep.step(2, "Providers")
	saved, providersChanged, err := providerStep(ctx, p, rep, o)
	if err != nil {
		return res, err
	}
	d, _ := saved.DefaultProvider()
	res.Executor, res.BaseURL, res.Model, res.Default = "runtime", d.BaseURL, d.Model, d.Name
	if d.IsClaude() {
		res.Executor = "claude"
	}
	res.Providers = []providerJSON{}
	for _, pr := range saved.Providers {
		res.Providers = append(res.Providers, providerJSON{Name: pr.Name, Type: pr.Type, BaseURL: pr.BaseURL, APIKey: mask(pr.APIKey), Model: pr.Model, Default: pr.Name == d.Name})
	}

	rep.step(3, "Runner")
	res.Runner, res.PID, err = runnerStep(ctx, s, p, rep, o, creds, loginChanged, providersChanged)
	if err != nil {
		return res, err
	}

	rep.step(4, "Assistants")
	res.MCP = mcpStep(ctx, p, rep, o)

	rep.print("")
	rep.print(titleStyle.Render("All set"))
	rep.print(fmt.Sprintf("  Signed in   %s at %s", who.Name, creds.Server))
	rep.print(fmt.Sprintf("  Providers   %s", describeProviders(saved)))
	rep.print(fmt.Sprintf("  Runner      %s", describeRunner(res)))
	rep.print(fmt.Sprintf("  Assistants  %s", describeMCP(res)))
	rep.print("")
	rep.print("Next:")
	rep.print("  1. inside the git clone of a project: " + titleStyle.Render("osamu project add"))
	rep.print("  2. on the web app, configure a board column: pick its agent and the model it uses")
	return res, nil
}

func describeRunner(r initResult) string {
	switch r.Runner {
	case "connected":
		return fmt.Sprintf("connected (pid %d)", r.PID)
	case "restarted":
		return fmt.Sprintf("restarted and connected (pid %d)", r.PID)
	case "reloaded":
		return fmt.Sprintf("already running (pid %d), reloaded the providers", r.PID)
	case "already-running":
		return fmt.Sprintf("already running (pid %d)", r.PID)
	}
	return "not started (--no-runner): run `osamu runner`"
}

// ---- passo 1: login ----

func loginStep(ctx context.Context, p tui.Prompter, rep reporter, o initOptions) (Credentials, me, bool, error) {
	existing, lerr := LoadCredentials()
	// Chave ou server dados por flag pedem um login novo; senão, o que já está salvo vale se ainda funcionar.
	explicit := o.key != "" || (o.server != "" && existing.Server != strings.TrimRight(o.server, "/"))
	if lerr == nil && !explicit {
		who, err := checkKey(ctx, p, existing)
		switch {
		case err == nil:
			choice, serr := p.Select(fmt.Sprintf("Signed in as %s at %s", who.Name, existing.Server), []tui.Option{
				{Label: "Keep it", Value: "keep"},
				{Label: "Sign in again", Value: "again"},
			}, tui.SelectOptions{Selected: "keep"})
			if serr != nil && !errors.Is(serr, tui.ErrNoTerminal) {
				return existing, who, false, serr
			}
			if serr != nil || choice == "keep" {
				rep.ok("Signed in as %s at %s", who.Name, existing.Server)
				return existing, who, false, nil
			}
		case errors.Is(err, tui.ErrCancelled):
			return existing, me{}, false, err
		default:
			rep.warn("The saved key no longer works: %v", err)
		}
	}

	server := strings.TrimSpace(o.server)
	if server == "" {
		def := withDefault(existing.Server, DefaultServer)
		var err error
		server, err = p.Input("Server address", tui.InputOptions{Default: def, Validate: func(v string) error { _, err := cleanServer(v); return err }})
		if errors.Is(err, tui.ErrNoTerminal) {
			server, err = def, nil
		}
		if err != nil {
			return Credentials{}, me{}, false, err
		}
	}
	server, err := cleanServer(server)
	if err != nil {
		return Credentials{}, me{}, false, err
	}

	key := strings.TrimSpace(o.key)
	for attempt := 0; ; attempt++ {
		if key == "" {
			if attempt == 0 {
				showKeyHelp(ctx, rep, server)
			}
			var err error
			key, err = p.Input("API key", tui.InputOptions{Secret: true, Placeholder: "osu_…", Validate: func(v string) error {
				if !strings.HasPrefix(v, "osu_") {
					return errors.New("an Osamu API key starts with osu_")
				}
				return nil
			}})
			if errors.Is(err, tui.ErrNoTerminal) {
				return Credentials{}, me{}, false, errors.New("no API key: pass --key (create one in Settings → API keys)")
			}
			if err != nil {
				return Credentials{}, me{}, false, err
			}
		}
		creds := Credentials{Server: server, Key: key}
		who, err := checkKey(ctx, p, creds)
		if err == nil {
			if err := SaveCredentials(creds); err != nil {
				return creds, who, false, err
			}
			rep.ok("Signed in as %s at %s", who.Name, server)
			return creds, who, true, nil
		}
		if errors.Is(err, tui.ErrCancelled) || o.key != "" || !o.interactive {
			return Credentials{}, me{}, false, err
		}
		rep.warn("%v", err)
		key = ""
	}
}

// checkKey confere a chave no server, com uma espera na tela.
func checkKey(ctx context.Context, p tui.Prompter, c Credentials) (me, error) {
	var who me
	err := p.Run(ctx, "Checking the key with "+c.Server, func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var err error
		who, err = newAPI(c).me(ctx)
		return err
	})
	if errors.Is(err, ErrRejected) {
		err = errors.New("the server rejected this API key (wrong, expired or revoked)")
	}
	return who, err
}

// showKeyHelp diz onde criar a chave e abre a página, quando o server sabe onde fica a tela.
func showKeyHelp(ctx context.Context, rep reporter, server string) {
	link := ""
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, server+"/api/cli", nil); err == nil {
		if resp, err := http.DefaultClient.Do(req); err == nil {
			var listing struct {
				WebURL string `json:"web_url"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&listing)
			resp.Body.Close()
			if listing.WebURL != "" {
				link = listing.WebURL + "/settings/api-keys"
			}
		}
	}
	if link == "" {
		rep.note("Create an API key in the Osamu web app: account menu → Settings → API keys.")
		return
	}
	rep.note("Create an API key here (it opens in your browser):\n  %s", link)
	_ = openBrowser(link)
}

// ---- passo 2: quem executa os agentes ----

// providerStep monta a lista de provedores. O modelo não é escolhido aqui: cada coluna do board
// escolhe provedor e modelo, e o `model` de cada provedor é só o padrão dele.
func providerStep(ctx context.Context, p tui.Prompter, rep reporter, o initOptions) (Settings, bool, error) {
	saved, err := LoadSettings()
	if err != nil {
		return saved, false, err
	}
	for _, env := range []string{"OSAMU_BASE_URL", "OSAMU_API_KEY", "OSAMU_MODEL", "OSAMU_EXECUTOR"} {
		if os.Getenv(env) != "" {
			rep.warn("%s is set in your environment and wins over what is saved here.", env)
		}
	}

	// Pelas flags: sem perguntar nada, e sem rede.
	if o.executor != "" || o.baseURL != "" || o.apiKey != "" || o.model != "" {
		next, err := providersFromFlags(saved, o)
		if err != nil {
			return saved, false, err
		}
		return finishProvider(rep, saved, next)
	}

	next := saved.clone()
	if len(saved.Providers) > 0 {
		options := []tui.Option{
			{Label: "Keep them", Value: "keep"},
			{Label: "Add a provider", Value: "add", Hint: "Claude Code or a model API, next to the ones you have"},
		}
		if len(saved.Providers) > 1 {
			options = append(options, tui.Option{Label: "Choose the default", Value: "default"})
		}
		choice, err := p.Select("Providers: "+describeProviders(saved), options, tui.SelectOptions{Selected: "keep"})
		if err != nil && !errors.Is(err, tui.ErrNoTerminal) {
			return saved, false, err
		}
		if err != nil || choice == "keep" {
			rep.ok("Providers: %s", describeProviders(saved))
			return saved, false, nil
		}
		if choice == "default" {
			if next.Default, err = askDefault(p, next); err != nil {
				return saved, false, err
			}
			return finishProvider(rep, saved, next)
		}
	} else if !o.interactive {
		return saved, false, errors.New("no provider configured: pass --executor claude, or --base-url (and --api-key)")
	}

	for {
		added, err := askNewProvider(ctx, p, rep, next)
		if err != nil {
			return saved, false, err
		}
		next.put(added)
		more, err := p.Confirm("Add another provider?", false)
		if err != nil {
			return saved, false, err
		}
		if !more {
			break
		}
	}
	if len(next.Providers) > 1 {
		if next.Default, err = askDefault(p, next); err != nil {
			return saved, false, err
		}
	}
	return finishProvider(rep, saved, next)
}

// askNewProvider pergunta o tipo, o endereço e a chave (numa API, conferidos) e o nome.
func askNewProvider(ctx context.Context, p tui.Prompter, rep reporter, cur Settings) (Provider, error) {
	engine, err := p.Select("Who runs the agents?", []tui.Option{
		{Label: "A model API", Value: "runtime", Hint: "Gemini, OpenAI, Ollama or any OpenAI-compatible API"},
		{Label: "Claude Code", Value: "claude", Hint: "uses the claude CLI, which signs in by itself"},
	}, tui.SelectOptions{Selected: "runtime"})
	if err != nil {
		return Provider{}, err
	}
	np := Provider{Type: TypeClaude}
	suggested := "claude"
	if engine == "claude" {
		if !claudeInstalled() {
			rep.warn("The claude command was not found in your PATH. Install Claude Code before running cards.")
		}
	} else {
		if np, err = askAPI(p, Provider{}); err != nil {
			return Provider{}, err
		}
		var checked string
		if np, checked, err = checkProvider(ctx, p, np); err != nil {
			return Provider{}, err
		}
		rep.note("%s", capitalize(checked))
		suggested = nameFor(np.BaseURL)
	}
	np.Name, err = p.Input("Name of this provider", tui.InputOptions{
		Default: cur.freeName(suggested),
		Help:    "Board columns choose the provider by this name",
		Validate: func(v string) error {
			if err := checkProviderName(v); err != nil {
				return err
			}
			if _, taken := cur.find(v); taken {
				return fmt.Errorf("there is already a provider %q", v)
			}
			return nil
		},
	})
	return np, err
}

// askDefault pergunta qual provedor vale para as colunas que não escolhem um.
func askDefault(p tui.Prompter, s Settings) (string, error) {
	options := make([]tui.Option, len(s.Providers))
	for i, pr := range s.Providers {
		options[i] = tui.Option{Label: pr.Name, Value: pr.Name, Hint: describeProvider(pr)}
	}
	d, _ := s.DefaultProvider()
	return p.Select("Which provider do columns without a model use?", options, tui.SelectOptions{Selected: d.Name})
}

// providersFromFlags aplica as flags de antes à lista: --executor claude põe o Claude Code como
// padrão; --base-url acrescenta (ou atualiza) uma API, que vira o padrão; --model é o modelo padrão
// do provedor padrão.
func providersFromFlags(saved Settings, o initOptions) (Settings, error) {
	next := saved.clone()
	if err := checkExecutor(o.executor); err != nil {
		return saved, err
	}
	if o.baseURL != "" {
		if err := validateBaseURL(o.baseURL); err != nil {
			return saved, fmt.Errorf("--base-url: %w", err)
		}
		api := Provider{Name: next.freeName(nameFor(o.baseURL)), Type: TypeAPI}
		for _, pr := range next.Providers {
			if !pr.IsClaude() && pr.BaseURL == o.baseURL {
				api = pr
			}
		}
		api.BaseURL = o.baseURL
		if o.apiKey != "" {
			api.APIKey = o.apiKey
		}
		next.put(api)
		next.Default = api.Name
	} else if o.apiKey != "" {
		i := slices.IndexFunc(next.Providers, func(p Provider) bool { return !p.IsClaude() })
		if d, ok := next.DefaultProvider(); ok && !d.IsClaude() {
			i, _ = next.find(d.Name)
		}
		if i < 0 {
			return saved, errors.New("--api-key needs a model API provider: pass --base-url too")
		}
		next.Providers[i].APIKey = o.apiKey
	}
	switch o.executor {
	case "claude":
		if err := setSetting(&next, "executor", "claude"); err != nil {
			return saved, err
		}
	case "runtime":
		if o.baseURL == "" {
			if err := setSetting(&next, "executor", "runtime"); err != nil {
				return saved, errors.New("the runtime executor needs a provider: pass --base-url (and --api-key), or --executor claude")
			}
		}
	}
	if len(next.Providers) == 0 {
		return saved, errors.New("no provider configured: pass --executor claude, or --base-url (and --api-key)")
	}
	if o.model != "" {
		d, _ := next.DefaultProvider()
		d.Model = o.model
		next.put(d)
	}
	return next, nil
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// finishProvider grava a lista, se mudou algo, e diz o que ficou.
func finishProvider(rep reporter, before, after Settings) (Settings, bool, error) {
	if reflect.DeepEqual(before.Providers, after.Providers) && before.Default == after.Default {
		rep.ok("Providers: %s", describeProviders(after))
		return after, false, nil
	}
	if err := SaveSettings(after); err != nil {
		return before, false, err
	}
	rep.ok("Providers: %s", describeProviders(after))
	return after, true, nil
}

// ---- passo 3: runner ----

func runnerStep(ctx context.Context, s streams, p tui.Prompter, rep reporter, o initOptions, creds Credentials, loginChanged, providersChanged bool) (string, int, error) {
	if o.noRunner {
		rep.ok("Runner not started (--no-runner)")
		return "skipped", 0, nil
	}
	home, err := Home()
	if err != nil {
		return "", 0, err
	}
	status := "connected"
	if pid, running := runningPID(home); running {
		if !loginChanged {
			// Só os provedores mudaram: o runner os recarrega sem reiniciar.
			if providersChanged && reloadRunner(streams{in: s.in, out: io.Discard, err: s.err}, true) {
				rep.ok("The runner reloaded the providers (pid %d)", pid)
				return "reloaded", pid, nil
			}
			rep.ok("The runner is already running (pid %d)", pid)
			return "already-running", pid, nil
		}
		restart, err := p.Confirm("The login changed. Restart the runner to use them?", true)
		if errors.Is(err, tui.ErrNoTerminal) {
			restart, err = true, nil
		}
		if err != nil {
			return "", 0, err
		}
		if !restart {
			rep.warn("The runner (pid %d) keeps the old settings until you run `osamu runner stop` and start it again.", pid)
			return "already-running", pid, nil
		}
		if err := stopRunner(streams{in: s.in, out: io.Discard, err: s.err}, home); err != nil {
			return "", 0, err
		}
		status = "restarted"
	}

	// O startInBackground e o stopRunner imprimem as suas linhas; o init conta isso à sua maneira.
	if err := startInBackground(ctx, streams{in: s.in, out: io.Discard, err: s.err}, creds, agentFlags{maxTurns: 20, timeout: 10 * time.Minute}); err != nil {
		return "", 0, fmt.Errorf("%w\n(your login and provider are saved: fix the problem and run `osamu runner`)", err)
	}
	pid, _ := runningPID(home)
	rep.ok("The runner is connected to %s (pid %d)", creds.Server, pid)
	return status, pid, nil
}

// ---- passo 4: assistentes (MCP) ----

func describeMCP(r initResult) string {
	switch r.MCP {
	case "connected", "already-connected":
		return "Claude Code is connected over MCP"
	case "manual":
		return "connect an assistant by hand (see `osamu mcp --help`)"
	}
	return "not connected (see `osamu mcp --help`)"
}

// mcpStep oferece ligar o Claude Code ao quadro. Só mexe na configuração dele com a sua
// resposta: com --yes, --json ou sem terminal, só diz o comando. Nenhuma falha aqui impede o init.
func mcpStep(ctx context.Context, p tui.Prompter, rep reporter, o initOptions) string {
	if o.noMCP {
		rep.ok("MCP skipped (--no-mcp)")
		return "skipped"
	}
	self := osamuPath()
	command := "claude mcp add --scope user osamu -- " + self + " mcp"
	if !claudeInstalled() {
		rep.note("Claude Code was not found in your PATH. To use another assistant, point it at the command `%s mcp` (Settings → MCP on the web app has the snippet).", self)
		return "manual"
	}
	if claudeMCP(ctx, "get", "osamu") == nil {
		rep.ok("Claude Code already has the osamu MCP server")
		return "already-connected"
	}
	if !o.interactive {
		rep.note("To connect Claude Code to your boards, run: %s", command)
		return "skipped"
	}
	yes, err := p.Confirm("Connect Claude Code to your boards over MCP? It adds the osamu server for all your projects.", true)
	if err != nil || !yes {
		rep.note("Not connected. To do it later, run: %s", command)
		return "skipped"
	}
	if err := claudeMCP(ctx, "add", "--scope", "user", "osamu", "--", self, "mcp"); err != nil {
		rep.warn("Claude Code could not add the server (%v). Run it by hand: %s", err, command)
		return "manual"
	}
	rep.ok("Claude Code is connected: ask it about your boards")
	return "connected"
}
