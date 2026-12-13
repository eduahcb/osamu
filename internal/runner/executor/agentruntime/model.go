package agentruntime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client fala o formato "chat completions" da OpenAI, aceito também por
// Gemini, Ollama, OpenRouter, Groq e outros.
type Client struct {
	BaseURL string
	APIKey  string // vazio para modelos locais
}

type toolCall struct {
	ID       string `json:"id"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"` // um JSON dentro de uma string
	} `json:"function"`
}

type reply struct {
	// Raw é a mensagem do modelo como veio. Ela volta intacta para o histórico,
	// porque alguns provedores mandam campos extras que exigem receber de volta.
	Raw       json.RawMessage
	Text      string
	ToolCalls []toolCall
	// Entrada e saída; a saída inclui o que o provedor cobra e não separa (raciocínio).
	InputTokens, OutputTokens int
}

func (c Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("call model: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusServiceUnavailable {
		return &retryableError{status: res.Status, body: strings.TrimSpace(string(data)), wait: retryDelay(res.Header, data)}
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("provider returned %s: %s", res.Status, strings.TrimSpace(string(data)))
	}
	return json.Unmarshal(data, out)
}

func (c Client) chat(ctx context.Context, model string, messages []any, tools []toolSpec) (reply, error) {
	body := map[string]any{"model": model, "messages": messages}
	if len(tools) > 0 {
		body["tools"] = tools
	}

	var out struct {
		Choices []struct {
			Message json.RawMessage `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := c.do(ctx, http.MethodPost, "/chat/completions", body, &out); err != nil {
		return reply{}, err
	}
	if len(out.Choices) == 0 {
		return reply{}, fmt.Errorf("the provider returned no response")
	}

	var msg struct {
		Content   string     `json:"content"`
		ToolCalls []toolCall `json:"tool_calls"`
	}
	raw := out.Choices[0].Message
	if err := json.Unmarshal(raw, &msg); err != nil {
		return reply{}, fmt.Errorf("unexpected message: %w", err)
	}
	total := max(out.Usage.TotalTokens, out.Usage.PromptTokens+out.Usage.CompletionTokens)
	return reply{
		Raw: raw, Text: msg.Content, ToolCalls: msg.ToolCalls,
		InputTokens: out.Usage.PromptTokens, OutputTokens: total - out.Usage.PromptTokens,
	}, nil
}

// ListModels devolve os nomes dos modelos disponíveis no provedor.
func (c Client) ListModels(ctx context.Context) ([]string, error) {
	var out struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, "/models", nil, &out); err != nil {
		return nil, err
	}
	names := make([]string, len(out.Data))
	for i, m := range out.Data {
		names[i] = m.ID
	}
	return names, nil
}
