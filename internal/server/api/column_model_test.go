package api_test

import (
	"fmt"
	"testing"
)

// O mesmo agente em colunas diferentes, cada uma com o seu modelo; trocar o modelo depois não mexe no agente.
func TestColumnModel(t *testing.T) {
	srv := newServer(t)
	var board, agent, plan, build id
	call(t, srv, "POST", "/api/boards", `{"name":"b"}`, 201, &board)
	call(t, srv, "POST", "/api/agents", `{"name":"dev","instructions":"faça","tools":["read"]}`, 201, &agent)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", board.ID), `{"name":"Plan"}`, 201, &plan)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", board.ID), `{"name":"Build"}`, 201, &build)

	type column struct {
		AgentID *int64 `json:"agent_id"`
		Model   string `json:"model"`
	}
	set := func(col id, body string, status int) column {
		var out column
		call(t, srv, "PUT", fmt.Sprintf("/api/columns/%d/agent", col.ID), body, status, &out)
		return out
	}
	with := func(model string) string {
		return fmt.Sprintf(`{"agent_id":%d,"produces":"","advance":"manual","model":%q}`, agent.ID, model)
	}

	if got := set(plan, with("strong-model"), 200); got.Model != "strong-model" {
		t.Errorf("plan = %+v", got)
	}
	if got := set(build, with("  weak-model "), 200); got.Model != "weak-model" {
		t.Errorf("build (trimmed) = %+v", got)
	}
	// Sem o campo, o modelo fica como estava: a tela antiga edita a coluna sem apagá-lo.
	if got := set(plan, fmt.Sprintf(`{"agent_id":%d,"produces":"Plan","advance":"manual"}`, agent.ID), 200); got.Model != "strong-model" {
		t.Errorf("without the field = %+v", got)
	}
	// Vazio é uma escolha: usar o padrão do runner.
	if got := set(plan, with(""), 200); got.Model != "" {
		t.Errorf("cleared = %+v", got)
	}
	// Tirar o agente tira o modelo junto.
	if got := set(build, `{"agent_id":null,"produces":"","advance":"manual"}`, 200); got.AgentID != nil || got.Model != "" {
		t.Errorf("without agent = %+v", got)
	}
	// O quadro devolve o modelo de cada coluna.
	var loaded struct {
		Columns []struct {
			Name  string `json:"name"`
			Model string `json:"model"`
		} `json:"columns"`
	}
	set(plan, with("strong-model"), 200)
	call(t, srv, "GET", fmt.Sprintf("/api/boards/%d", board.ID), "", 200, &loaded)
	if len(loaded.Columns) != 2 || loaded.Columns[0].Model != "strong-model" || loaded.Columns[1].Model != "" {
		t.Errorf("board = %+v", loaded)
	}

	for _, bad := range []string{with("two words"), with("a\tb"), with(fmt.Sprintf("%0201d", 1))} {
		set(plan, bad, 400)
	}

	// O agente não carrega mais modelo: a web antiga que ainda o envia não quebra, e ele é ignorado.
	var out map[string]any
	call(t, srv, "PUT", fmt.Sprintf("/api/agents/%d", agent.ID), `{"name":"dev","instructions":"faça","model":"ignored","tools":["read"]}`, 200, &out)
	if model, ok := out["model"]; !ok || model != "" {
		t.Errorf("the agent's model must be present and empty (the old web reads it), got %v (present: %v)", model, ok)
	}
}

func TestRunnerModelsEndpoints(t *testing.T) {
	srv := newServer(t)
	var models struct {
		Connected bool     `json:"connected"`
		Executor  string   `json:"executor"`
		Models    []string `json:"models"`
		Error     string   `json:"error"`
		UpdatedAt *string  `json:"updated_at"`
		Providers []any    `json:"providers"`
		Default   string   `json:"default"`
	}
	call(t, srv, "GET", "/api/runner/models", "", 200, &models)
	if models.Connected || models.Models == nil || len(models.Models) != 0 || models.UpdatedAt != nil || models.Providers == nil || len(models.Providers) != 0 {
		t.Errorf("empty = %+v", models)
	}
	// Sem runner conectado, pedir a lista de novo é um conflito claro.
	call(t, srv, "POST", "/api/runner/models/refresh", "", 409, nil)
}

// A coluna escolhe o provedor pelo nome: ausente mantém, vazio deixa o runner decidir, nome inválido é recusado.
func TestColumnProvider(t *testing.T) {
	srv := newServer(t)
	var board, agent, col id
	call(t, srv, "POST", "/api/boards", `{"name":"b"}`, 201, &board)
	call(t, srv, "POST", "/api/agents", `{"name":"dev","instructions":"faça","tools":["read"]}`, 201, &agent)
	call(t, srv, "POST", fmt.Sprintf("/api/boards/%d/columns", board.ID), `{"name":"Plan"}`, 201, &col)

	type column struct {
		AgentID  *int64 `json:"agent_id"`
		Provider string `json:"provider"`
	}
	set := func(body string, status int) column {
		var out column
		call(t, srv, "PUT", fmt.Sprintf("/api/columns/%d/agent", col.ID), body, status, &out)
		return out
	}
	with := func(provider string) string {
		return fmt.Sprintf(`{"agent_id":%d,"produces":"","advance":"manual","provider":%q}`, agent.ID, provider)
	}

	if got := set(with(" gemini-2 "), 200); got.Provider != "gemini-2" {
		t.Errorf("set = %+v", got)
	}
	if got := set(fmt.Sprintf(`{"agent_id":%d,"produces":"","advance":"manual"}`, agent.ID), 200); got.Provider != "gemini-2" {
		t.Errorf("absent must keep the provider, got %+v", got)
	}
	if got := set(with(""), 200); got.Provider != "" {
		t.Errorf("cleared = %+v", got)
	}
	for _, bad := range []string{"Gemini", "two words", "-x", fmt.Sprintf("%033d", 1)} {
		set(with(bad), 400)
	}
	set(with("claude"), 200)
	if got := set(`{"agent_id":null,"produces":"","advance":"manual"}`, 200); got.AgentID != nil || got.Provider != "" {
		t.Errorf("without agent = %+v", got)
	}
}
