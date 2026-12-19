package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/eduahcb/osamu/internal/gitorigin"
	"github.com/eduahcb/osamu/internal/runner/projects"
)

// Os tipos abaixo são a resposta do server. Os de saída (cardJSON, cardRow) são o
// contrato da opção --json, documentado em docs/guia.md: não mude os nomes à toa.

type board struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type column struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Cards []card `json:"cards"`
}

type card struct {
	ID          int64     `json:"id"`
	BoardID     int64     `json:"board_id"`
	ColumnID    int64     `json:"column_id"`
	ProjectID   int64     `json:"project_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Position    int       `json:"position"`
	PRURL       string    `json:"pr_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type run struct {
	ID         int64      `json:"id"`
	CardID     int64      `json:"card_id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	Review     string     `json:"review"`
	Error      string     `json:"error"`
	Turns      int        `json:"turns"`
	Tokens     int        `json:"tokens"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

type boardView struct {
	Board   board    `json:"board"`
	Columns []column `json:"columns"`
	Runs    []run    `json:"runs"` // a mais recente de cada card
}

// latestRun é a execução mais recente do card, ou nil se ele nunca rodou.
func (v boardView) latestRun(cardID int64) *run {
	for i := range v.Runs {
		if v.Runs[i].CardID == cardID {
			return &v.Runs[i]
		}
	}
	return nil
}

func (v boardView) columnOf(c card) column {
	for _, col := range v.Columns {
		if col.ID == c.ColumnID {
			return col
		}
	}
	return column{ID: c.ColumnID}
}

// ---- a saída --json ----

type refJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type runJSON struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"` // queued, running, succeeded, failed ou canceled
	Review     string     `json:"review"` // "", pending, approved ou rejected
	Error      string     `json:"error"`
	Turns      int        `json:"turns"`
	Tokens     int        `json:"tokens"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// cardJSON é a saída de `card show` e `card create`/`move`.
type cardJSON struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Board       refJSON   `json:"board"`
	Column      refJSON   `json:"column"`
	Project     refJSON   `json:"project"`
	Position    int       `json:"position"` // começa em 1
	PRURL       string    `json:"pr_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Run         *runJSON  `json:"run"` // null se o card nunca rodou
	Origin      string    `json:"project_origin"`
}

// cardRow é um item de `card list`.
type cardRow struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Column   string  `json:"column"`
	Project  string  `json:"project"`
	Position int     `json:"position"` // começa em 1
	Status   *string `json:"status"`   // status da última execução; null se nunca rodou
	Review   *string `json:"review"`   // null se não há revisão
}

func toRunJSON(r *run) *runJSON {
	if r == nil {
		return nil
	}
	return &runJSON{ID: r.ID, Kind: r.Kind, Status: r.Status, Review: r.Review, Error: r.Error,
		Turns: r.Turns, Tokens: r.Tokens, CreatedAt: r.CreatedAt, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt}
}

func cardCmd(s streams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "card",
		Short: "Cards on the boards: create, move, show and list",
		Long: "Talks to the server with your API key. A board, column or project can be given by name or by id.\n" +
			"Every command accepts --json; the fields are documented in docs/guia.md.",
	}
	cmd.AddCommand(cardCreateCmd(s), cardMoveCmd(s), cardShowCmd(s), cardListCmd(s))
	return cmd
}

// ---- resolver nomes ----

// candidate é algo que o usuário pode citar por id ou por nome.
type candidate struct {
	id    int64
	names []string
}

// pick acha, entre as opções, a que o texto cita: o id, o nome inteiro ou, na falta, um
// pedaço do nome que só uma opção tem. Ambiguidade e ausência dão erros que listam as opções.
func pick(what, text string, options []candidate) (int64, error) {
	text = strings.TrimSpace(text)
	lower := strings.ToLower(text)
	var exact, partial []candidate
	for _, o := range options {
		for _, n := range o.names {
			switch {
			case strings.EqualFold(n, text):
				exact = append(exact, o)
			case lower != "" && strings.Contains(strings.ToLower(n), lower):
				partial = append(partial, o)
			default:
				continue
			}
			break
		}
	}
	list := func(c []candidate) string {
		parts := make([]string, len(c))
		for i, o := range c {
			parts[i] = fmt.Sprintf("%q (id %d)", o.names[0], o.id)
		}
		return strings.Join(parts, ", ")
	}
	if len(exact) == 1 {
		return exact[0].id, nil
	}
	if len(exact) > 1 {
		return 0, fmt.Errorf("%s %q is ambiguous, use the id: %s", what, text, list(exact))
	}
	if id, err := strconv.ParseInt(text, 10, 64); err == nil {
		for _, o := range options {
			if o.id == id {
				return id, nil
			}
		}
	}
	if len(partial) == 1 {
		return partial[0].id, nil
	}
	if len(partial) > 1 {
		return 0, fmt.Errorf("%s %q is ambiguous, use the full name or the id: %s", what, text, list(partial))
	}
	if len(options) == 0 {
		return 0, fmt.Errorf("there is no %s yet", what)
	}
	return 0, fmt.Errorf("no %s matches %q, options: %s", what, text, list(options))
}

