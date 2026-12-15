package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/gitorigin"
	"github.com/eduahcb/osamu/internal/runner/projects"
)

func projectCmd(s streams) *cobra.Command {
	cmd := &cobra.Command{Use: "project", Short: "Projetos (repositórios git)"}
	cmd.AddCommand(projectAddCmd(s))
	return cmd
}

type project struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Origin string `json:"origin"`
}

func projectAddCmd(s streams) *cobra.Command {
	var asJSON, force bool
	cmd := &cobra.Command{
		Use:   "add [pasta]",
		Short: "Cadastra o repositório da pasta atual e liga o projeto a este clone",
		Long: "Lê o `origin` do repositório, cadastra o projeto no server (ou reaproveita o que já existe)\n" +
			"e anota em ~/.osamu/projects.json que este clone é a pasta do projeto.\n" +
			"As formas ssh e https da mesma URL são o mesmo projeto.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			folder := "."
			if len(args) == 1 {
				folder = args[0]
			}
			abs, err := filepath.Abs(folder)
			if err != nil {
				return err
			}
			if abs, err = filepath.EvalSymlinks(abs); err != nil {
				return fmt.Errorf("folder: %w", err)
			}
			api, err := session()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()

			raw, err := projects.RawOrigin(ctx, abs)
			if err != nil {
				return err
			}
			origin, err := gitorigin.Normalize(raw)
			if err != nil {
				return fmt.Errorf("the origin of %s is not usable: %w", abs, err)
			}
			home, err := Home()
			if err != nil {
				return err
			}
			local := projects.Map{Home: home}
			// Outra pasta já é o clone deste projeto: trocar de clone é uma escolha sua.
			if other, err := local.Folder(ctx, origin); err == nil && other != abs && !force {
				return fmt.Errorf("%s is already registered at %s; use --force to use this folder instead", origin, other)
			}

			created := true
			var p project
			status, err := api.do(ctx, http.MethodPost, "/projects", map[string]string{"origin": raw}, &p)
			var apiErr *apiError
			if errors.As(err, &apiErr) && status == http.StatusConflict {
				created, err = false, findProject(ctx, api, origin, &p)
			}
			if err != nil {
				return err
			}
			if _, err := local.Add(ctx, abs); err != nil {
				return err
			}
			if asJSON {
				return s.json(map[string]any{"id": p.ID, "name": p.Name, "origin": p.Origin, "folder": abs, "created": created})
			}
			verb := "Registered"
			if !created {
				verb = "Already registered"
			}
			fmt.Fprintf(s.out, "%s %s (%s)\n  folder: %s\n", verb, p.Name, p.Origin, abs)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "saída em JSON")
	cmd.Flags().BoolVar(&force, "force", false, "troca a pasta de um projeto que já tem outro clone")
	return cmd
}

// findProject acha no server o projeto já cadastrado com este origin.
func findProject(ctx context.Context, api *apiClient, origin string, into *project) error {
	var all []project
	if _, err := api.do(ctx, http.MethodGet, "/projects", nil, &all); err != nil {
		return err
	}
	for _, p := range all {
		if p.Origin == origin {
			*into = p
			return nil
		}
	}
	return fmt.Errorf("the server says %s exists but did not list it", origin)
}
