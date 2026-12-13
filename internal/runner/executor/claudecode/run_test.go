package claudecode

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

// fakeClaude cria um "claude" de mentira: um script que imprime o que mandarmos.
func fakeClaude(t *testing.T, script string) Executor {
	t.Helper()
	path := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return Executor{Bin: path}
}

func TestRun(t *testing.T) {
	ok := `echo '{"type":"result","subtype":"success","is_error":false,"result":"feito","num_turns":1}'`
	cases := map[string]struct{ script, want string }{
		"sucesso":       {ok, ""},
		"erro":          {`echo '{"type":"result","is_error":true,"result":"quebrou"}'`, "quebrou"},
		"saída ruim":    {`echo 'isto não é json'`, ""},
		"processo caiu": {`echo motivo >&2; exit 3`, "motivo"},
		"sem resultado": {`true`, "without reporting"},
	}
	for name, c := range cases {
		err := fakeClaude(t, c.script).Run(context.Background(),
			executor.Task{Dir: t.TempDir(), Prompt: "p"}, func(executor.Event) {})
		switch {
		case name == "sucesso" && err != nil:
			t.Errorf("%s: %v", name, err)
		case name != "sucesso" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: err = %v", name, err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := fakeClaude(t, ok).Run(ctx, executor.Task{Dir: t.TempDir()}, func(executor.Event) {}); err == nil {
		t.Error("contexto cancelado deveria falhar")
	}
	if err := (Executor{Bin: "/nao/existe"}).Run(context.Background(), executor.Task{Dir: t.TempDir()}, nil); err == nil {
		t.Error("binário ausente deveria falhar")
	}
}

func TestFullPrompt(t *testing.T) {
	got := fullPrompt(executor.Task{
		System: "PAPEL", Prompt: "CARD", Produces: "Plano",
		Skills: []executor.Skill{{Name: "s", Body: "CORPO", References: []executor.Reference{{Name: "r", Content: "REF"}}}},
	})
	for _, want := range []string{"PAPEL", "Passo 1: s", "CORPO", "REF", "CARD", "documento Plano"} {
		if !strings.Contains(got, want) {
			t.Errorf("faltou %q em %q", want, got)
		}
	}
}
