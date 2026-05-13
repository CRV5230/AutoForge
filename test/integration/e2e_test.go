package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
)

// TestE2E_HappyPath exercises the full pipeline: init -> interview -> plan -> run -> verify.
func TestE2E_HappyPath(t *testing.T) {
	dir := t.TempDir()
	autoforgeDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
		t.Fatal(err)
	}

	// --- Phase 1: Init ---
	eventLogPath := filepath.Join(autoforgeDir, "event.log")

	eventLog, err := memory.NewEventLog(eventLogPath)
	if err != nil {
		t.Fatalf("init event log: %v", err)
	}
	defer eventLog.Close()

	machine := core.NewMachine(eventLog)
	if st := machine.CurrentState(); st != types.StateIDLE {
		t.Fatalf("expected IDLE, got %s", st)
	}

	// --- Phase 2: Interview (spec assembly) ---
	handoff := spec.AssembleHandoff(
		"Build a CLI tool",
		[]core.ModuleSpec{
			{Name: "cli", Purpose: "CLI entry point", Inputs: []string{"config"}, Outputs: []string{"commands"}, Interfaces: []string{"Run"}},
			{Name: "memory", Purpose: "Event log", Inputs: []string{"events"}, Outputs: []string{"log"}, Interfaces: []string{"Append", "Replay"}},
		},
		[]string{"CLI tool accepts --help", "Event log supports append and replay"},
		[]string{"Disk corruption"},
		[]string{"Go 1.22+ installed"},
		nil,
	)
	if handoff.Goal == "" {
		t.Fatal("handoff goal is empty")
	}
	if len(handoff.Modules) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(handoff.Modules))
	}

	// Validate handoff.
	if err := spec.ValidateHandoff(handoff); err != nil {
		t.Fatalf("handoff validation failed: %v", err)
	}

	// Generate schema.
	schema, err := spec.GenerateJSONSchema(handoff)
	if err != nil {
		t.Fatalf("schema generation failed: %v", err)
	}
	if schema.Title == "" {
		t.Fatal("schema title is empty")
	}

	// Readiness gate.
	readiness := spec.SpecReadinessGate(handoff)
	if readiness.Result == types.GateVERIFIED {
		t.Logf("readiness gate: %s (expected NOT_VERIFIED for partial spec)", readiness.Result)
	}

	// Transition: IDLE -> RUNNING.
	if err := machine.Start(); err != nil {
		t.Fatalf("machine.Start failed: %v", err)
	}

	// --- Phase 3: Plan ---
	builder := plan.NewDAGBuilder()
	dag, err := builder.BuildDAG(handoff)
	if err != nil {
		t.Fatalf("BuildDAG failed: %v", err)
	}
	if len(dag.Tasks) < 2 {
		t.Fatalf("expected >= 2 tasks, got %d", len(dag.Tasks))
	}

	// Validate DAG constraints.
	if err := plan.ValidateDAGConstraints(dag); err != nil {
		t.Fatalf("DAG constraint validation failed: %v", err)
	}

	// Topological sort.
	topo, err := plan.TopologicalSort(dag)
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}
	if len(topo) != len(dag.Tasks) {
		t.Fatalf("topo order has %d entries, expected %d", len(topo), len(dag.Tasks))
	}

	// --- Phase 4: Run (simulate task execution) ---
	completed := make([]string, 0)
	for i := 0; i < len(dag.Tasks); i++ {
		frontier := dag.ActiveFrontier(completed)
		if len(frontier) == 0 {
			break
		}
		// Complete the first frontier task.
		taskID := frontier[0].ID
		completed = append(completed, taskID)

		// Simulate task completion by updating status.
		for j := range dag.Tasks {
			if dag.Tasks[j].ID == taskID {
				dag.Tasks[j].Status = types.TaskCompleted
				break
			}
		}
	}

	if len(completed) == 0 {
		t.Error("no tasks were completed during the run phase")
	}

	// --- Phase 5: Verify ---
	// Transition to all_done.
	if err := machine.Stop(); err != nil {
		t.Fatalf("machine.Stop failed: %v", err)
	}

	gateway := &verify.Gateway{RootDir: dir}
	report := gateway.RunChecks(nil, dag)
	if report == nil {
		t.Fatal("gateway returned nil report")
	}

	// Render the decision card.
	card := confirm.RenderCard(*report, machine.CurrentState())
	if card.Gate == "" || card.Decision == "" {
		t.Error("decision card has empty fields")
	}
}

