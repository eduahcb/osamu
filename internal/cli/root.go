package cli

import (
	"encoding/json"
	"io"

	"github.com/spf13/cobra"
)

// Version é a versão do binário. O goreleaser a preenche; num build comum fica "dev".
var Version = "dev"

// streams é por onde os comandos leem e escrevem; os testes trocam por buffers.
type streams struct {
	in  io.Reader
	out io.Writer
	err io.Writer
}

// json imprime um valor como JSON indentado.
func (s streams) json(v any) error {
	enc := json.NewEncoder(s.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// Execute roda o comando com os argumentos dados.
func Execute(in io.Reader, out, errOut io.Writer, args []string) error {
	root := NewRoot(in, out, errOut)
	root.SetArgs(args)
	return root.Execute()
}

// NewRoot monta o comando "osamu" e seus subcomandos.
func NewRoot(in io.Reader, out, errOut io.Writer) *cobra.Command {
	s := streams{in: in, out: out, err: errOut}
	root := &cobra.Command{
		Use:   "osamu",
		Short: "Osamu: the CLI and the runner of your product factory",
		Long: "Osamu orchestrates agents in your development flow.\n" +
			"Run `osamu init` once to sign in, set up the provider and start the runner.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetIn(in)
	root.SetOut(out)
	root.SetErr(errOut)
	root.AddCommand(
		initCmd(s), loginCmd(s), logoutCmd(s), configCmd(s), providerCmd(s), projectCmd(s),
		mcpCmd(s), runnerCmd(s), execCmd(s),
	)
	return root
}
