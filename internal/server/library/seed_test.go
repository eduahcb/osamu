package library_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/eduahcb/osamu/internal/server/library"
	"github.com/eduahcb/osamu/internal/server/store/storetest"
)

func TestSeedAgentsOnAnEmptyLibrary(t *testing.T) {
	ctx := context.Background()
	lib := library.NewService(storetest.Open(t))

	n, err := lib.SeedAgents(ctx)
	if err != nil || n != 2 {
		t.Fatalf("SeedAgents = %d, %v; want 2", n, err)
	}
	agents, err := lib.Agents(ctx)
	if err != nil || len(agents) != 2 {
		t.Fatalf("agents = %d, %v", len(agents), err)
	}
	byName := map[string]library.Agent{}
	for _, a := range agents {
		byName[a.Name] = a
	}

	plan, impl := byName["dev-plan"], byName["dev-implement"]
	// Quem planeja só lê; quem implementa também edita.
	if !slices.Equal(plan.Tools, []string{"read"}) || !slices.Equal(impl.Tools, []string{"read", "edit"}) {
		t.Fatalf("tools: plan %v, implement %v", plan.Tools, impl.Tools)
	}
	for _, a := range []library.Agent{plan, impl} {
		if a.Description == "" || a.Instructions == "" || a.Model != "" || a.Version != 1 {
			t.Errorf("%s is incomplete: %+v", a.Name, a)
		}
	}
	// O segundo precisa saber que recebe o plano do primeiro.
	if !strings.Contains(impl.Instructions, "plano") || !strings.Contains(plan.Instructions, "Plano") {
		t.Error("the instructions do not mention the plan")
	}
}

func TestSeedAgentsLeavesAnExistingLibraryAlone(t *testing.T) {
	ctx := context.Background()
	lib := library.NewService(storetest.Open(t))
	if _, err := lib.SaveAgent(ctx, 0, library.AgentInput{Name: "mine", Instructions: "x", Tools: []string{"read"}}); err != nil {
		t.Fatal(err)
	}
	if n, err := lib.SeedAgents(ctx); err != nil || n != 0 {
		t.Fatalf("SeedAgents = %d, %v; want 0", n, err)
	}
	agents, _ := lib.Agents(ctx)
	if len(agents) != 1 || agents[0].Name != "mine" {
		t.Fatalf("agents = %+v", agents)
	}

	// Rodar de novo num banco semeado não duplica.
	fresh := library.NewService(storetest.Open(t))
	fresh.SeedAgents(ctx)
	if n, _ := fresh.SeedAgents(ctx); n != 0 {
		t.Fatalf("second seed created %d", n)
	}
	if agents, _ := fresh.Agents(ctx); len(agents) != 2 {
		t.Fatalf("agents = %d, want 2", len(agents))
	}
}
