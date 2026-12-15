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
		Short: "Osamu: a CLI e o runner da sua product factory",
		Long: "Osamu orquestra agentes no fluxo de desenvolvimento.\n" +
			"Crie uma chave de API em Settings na tela, entre com `osamu login`\n" +
			"e ligue o runner com `osamu runner`.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetIn(in)
	root.SetOut(out)
	root.SetErr(errOut)
	root.AddCommand(
		loginCmd(s), logoutCmd(s), configCmd(s), projectCmd(s),
		cardCmd(s), runnerCmd(s), execCmd(s), modelsCmd(s),
	)
	return root
}
