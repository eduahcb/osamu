// Package e2e testa server e runner juntos, com um modelo falso.
package e2e

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eduahcb/osamu/internal/runner/client"
	"github.com/eduahcb/osamu/internal/runner/executor/agentruntime"
	"github.com/eduahcb/osamu/internal/runner/worker"
	"github.com/eduahcb/osamu/internal/server/api"
	"github.com/eduahcb/osamu/internal/server/board"
	"github.com/eduahcb/osamu/internal/server/hub"
	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/orchestrator"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

type system struct {
	t       *testing.T
	url     string
	repo    string
	release chan struct{} // o modelo falso espera aqui quando o card é "lento"
	// requests guarda o que chegou ao modelo.
	requests *[]string
}

// fakeModel abre a skill, abre a reference, escreve um arquivo e encerra.
func fakeModel(t *testing.T, release chan struct{}, requests *[]string) *httptest.Server {
	call := func(name, args string) string {
		quoted, _ := json.Marshal(args)
		return fmt.Sprintf(`{"role":"assistant","tool_calls":[{"id":"1","type":"function","function":{"name":%q,"arguments":%s}}]}`, name, quoted)
	}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		*requests = append(*requests, string(body))
		mu.Unlock()
		if strings.Contains(string(body), "lento") {
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		var msg string
		// Etapa com documento: esquece na primeira vez, para o harness cobrar.
		if strings.Contains(string(body), `"name":"write_artifact"`) {
			switch {
			case strings.Contains(string(body), `saved plan.md`):
				msg = `{"role":"assistant","content":"Plano gravado."}`
			case strings.Contains(string(body), "ainda não gravou"), strings.Contains(string(body), "DETALHE-MAIS"):
				msg = call("write_artifact", `{"content":"PLANO-1"}`)
			default:
				msg = `{"role":"assistant","content":"Pensei no plano."}`
			}
			fmt.Fprintf(w, `{"choices":[{"message":%s}],"usage":{"total_tokens":5}}`, msg)
			return
		}
		switch strings.Count(string(body), `"tool_call_id"`) {
		case 0:
			msg = call("read_skill", `{"name":"planejar"}`)
		case 1:
			msg = call("read_reference", `{"skill":"planejar","name":"modelo.md"}`)
		case 2:
			msg = call("write_file", `{"path":"spec.md","content":"plano"}`)
		default:
			msg = `{"role":"assistant","content":"Feito."}`
		}
		fmt.Fprintf(w, `{"choices":[{"message":%s}],"usage":{"total_tokens":5}}`, msg)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func start(t *testing.T) *system {
	st := storetest.Open(t)
	ctx, cancel := context.WithCancel(context.Background())

	runs := orchestrator.New(st)
	boards := board.NewService(st)
	boards.OnQueued = runs.Wake
	srv := httptest.NewServer(api.New(ctx, boards, library.NewService(st), runs, hub.Handler(ctx, runs, func(_ context.Context, key string) (string, error) {
		if key != "segredo" {
			return "", errors.New("chave errada")
		}
		return "teste", nil
	}), nil))

	repo := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"}, {"config", "user.email", "teste@example.com"}, {"config", "user.name", "teste"},
		{"commit", "-q", "--allow-empty", "-m", "inicial"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}

	release := make(chan struct{})
	requests := &[]string{}
	model := fakeModel(t, release, requests)
	w := worker.Worker{
		Executor:     agentruntime.Runtime{Client: agentruntime.Client{BaseURL: model.URL}},
		Home:         t.TempDir(),
		DefaultModel: "falso",
		Timeout:      time.Minute,
		Folder:       func(context.Context, string) (string, error) { return repo, nil },
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = client.Client{
			URL:    "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/runner/ws",
			Token:  "segredo",
			Handle: w.Run,
		}.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-stopped
		srv.Close()
	})

	return &system{t: t, url: srv.URL, repo: repo, release: release, requests: requests}
}

func (s *system) call(method, path, body string, status int, out any) {
	s.t.Helper()
	req, _ := http.NewRequest(method, s.url+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != status {
		s.t.Fatalf("%s %s = %d %s, quero %d", method, path, res.StatusCode, data, status)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			s.t.Fatal(err)
		}
	}
}

type run struct {
	ID         int64  `json:"id"`
	Status     string `json:"status"`
	Error      string `json:"error"`
	CommitHash string `json:"commit_hash"`
	Review     string `json:"review"`
}

// waitNewRun espera uma execução posterior à informada chegar ao estado.
func (s *system) waitNewRun(card, after int64, status string) run {
	s.t.Helper()
	var runs []run
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		s.call("GET", fmt.Sprintf("/api/cards/%d/runs", card), "", 200, &runs)
		if len(runs) > 0 && runs[0].ID > after && runs[0].Status == status {
			return runs[0]
		}
	}
	s.t.Fatalf("card %d sem nova execução %q: %+v", card, status, runs)
	return run{}
}

