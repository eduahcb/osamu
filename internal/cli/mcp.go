package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/gitorigin"
	"github.com/eduahcb/osamu/internal/mcp"
	"github.com/eduahcb/osamu/internal/runner/projects"
)

func mcpCmd(s streams) *cobra.Command {
	var check, asJSON bool
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Serve the boards to an AI assistant over MCP (stdio)",
		Long: "Starts an MCP server on stdin/stdout, for Claude Code, Cursor and other assistants to start by themselves.\n" +
			"It acts as you, with the API key saved by `osamu login`: list boards, create and move cards, read the\n" +
			"state and the log of a run, approve or reject it.\n\n" +
			"Add it to Claude Code with:  claude mcp add --scope user osamu -- osamu mcp\n" +
			"Other clients take a command: {\"command\": \"osamu\", \"args\": [\"mcp\"]}.\n\n" +
			"With --check nothing is served: it only tells whether you are signed in, whether the server answers\n" +
			"and whether Claude Code has the server, and what to run if not.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if check || asJSON {
				return runMCPCheck(cmd.Context(), s, asJSON)
			}
			// Nada vai para o stdout além do protocolo; o que não é protocolo vai para o stderr.
			api, err := session()
			if err != nil {
				return err
			}
			ctx, stop := signalContext(cmd.Context())
			defer stop()
			server := mcp.New(mcp.NewAPIBackend(api), Version, mcp.WithFolder(folderOrigin))
			return server.Run(ctx, &sdk.StdioTransport{})
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "do not serve: check the sign-in, the server and Claude Code, and say what is missing")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output the check as JSON (implies --check)")
	return cmd
}

// folderOrigin é o repositório da pasta onde o comando roda (o Claude Code o inicia na pasta em que foi
// aberto): o origin normalizado, ou "" se a pasta não é um repositório com origin.
func folderOrigin(ctx context.Context) string {
	raw, err := projects.RawOrigin(ctx, ".")
	if err != nil {
		return ""
	}
	origin, err := gitorigin.Normalize(raw)
	if err != nil {
		return ""
	}
	return origin
}

// mcpCheck é o resultado do `osamu mcp --check`.
type mcpCheck struct {
	SignedIn  bool   `json:"signed_in"`
	User      string `json:"user,omitempty"`
	Server    string `json:"server,omitempty"`
	Reachable bool   `json:"server_reachable"`
	// Claude: registered, not-registered ou not-installed
	Claude string `json:"claude"`
	Fix    string `json:"fix,omitempty"` // o que rodar para ligar o Claude Code
	Error  string `json:"error,omitempty"`
}

// runMCPCheck só lê: não muda a configuração de ninguém. Falha se o login ou o server falham,
// porque sem eles o MCP não serve; o Claude Code ausente é só um aviso, há outros assistentes.
func runMCPCheck(ctx context.Context, s streams, asJSON bool) error {
	res := mcpCheck{}
	failStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171"))
	line := func(mark, format string, args ...any) {
		if !asJSON {
			_, _ = lipgloss.Fprintln(s.out, mark+" "+fmt.Sprintf(format, args...))
		}
	}
	good, bad, warn := okStyle.Render("✔"), failStyle.Render("✘"), warnStyle.Render("!")

	var problem error
	creds, err := LoadCredentials()
	switch {
	case err != nil:
		problem = err
		line(bad, "Not signed in: run `osamu init` (or `osamu login`)")
	default:
		res.Server = creds.Server
		ctx2, cancel := context.WithTimeout(ctx, 15*time.Second)
		who, err := newAPI(creds).me(ctx2)
		cancel()
		switch {
		case errors.Is(err, ErrRejected):
			problem = err
			line(bad, "The server %s rejected your key: run `osamu login` with a new one", creds.Server)
		case err != nil:
			problem = err
			res.SignedIn = true
			line(good, "A key is saved for %s", creds.Server)
			line(bad, "The server does not answer: %v", err)
		default:
			res.SignedIn, res.Reachable, res.User = true, true, who.Name
			line(good, "Signed in as %s at %s", who.Name, creds.Server)
			line(good, "The server answers")
		}
	}

	self := osamuPath()
	res.Fix = "claude mcp add --scope user osamu -- " + self + " mcp"
	switch {
	case !claudeInstalled():
		res.Claude, res.Fix = "not-installed", ""
		line(warn, "Claude Code was not found in your PATH. For other assistants, point them at `%s mcp` (Settings → MCP on the web app)", self)
	case claudeMCP(ctx, "get", "osamu") == nil:
		res.Claude, res.Fix = "registered", ""
		line(good, "Claude Code has the osamu MCP server")
	default:
		res.Claude = "not-registered"
		line(warn, "Claude Code does not have the osamu MCP server yet. Run: %s", res.Fix)
	}

	if problem != nil {
		res.Error = problem.Error()
	}
	if asJSON {
		if err := s.json(res); err != nil {
			return err
		}
	}
	if problem != nil {
		if asJSON {
			return fmt.Errorf("the MCP server would not work: %w", problem)
		}
		return errors.New("the MCP server would not work: see the ✘ line above")
	}
	return nil
}
