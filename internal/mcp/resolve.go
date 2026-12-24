package mcp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// candidate é algo que o usuário pode citar por id ou por nome.
type candidate struct {
	id    int64
	names []string
}

// pick acha, entre as opções, a que o texto cita: o nome inteiro, o id ou, na falta, um
// pedaço do nome que só uma opção tem. Ambiguidade e ausência dão erros que listam as opções,
// para quem chama (uma pessoa ou um modelo) acertar na próxima.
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

func candidates[T any](items []T, f func(T) (int64, string)) []candidate {
	out := make([]candidate, len(items))
	for i, it := range items {
		id, name := f(it)
		out[i] = candidate{id: id, names: []string{name}}
	}
	return out
}

// resolveBoard devolve o quadro citado; sem citar, o único que existe.
func resolveBoard(ctx context.Context, b Backend, text string) (BoardView, error) {
	all, err := b.Boards(ctx)
	if err != nil {
		return BoardView{}, err
	}
	if strings.TrimSpace(text) == "" {
		switch len(all) {
		case 0:
			return BoardView{}, errors.New("there is no board yet: create one on the web app")
		case 1:
			return b.BoardView(ctx, all[0].ID)
		}
		names := make([]string, len(all))
		for i, x := range all {
			names[i] = fmt.Sprintf("%q (id %d)", x.Name, x.ID)
		}
		return BoardView{}, fmt.Errorf("choose a board with the board argument, options: %s", strings.Join(names, ", "))
	}
	id, err := pick("board", text, candidates(all, func(x Board) (int64, string) { return x.ID, x.Name }))
	if err != nil {
		return BoardView{}, err
	}
	return b.BoardView(ctx, id)
}

func (v BoardView) pickColumn(text string) (Column, error) {
	id, err := pick("column", text, candidates(v.Columns, func(c Column) (int64, string) { return c.ID, c.Name }))
	if err != nil {
		return Column{}, fmt.Errorf("board %q: %w", v.Board.Name, err)
	}
	for _, c := range v.Columns {
		if c.ID == id {
			return c, nil
		}
	}
	return Column{}, errors.New("column not found")
}

// nextColumn é a coluna depois da que contém o card.
func (v BoardView) nextColumn(columnID int64) (Column, error) {
	for i, c := range v.Columns {
		if c.ID != columnID {
			continue
		}
		if i == len(v.Columns)-1 {
			return Column{}, fmt.Errorf("%q is the last column of board %q", c.Name, v.Board.Name)
		}
		return v.Columns[i+1], nil
	}
	return Column{}, errors.New("the card's column is not on its board")
}

func (v BoardView) column(id int64) Column {
	for _, c := range v.Columns {
		if c.ID == id {
			return c
		}
	}
	return Column{ID: id}
}

// resolveProject acha o projeto citado. Sem citar, vale o do repositório onde o assistente foi aberto
// (folder é o origin normalizado dele, ou "" se a pasta não é um repositório). Um repositório que não
// está cadastrado nunca cai em outro projeto: o card iria para o lugar errado.
func resolveProject(ctx context.Context, b Backend, text, folder string) (Project, error) {
	all, err := b.Projects(ctx)
	if err != nil {
		return Project{}, err
	}
	if strings.TrimSpace(text) == "" {
		if folder != "" {
			if p, ok := projectOf(all, folder); ok {
				return p, nil
			}
			return Project{}, fmt.Errorf("the repository of this folder (%s) is not registered in Osamu: "+
				"ask the user to add it (Projects on the web app, or `osamu project add` inside the clone), then try again. "+
				"Do not use another project", folder)
		}
		switch len(all) {
		case 0:
			return Project{}, errors.New("there is no project yet: run `osamu project add` inside a clone")
		case 1:
			return all[0], nil
		}
		names := make([]string, len(all))
		for i, p := range all {
			names[i] = fmt.Sprintf("%q (id %d)", p.Name, p.ID)
		}
		return Project{}, fmt.Errorf("choose a project with the project argument, options: %s", strings.Join(names, ", "))
	}
	opts := make([]candidate, len(all))
	for i, p := range all {
		opts[i] = candidate{id: p.ID, names: []string{p.Name, p.Origin}}
	}
	id, err := pick("project", text, opts)
	if err != nil {
		return Project{}, err
	}
	for _, p := range all {
		if p.ID == id {
			return p, nil
		}
	}
	return Project{}, errors.New("project not found")
}

func projectOf(all []Project, origin string) (Project, bool) {
	for _, p := range all {
		if p.Origin == origin {
			return p, true
		}
	}
	return Project{}, false
}
