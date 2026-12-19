// Package tui são as telas de pergunta da CLI, feitas com Bubble Tea. Elas ficam atrás de uma
// interface (Prompter) para a lógica do `osamu init` e do `osamu models` rodar também sem
// terminal: nos scripts, nos testes e quando a saída não é um terminal.
package tui

import (
	"context"
	"errors"
	"io"
	"os"

	"golang.org/x/term"
)

var (
	// ErrCancelled: a pessoa desistiu (Ctrl+C ou Esc).
	ErrCancelled = errors.New("cancelled")
	// ErrNoTerminal: a pergunta precisa de um terminal e não há um.
	ErrNoTerminal = errors.New("no terminal to ask on")
)

// Option é uma linha de uma lista de escolha.
type Option struct {
	Label string
	Value string
	Hint  string // texto apagado ao lado do rótulo
}

// InputOptions descrevem uma pergunta de texto.
type InputOptions struct {
	Default     string // valor usado se a pessoa só apertar Enter
	Placeholder string
	Help        string // uma linha de ajuda abaixo do campo
	Secret      bool   // esconde o que é digitado, e a resposta não aparece no resumo
	Validate    func(string) error
}

// SelectOptions descrevem uma lista de escolha.
type SelectOptions struct {
	Selected string // o valor que começa marcado
	Filter   bool   // digitar filtra a lista
}

// Prompter faz as perguntas. As respostas são sempre o texto ou o valor escolhido.
type Prompter interface {
	Input(label string, o InputOptions) (string, error)
	Select(label string, options []Option, o SelectOptions) (string, error)
	Confirm(label string, def bool) (bool, error)
	// Run mostra um indicador de espera enquanto fn trabalha. O contexto é cancelado se a pessoa desistir.
	Run(ctx context.Context, title string, fn func(context.Context) error) error
}

// IsTerminal diz se a entrada e a saída são um terminal: só então vale perguntar.
func IsTerminal(in io.Reader, out io.Writer) bool {
	i, iok := in.(*os.File)
	o, ook := out.(*os.File)
	return iok && ook && term.IsTerminal(int(i.Fd())) && term.IsTerminal(int(o.Fd()))
}

// Never é o Prompter de quem não pode perguntar nada: toda pergunta devolve ErrNoTerminal.
type Never struct{}

func (Never) Input(string, InputOptions) (string, error)             { return "", ErrNoTerminal }
func (Never) Select(string, []Option, SelectOptions) (string, error) { return "", ErrNoTerminal }
func (Never) Confirm(string, bool) (bool, error)                     { return false, ErrNoTerminal }
func (Never) Run(ctx context.Context, _ string, fn func(context.Context) error) error {
	return fn(ctx)
}
