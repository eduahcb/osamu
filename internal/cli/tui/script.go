package tui

import (
	"context"
	"fmt"
	"strings"
)

// Cancel, como resposta de um Script, faz a pergunta devolver ErrCancelled.
const Cancel = "\x00cancel"

// Script responde às perguntas com uma lista pronta, na ordem. É o Prompter dos testes.
// Uma resposta vazia usa o padrão da pergunta; "y" e "n" respondem as confirmações.
type Script struct {
	Answers []string
	Asked   []string // os rótulos já perguntados, para os testes conferirem
}

func (s *Script) next(label string) (string, error) {
	s.Asked = append(s.Asked, label)
	if len(s.Answers) == 0 {
		return "", fmt.Errorf("script: no answer left for %q", label)
	}
	a := s.Answers[0]
	s.Answers = s.Answers[1:]
	if a == Cancel {
		return "", ErrCancelled
	}
	return a, nil
}

func (s *Script) Input(label string, o InputOptions) (string, error) {
	a, err := s.next(label)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(a) == "" {
		a = o.Default
	}
	a = strings.TrimSpace(a)
	if o.Validate != nil {
		if err := o.Validate(a); err != nil {
			return "", fmt.Errorf("script: %q: %w", label, err)
		}
	}
	return a, nil
}

func (s *Script) Select(label string, options []Option, o SelectOptions) (string, error) {
	a, err := s.next(label)
	if err != nil {
		return "", err
	}
	if a == "" {
		a = o.Selected
	}
	for _, opt := range options {
		if opt.Value == a {
			return a, nil
		}
	}
	return "", fmt.Errorf("script: %q: %q is not one of the options", label, a)
}

func (s *Script) Confirm(label string, def bool) (bool, error) {
	a, err := s.next(label)
	if err != nil {
		return false, err
	}
	switch strings.ToLower(a) {
	case "":
		return def, nil
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	}
	return false, fmt.Errorf("script: %q: answer y or n, got %q", label, a)
}

func (s *Script) Run(ctx context.Context, title string, fn func(context.Context) error) error {
	s.Asked = append(s.Asked, "run: "+title)
	return fn(ctx)
}
