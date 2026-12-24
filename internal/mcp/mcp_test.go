package mcp_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/eduahcb/osamu/internal/mcp"
)

// connect liga um cliente MCP ao servidor, em memória.
func connect(t *testing.T, b mcp.Backend, options ...mcp.Option) *sdk.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	server, client := sdk.NewInMemoryTransports()
	if _, err := mcp.New(b, "test", options...).Connect(ctx, server, nil); err != nil {
		t.Fatal(err)
	}
	session, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(ctx, client, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

// call chama a ferramenta e devolve o JSON estruturado, ou o texto do erro.
func call(t *testing.T, s *sdk.ClientSession, name string, args map[string]any) (out map[string]any, failure string) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		var text []string
		for _, c := range res.Content {
			if tc, ok := c.(*sdk.TextContent); ok {
				text = append(text, tc.Text)
			}
		}
		return nil, strings.Join(text, " ")
	}
	if res.StructuredContent != nil {
		data, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	return out, ""
}

func mustCall(t *testing.T, s *sdk.ClientSession, name string, args map[string]any) map[string]any {
	t.Helper()
	out, failure := call(t, s, name, args)
	if failure != "" {
		t.Fatalf("%s failed: %s", name, failure)
	}
	return out
}

func TestToolsMatchTheDocsFile(t *testing.T) {
	s := connect(t, newFake())
	res, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	type entry struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Kind        string `json:"kind"`
	}
	data, err := os.ReadFile("../../docs/mcp-tools.json")
	if err != nil {
		t.Fatal(err)
	}
	var docs []entry
	if err := json.Unmarshal(data, &docs); err != nil {
		t.Fatal(err)
	}
	var live []entry
	for _, tool := range res.Tools {
		kind := "action"
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			kind = "read"
		}
		live = append(live, entry{tool.Name, tool.Description, kind})
	}
	byName := func(a, b entry) int { return strings.Compare(a.Name, b.Name) }
	slices.SortFunc(live, byName)
	slices.SortFunc(docs, byName)
	if !slices.Equal(live, docs) {
		got, _ := json.MarshalIndent(live, "", "  ")
		t.Fatalf("docs/mcp-tools.json is out of date with the tools. It should be:\n%s", got)
	}
	if slices.ContainsFunc(live, func(e entry) bool { return strings.Contains(e.Name, "delete") }) {
		t.Error("no tool deletes anything for now")
	}
}

func TestOnlyBoardIsUsedWithoutAName(t *testing.T) {
	s := connect(t, newFake())
	out := mustCall(t, s, "get_board", nil)
	cols := out["columns"].([]any)
	if len(cols) != 3 || out["board"].(map[string]any)["name"] != "Team" {
		t.Fatalf("board = %v", out)
	}
	if first := cols[0].(map[string]any)["cards"].([]any); len(first) != 1 {
		t.Errorf("Todo cards = %v", first)
	}
}

func TestAskingForABoardWhenThereAreSeveralListsThem(t *testing.T) {
	f := newFake()
	f.boards = append(f.boards, mcp.Board{ID: 2, Name: "Ops"})
	f.columns[2] = nil
	s := connect(t, f)
	if _, failure := call(t, s, "get_board", nil); !strings.Contains(failure, `"Team" (id 1)`) || !strings.Contains(failure, `"Ops" (id 2)`) {
		t.Errorf("failure = %q", failure)
	}
	mustCall(t, s, "get_board", map[string]any{"board": "ops"})
}