type sse struct {
	t     *testing.T
	lines *bufio.Scanner
}

func (s *system) stream(path string) sse {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	req, _ := http.NewRequestWithContext(ctx, "GET", s.url+path, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { cancel(); res.Body.Close() })
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		s.t.Fatalf("%s: Content-Type = %q", path, ct)
	}
	return sse{t: s.t, lines: bufio.NewScanner(res.Body)}
}

// expect lê o stream até achar o texto.
func (s sse) expect(text string) {
	s.t.Helper()
	for s.lines.Scan() {
		if strings.Contains(s.lines.Text(), text) {
			return
		}
	}
	s.t.Fatalf("o stream acabou sem %q: %v", text, s.lines.Err())
}

// waitRun espera a última execução do card chegar ao estado desejado.
func (s *system) waitRun(card int64, status string) run {
	s.t.Helper()
	var runs []run
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		s.call("GET", fmt.Sprintf("/api/cards/%d/runs", card), "", 200, &runs)
		if len(runs) > 0 && runs[0].Status == status {
			return runs[0]
		}
	}
	s.t.Fatalf("card %d não chegou a %q: %+v", card, status, runs)
	return run{}
}

func TestCardTriggersAgent(t *testing.T) {
	s := start(t)
	var repo, b, backlog, plan, card, slow struct {
		ID int64 `json:"id"`
	}
	s.call("POST", "/api/projects", `{"origin":"git@github.com:o/r.git"}`, 201, &repo)
	s.call("POST", "/api/boards", `{"name":"b"}`, 201, &b)
	cols := fmt.Sprintf("/api/boards/%d/columns", b.ID)
	s.call("POST", cols, `{"name":"Backlog"}`, 201, &backlog)
	s.call("POST", cols, `{"name":"Plan"}`, 201, &plan)
	var skill, agent struct {
		ID      int64 `json:"id"`
		Version int   `json:"version"`
	}
	skillBody := `{"name":"planejar","description":"Como planejar","body":"PASSO-A-PASSO","references":[{"name":"modelo.md","content":"MODELO-DE-PLANO"}]}`
	s.call("POST", "/api/skills", skillBody, 201, &skill)
	s.call("POST", "/api/skills", skillBody, 409, nil)
	s.call("PUT", fmt.Sprintf("/api/skills/%d", skill.ID), skillBody, 200, &skill)
	if skill.Version != 2 {
		t.Errorf("versão da skill = %d", skill.Version)
	}
	agentBody := func(tools string) string {
		return fmt.Sprintf(`{"name":"arquiteto","instructions":"PAPEL","model":"","tools":[%s],"skill_ids":[%d]}`, tools, skill.ID)
	}
	s.call("POST", "/api/agents", agentBody(`"terminal"`), 400, nil)
	s.call("POST", "/api/agents", agentBody(`"read","edit"`), 201, &agent)
	s.call("PUT", fmt.Sprintf("/api/columns/%d/agent", plan.ID), `{"agent_id":9999}`, 400, nil)
	s.call("PUT", fmt.Sprintf("/api/columns/%d/agent", plan.ID), fmt.Sprintf(`{"agent_id":%d}`, agent.ID), 200, nil)
	// Em uso: não dá para apagar.
	s.call("DELETE", fmt.Sprintf("/api/agents/%d", agent.ID), "", 409, nil)
	s.call("DELETE", fmt.Sprintf("/api/skills/%d", skill.ID), "", 409, nil)

	cards := fmt.Sprintf("/api/columns/%d/cards", backlog.ID)
	s.call("POST", cards, fmt.Sprintf(`{"title":"login","project_id":%d}`, repo.ID), 201, &card)
	move := func(card, column int64, status int) {
		t.Helper()
		s.call("POST", fmt.Sprintf("/api/cards/%d/move", card), fmt.Sprintf(`{"column_id":%d,"position":0}`, column), status, nil)
	}

	// Caminho feliz: mover para a coluna com agente gera um commit na branch do card.
	move(card.ID, plan.ID, 200)
	done := s.waitRun(card.ID, "succeeded")
	if done.CommitHash == "" {
		t.Error("sem commit")
	}
	out, err := exec.Command("git", "-C", s.repo, "show", fmt.Sprintf("osamu/card-%d:spec.md", card.ID)).Output()
	if err != nil || string(out) != "plano" {
		t.Errorf("spec.md na branch = %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(s.repo, "spec.md")); err == nil {
		t.Error("o diretório original foi alterado")
	}
	var events []json.RawMessage
	s.call("GET", fmt.Sprintf("/api/runs/%d/events", done.ID), "", 200, &events)
	if len(events) == 0 || !strings.Contains(string(events[0]), `"data":{"kind":"started"`) {
		t.Errorf("eventos = %s", events)
	}

	// A skill só chega ao modelo depois de pedida, e a execução registra as versões e o modelo
	// que o runner usou (aqui, o padrão dele, porque a coluna não escolheu um).
	sent := *s.requests
	if len(sent) != 4 || !strings.Contains(sent[0], "PAPEL") || strings.Contains(sent[0], "PASSO-A-PASSO") ||
		!strings.Contains(sent[1], "PASSO-A-PASSO") || !strings.Contains(sent[2], "MODELO-DE-PLANO") {
		t.Errorf("contexto enviado ao modelo: %q", sent)
	}
	var history []struct {
		Context json.RawMessage `json:"context"`
	}
	s.call("GET", fmt.Sprintf("/api/cards/%d/runs", card.ID), "", 200, &history)
	want := `{"agent":{"name":"arquiteto","version":1},"model":"falso","skills":[{"name":"planejar","version":2}]}`
	if got := strings.ReplaceAll(string(history[0].Context), " ", ""); got != want {
		t.Errorf("contexto da execução = %s", got)
	}

	// O quadro traz a última execução de cada card.
	var view struct {
		Runs  []run `json:"runs"`
		Usage []struct {
			CardID int64 `json:"card_id"`
			Tokens int64 `json:"tokens"`
		} `json:"usage"`
	}
	s.call("GET", fmt.Sprintf("/api/boards/%d", b.ID), "", 200, &view)
	// Quatro respostas do modelo, 5 tokens cada.
	if len(view.Usage) != 1 || view.Usage[0].CardID != card.ID || view.Usage[0].Tokens != 20 {
		t.Errorf("consumo no quadro = %+v", view.Usage)
	}
	if len(view.Runs) != 1 || view.Runs[0].Status != "succeeded" {
		t.Errorf("runs no quadro = %+v", view.Runs)
	}
	// Execução terminada: o stream repete o log inteiro e encerra.
	log := s.stream(fmt.Sprintf("/api/runs/%d/stream", done.ID))
	log.expect("event: log")
	log.expect("event: end")
	state := s.stream("/api/stream")
	state.expect(`data: {"runner_connected":true}`)

	// Enquanto roda, o card fica travado; cancelar o libera.
	s.call("POST", cards, fmt.Sprintf(`{"title":"lento","project_id":%d}`, repo.ID), 201, &slow)
	move(slow.ID, plan.ID, 200)
	running := s.waitRun(slow.ID, "running")
	// Ao vivo: o stream entrega o começo agora e o fim quando ele acontecer.
	live := s.stream(fmt.Sprintf("/api/runs/%d/stream", running.ID))
	live.expect(`"kind":"started"`)
	move(slow.ID, backlog.ID, 409)
	s.call("DELETE", fmt.Sprintf("/api/cards/%d", slow.ID), "", 409, nil)
	s.call("POST", fmt.Sprintf("/api/runs/%d/cancel", running.ID), `{}`, 204, nil)
	live.expect("event: end")
	if got := s.waitRun(slow.ID, "canceled"); got.Error != "" {
		t.Errorf("cancelamento com erro: %q", got.Error)
	}
	move(slow.ID, backlog.ID, 200)
}
