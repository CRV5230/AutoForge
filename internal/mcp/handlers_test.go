package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// testEventLog implements core.EventLogger for test assertions.
type testEventLog struct {
	entries []types.EventLogEntry
}

func (l *testEventLog) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *testEventLog) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	return l.entries, nil
}
func (l *testEventLog) Validate() error { return nil }

// stubSpecEngine implements core.SpecEngine for tests.
type stubSpecEngine struct{}

func (s *stubSpecEngine) RunInterview() (*core.SpecHandoffPacket, error) { return nil, nil }
func (s *stubSpecEngine) ReadinessGate(sp *core.SpecHandoffPacket) *types.GateReport {
	return &types.GateReport{}
}
func (s *stubSpecEngine) HandoffPacket() (*core.SpecHandoffPacket, error) { return nil, nil }
func (s *stubSpecEngine) Ask(q, a string) bool                            { return false }
func (s *stubSpecEngine) RoundCount() int                                 { return 0 }
func (s *stubSpecEngine) Convergence() bool                               { return false }

// stubPlanEngine implements core.PlanEngine for tests.
type stubPlanEngine struct{}

func (s *stubPlanEngine) BuildDAG(sp *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	return nil, nil
}
func (s *stubPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}
func (s *stubPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return nil, nil
}

// stubVerifyGateway implements core.VerificationGateway for tests.
type stubVerifyGateway struct {
	report *types.GateReport
}

func (s *stubVerifyGateway) RunChecks(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport {
	if s.report != nil {
		return s.report
	}
	return &types.GateReport{}
}

// stubConfirmSurface implements core.ConfirmationSurface for tests.
type stubConfirmSurface struct{}

func (s *stubConfirmSurface) RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard {
	return nil
}

func newTestHandler() *Handler {
	log := &testEventLog{}
	m := core.NewMachine(log)
	return NewHandler(m, log, &stubSpecEngine{}, &stubPlanEngine{}, &stubVerifyGateway{}, &stubConfirmSurface{})
}

func TestHandleTaskDispatch_DrivesMachine(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()

	h.DAG = &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "test task", Status: types.TaskPending},
		},
	}

	raw, _ := json.Marshal(map[string]string{"task_id": "T1"})
	result, err := h.handleTaskDispatch(raw)
	if err != nil {
		t.Fatalf("handleTaskDispatch failed: %v", err)
	}

	r, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}
	if r["status"] != "dispatched" {
		t.Errorf("expected status=dispatched, got %v", r["status"])
	}

	// Verify the event was logged.
	log := h.EventLog.(*testEventLog)
	found := false
	for _, e := range log.entries {
		if e.EventType == types.EventTaskDispatched {
			if e.Timestamp.IsZero() {
				t.Fatal("task_dispatched timestamp is zero")
			}
			found = true
			break
		}
	}
	if !found {
		t.Error("expected EventTaskDispatched in log, not found")
	}
}

func TestHandleTaskComplete_AdvancesMachine(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()

	evidence := `{"status":"ok","output":"build passed"}`
	raw, _ := json.Marshal(map[string]string{"task_id": "T1", "evidence": evidence})
	result, err := h.handleTaskComplete(raw)
	if err != nil {
		t.Fatalf("handleTaskComplete failed: %v", err)
	}

	r, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}
	if r["new_state"] != "RUNNING" {
		t.Errorf("expected new_state=RUNNING, got %v", r["new_state"])
	}

	// Verify EventTaskCompleted was logged.
	log := h.EventLog.(*testEventLog)
	found := false
	for _, e := range log.entries {
		if e.EventType == types.EventTaskCompleted {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected EventTaskCompleted in log, not found")
	}
}

func TestHandleTaskComplete_WithFailure_ClassifiesAndRoutes(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()

	evidence := `{"status":"failed","error":"build error"}`
	raw, _ := json.Marshal(map[string]string{"task_id": "T1", "evidence": evidence})
	result, err := h.handleTaskComplete(raw)
	if err != nil {
		t.Fatalf("handleTaskComplete failed: %v", err)
	}

	r, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map result")
	}
	if fc, ok := r["failure_class"]; !ok {
		t.Error("expected failure_class in response")
	} else {
		_ = fc
	}
	if ra, ok := r["recovery_action"]; !ok {
		t.Error("expected recovery_action in response")
	} else {
		_ = ra
	}
}