func (a *apiClient) boards(ctx context.Context) ([]board, error) {
	var all []board
	for page := 1; ; page++ {
		var out struct {
			Items    []board `json:"items"`
			Total    int64   `json:"total"`
			PageSize int     `json:"page_size"`
		}
		if _, err := a.do(ctx, http.MethodGet, fmt.Sprintf("/boards?page=%d", page), nil, &out); err != nil {
			return nil, err
		}
		all = append(all, out.Items...)
		if len(out.Items) == 0 || int64(len(all)) >= out.Total {
			return all, nil
		}
	}
}

func (a *apiClient) view(ctx context.Context, boardID int64) (boardView, error) {
	var v boardView
	_, err := a.do(ctx, http.MethodGet, fmt.Sprintf("/boards/%d", boardID), nil, &v)
	return v, err
}

func (a *apiClient) projects(ctx context.Context) ([]project, error) {
	var all []project
	_, err := a.do(ctx, http.MethodGet, "/projects", nil, &all)
	return all, err
}

func (a *apiClient) card(ctx context.Context, id int64) (card, error) {
	var c card
	_, err := a.do(ctx, http.MethodGet, fmt.Sprintf("/cards/%d", id), nil, &c)
	return c, err
}

// resolveBoard devolve o quadro citado; sem citar, o único que existe.
func resolveBoard(ctx context.Context, a *apiClient, text string) (boardView, error) {
	all, err := a.boards(ctx)
	if err != nil {
		return boardView{}, err
	}
	var id int64
	if text == "" {
		if len(all) != 1 {
			if len(all) == 0 {
				return boardView{}, errors.New("there is no board yet: create one on the web app")
			}
			names := make([]string, len(all))
			for i, b := range all {
				names[i] = fmt.Sprintf("%q (id %d)", b.Name, b.ID)
			}
			return boardView{}, fmt.Errorf("choose a board with --board, options: %s", strings.Join(names, ", "))
		}
		id = all[0].ID
	} else if id, err = pick("board", text, toCandidates(all, func(b board) (int64, string) { return b.ID, b.Name })); err != nil {
		return boardView{}, err
	}
	return a.view(ctx, id)
}

func toCandidates[T any](items []T, f func(T) (int64, string)) []candidate {
	out := make([]candidate, len(items))
	for i, it := range items {
		id, name := f(it)
		out[i] = candidate{id: id, names: []string{name}}
	}
	return out
}

func (v boardView) pickColumn(text string) (column, error) {
	id, err := pick("column", text, toCandidates(v.Columns, func(c column) (int64, string) { return c.ID, c.Name }))
	if err != nil {
		return column{}, fmt.Errorf("board %q: %w", v.Board.Name, err)
	}
	for _, c := range v.Columns {
		if c.ID == id {
			return c, nil
		}
	}
	return column{}, errors.New("column not found")
}

func pickProject(all []project, text string) (project, error) {
	opts := make([]candidate, len(all))
	for i, p := range all {
		opts[i] = candidate{id: p.ID, names: []string{p.Name, p.Origin}}
	}
	id, err := pick("project", text, opts)
	if err != nil {
		return project{}, err
	}
	for _, p := range all {
		if p.ID == id {
			return p, nil
		}
	}
	return project{}, errors.New("project not found")
}

// projectOfThisClone acha o projeto do repositório em que o comando roda.
func projectOfThisClone(ctx context.Context, all []project) (project, error) {
	raw, err := projects.RawOrigin(ctx, ".")
	if err != nil {
		return project{}, errors.New("no project given: pass --project, or run this inside the clone of a registered project")
	}
	origin, err := gitorigin.Normalize(raw)
	if err != nil {
		return project{}, fmt.Errorf("the origin of this folder is not usable: %w", err)
	}
	for _, p := range all {
		if p.Origin == origin {
			return p, nil
		}
	}
	return project{}, fmt.Errorf("%s is not registered: run `osamu project add` first", origin)
}

