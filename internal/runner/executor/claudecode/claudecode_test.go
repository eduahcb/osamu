package claudecode

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

// Usa uma saída gravada: testa o parser sem chamar o modelo e sem gastar cota.
func TestReadStream(t *testing.T) {
	f, err := os.Open("testdata/stream.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var events []executor.Event
	finished, err := readStream(f, func(e executor.Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}

	var kinds []executor.Kind
	for _, e := range events {
		kinds = append(kinds, e.Kind)
	}
	want := []executor.Kind{
		executor.KindStarted,
		executor.KindToolCall,
		executor.KindDenied,
		executor.KindToolResult,
		executor.KindToolResult,
		executor.KindMessage,
		executor.KindFinished,
	}
	if !slices.Equal(kinds, want) {
		t.Fatalf("eventos = %v, quero %v", kinds, want)
	}
	if got := events[4].Text; got != "linha 1\nlinha 2" {
		t.Errorf("resultado em blocos = %q", got)
	}
	if finished == nil || finished.Turns != 3 {
		t.Errorf("evento final = %+v", finished)
	}
}

func TestBuildArgs(t *testing.T) {
	args, err := buildArgs(executor.Task{Tools: []executor.Tool{executor.ToolRead}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(args, "--tools=Read,Glob,Grep") {
		t.Errorf("args = %s", strings.Join(args, " "))
	}

	if _, err := buildArgs(executor.Task{Tools: []executor.Tool{"voar"}}); err == nil {
		t.Error("ferramenta desconhecida deveria dar erro")
	}
}
