package claudecode

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

// line é o subconjunto do JSON do Claude Code que nos interessa.
// Campos desconhecidos são ignorados pelo encoding/json.
type line struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype"`

	// system/init
	Model string   `json:"model"`
	Tools []string `json:"tools"`

	// system/permission_denied
	ToolName string `json:"tool_name"`
	// Em permission_denied é um texto; em assistant e user é um objeto.
	// RawMessage adia a decodificação até sabermos o tipo da linha.
	Message json.RawMessage `json:"message"`

	// result
	Result     string  `json:"result"`
	IsError    bool    `json:"is_error"`
	NumTurns   int     `json:"num_turns"`
	DurationMS int64   `json:"duration_ms"`
	CostUSD    float64 `json:"total_cost_usd"`
	Usage      struct {
		Input         int `json:"input_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
		Output        int `json:"output_tokens"`
	} `json:"usage"`
}

type message struct {
	Content json.RawMessage `json:"content"`
}

type block struct {
	Type    string          `json:"type"`
	Text    string          `json:"text"`
	Name    string          `json:"name"`
	Input   map[string]any  `json:"input"`
	Content json.RawMessage `json:"content"`
	IsError bool            `json:"is_error"`
}

// parseLine converte uma linha do stream em zero ou mais eventos nossos.
func parseLine(data []byte) ([]executor.Event, error) {
	var l line
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("invalid line in stream: %w", err)
	}

	switch l.Type {
	case "system":
		switch l.Subtype {
		case "init":
			return []executor.Event{{Kind: executor.KindStarted, Model: l.Model, Tools: l.Tools}}, nil
		case "permission_denied":
			var reason string
			if err := json.Unmarshal(l.Message, &reason); err != nil {
				return nil, fmt.Errorf("denial reason: %w", err)
			}
			return []executor.Event{{Kind: executor.KindDenied, Tool: l.ToolName, Text: reason}}, nil
		}

	case "assistant", "user":
		return parseMessage(l.Type, l.Message)

	case "result":
		// O cache também é entrada enviada ao modelo.
		input := l.Usage.Input + l.Usage.CacheCreation + l.Usage.CacheRead
		var events []executor.Event
		if input+l.Usage.Output > 0 {
			events = append(events, executor.Event{Kind: executor.KindUsage, InputTokens: input, OutputTokens: l.Usage.Output})
		}
		return append(events, executor.Event{
			Kind:     executor.KindFinished,
			Text:     l.Result,
			IsError:  l.IsError,
			Turns:    l.NumTurns,
			Duration: time.Duration(l.DurationMS) * time.Millisecond,
			CostUSD:  l.CostUSD,
			Tokens:   input + l.Usage.Output,
		}), nil
	}

	// Tipos que ainda não usamos (limite de uso, contagem de raciocínio etc.).
	return nil, nil
}

func parseMessage(role string, raw json.RawMessage) ([]executor.Event, error) {
	var m message
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("invalid message: %w", err)
	}

	var blocks []block
	if err := json.Unmarshal(m.Content, &blocks); err != nil {
		// O conteúdo também pode ser um texto simples; não gera evento.
		return nil, nil
	}

	var events []executor.Event
	for _, b := range blocks {
		switch {
		case role == "assistant" && b.Type == "text":
			events = append(events, executor.Event{Kind: executor.KindMessage, Text: b.Text})
		case role == "assistant" && b.Type == "tool_use":
			events = append(events, executor.Event{Kind: executor.KindToolCall, Tool: b.Name, Input: b.Input})
		case role == "user" && b.Type == "tool_result":
			events = append(events, executor.Event{Kind: executor.KindToolResult, Text: resultText(b.Content), IsError: b.IsError})
		}
	}
	return events, nil
}

// resultText aceita os dois formatos de resultado: texto ou lista de blocos.
func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []block
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		if b.Type == "text" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}