func TestGetCardShowsNamesRunAndDocuments(t *testing.T) {
	f := newFake()
	f.cards[100].Status, f.cards[100].LastRunID = "in_review", ptr(int64(5))
	f.runs[100] = []mcp.Run{{ID: 5, CardID: 100, Status: "succeeded", Review: "pending"}}
	f.artifacts[100] = []mcp.Artifact{{Name: "plan.md", Content: "# plan"}}
	out := mustCall(t, connect(t, f), "get_card", map[string]any{"card_id": 100})

	if out["column"].(map[string]any)["name"] != "Todo" || out["project"].(map[string]any)["name"] != "shop" ||
		out["board"].(map[string]any)["name"] != "Team" || out["card"].(map[string]any)["status"] != "in_review" {
		t.Errorf("card = %v", out)
	}
	if out["last_run"].(map[string]any)["review"] != "pending" || out["artifacts"].([]any)[0].(map[string]any)["content"] != "# plan" {
		t.Errorf("run or documents missing: %v", out)
	}
	if _, failure := call(t, connect(t, f), "get_card", map[string]any{"card_id": 999}); !strings.Contains(failure, "not found") {
		t.Errorf("failure = %q", failure)
	}
}

func TestCreateCardUsesTheDefaults(t *testing.T) {
	f := newFake()
	s := connect(t, f)
	out := mustCall(t, s, "create_card", map[string]any{"title": "New thing", "description": "do it"})
	if out["card"].(map[string]any)["title"] != "New thing" {
		t.Errorf("card = %v", out)
	}
	if want := `create column=10 project=7 title="New thing" description="do it"`; f.calls[0] != want {
		t.Errorf("call = %q, want %q", f.calls[0], want)
	}

	mustCall(t, s, "create_card", map[string]any{"title": "In Doing", "column": "doing", "project": "acme/shop"})
	if !strings.HasPrefix(f.calls[1], "create column=11 project=7") {
		t.Errorf("call = %q", f.calls[1])
	}
	if _, failure := call(t, s, "create_card", map[string]any{"title": "  "}); !strings.Contains(failure, "title is required") {
		t.Errorf("failure = %q", failure)
	}
	if _, failure := call(t, s, "create_card", map[string]any{"title": "x", "column": "nope"}); !strings.Contains(failure, `"Todo" (id 10)`) {
		t.Errorf("failure should list the columns: %q", failure)
	}
}

func TestCreateCardNeedsAProjectWhenThereAreSeveral(t *testing.T) {
	f := newFake()
	f.projects = append(f.projects, mcp.Project{ID: 8, Name: "blog", Origin: "github.com/acme/blog"})
	if _, failure := call(t, connect(t, f), "create_card", map[string]any{"title": "x"}); !strings.Contains(failure, `"blog" (id 8)`) {
		t.Errorf("failure = %q", failure)
	}
}

func TestMoveCard(t *testing.T) {
	f := newFake()
	s := connect(t, f)
	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"card_id": 100, "column": "next"}, "move 100 column=11 position=1073741824"},
		{map[string]any{"card_id": 100, "column": "next"}, "move 100 column=12 position=1073741824"},
		{map[string]any{"card_id": 100, "column": "Todo", "position": 1}, "move 100 column=10 position=0"},
		{map[string]any{"card_id": 100, "column": "11"}, "move 100 column=11 position=1073741824"},
	} {
		mustCall(t, s, "move_card", c.args)
		if got := f.calls[len(f.calls)-1]; got != c.want {
			t.Errorf("%v: call = %q, want %q", c.args, got, c.want)
		}
	}
	f.cards[100].ColumnID = 12
	if _, failure := call(t, s, "move_card", map[string]any{"card_id": 100, "column": "next"}); !strings.Contains(failure, "last column") {
		t.Errorf("failure = %q", failure)
	}
	if _, failure := call(t, s, "move_card", map[string]any{"card_id": 100, "column": "Review"}); !strings.Contains(failure, `"Done" (id 12)`) {
		t.Errorf("failure should list the columns: %q", failure)
	}
}

func TestColumnNamedNextWinsOverTheKeyword(t *testing.T) {
	f := newFake()
	f.columns[1] = append(f.columns[1], mcp.Column{ID: 13, Name: "Next"})
	s := connect(t, f)
	mustCall(t, s, "move_card", map[string]any{"card_id": 100, "column": "next"})
	if f.calls[0] != "move 100 column=13 position=1073741824" {
		t.Errorf("call = %q", f.calls[0])
	}
}

