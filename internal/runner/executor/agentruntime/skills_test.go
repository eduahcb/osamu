package agentruntime

import (
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/runner/executor"
)

func TestSkillsAreLoadedOnDemand(t *testing.T) {
	task := executor.Task{System: "Você revisa código.", Skills: []executor.Skill{
		{Name: "plano", Description: "Como planejar", Body: "CORPO-SECRETO", References: []executor.Reference{{Name: "padroes.md", Content: "use tabs"}}},
	}}

	system := buildSystem(task)
	for _, want := range []string{"Você revisa código.", "1. plano: Como planejar"} {
		if !strings.Contains(system, want) {
			t.Errorf("o contexto inicial não tem %q", want)
		}
	}
	if strings.Contains(system, "CORPO-SECRETO") || strings.Contains(system, "use tabs") {
		t.Error("o texto da skill não deve ir antes de ser pedido")
	}

	tools := skillTools(task.Skills)
	if len(tools) != 2 {
		t.Fatalf("ferramentas = %d", len(tools))
	}
	body, err := tools[0].run(nil, toolArgs{Name: "plano"})
	if err != nil || !strings.Contains(body, "CORPO-SECRETO") || !strings.Contains(body, "padroes.md") {
		t.Errorf("read_skill = %q, %v", body, err)
	}
	if ref, err := tools[1].run(nil, toolArgs{Skill: "plano", Name: "padroes.md"}); err != nil || ref != "use tabs" {
		t.Errorf("read_reference = %q, %v", ref, err)
	}
	if _, err := tools[0].run(nil, toolArgs{Name: "outra"}); err == nil {
		t.Error("skill desconhecida deveria falhar")
	}
}