func parseCardID(text string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(text), "#"), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%q is not a card id", text)
	}
	return id, nil
}

// describe monta a saída de um card já com os nomes.
func describe(v boardView, c card, all []project) cardJSON {
	col := v.columnOf(c)
	out := cardJSON{
		ID: c.ID, Title: c.Title, Description: c.Description,
		Board:    refJSON{ID: v.Board.ID, Name: v.Board.Name},
		Column:   refJSON{ID: col.ID, Name: col.Name},
		Position: c.Position + 1, PRURL: c.PRURL, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		Run: toRunJSON(v.latestRun(c.ID)),
	}
	for _, p := range all {
		if p.ID == c.ProjectID {
			out.Project, out.Origin = refJSON{ID: p.ID, Name: p.Name}, p.Origin
		}
	}
	return out
}

func printCard(s streams, c cardJSON) {
	fmt.Fprintf(s.out, "#%d %s\n", c.ID, c.Title)
	fmt.Fprintf(s.out, "  board:   %s\n  column:  %s (position %d)\n  project: %s\n", c.Board.Name, c.Column.Name, c.Position, c.Project.Name)
	fmt.Fprintf(s.out, "  run:     %s\n", describeRun(c.Run))
	if c.PRURL != "" {
		fmt.Fprintf(s.out, "  pr:      %s\n", c.PRURL)
	}
	if c.Description != "" {
		fmt.Fprintf(s.out, "\n%s\n", c.Description)
	}
}

func describeRun(r *runJSON) string {
	if r == nil {
		return "none yet"
	}
	text := r.Status
	if r.Review == "pending" {
		text += ", waiting for your review"
	} else if r.Review != "" {
		text += ", review " + r.Review
	}
	if r.Error != "" {
		text += ": " + r.Error
	}
	return text
}

// ---- os comandos ----

