package cli

import (
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/mcp"
)

func mcpCmd(_ streams) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve the boards to an AI assistant over MCP (stdio)",
		Long: "Starts an MCP server on stdin/stdout, for Claude Code, Cursor and other assistants to start by themselves.\n" +
			"It acts as you, with the API key saved by `osamu login`: list boards, create and move cards, read the\n" +
			"state and the log of a run, approve or reject it.\n\n" +
			"Add it to Claude Code with:  claude mcp add --scope user osamu -- osamu mcp\n" +
			"Other clients take a command: {\"command\": \"osamu\", \"args\": [\"mcp\"]}.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Nada vai para o stdout além do protocolo; o que não é protocolo vai para o stderr.
			api, err := session()
			if err != nil {
				return err
			}
			ctx, stop := signalContext(cmd.Context())
			defer stop()
			server := mcp.New(mcp.NewAPIBackend(api), Version)
			return server.Run(ctx, &sdk.StdioTransport{})
		},
	}
}
