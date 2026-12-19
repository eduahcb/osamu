package tui

import (
	"context"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Terminal faz as perguntas de verdade, no terminal, com Bubble Tea. Cada pergunta é um
// programa curto; ao terminar, ela deixa uma linha de resumo e a tela segue para a próxima.
type Terminal struct {
	In  io.Reader
	Out io.Writer
}

var (
	accent = lipgloss.NewStyle().Foreground(lipgloss.Color("#C084FC")).Bold(true)
	dim    = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B8B9A"))
	good   = lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80"))
	bad    = lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171"))
)

func (t Terminal) run(ctx context.Context, m tea.Model) (tea.Model, error) {
	return tea.NewProgram(m, tea.WithInput(t.In), tea.WithOutput(t.Out), tea.WithContext(ctx)).Run()
}

// done deixa a linha de resumo de uma pergunta respondida.
func (t Terminal) done(label, value string) {
	line := good.Render("✔") + " " + label
	if value != "" {
		line += "  " + dim.Render(value)
	}
	_, _ = lipgloss.Fprintln(t.Out, line)
}

func (t Terminal) Input(label string, o InputOptions) (string, error) {
	m := newInput(label, o)
	final, err := t.run(context.Background(), m)
	if err != nil {
		return "", err
	}
	res := final.(*inputModel)
	if res.cancelled {
		return "", ErrCancelled
	}
	shown := res.value
	if o.Secret {
		shown = "••••••••"
	}
	t.done(label, shown)
	return res.value, nil
}

func (t Terminal) Select(label string, options []Option, o SelectOptions) (string, error) {
	m := newSelect(label, options, o)
	final, err := t.run(context.Background(), m)
	if err != nil {
		return "", err
	}
	res := final.(*selectModel)
	if res.cancelled {
		return "", ErrCancelled
	}
	shown := res.value
	for _, opt := range options {
		if opt.Value == res.value {
			shown = opt.Label
		}
	}
	t.done(label, shown)
	return res.value, nil
}

func (t Terminal) Confirm(label string, def bool) (bool, error) {
	m := &confirmModel{label: label, def: def}
	final, err := t.run(context.Background(), m)
	if err != nil {
		return false, err
	}
	res := final.(*confirmModel)
	if res.cancelled {
		return false, ErrCancelled
	}
	answer := "no"
	if res.value {
		answer = "yes"
	}
	t.done(label, answer)
	return res.value, nil
}

func (t Terminal) Run(ctx context.Context, title string, fn func(context.Context) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := newSpinner(ctx, cancel, title, fn)
	final, err := t.run(ctx, m)
	if err != nil {
		return err
	}
	res := final.(*spinModel)
	switch {
	case res.cancelled:
		return ErrCancelled
	case res.err != nil:
		_, _ = lipgloss.Fprintln(t.Out, bad.Render("✘")+" "+title)
		return res.err
	}
	t.done(title, "")
	return nil
}

func help(parts ...string) string { return dim.Render(strings.Join(parts, " · ")) }
