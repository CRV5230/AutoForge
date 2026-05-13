package spec

import (
	"testing"

	"github.com/autoforge/autoforge/internal/core"
)

func TestBuildLandscape(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		Goal: "Build a system",
		Modules: []core.ModuleSpec{
			{
				Name:       "web",
				Purpose:    "Serves UI",
				Inputs:     []string{"HTTP request"},
				Outputs:    []string{"HTML page"},
				Interfaces: []string{"HTTP"},
			},
			{
				Name:       "api",
				Purpose:    "Business logic",
				Inputs:     []string{"API call"},
				Outputs:    []string{"JSON response"},
				Interfaces: []string{"HTTP", "gRPC"},
			},
		},
		AcceptanceCriteria: []string{
			"should serve web pages",
			"should process API requests",
		},
		Risks:       []string{"Scaling concerns"},
		Assumptions: []string{"Users have browsers"},
	}

	ls := BuildLandscape(handoff)

	if ls.Goal != "Build a system" {
		t.Fatalf("expected goal 'Build a system', got %q", ls.Goal)
	}

	if len(ls.Modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(ls.Modules))
	}

	if len(ls.Interfaces) != 2 {
		t.Fatalf("expected 2 unique interfaces, got %d: %v", len(ls.Interfaces), ls.Interfaces)
	}

	if len(ls.Risks) != 1 || ls.Risks[0] != "Scaling concerns" {
		t.Fatal("risks not preserved correctly")
	}

	if len(ls.Milestones) != 2 {
		t.Fatalf("expected 2 milestones from acceptance criteria, got %d", len(ls.Milestones))
	}
}

func TestSpecDelta(t *testing.T) {
	old := &core.SpecHandoffPacket{
		Goal:               "Build a small system",
		Modules:            []core.ModuleSpec{{Name: "mod-a", Purpose: "A", Inputs: []string{"a"}, Outputs: []string{"b"}}},
		AcceptanceCriteria: []string{"should work"},
		Risks:              []string{"risk-a"},
		Assumptions:        []string{"assume-a"},
		Unresolved:         []string{"todo-x"},
	}

	new := &core.SpecHandoffPacket{
		Goal:               "Build a LARGE system",
		Modules:            []core.ModuleSpec{{Name: "mod-a", Purpose: "A", Inputs: []string{"a"}, Outputs: []string{"b"}}, {Name: "mod-b", Purpose: "B", Inputs: []string{"c"}, Outputs: []string{"d"}}},
		AcceptanceCriteria: []string{"should work", "should also work"},
		Risks:              []string{"risk-b"},
		Assumptions:        []string{"assume-a"},
		Unresolved:         nil,
	}

	delta := DiffSpecs(old, new)

	// Goal changed.
	if len(delta.Changed) == 0 || !containsSubstring(delta.Changed, "goal") {
		t.Fatal("expected goal change in delta")
	}

	// Module added.
	if len(delta.Added) == 0 || !containsSubstring(delta.Added, "mod-b") {
		t.Fatal("expected mod-b to be in added items")
	}

	// AC added.
	acAdded := false
	for _, a := range delta.Added {
		if a == "ac: should also work" {
			acAdded = true
			break
		}
	}
	if !acAdded {
		t.Fatal("expected new AC in added items")
	}

	// Risk removed, risk added.
	if !containsSubstring(delta.Removed, "risk-a") {
		t.Fatal("expected risk-a in removed items")
	}
	if !containsSubstring(delta.Added, "risk-b") {
		t.Fatal("expected risk-b in added items")
	}

	// Unresolved removed.
	if !containsSubstring(delta.Removed, "todo-x") {
		t.Fatal("expected todo-x in removed items")
	}
}

func TestSpecDelta_Identical(t *testing.T) {
	handoff := &core.SpecHandoffPacket{
		Goal:    "Same goal",
		Modules: []core.ModuleSpec{{Name: "m1", Purpose: "P1", Inputs: []string{"in"}, Outputs: []string{"out"}}},
	}

	delta := DiffSpecs(handoff, handoff)

	if len(delta.Added) > 0 || len(delta.Removed) > 0 || len(delta.Changed) > 0 {
		t.Fatal("expected empty delta for identical specs")
	}
}

func containsSubstring(items []string, substr string) bool {
	for _, item := range items {
		if len(item) >= len(substr) {
			for i := 0; i <= len(item)-len(substr); i++ {
				if item[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}