func TestHandleTaskDispatch_NotRunning(t *testing.T) {
	h := newTestHandler()
	// Machine is IDLE.

	raw, _ := json.Marshal(map[string]string{"task_id": "T1"})
	_, err := h.handleTaskDispatch(raw)
	if err == nil {
		t.Fatal("expected error for non-RUNNING machine, got nil")
	}
	if !strings.Contains(err.Error(), "not running") {
		t.Errorf("expected 'not running' in error, got: %v", err)
	}
}

func TestHandleDecisionRespond_Approved(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()
	h.Machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	h.Machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8")

	raw, _ := json.Marshal(map[string]string{"card_id": "card-1", "decision": "approve"})
	result, err := h.handleDecisionRespond(raw)
	if err != nil {
		t.Fatalf("handleDecisionRespond failed: %v", err)
	}

	r := result.(map[string]any)
	if r["resolution"] != "APPROVED" {
		t.Errorf("expected APPROVED, got %v", r["resolution"])
	}
	if h.Machine.CurrentState() != types.StateRUNNING {
		t.Errorf("expected RUNNING after approve, got %s", h.Machine.CurrentState())
	}
}

func TestHandleDecisionRespond_Blocked(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()
	h.Machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	h.Machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8")

	raw, _ := json.Marshal(map[string]string{"card_id": "card-1", "decision": "block"})
	result, err := h.handleDecisionRespond(raw)
	if err != nil {
		t.Fatalf("handleDecisionRespond failed: %v", err)
	}

	r := result.(map[string]any)
	if r["resolution"] != "BLOCKED" {
		t.Errorf("expected BLOCKED, got %v", r["resolution"])
	}
	if h.Machine.CurrentState() != types.StateBLOCKED {
		t.Errorf("expected BLOCKED after block, got %s", h.Machine.CurrentState())
	}
}

func TestHandleDecisionRespond_LogsReplaySafeOutcome(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()
	h.Machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	h.Machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8")

	raw, _ := json.Marshal(map[string]string{"card_id": "card-1", "decision": "approve"})
	if _, err := h.handleDecisionRespond(raw); err != nil {
		t.Fatalf("handleDecisionRespond failed: %v", err)
	}

	log := h.EventLog.(*testEventLog)
	var decisionEvent *types.EventLogEntry
	for i := range log.entries {
		if log.entries[i].EventType == types.EventDecisionResponded {
			decisionEvent = &log.entries[i]
		}
	}
	if decisionEvent == nil {
		t.Fatal("expected decision_responded event")
	}
	if decisionEvent.Timestamp.IsZero() {
		t.Fatal("decision_responded timestamp is zero")
	}
	var payload struct {
		Outcome string `json:"outcome"`
	}
	if err := json.Unmarshal(decisionEvent.Payload, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if payload.Outcome != "approved" {
		t.Fatalf("outcome = %q, want replay-safe approved", payload.Outcome)
	}
	if err := core.NewMachine(nil).Replay([]types.EventLogEntry{*decisionEvent}); err != nil {
		t.Fatalf("replay of decision event failed: %v", err)
	}
}

func TestHandleDecisionRespond_AcceptsCanonicalOutcome(t *testing.T) {
	h := newTestHandler()
	h.Machine.Start()
	h.Machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	h.Machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8")

	raw, _ := json.Marshal(map[string]string{"card_id": "card-1", "decision": "approved"})
	result, err := h.handleDecisionRespond(raw)
	if err != nil {
		t.Fatalf("handleDecisionRespond canonical approved failed: %v", err)
	}
	if result.(map[string]any)["resolution"] != "APPROVED" {
		t.Fatalf("resolution = %v, want APPROVED", result.(map[string]any)["resolution"])
	}
}

func TestHandleDecisionRespond_NoPendingCardDoesNotPanic(t *testing.T) {
	log := &testEventLog{}
	h := NewHandler(
		core.NewMachine(log),
		log,
		&stubSpecEngine{},
		&stubPlanEngine{},
		&stubVerifyGateway{},
		&confirm.Surface{Tracker: confirm.NewQualityTracker()},
	)
	h.Machine.Start()
	h.Machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed")
	h.Machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8")

	raw, _ := json.Marshal(map[string]string{"card_id": "missing-card", "decision": "approve"})
	if _, err := h.handleDecisionRespond(raw); err != nil {
		t.Fatalf("handleDecisionRespond with no pending card should not panic/error from tracker path: %v", err)
	}
}

func TestHandleVerifyRunFiltersCheckNames(t *testing.T) {
	h := newTestHandler()
	h.VerifyGateway = &stubVerifyGateway{report: &types.GateReport{
		Result: types.GateFAILED,
		HardBlocks: []types.HardBlock{
			{Name: "Build Failure", Passed: false, Evidence: "failed"},
			{Name: "DAG Valid", Passed: true, Evidence: "ok"},
		},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "Security Concern", Severity: "high", Description: "risk"},
		},
	}}

	raw, _ := json.Marshal(map[string]any{"check_names": []string{"DAG Valid", "Security Concern"}})
	result, err := h.handleVerifyRun(raw)
	if err != nil {
		t.Fatalf("handleVerifyRun failed: %v", err)
	}
	r := result.(map[string]any)
	blocks := r["hard_blocks"].([]map[string]any)
	if len(blocks) != 1 || blocks[0]["name"] != "DAG Valid" {
		t.Fatalf("hard_blocks = %#v, want only DAG Valid", blocks)
	}
	flags := r["advisory_flags"].([]map[string]any)
	if len(flags) != 1 || flags[0]["name"] != "Security Concern" {
		t.Fatalf("advisory_flags = %#v, want only Security Concern", flags)
	}
	if r["result"] != "ADVISORY" {
		t.Fatalf("result = %v, want ADVISORY for selected advisory", r["result"])
	}
}

