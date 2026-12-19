package tui

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// plain tira as cores de uma tela, para os testes lerem só o texto.
func plain(m tea.Model) string { return ansi.ReplaceAllString(m.View().Content, "") }

// press digita as teclas, depois de fazer o que o programa faz ao abrir (o foco do campo).
func press(m tea.Model, keys ...string) tea.Model {
	m.Init()
	for _, k := range keys {
		var msg tea.KeyPressMsg
		switch k {
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEscape}
		case "up":
			msg = tea.KeyPressMsg{Code: tea.KeyUp}
		case "down":
			msg = tea.KeyPressMsg{Code: tea.KeyDown}
		case "ctrl+c":
			msg = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
		default:
			for _, r := range k {
				m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
			}
			continue
		}
		m, _ = m.Update(msg)
	}
	return m
}

func TestInputTypesValidatesAndUsesTheDefault(t *testing.T) {
	m := newInput("API key", InputOptions{
		Validate: func(v string) error {
			if !strings.HasPrefix(v, "osu_") {
				return errors.New("a key starts with osu_")
			}
			return nil
		},
	})
	press(m, "abc", "enter")
	if m.finished || !strings.Contains(plain(m), "a key starts with osu_") {
		t.Fatalf("an invalid value must show the error and stay:\n%s", plain(m))
	}
	// Digitar de novo limpa o erro; o valor errado continua no campo, então apaga-se tudo.
	m.input.SetValue("")
	press(m, "osu_123", "enter")
	if !m.finished || m.value != "osu_123" {
		t.Fatalf("value = %q, finished %v", m.value, m.finished)
	}

	d := newInput("Server", InputOptions{Default: "http://localhost:8080"})
	press(d, "enter")
	if d.value != "http://localhost:8080" {
		t.Fatalf("default = %q", d.value)
	}
}

func TestSecretInputIsMasked(t *testing.T) {
	m := newInput("API key", InputOptions{Secret: true})
	press(m, "supersecret")
	if view := plain(m); strings.Contains(view, "supersecret") {
		t.Fatalf("the secret is on screen:\n%s", view)
	}
}

func TestSelectMovesFiltersAndPicks(t *testing.T) {
	options := []Option{{Label: "Gemini", Value: "gemini"}, {Label: "OpenAI", Value: "openai"}, {Label: "Ollama", Value: "ollama", Hint: "local"}}
	m := newSelect("Provider", options, SelectOptions{Selected: "openai", Filter: true})
	if m.cursor != 1 {
		t.Fatalf("the current value must start selected, cursor = %d", m.cursor)
	}
	press(m, "down", "enter")
	if m.value != "ollama" {
		t.Fatalf("value = %q", m.value)
	}

	f := newSelect("Provider", options, SelectOptions{Filter: true})
	press(f, "open")
	if len(f.shown) != 1 || f.all[f.shown[0]].Value != "openai" {
		t.Fatalf("filter = %v", f.shown)
	}
	if view := plain(f); !strings.Contains(view, "OpenAI") || strings.Contains(view, "Gemini") {
		t.Fatalf("view:\n%s", view)
	}
	press(f, "enter")
	if f.value != "openai" {
		t.Fatalf("filtered pick = %q", f.value)
	}

	none := newSelect("Provider", options, SelectOptions{Filter: true})
	press(none, "zzz", "enter")
	if none.finished || !strings.Contains(plain(none), "no match") {
		t.Fatal("an empty list cannot be confirmed")
	}
}

func TestSelectScrollsLongLists(t *testing.T) {
	var options []Option
	for i := 0; i < 30; i++ {
		options = append(options, Option{Label: strings.Repeat("m", i+1), Value: strings.Repeat("m", i+1)})
	}
	m := newSelect("Model", options, SelectOptions{Selected: options[20].Value})
	lines := strings.Split(plain(m), "\n")
	has := func(label string) bool {
		for _, l := range lines {
			if strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "›")) == label {
				return true
			}
		}
		return false
	}
	if !has(options[20].Label) || has(options[0].Label) {
		t.Fatalf("the window must follow the selection:\n%s", plain(m))
	}
	if len(lines) > visibleRows+4 {
		t.Fatalf("%d lines: the list is not windowed", len(lines))
	}
}

