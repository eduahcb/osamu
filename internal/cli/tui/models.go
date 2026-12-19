package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

// ---- campo de texto ----

type inputModel struct {
	label     string
	help      string
	def       string
	validate  func(string) error
	input     textinput.Model
	err       string
	value     string
	finished  bool
	cancelled bool
}

func newInput(label string, o InputOptions) *inputModel {
	ti := textinput.New()
	ti.Prompt = "› "
	ti.Placeholder = o.Placeholder
	if o.Default != "" && o.Placeholder == "" && !o.Secret {
		ti.Placeholder = o.Default
	}
	if o.Secret {
		ti.EchoMode = textinput.EchoPassword
	}
	ti.SetWidth(60)
	return &inputModel{label: label, help: o.Help, def: o.Default, validate: o.Validate, input: ti}
}

func (m *inputModel) Init() tea.Cmd { return m.input.Focus() }

func (m *inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "enter":
			value := strings.TrimSpace(m.input.Value())
			if value == "" {
				value = m.def
			}
			if m.validate != nil {
				if err := m.validate(value); err != nil {
					m.err = err.Error()
					return m, nil
				}
			}
			m.value, m.finished = value, true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		}
		m.err = ""
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *inputModel) View() tea.View {
	if m.finished || m.cancelled {
		return tea.NewView("")
	}
	var b strings.Builder
	b.WriteString(accent.Render("? ") + m.label + "\n")
	b.WriteString(m.input.View() + "\n")
	if m.err != "" {
		b.WriteString(bad.Render(m.err) + "\n")
	}
	if m.help != "" {
		b.WriteString(dim.Render(m.help) + "\n")
	}
	b.WriteString(help("enter confirm", "esc cancel") + "\n")
	return tea.NewView(b.String())
}

// ---- lista de escolha ----

const visibleRows = 8

type selectModel struct {
	label     string
	all       []Option
	filterOn  bool
	filter    textinput.Model
	shown     []int // posições de all que passam no filtro
	cursor    int
	offset    int
	value     string
	finished  bool
	cancelled bool
}

func newSelect(label string, options []Option, o SelectOptions) *selectModel {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "type to filter"
	ti.SetWidth(40)
	m := &selectModel{label: label, all: options, filterOn: o.Filter, filter: ti}
	m.refilter()
	for i, idx := range m.shown {
		if options[idx].Value == o.Selected {
			m.cursor = i
		}
	}
	m.scroll()
	return m
}

func (m *selectModel) refilter() {
	text := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	m.shown = m.shown[:0]
	for i, o := range m.all {
		if text == "" || strings.Contains(strings.ToLower(o.Label+" "+o.Hint+" "+o.Value), text) {
			m.shown = append(m.shown, i)
		}
	}
	m.cursor = max(0, min(m.cursor, len(m.shown)-1))
	m.scroll()
}

// scroll mantém o cursor dentro da janela de linhas visíveis.
func (m *selectModel) scroll() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+visibleRows {
		m.offset = m.cursor - visibleRows + 1
	}
	m.offset = max(0, m.offset)
}

func (m *selectModel) Init() tea.Cmd {
	if m.filterOn {
		return m.filter.Focus()
	}
	return nil
}

func (m *selectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "up", "ctrl+p":
		m.cursor = max(0, m.cursor-1)
		m.scroll()
	case "down", "ctrl+n":
		m.cursor = min(len(m.shown)-1, m.cursor+1)
		m.scroll()
	case "enter":
		if len(m.shown) > 0 {
			m.value, m.finished = m.all[m.shown[m.cursor]].Value, true
			return m, tea.Quit
		}
	case "ctrl+c", "esc":
		m.cancelled = true
		return m, tea.Quit
	default:
		if m.filterOn {
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.refilter()
			return m, cmd
		}
	}
	return m, nil
}

func (m *selectModel) View() tea.View {
	if m.finished || m.cancelled {
		return tea.NewView("")
	}
	var b strings.Builder
	b.WriteString(accent.Render("? ") + m.label + "\n")
	if m.filterOn {
		b.WriteString(m.filter.View() + "\n")
	}
	if len(m.shown) == 0 {
		b.WriteString(dim.Render("  no match") + "\n")
	}
	end := min(len(m.shown), m.offset+visibleRows)
	for i := m.offset; i < end; i++ {
		o := m.all[m.shown[i]]
		line := o.Label
		if o.Hint != "" {
			line += "  " + dim.Render(o.Hint)
		}
		if i == m.cursor {
			b.WriteString(accent.Render("› ") + line + "\n")
		} else {
			b.WriteString("  " + line + "\n")
		}
	}
	if hidden := len(m.shown) - end; hidden > 0 {
		b.WriteString(dim.Render(fmt.Sprintf("  … %d more", hidden)) + "\n")
	}
	hints := []string{"↑/↓ move", "enter select"}
	if m.filterOn {
		hints = append(hints, "type to filter")
	}
	b.WriteString(help(append(hints, "esc cancel")...) + "\n")
	return tea.NewView(b.String())
}

// ---- confirmação ----

type confirmModel struct {
	label     string
	def       bool
	value     bool
	finished  bool
	cancelled bool
}

func (m *confirmModel) Init() tea.Cmd { return nil }

func (m *confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch strings.ToLower(key.String()) {
		case "y":
			m.value, m.finished = true, true
			return m, tea.Quit
		case "n":
			m.value, m.finished = false, true
			return m, tea.Quit
		case "enter":
			m.value, m.finished = m.def, true
			return m, tea.Quit
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *confirmModel) View() tea.View {
	if m.finished || m.cancelled {
		return tea.NewView("")
	}
	choice := "y/N"
	if m.def {
		choice = "Y/n"
	}
	return tea.NewView(accent.Render("? ") + m.label + " " + dim.Render("("+choice+")") + "\n")
}

// ---- espera ----

type spinModel struct {
	title     string
	spin      spinner.Model
	ctx       context.Context
	cancel    context.CancelFunc
	fn        func(context.Context) error
	err       error
	finished  bool
	cancelled bool
}

type workDone struct{ err error }

func newSpinner(ctx context.Context, cancel context.CancelFunc, title string, fn func(context.Context) error) *spinModel {
	return &spinModel{title: title, spin: spinner.New(spinner.WithSpinner(spinner.Dot)), ctx: ctx, cancel: cancel, fn: fn}
}

func (m *spinModel) Init() tea.Cmd {
	work := func() tea.Msg { return workDone{err: m.fn(m.ctx)} }
	return tea.Batch(m.spin.Tick, work)
}

func (m *spinModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case workDone:
		m.err, m.finished = msg.err, true
		return m, tea.Quit
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			// Espera o trabalho terminar: ele recebe o cancelamento pelo contexto.
			m.cancelled = true
			m.cancel()
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *spinModel) View() tea.View {
	if m.finished {
		return tea.NewView("")
	}
	return tea.NewView(m.spin.View() + " " + m.title + "\n")
}
