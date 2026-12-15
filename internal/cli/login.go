package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func loginCmd(s streams) *cobra.Command {
	var server, key string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Guarda a sua chave de API (criada em Settings)",
		Long: "Guarda a chave de API e o endereço do server em ~/.osamu/credentials (permissão 0600).\n" +
			"Sem --key, a chave é lida da entrada padrão.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			server, err := cleanServer(server)
			if err != nil {
				return err
			}
			if key == "" {
				fmt.Fprint(s.err, "API key: ")
				line, err := bufio.NewReader(s.in).ReadString('\n')
				if err != nil && line == "" {
					return errors.New("no API key given: pass --key or type it")
				}
				key = line
			}
			key = strings.TrimSpace(key)
			if key == "" {
				return errors.New("no API key given: pass --key or type it")
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()
			who, err := newAPI(Credentials{Server: server, Key: key}).me(ctx)
			if err != nil {
				return err
			}
			if err := SaveCredentials(Credentials{Server: server, Key: key}); err != nil {
				return err
			}
			if asJSON {
				return s.json(map[string]any{"server": server, "user": who})
			}
			fmt.Fprintf(s.out, "Logged in to %s as %s <%s>\n", server, who.Name, who.Email)
			return nil
		},
	}
	cmd.Flags().StringVar(&server, "server", DefaultServer, "endereço do server")
	cmd.Flags().StringVar(&key, "key", "", "a chave de API (osu_...)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "saída em JSON")
	return cmd
}

func logoutCmd(s streams) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Apaga a chave guardada nesta máquina",
		Long: "Apaga ~/.osamu/credentials. A chave continua valendo no server:\n" +
			"para invalidá-la, revogue em Settings.",
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			removed, err := RemoveCredentials()
			if err != nil {
				return err
			}
			if asJSON {
				return s.json(map[string]any{"removed": removed})
			}
			if removed {
				fmt.Fprintln(s.out, "Logged out. The key still works until you revoke it in Settings.")
			} else {
				fmt.Fprintln(s.out, "You were not logged in.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "saída em JSON")
	return cmd
}

// session lê a chave guardada, ou explica o que fazer.
func session() (*apiClient, error) {
	c, err := LoadCredentials()
	if err != nil {
		return nil, err
	}
	return newAPI(c), nil
}
