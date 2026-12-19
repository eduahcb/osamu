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
	cmd := &cobra.Command{Use: "project", Short: "Projects (git repositories)"}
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
		Use:   "add [folder]",
		Short: "Register the current folder's repository and link the project to this clone",
		Long: "Reads the repository's `origin`, registers the project on the server (or reuses the existing one)\n" +
			"and records in ~/.osamu/projects.json that this clone is the project's folder.\n" +
			"The ssh and https forms of the same URL are the same project.",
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
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	cmd.Flags().BoolVar(&force, "force", false, "replace the folder of a project that already has another clone")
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
