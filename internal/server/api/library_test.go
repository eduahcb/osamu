package api_test

import (
	"fmt"
	"testing"
)

func TestListsAndEdits(t *testing.T) {
	srv := newServer(t)
	var boards boardPage
	call(t, srv, "GET", "/api/boards", "", 200, &boards)
	if boards.Items == nil || len(boards.Items) != 0 || boards.Total != 0 {
		t.Errorf("quadros no começo: %+v", boards)
	}
	for _, path := range []string{"/api/repositories", "/api/skills", "/api/agents"} {
		var list []any
		call(t, srv, "GET", path, "", 200, &list)
		if list == nil || len(list) != 0 {
			t.Errorf("%s deveria ser [] no começo: %v", path, list)
		}
	}

	var board, column, skill, agent id
	call(t, srv, "POST", "/api/boards", `{"name":"b"}`, 201, &board)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", board.ID), `{"name":"A"}`, 201, &column)
	call(t, srv, "PATCH", fmt.Sprintf("/api/columns/%d", column.ID), `{"name":"B"}`, 200, nil)
	call(t, srv, "PATCH", "/api/columns/999", `{"name":"B"}`, 404, nil)
	call(t, srv, "PATCH", fmt.Sprintf("/api/columns/%d", column.ID), `{"name":" "}`, 400, nil)

	call(t, srv, "POST", "/api/skills", `{"name":"s","description":"","body":"x","references":[]}`, 400, nil)
	call(t, srv, "POST", "/api/skills", `{"name":"s","description":"d","body":"x","references":[{"name":"r","content":""},{"name":"r","content":""}]}`, 400, nil)
	call(t, srv, "POST", "/api/skills", `{"name":"s","description":"d","body":"x","references":[]}`, 201, &skill)
	call(t, srv, "PUT", "/api/skills/999", `{"name":"z","description":"d","body":"x","references":[]}`, 404, nil)

	body := func(name string, skills string) string {
		return fmt.Sprintf(`{"name":%q,"instructions":"","model":"","tools":["read"],"skill_ids":[%s]}`, name, skills)
	}
	call(t, srv, "POST", "/api/agents", body("a", ""), 400, nil)
	call(t, srv, "POST", "/api/agents", body("a", "999"), 400, nil)
	call(t, srv, "POST", "/api/agents", body("a", fmt.Sprint(skill.ID)), 201, &agent)
	call(t, srv, "PUT", fmt.Sprintf("/api/agents/%d", agent.ID), body("novo", fmt.Sprint(skill.ID)), 200, nil)

	var agents []struct {
		Name    string `json:"name"`
		Version int    `json:"version"`
	}
	call(t, srv, "GET", "/api/agents", "", 200, &agents)
	if len(agents) != 1 || agents[0].Name != "novo" || agents[0].Version != 2 {
		t.Errorf("agentes = %+v", agents)
	}
	var skills []id
	call(t, srv, "GET", "/api/skills", "", 200, &skills)
	if len(skills) != 1 {
		t.Errorf("skills = %+v", skills)
	}

	call(t, srv, "DELETE", fmt.Sprintf("/api/agents/%d", agent.ID), "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/agents/%d", agent.ID), "", 404, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/skills/%d", skill.ID), "", 204, nil)
	call(t, srv, "DELETE", fmt.Sprintf("/api/skills/%d", skill.ID), "", 404, nil)
	for _, path := range []string{"/api/cards/x/runs", "/api/cards/x/artifacts", "/api/runs/x/events", "/api/runs/x/stream"} {
		call(t, srv, "GET", path, "", 400, nil)
	}
	call(t, srv, "GET", "/api/runs/999/stream", "", 404, nil)
	call(t, srv, "POST", "/api/runs/999/approve", `{}`, 404, nil)
	call(t, srv, "POST", "/api/runs/999/cancel", `{}`, 409, nil)
}

func TestPublishNeedsACommit(t *testing.T) {
	srv := newServer(t)
	var repo, board, column, card id
	call(t, srv, "POST", "/api/repositories", `{"name":"r","path":"/tmp/r"}`, 201, &repo)
	call(t, srv, "POST", "/api/boards", `{"name":"b"}`, 201, &board)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", board.ID), `{"name":"A"}`, 201, &column)
	call(t, srv, "POST", fmt.Sprintf("/api/columns/%d/cards", column.ID), fmt.Sprintf(`{"title":"t","repository_id":%d}`, repo.ID), 201, &card)
	call(t, srv, "POST", fmt.Sprintf("/api/cards/%d/publish", card.ID), `{}`, 409, nil)
	call(t, srv, "POST", "/api/cards/999/publish", `{}`, 404, nil)
}