func TestHandleVerifyRunRejectsUnknownCheckName(t *testing.T) {
	h := newTestHandler()
	h.VerifyGateway = &stubVerifyGateway{report: &types.GateReport{
		HardBlocks: []types.HardBlock{{Name: "DAG Valid", Passed: true, Evidence: "ok"}},
	}}

	raw, _ := json.Marshal(map[string]any{"check_names": []string{"Not A Check"}})
	_, err := h.handleVerifyRun(raw)
	if err == nil {
		t.Fatal("expected unknown check_names error")
	}
	if !strings.Contains(err.Error(), "unknown check_names") {
		t.Fatalf("error = %v, want unknown check_names", err)
	}
}

func TestHandleSpecSubmitPersistsHandoffAndUpdatesHandler(t *testing.T) {
	h := newTestHandler()
	specPath := filepath.Join(t.TempDir(), ".autoforge", "spec.json")
	h.SpecPath = specPath

	raw, _ := json.Marshal(map[string]any{
		"goal": " Build API ",
		"modules": []map[string]any{{
			"name": "api", "purpose": "HTTP API",
		}},
		"acceptance_criteria": []string{"all tests pass"},
	})
	result, err := h.handleSpecSubmit(raw)
	if err != nil {
		t.Fatalf("handleSpecSubmit failed: %v", err)
	}
	r := result.(map[string]any)
	if r["status"] != "persisted" {
		t.Fatalf("status = %v, want persisted", r["status"])
	}
	if r["validated"] != true || r["ready_for_plan"] != true {
		t.Fatalf("validated/ready fields = %#v", r)
	}
	if r["spec_path"] != specPath {
		t.Fatalf("spec_path = %v, want %s", r["spec_path"], specPath)
	}
	if h.Handoff == nil || h.Handoff.Goal != "Build API" {
		t.Fatalf("handler handoff = %#v, want trimmed goal", h.Handoff)
	}

	data, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read persisted spec: %v", err)
	}
	var persisted core.SpecHandoffPacket
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("unmarshal persisted spec: %v", err)
	}
	if persisted.Goal != "Build API" || len(persisted.Modules) != 1 || persisted.Modules[0].Name != "api" {
		t.Fatalf("persisted = %#v", persisted)
	}
}

func TestHandleSpecSubmitWarnsWhenNotReadyForPlan(t *testing.T) {
	h := newTestHandler()
	h.SpecPath = filepath.Join(t.TempDir(), ".autoforge", "spec.json")

	result, err := h.handleSpecSubmit(json.RawMessage(`{"goal":"Build API"}`))
	if err != nil {
		t.Fatalf("handleSpecSubmit failed: %v", err)
	}
	r := result.(map[string]any)
	if r["ready_for_plan"] != false {
		t.Fatalf("ready_for_plan = %v, want false", r["ready_for_plan"])
	}
	warnings := r["warnings"].([]string)
	if len(warnings) == 0 {
		t.Fatalf("expected warnings for minimal spec")
	}
}

func TestHandleSpecSubmitRejectsEmptyModuleName(t *testing.T) {
	h := newTestHandler()
	h.SpecPath = filepath.Join(t.TempDir(), ".autoforge", "spec.json")

	_, err := h.handleSpecSubmit(json.RawMessage(`{"goal":"Build API","modules":[{"name":"  "}]}`))
	if err == nil {
		t.Fatal("expected empty module name error")
	}
}
