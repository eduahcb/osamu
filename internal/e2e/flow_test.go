package e2e

import (
	"fmt"
	"strings"
	"testing"
)

type flowCard struct {
	ID       int64 `json:"id"`
	ColumnID int64 `json:"column_id"`
}

func TestApprovalAndAutoAdvance(t *testing.T) {
	s := start(t)
	var repo, b, plan, doing, review, planner, dev, card struct {
		ID int64 `json:"id"`
	}
	s.call("POST", "/api/repositories", fmt.Sprintf(`{"name":"r","path":%q}`, s.repo), 201, &repo)
	s.call("POST", "/api/boards", `{"name":"b"}`, 201, &b)
	cols := fmt.Sprintf("/api/boards/%d/columns", b.ID)
	s.call("POST", cols, `{"name":"Plan"}`, 201, &plan)
	s.call("POST", cols, `{"name":"Doing"}`, 201, &doing)
	s.call("POST", cols, `{"name":"Review"}`, 201, &review)
	s.call("POST", "/api/agents", `{"name":"planner","instructions":"PLANEJE","model":"","tools":["read"],"skill_ids":[]}`, 201, &planner)
	s.call("POST", "/api/agents", `{"name":"dev","instructions":"IMPLEMENTE","model":"","tools":["read","edit"],"skill_ids":[]}`, 201, &dev)
	config := func(column, agent int64, produces, advance string, status int) {
		t.Helper()
		body := fmt.Sprintf(`{"agent_id":%d,"produces":%q,"advance":%q}`, agent, produces, advance)
		s.call("PUT", fmt.Sprintf("/api/columns/%d/agent", column), body, status, nil)
	}
	config(plan.ID, planner.ID, "../x", "approval", 400)
	config(plan.ID, planner.ID, "plan.md", "sempre", 400)
	config(plan.ID, planner.ID, "plan.md", "approval", 200)
	config(doing.ID, dev.ID, "", "auto", 200)

	columnOfCard := func() int64 {
		t.Helper()
		var view struct {
			Columns []struct {
				Cards []flowCard `json:"cards"`
			} `json:"columns"`
		}
		s.call("GET", fmt.Sprintf("/api/boards/%d", b.ID), "", 200, &view)
		for _, col := range view.Columns {
			for _, c := range col.Cards {
				if c.ID == card.ID {
					return c.ColumnID
				}
			}
		}
		t.Fatal("card sumiu")
		return 0
	}
	type artifact struct {
		Name    string `json:"name"`
		Version int    `json:"version"`
		Content string `json:"content"`
	}
	document := func() artifact {
		t.Helper()
		var list []artifact
		s.call("GET", fmt.Sprintf("/api/cards/%d/artifacts", card.ID), "", 200, &list)
		if len(list) != 1 {
			t.Fatalf("documentos = %+v", list)
		}
		return list[0]
	}

	// O planejador esquece o documento, é cobrado, grava e espera aprovação.
	s.call("POST", fmt.Sprintf("/api/columns/%d/cards", plan.ID), fmt.Sprintf(`{"title":"login","repository_id":%d}`, repo.ID), 201, &card)
	first := s.waitRun(card.ID, "succeeded")
	if got := document(); got.Name != "plan.md" || got.Version != 1 || got.Content != "PLANO-1" {
		t.Errorf("documento = %+v", got)
	}
	if first.Review != "pending" || columnOfCard() != plan.ID {
		t.Errorf("deveria esperar aprovação: %+v", first)
	}
	if strings.Contains((*s.requests)[0], `"write_file"`) {
		t.Error("quem só lê não deveria receber write_file")
	}

	// Pedir mudanças roda a etapa de novo, com o comentário e o rascunho.
	before := len(*s.requests)
	s.call("POST", fmt.Sprintf("/api/runs/%d/request-changes", first.ID), `{"comment":""}`, 400, nil)
	s.call("POST", fmt.Sprintf("/api/runs/%d/request-changes", first.ID), `{"comment":"DETALHE-MAIS"}`, 204, nil)
	s.call("POST", fmt.Sprintf("/api/runs/%d/approve", first.ID), `{}`, 409, nil)
	second := s.waitNewRun(card.ID, first.ID, "succeeded")
	sent := (*s.requests)[before]
	if !strings.Contains(sent, "DETALHE-MAIS") || !strings.Contains(sent, "PLANO-1") {
		t.Errorf("a nova execução não recebeu o pedido: %s", sent)
	}
	if got := document(); got.Version != 2 {
		t.Errorf("versão = %d", got.Version)
	}

	// Você edita o plano e aprova: o dev recebe a sua versão, e o card avança sozinho até Review.
	s.call("PUT", fmt.Sprintf("/api/cards/%d/artifacts/outro.md", card.ID), `{"content":"x"}`, 404, nil)
	s.call("PUT", fmt.Sprintf("/api/cards/%d/artifacts/plan.md", card.ID), `{"content":"PLANO-EDITADO"}`, 200, nil)
	before = len(*s.requests)
	s.call("POST", fmt.Sprintf("/api/runs/%d/approve", second.ID), `{}`, 204, nil)
	s.waitNewRun(card.ID, second.ID, "succeeded")
	if sent := (*s.requests)[before]; !strings.Contains(sent, "PLANO-EDITADO") || !strings.Contains(sent, "IMPLEMENTE") {
		t.Errorf("o dev não recebeu o plano: %s", sent)
	}
	if got := columnOfCard(); got != review.ID {
		t.Errorf("coluna = %d, quero Review (%d)", got, review.ID)
	}

	// Publicar entra na mesma fila. Sem "origin" no repositório, falha com um motivo claro.
	s.call("POST", fmt.Sprintf("/api/cards/%d/publish", card.ID), `{}`, 204, nil)
	var runs []run
	s.call("GET", fmt.Sprintf("/api/cards/%d/runs", card.ID), "", 200, &runs)
	failed := s.waitNewRun(card.ID, runs[1].ID, "failed")
	if !strings.Contains(failed.Error, "origin") {
		t.Errorf("erro = %q", failed.Error)
	}
}
