package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

// printer escreve os eventos de um agente, um por linha.
type printer struct{ w io.Writer }

func (p printer) event(dir string, e executor.Event) {
	switch e.Kind {
	case executor.KindStarted:
		if e.Model != "" {
			fmt.Fprintf(p.w, "[start]       model: %s | tools: %s\n", e.Model, strings.Join(e.Tools, ", "))
		}
	case executor.KindMessage:
		fmt.Fprintf(p.w, "[agent]       %s\n", e.Text)
	case executor.KindToolCall:
		fmt.Fprintf(p.w, "[tool]        %s %s\n", e.Tool, describeInput(dir, e.Input))
	case executor.KindToolResult:
		label := "[result]     "
		if e.IsError {
			label = "[failed]     "
		}
		fmt.Fprintf(p.w, "%s %s\n", label, summarize(e.Text))
	case executor.KindWaiting:
		fmt.Fprintf(p.w, "[waiting]     %s\n", e.Text)
	case executor.KindDenied:
		fmt.Fprintf(p.w, "[denied]      %s: %s\n", e.Tool, e.Text)
	case executor.KindUsage:
		// o total sai na linha "done"
	case executor.KindFinished:
		if e.Turns == 0 {
			return
		}
		fmt.Fprintf(p.w, "[done]        %d turns · %s", e.Turns, e.Duration.Round(100*time.Millisecond))
		if e.Tokens > 0 {
			fmt.Fprintf(p.w, " · %d tokens", e.Tokens)
		}
		if e.CostUSD > 0 {
			fmt.Fprintf(p.w, " · US$ %.4f (estimated)", e.CostUSD)
		}
		fmt.Fprintln(p.w)
	}
}

// describeInput mostra o argumento mais útil de uma chamada de ferramenta.
func describeInput(dir string, input map[string]any) string {
	for _, key := range []string{"file_path", "path", "command", "pattern"} {
		if v, ok := input[key].(string); ok {
			return summarize(strings.TrimPrefix(v, dir+string(filepath.Separator)))
		}
	}
	return ""
}

// summarize mantém cada evento em uma linha.
func summarize(s string) string {
	s = strings.TrimSpace(s)
	first, rest, more := strings.Cut(s, "\n")
	if r := []rune(first); len(r) > 100 {
		first = string(r[:100]) + "…"
	}
	if more {
		first += fmt.Sprintf(" (+%d lines)", strings.Count(rest, "\n")+1)
	}
	return first
}