// TestE2E_SpecSchemaRoundtrip verifies spec -> schema -> handoff roundtrip.
func TestE2E_SpecSchemaRoundtrip(t *testing.T) {
	handoff := spec.AssembleHandoff(
		"Test project",
		[]core.ModuleSpec{
			{Name: "api", Purpose: "HTTP API", Inputs: []string{"db"}, Outputs: []string{"json"}, Interfaces: []string{"handler"}},
		},
		[]string{"All tests pass"},
		nil, nil, nil,
	)

	schemaBytes, err := spec.GenerateSpecSchema(handoff)
	if err != nil {
		t.Fatalf("GenerateSpecSchema: %v", err)
	}

	var parsedSchema map[string]any
	if err := json.Unmarshal(schemaBytes, &parsedSchema); err != nil {
		t.Fatalf("failed to parse schema as JSON: %v", err)
	}
	if parsedSchema["title"] != "SpecHandoffPacket" {
		t.Errorf("schema title = %q, want SpecHandoffPacket", parsedSchema["title"])
	}
}

// TestE2E_PlanWithValidation verifies plan generation + gate validation.
func TestE2E_PlanWithValidation(t *testing.T) {
	handoff := spec.AssembleHandoff(
		"Test Plan",
		[]core.ModuleSpec{
			{Name: "mod_a", Purpose: "Module A", Inputs: []string{"data"}, Outputs: []string{"result_a"}, Interfaces: []string{"ProcessA"}},
			{Name: "mod_b", Purpose: "Module B", Inputs: []string{"result_a"}, Outputs: []string{"result_b"}, Interfaces: []string{"ProcessB"}},
		},
		[]string{"Output matches expected"},
		nil, nil, nil,
	)

	builder := plan.NewDAGBuilder()
	dag, err := builder.BuildDAG(handoff)
	if err != nil {
		t.Fatalf("BuildDAG: %v", err)
	}

	// Gate validation.
	gateReport := builder.ValidateDAG(dag)
	if gateReport.Result == types.GateFAILED {
		t.Errorf("DAG validation failed: %+v", gateReport.HardBlocks)
	}

	// Verify DAG is acyclic.
	_, err = plan.TopologicalSort(dag)
	if err != nil {
		t.Fatalf("DAG has cycles: %v", err)
	}

	// Critical path should be reasonable.
	cpNodes, cpLen := plan.CriticalPath(dag)
	if cpLen < 1 {
		t.Errorf("critical path too short: %d", cpLen)
	}
	if cpLen > plan.MaxCriticalPath {
		t.Errorf("critical path %d exceeds max %d", cpLen, plan.MaxCriticalPath)
	}
	_ = cpNodes
}

// TestE2E_ConfirmCardThroughPipeline verifies confirmation surface through full pipeline.
func TestE2E_ConfirmCardThroughPipeline(t *testing.T) {
	dir := t.TempDir()
	autoforgeDir := filepath.Join(dir, ".autoforge")
	os.MkdirAll(autoforgeDir, 0755)

	logPath := filepath.Join(autoforgeDir, "event.log")
	elog, _ := memory.NewEventLog(logPath)
	defer elog.Close()

	machine := core.NewMachine(elog)
	machine.Start()

	// Run verify checks and render results via both renderers.
	gateway := &verify.Gateway{RootDir: dir}
	report := gateway.RunChecks(nil, nil)

	// Structured card.
	structCard := confirm.RenderCard(*report, machine.CurrentState())
	if structCard.Gate == "" || structCard.Decision == "" {
		t.Error("structured card has empty fields")
	}

	// Text card.
	textCard := confirm.RenderCardText(*report, machine.CurrentState())
	if len(textCard) == 0 {
		t.Error("text card is empty")
	}

	// New metrics tracking.
	metrics := confirm.NewCalibratedConfirmationQuality(nil)
	metrics.RecordDecision("approved")
	metrics.RecordDecision("revised")
	if metrics.TotalDecisions() != 2 {
		t.Errorf("expected 2 decisions, got %d", metrics.TotalDecisions())
	}
}

// TestE2E_TempDirIsolation verifies that tests use isolated directories.
func TestE2E_TempDirIsolation(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()

	path1 := filepath.Join(dir1, ".autoforge", "event.log")
	path2 := filepath.Join(dir2, ".autoforge", "event.log")
	os.MkdirAll(filepath.Dir(path1), 0755)
	os.MkdirAll(filepath.Dir(path2), 0755)

	// Write to dir1.
	log1, _ := memory.NewEventLog(path1)
	log1.Append(types.EventLogEntry{
		EventID:   "e1",
		EventType: types.EventStateTransition,
		Timestamp: time.Now(),
		Payload:   []byte(`{"test":true}`),
	})
	log1.Close()

	// Verify dir2 is unaffected by checking no events exist there.
	log2, err := memory.NewEventLog(path2)
	if err != nil {
		t.Fatal(err)
	}
	defer log2.Close()
	entries2, _ := log2.Replay("")
	if len(entries2) != 0 {
		t.Errorf("dir2 should be empty, got %d entries", len(entries2))
	}
}
