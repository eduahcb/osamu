// Package executor define o contrato entre o Osamu e quem roda o loop do agente.
//
// O resto do sistema só conhece estes tipos. Trocar o Claude Code por outro
// executor significa escrever outra implementação de Executor.
package executor

import (
	"context"
	"time"
)

// Tool é uma permissão com nome nosso. Cada executor traduz para as suas ferramentas.
type Tool string

const (
	ToolRead     Tool = "read"
	ToolEdit     Tool = "edit"
	ToolTerminal Tool = "terminal"
)

// Task é o que se pede ao agente.
type Task struct {
	Dir    string // pasta onde o agente trabalha
	System string // o papel do agente, vale para a execução toda
	Skills []Skill
	Prompt string
	// Produces é o documento que o agente deve entregar; vazio se nenhum.
	Produces string
	Model    string
	Tools    []Tool
}

// Skill é o passo a passo de uma tarefa, com o material de apoio.
type Skill struct {
	Name        string
	Description string
	Body        string
	References  []Reference
}

type Reference struct {
	Name    string
	Content string
}

// Kind diz o que um evento representa.
type Kind string

const (
	KindStarted    Kind = "started"
	KindMessage    Kind = "message"     // texto escrito pelo modelo
	KindToolCall   Kind = "tool_call"   // o modelo pediu uma ferramenta
	KindToolResult Kind = "tool_result" // o harness devolveu o resultado
	KindDenied     Kind = "denied"      // o harness negou uma ferramenta
	KindFinished   Kind = "finished"
	KindWaiting    Kind = "waiting"  // o harness está esperando para tentar de novo
	KindArtifact   Kind = "artifact" // o conteúdo do documento da etapa, em Text
	KindUsage      Kind = "usage"    // tokens gastos desde o último evento deste tipo
)

// Event é o nosso formato de evento. Cada Kind preenche só os campos que usa.
type Event struct {
	Kind     Kind
	Text     string         // mensagem, resultado, motivo da negativa ou resposta final
	Model    string         // started
	Tools    []string       // started
	Tool     string         // tool_call, denied
	Input    map[string]any // tool_call
	IsError  bool           // tool_result, finished
	Turns    int            // finished
	Duration time.Duration  // finished
	CostUSD  float64        // finished (estimativa, se o executor informar)
	Tokens   int            // finished (total, se o executor informar)

	InputTokens, OutputTokens int // usage
}

// Executor roda um agente até o fim, chamando emit a cada evento.
type Executor interface {
	Run(ctx context.Context, task Task, emit func(Event)) error
}