func TestEscCancels(t *testing.T) {
	for name, m := range map[string]tea.Model{
		"input":   newInput("x", InputOptions{}),
		"select":  newSelect("x", []Option{{Label: "a", Value: "a"}}, SelectOptions{}),
		"confirm": &confirmModel{label: "x"},
	} {
		press(m, "esc")
		cancelled := false
		switch r := m.(type) {
		case *inputModel:
			cancelled = r.cancelled
		case *selectModel:
			cancelled = r.cancelled
		case *confirmModel:
			cancelled = r.cancelled
		}
		if !cancelled {
			t.Errorf("%s: esc did not cancel", name)
		}
	}
}

func TestConfirmKeys(t *testing.T) {
	for _, c := range []struct {
		def  bool
		key  string
		want bool
	}{{true, "enter", true}, {false, "enter", false}, {false, "y", true}, {true, "n", false}} {
		m := &confirmModel{label: "ok?", def: c.def}
		press(m, c.key)
		if m.value != c.want || !m.finished {
			t.Errorf("default %v, key %q = %v", c.def, c.key, m.value)
		}
	}
}

func TestScriptAnswersInOrder(t *testing.T) {
	s := &Script{Answers: []string{"", "ollama", "y", Cancel}}
	if v, err := s.Input("Server", InputOptions{Default: "http://x"}); err != nil || v != "http://x" {
		t.Fatalf("input = %q, %v", v, err)
	}
	opts := []Option{{Value: "gemini"}, {Value: "ollama"}}
	if v, err := s.Select("Provider", opts, SelectOptions{}); err != nil || v != "ollama" {
		t.Fatalf("select = %q, %v", v, err)
	}
	if ok, err := s.Confirm("Restart?", false); err != nil || !ok {
		t.Fatalf("confirm = %v, %v", ok, err)
	}
	if _, err := s.Input("Key", InputOptions{}); !errors.Is(err, ErrCancelled) {
		t.Fatalf("cancel = %v", err)
	}
	if _, err := s.Input("More", InputOptions{}); err == nil || !strings.Contains(err.Error(), "no answer left") {
		t.Fatalf("exhausted = %v", err)
	}
	if len(s.Asked) != 5 || s.Asked[1] != "Provider" {
		t.Fatalf("asked = %v", s.Asked)
	}
}

func TestNeverCannotAsk(t *testing.T) {
	var p Prompter = Never{}
	if _, err := p.Input("x", InputOptions{}); !errors.Is(err, ErrNoTerminal) {
		t.Fatalf("input = %v", err)
	}
	ran := false
	if err := p.Run(context.Background(), "work", func(context.Context) error { ran = true; return nil }); err != nil || !ran {
		t.Fatalf("run = %v, ran %v", err, ran)
	}
}

// Uma pergunta de verdade, de ponta a ponta: o Bubble Tea lê as teclas de um leitor e escreve num buffer.
func TestTerminalReadsKeystrokes(t *testing.T) {
	var out bytes.Buffer
	term := Terminal{In: strings.NewReader("my-model\r"), Out: &out}
	done := make(chan struct{})
	var got string
	var err error
	go func() {
		defer close(done)
		got, err = term.Input("Model name", InputOptions{})
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the prompt never returned")
	}
	if err != nil || got != "my-model" {
		t.Fatalf("got %q, %v", got, err)
	}
	if !strings.Contains(out.String(), "Model name") {
		t.Fatalf("no summary line in the output: %q", out.String())
	}
}

func TestTerminalRunShowsFailureAndSuccess(t *testing.T) {
	var out bytes.Buffer
	term := Terminal{In: strings.NewReader(""), Out: &out}
	if err := term.Run(context.Background(), "Checking", func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := term.Run(context.Background(), "Failing", func(context.Context) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(out.String(), "Checking") || !strings.Contains(out.String(), "Failing") {
		t.Fatalf("output: %q", out.String())
	}
}