func TestUpdateCard(t *testing.T) {
	f := newFake()
	s := connect(t, f)
	mustCall(t, s, "update_card", map[string]any{"card_id": 100, "title": "Better title"})
	if f.calls[0] != `update 100 title=Better title description=<nil> project=false` {
		t.Errorf("call = %q", f.calls[0])
	}
	if _, failure := call(t, s, "update_card", map[string]any{"card_id": 100}); !strings.Contains(failure, "nothing to change") {
		t.Errorf("failure = %q", failure)
	}
}

func TestRunEventsAreLimitedToTheLastOnes(t *testing.T) {
	f := newFake()
	for i := 1; i <= 120; i++ {
		f.events[9] = append(f.events[9], mcp.Event{ID: int64(i), RunID: 9, Data: map[string]any{"text": "line"}})
	}
	s := connect(t, f)

	out := mustCall(t, s, "get_run_events", map[string]any{"run_id": 9})
	events := out["events"].([]any)
	if len(events) != 50 || out["total"].(float64) != 120 || events[0].(map[string]any)["id"].(float64) != 71 {
		t.Errorf("default: %d events, total %v, first %v", len(events), out["total"], events[0])
	}
	out = mustCall(t, s, "get_run_events", map[string]any{"run_id": 9, "limit": 5})
	if len(out["events"].([]any)) != 5 {
		t.Errorf("limit 5 gave %d", len(out["events"].([]any)))
	}
	out = mustCall(t, s, "get_run_events", map[string]any{"run_id": 9, "limit": 100000})
	if len(out["events"].([]any)) != 120 {
		t.Errorf("a huge limit gave %d", len(out["events"].([]any)))
	}
	out = mustCall(t, s, "get_run_events", map[string]any{"run_id": 77})
	if len(out["events"].([]any)) != 0 {
		t.Errorf("a run without log = %v", out)
	}
}

func TestReviewAndPublishActions(t *testing.T) {
	f := newFake()
	s := connect(t, f)
	mustCall(t, s, "approve_run", map[string]any{"run_id": 5})
	mustCall(t, s, "request_changes", map[string]any{"run_id": 5, "comment": "add tests"})
	mustCall(t, s, "publish_card", map[string]any{"card_id": 100})
	out := mustCall(t, s, "edit_artifact", map[string]any{"card_id": 100, "name": "plan.md", "content": "new"})
	if out["content"] != "new" {
		t.Errorf("artifact = %v", out)
	}
	want := []string{`approve 5`, `changes 5 "add tests"`, `publish 100`, `edit 100 plan.md "new"`}
	if !slices.Equal(f.calls, want) {
		t.Errorf("calls = %q, want %q", f.calls, want)
	}
	if _, failure := call(t, s, "request_changes", map[string]any{"run_id": 5, "comment": " "}); !strings.Contains(failure, "comment is required") {
		t.Errorf("failure = %q", failure)
	}
	// O erro do backend chega ao assistente, não derruba o servidor.
	if _, failure := call(t, s, "cancel_run", map[string]any{"run_id": 5}); !strings.Contains(failure, "not active") {
		t.Errorf("failure = %q", failure)
	}
}

