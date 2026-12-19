package agentruntime

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

func TestFileTools(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	if out, err := listFiles(root, toolArgs{Path: "."}); err != nil || out != "(empty directory)" {
		t.Errorf("vazio = %q, %v", out, err)
	}
	if _, err := writeFile(root, toolArgs{Path: "a/b.txt", Content: "oi"}); err != nil {
		t.Fatal(err)
	}
	if out, err := listFiles(root, toolArgs{Path: "."}); err != nil || out != "a/\n" {
		t.Errorf("lista = %q, %v", out, err)
	}
	if out, err := readFile(root, toolArgs{Path: "a/b.txt"}); err != nil || out != "oi" {
		t.Errorf("leitura = %q, %v", out, err)
	}
	if err := root.WriteFile("grande", []byte(strings.Repeat("x", maxFileBytes+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := readFile(root, toolArgs{Path: "grande"})
	if err != nil || !strings.HasSuffix(out, "[file truncated]") {
		t.Errorf("arquivo grande não foi cortado: %d bytes, %v", len(out), err)
	}
	for _, missing := range []func() (string, error){
		func() (string, error) { return readFile(root, toolArgs{Path: "nada"}) },
		func() (string, error) { return listFiles(root, toolArgs{Path: "nada"}) },
		func() (string, error) { return writeFile(root, toolArgs{Path: "a/b.txt/c", Content: "x"}) },
	} {
		if _, err := missing(); err == nil {
			t.Error("deveria falhar")
		}
	}
}

func TestArtifactToolAndReminder(t *testing.T) {
	saved := ""
	tool := artifactTool("Plano", func(c string) { saved = c })
	if _, err := tool.run(nil, toolArgs{Content: "  "}); err == nil {
		t.Error("documento vazio deveria falhar")
	}
	if _, err := tool.run(nil, toolArgs{Content: "texto"}); err != nil || saved != "texto" {
		t.Errorf("saved = %q, %v", saved, err)
	}

	// Um modelo que nunca grava o documento faz a execução falhar.
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"pronto"}}]}`))
	}))
	defer srv.Close()
	err := Runtime{Client: Client{BaseURL: srv.URL}}.Run(context.Background(),
		executor.Task{Dir: t.TempDir(), Model: "m", Produces: "Plano"}, func(executor.Event) {})
	if err == nil || !strings.Contains(err.Error(), "Plano") || requests != maxReminders+1 {
		t.Errorf("err = %v, chamadas = %d", err, requests)
	}
}

func TestListModelsAndProviderErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer chave" {
			http.Error(w, "sem chave", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"a"},{"id":"b"}]}`))
	}))
	defer srv.Close()

	names, err := Client{BaseURL: srv.URL + "/", APIKey: "chave"}.ListModels(context.Background())
	if err != nil || strings.Join(names, ",") != "a,b" {
		t.Errorf("modelos = %v, %v", names, err)
	}
	if _, err := (Client{BaseURL: srv.URL}).ListModels(context.Background()); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("err = %v", err)
	}
}

// O Gemini lista os modelos como "models/<nome>"; o prefixo não faz parte do nome usado nos pedidos.
func TestListModelsDropsTheModelsPrefix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"models/gemini-2.5-pro"},{"id":"gpt-4o"},{"id":"models/models/odd"}]}`))
	}))
	defer srv.Close()
	names, err := Client{BaseURL: srv.URL}.ListModels(context.Background())
	if err != nil || strings.Join(names, ",") != "gemini-2.5-pro,gpt-4o,models/odd" {
		t.Fatalf("names = %v, err = %v", names, err)
	}
}