func cardCreateCmd(s streams) *cobra.Command {
	var boardFlag, columnFlag, projectFlag, description string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "create <title>",
		Short: "Create a card",
		Long: "Creates the card in a column. Without --board it uses the only board there is; without --column, the first column;\n" +
			"without --project, the project of the clone where the command runs. Entering a column with an agent queues the card.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			api, err := session()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()

			v, err := resolveBoard(ctx, api, boardFlag)
			if err != nil {
				return err
			}
			if len(v.Columns) == 0 {
				return fmt.Errorf("board %q has no columns yet", v.Board.Name)
			}
			col := v.Columns[0]
			if columnFlag != "" {
				if col, err = v.pickColumn(columnFlag); err != nil {
					return err
				}
			}
			all, err := api.projects(ctx)
			if err != nil {
				return err
			}
			var proj project
			if projectFlag != "" {
				proj, err = pickProject(all, projectFlag)
			} else {
				proj, err = projectOfThisClone(ctx, all)
			}
			if err != nil {
				return err
			}

			var created card
			body := map[string]any{"title": args[0], "description": description, "project_id": proj.ID}
			if _, err := api.do(ctx, http.MethodPost, fmt.Sprintf("/columns/%d/cards", col.ID), body, &created); err != nil {
				return err
			}
			// O quadro de novo: a execução que o card pode ter colocado na fila vem junto.
			if v, err = api.view(ctx, v.Board.ID); err != nil {
				return err
			}
			out := describe(v, created, all)
			if asJSON {
				return s.json(out)
			}
			fmt.Fprint(s.out, "Created ")
			printCard(s, out)
			return nil
		},
	}
	cmd.Flags().StringVarP(&boardFlag, "board", "b", "", "board (name or id)")
	cmd.Flags().StringVarP(&columnFlag, "column", "c", "", "column (name or id); default: the first one")
	cmd.Flags().StringVarP(&projectFlag, "project", "p", "", "project (name, origin or id); default: the current clone's")
	cmd.Flags().StringVarP(&description, "description", "d", "", "card description")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func cardMoveCmd(s streams) *cobra.Command {
	var columnFlag string
	var position int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "move <id>",
		Short: "Move a card to another column (and position)",
		Long: "The column is one of the card's board. --position starts at 1 (the top); without it the card goes to the end.\n" +
			"Entering a column with an agent queues the card; a card with a run in progress cannot change column.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseCardID(args[0])
			if err != nil {
				return err
			}
			if columnFlag == "" {
				return errors.New("--column is required")
			}
			if cmd.Flags().Changed("position") && position < 1 {
				return errors.New("--position starts at 1")
			}
			api, err := session()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()

			c, err := api.card(ctx, id)
			if err != nil {
				return err
			}
			v, err := api.view(ctx, c.BoardID)
			if err != nil {
				return err
			}
			col, err := v.pickColumn(columnFlag)
			if err != nil {
				return err
			}
			// O server limita a posição ao fim da coluna.
			at := 1 << 30
			if cmd.Flags().Changed("position") {
				at = position - 1
			}
			body := map[string]any{"column_id": col.ID, "position": at}
			if _, err := api.do(ctx, http.MethodPost, fmt.Sprintf("/cards/%d/move", id), body, &c); err != nil {
				return err
			}
			if v, err = api.view(ctx, c.BoardID); err != nil {
				return err
			}
			all, err := api.projects(ctx)
			if err != nil {
				return err
			}
			out := describe(v, c, all)
			if asJSON {
				return s.json(out)
			}
			fmt.Fprintf(s.out, "Moved #%d to %s\n", c.ID, out.Column.Name)
			return nil
		},
	}
	cmd.Flags().StringVarP(&columnFlag, "column", "c", "", "destination column (name or id)")
	cmd.Flags().IntVar(&position, "position", 0, "position in the column, from 1; default: the end")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func cardShowCmd(s streams) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Show a card's column and run state",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseCardID(args[0])
			if err != nil {
				return err
			}
			api, err := session()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()

			c, err := api.card(ctx, id)
			if err != nil {
				return err
			}
			v, err := api.view(ctx, c.BoardID)
			if err != nil {
				return err
			}
			all, err := api.projects(ctx)
			if err != nil {
				return err
			}
			out := describe(v, c, all)
			if asJSON {
				return s.json(out)
			}
			printCard(s, out)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func cardListCmd(s streams) *cobra.Command {
	var boardFlag, columnFlag, statusFlag string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the cards of a board, with column and state",
		Long: "Without --board it uses the only board there is. --status filters by the last run\n" +
			"(queued, running, succeeded, failed, canceled) or by none, for cards that never ran.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			api, err := session()
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 30*time.Second)
			defer cancel()

			v, err := resolveBoard(ctx, api, boardFlag)
			if err != nil {
				return err
			}
			var only *column
			if columnFlag != "" {
				col, err := v.pickColumn(columnFlag)
				if err != nil {
					return err
				}
				only = &col
			}
			all, err := api.projects(ctx)
			if err != nil {
				return err
			}
			names := map[int64]string{}
			for _, p := range all {
				names[p.ID] = p.Name
			}

			rows := []cardRow{}
			for _, col := range v.Columns {
				if only != nil && only.ID != col.ID {
					continue
				}
				for _, c := range col.Cards {
					row := cardRow{ID: c.ID, Title: c.Title, Column: col.Name, Project: names[c.ProjectID], Position: c.Position + 1}
					if r := v.latestRun(c.ID); r != nil {
						row.Status = &r.Status
						if r.Review != "" {
							row.Review = &r.Review
						}
					}
					if statusFlag != "" && !matchesStatus(row.Status, statusFlag) {
						continue
					}
					rows = append(rows, row)
				}
			}
			if asJSON {
				return s.json(map[string]any{"board": refJSON{ID: v.Board.ID, Name: v.Board.Name}, "cards": rows})
			}
			if len(rows) == 0 {
				fmt.Fprintf(s.out, "No cards on %s.\n", v.Board.Name)
				return nil
			}
			tw := tabwriter.NewWriter(s.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tCOLUMN\tSTATUS\tPROJECT\tTITLE")
			for _, r := range rows {
				status := "-"
				if r.Status != nil {
					status = *r.Status
					if r.Review != nil && *r.Review == "pending" {
						status += " (review)"
					}
				}
				fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", r.ID, r.Column, status, r.Project, r.Title)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().StringVarP(&boardFlag, "board", "b", "", "board (name or id)")
	cmd.Flags().StringVarP(&columnFlag, "column", "c", "", "only the cards of this column")
	cmd.Flags().StringVar(&statusFlag, "status", "", "only the cards with this run state")
	cmd.Flags().BoolVar(&asJSON, "json", false, "output as JSON")
	return cmd
}

func matchesStatus(have *string, want string) bool {
	if want == "none" {
		return have == nil
	}
	return have != nil && *have == want
}