func TestListToolsAnswerWithListsEvenWhenEmpty(t *testing.T) {
	s := connect(t, newFake())
	if out := mustCall(t, s, "list_skills", nil); out["skills"] == nil {
		t.Errorf("skills = %v, want []", out)
	}
	if out := mustCall(t, s, "list_agents", nil); len(out["agents"].([]any)) != 1 {
		t.Errorf("agents = %v", out)
	}
	if out := mustCall(t, s, "runner_status", nil); out["connected"] != true || len(out["models"].([]any)) != 2 {
		t.Errorf("runner = %v", out)
	}
	if out := mustCall(t, s, "list_boards", nil); len(out["boards"].([]any)) != 1 {
		t.Errorf("boards = %v", out)
	}
	if out := mustCall(t, s, "list_projects", nil); len(out["projects"].([]any)) != 1 {
		t.Errorf("projects = %v", out)
	}
	if out := mustCall(t, s, "list_card_runs", map[string]any{"card_id": 100}); out["runs"] == nil {
		t.Errorf("runs = %v", out)
	}
}

func ptr[T any](v T) *T { return &v }

// O assistente lê isto ao conectar: tem de dizer o que ele não adivinha sozinho.
func TestServerInstructionsExplainTheFlow(t *testing.T) {
	text := connect(t, newFake()).InitializeResult().Instructions
	for _, want := range []string{"in_review", `column "next"`, "request_changes", "only when the user asks", "web app", "cannot be moved", "never pick another project"} {
		if !strings.Contains(text, want) {
			t.Errorf("the instructions do not mention %q:\n%s", want, text)
		}
	}
}

// inFolder diz em que repositório o assistente foi aberto.
func inFolder(origin string) mcp.Option {
	return mcp.WithFolder(func(context.Context) string { return origin })
}

func TestCardGoesToTheProjectOfTheRepositoryYouAreIn(t *testing.T) {
	f := newFake()
	f.projects = append(f.projects, mcp.Project{ID: 8, Name: "blog", Origin: "github.com/acme/blog"})
	s := connect(t, f, inFolder("github.com/acme/blog"))

	mustCall(t, s, "create_card", map[string]any{"title": "Fix the feed"})
	if !strings.Contains(f.calls[0], "project=8") {
		t.Errorf("call = %q, want the blog project", f.calls[0])
	}
	// Dizer outro projeto continua valendo.
	mustCall(t, s, "create_card", map[string]any{"title": "Fix the cart", "project": "shop"})
	if !strings.Contains(f.calls[1], "project=7") {
		t.Errorf("call = %q, want the shop project", f.calls[1])
	}
}

func TestACardNeverGoesToAnotherProjectWhenTheRepositoryIsNotRegistered(t *testing.T) {
	// Mesmo com um só projeto cadastrado: o repositório novo não pode cair nele.
	f := newFake()
	s := connect(t, f, inFolder("github.com/acme/new-repo"))

	_, failure := call(t, s, "create_card", map[string]any{"title": "Something"})
	for _, want := range []string{"github.com/acme/new-repo", "not registered", "osamu project add", "Do not use another project"} {
		if !strings.Contains(failure, want) {
			t.Errorf("failure %q does not say %q", failure, want)
		}
	}
	if len(f.calls) != 0 {
		t.Errorf("a card was created anyway: %v", f.calls)
	}
	// Quem cita o projeto, escolheu.
	mustCall(t, s, "create_card", map[string]any{"title": "Something", "project": "shop"})
	if len(f.calls) != 1 {
		t.Errorf("calls = %v", f.calls)
	}
}

func TestListProjectsSaysWhichOneIsThisRepository(t *testing.T) {
	f := newFake()
	out := mustCall(t, connect(t, f, inFolder("github.com/acme/shop")), "list_projects", nil)
	if out["folder"] != "github.com/acme/shop" || out["current"].(map[string]any)["name"] != "shop" {
		t.Errorf("registered: %v", out)
	}
	out = mustCall(t, connect(t, f, inFolder("github.com/acme/new-repo")), "list_projects", nil)
	if out["folder"] != "github.com/acme/new-repo" || out["current"] != nil {
		t.Errorf("not registered: %v", out)
	}
	out = mustCall(t, connect(t, f), "list_projects", nil)
	if out["folder"] != "" || out["current"] != nil {
		t.Errorf("not a repository: %v", out)
	}
}
