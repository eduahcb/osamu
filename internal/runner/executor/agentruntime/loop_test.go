package agentruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

func call(id, name, args string) string {
	quoted, _ := json.Marshal(args)
	return fmt.Sprintf(`{"id":%q,"type":"function","function":{"name":%q,"arguments":%s},"extra_content":{"sig":"abc"}}`, id, name, quoted)
}

// fakeModel responde com um roteiro fixo, no lugar de um modelo de verdade.
func fakeModel(t *testing.T, replies []string, requests *[]string) Runtime {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*requests = append(*requests, string(body))
		msg := replies[min(len(*requests), len(replies))-1]
		fmt.Fprintf(w, `{"choices":[{"message":%s}],"usage":{"prompt_tokens":7,"completion_tokens":2,"total_tokens":10}}`, msg)
	}))
	t.Cleanup(srv.Close)
	return Runtime{Client: Client{BaseURL: srv.URL}, MaxTurns: 5}
}

func TestLoop(t *testing.T) {
	dir := t.TempDir()
	var requests []string
	rt := fakeModel(t, []string{
		`{"role":"assistant","tool_calls":[` + call("1", "write_file", `{"path":"docs/a.md","content":"oi"}`) + `]}`,
		`{"role":"assistant","content":"Feito."}`,
	}, &requests)

	var last executor.Event
	input, output := 0, 0
	err := rt.Run(context.Background(), executor.Task{Dir: dir, Model: "m", Prompt: "p", Tools: []executor.Tool{executor.ToolEdit}},
		func(e executor.Event) {
			last = e
			input, output = input+e.InputTokens, output+e.OutputTokens
		})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "docs/a.md")); string(data) != "oi" {
		t.Errorf("arquivo = %q", data)
	}
	if last.Kind != executor.KindFinished || last.Turns != 2 || last.Tokens != 20 {
		t.Errorf("fim = %+v", last)
	}
	// O que o provedor não separa (raciocínio) conta como saída: total 10, entrada 7.
	if input != 14 || output != 6 {
		t.Errorf("consumo = %d de entrada e %d de saída", input, output)
	}
	// A segunda chamada leva o pedido original intacto e o resultado da ferramenta.
	for _, want := range []string{`"extra_content":{"sig":"abc"}`, `"tool_call_id":"1"`} {
		if !strings.Contains(requests[1], want) {
			t.Errorf("segunda chamada sem %s", want)
		}
	}
}

func TestProtections(t *testing.T) {
	outside := t.TempDir()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "segredo"), []byte("SEGREDO"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("SEGREDO"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "atalho")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tools, err := toolsFor([]executor.Tool{executor.ToolRead})
	if err != nil {
		t.Fatal(err)
	}

	for _, c := range [][2]string{
		{"read_file", `{"path":"../segredo"}`},
		{"read_file", `{"path":"/etc/hosts"}`},
		{"read_file", `{"path":".env"}`},
		{"read_file", `{"path":".git/config"}`},
		{"read_file", `{"path":"atalho/segredo"}`},
		{"write_file", `{"path":"x","content":"y"}`}, // sem permissão de escrita
		{"read_file", `isto não é json`},
	} {
		var tc toolCall
		tc.Function.Name, tc.Function.Arguments = c[0], c[1]
		out := runTool(root, tools, tc, func(executor.Event) {})
		if !strings.HasPrefix(out, "error:") || strings.Contains(out, "SEGREDO") {
			t.Errorf("%s %s = %q", c[0], c[1], out)
		}
	}
}

func TestTurnLimit(t *testing.T) {
	var requests []string
	rt := fakeModel(t, []string{
		`{"role":"assistant","tool_calls":[` + call("1", "list_files", `{"path":"."}`) + `]}`,
	}, &requests)
	err := rt.Run(context.Background(), executor.Task{Dir: t.TempDir(), Model: "m", Tools: []executor.Tool{executor.ToolRead}},
		func(executor.Event) {})
	if err == nil || len(requests) != 5 {
		t.Errorf("err = %v, chamadas = %d", err, len(requests))
	}
}
