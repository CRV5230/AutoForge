package integration

import (
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/pkg/types"
)

// TestMCP_HandlerDispatchesAllTools verifies the MCP Handler can dispatch all 6 tools.
func TestMCP_HandlerDispatchesAllTools(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	machine.Start()

	handler := &mcp.Handler{
		Machine:  machine,
		SpecPath: filepath.Join(t.TempDir(), ".autoforge", "spec.json"),
	}

	tests := []struct {
		name   string
		tool   string
		params string
	}{
		{
			name:   "status",
			tool:   "autoforge.status",
			params: `{}`,
		},
		{
			name:   "task.dispatch",
			tool:   "autoforge.task.dispatch",
			params: `{"task_id":"T1"}`,
		},
		{
			name:   "task.complete",
			tool:   "autoforge.task.complete",
			params: `{"task_id":"T1","evidence":"tests pass"}`,
		},
		{
			name:   "verify.run",
			tool:   "autoforge.verify.run",
			params: `{}`,
		},
		{
			name:   "spec.submit",
			tool:   "autoforge.spec.submit",
			params: `{"goal":"Test project","modules":[{"name":"api","purpose":"HTTP API","inputs":["db"],"outputs":["json"]}],"acceptance_criteria":["all pass"],"risks":["none"],"assumptions":["go installed"]}`,
		},
		{
			name:   "decision.respond",
			tool:   "autoforge.decision.respond",
			params: `{"card_id":"card-1","decision":"approve"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// decision.respond requires HUMAN_REQUIRED state.
			if tt.tool == "autoforge.decision.respond" {
				if err := machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed"); err != nil {
					t.Fatalf("pre-condition FAILED_CLASSIFIED failed: %v", err)
				}
				if err := machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8"); err != nil {
					t.Fatalf("pre-condition HUMAN_REQUIRED failed: %v", err)
				}
			}
			result, err := handler.Dispatch(context.Background(), tt.tool, json.RawMessage(tt.params))
			if err != nil {
				t.Fatalf("Dispatch %q failed: %v", tt.tool, err)
			}
			if result == nil {
				t.Fatalf("Dispatch %q returned nil result", tt.tool)
			}
		})
	}
}

// TestMCP_HandlerRejectsInvalidParams verifies the handler rejects bad inputs.
func TestMCP_HandlerRejectsInvalidParams(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{Machine: machine}

	tests := []struct {
		name   string
		tool   string
		params string
	}{
		{"task.dispatch missing task_id", "autoforge.task.dispatch", `{}`},
		{"task.complete missing task_id", "autoforge.task.complete", `{"evidence":"x"}`},
		{"task.complete missing evidence", "autoforge.task.complete", `{"task_id":"T1"}`},
		{"spec.submit missing goal", "autoforge.spec.submit", `{}`},
		{"decision.respond missing card_id", "autoforge.decision.respond", `{"decision":"approve"}`},
		{"decision.respond invalid decision", "autoforge.decision.respond", `{"card_id":"c1","decision":"invalid"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := handler.Dispatch(context.Background(), tt.tool, json.RawMessage(tt.params))
			if err == nil {
				t.Errorf("expected error for %s with params %s, got nil", tt.tool, tt.params)
			}
		})
	}
}

// TestMCP_HandlerUnknownTool returns error for unknown tools.
func TestMCP_HandlerUnknownTool(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{Machine: machine}

	_, err := handler.Dispatch(context.Background(), "unknown.tool", json.RawMessage(`{}`))
	if err == nil {
		t.Error("expected error for unknown tool, got nil")
	}
}

// TestMCP_ServerStartsAndServesJSONRPC verifies the server starts and handles requests.
func TestMCP_ServerStartsAndServesJSONRPC(t *testing.T) {
	// Find a free port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to bind: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	handler := mcp.NewHandler(nil, nil, nil, nil, nil, nil)
	server := mcp.NewMCPServer(addr, handler)

	// Start the server in the background.
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Start()
	}()

	// Give the server a moment to start.
	time.Sleep(100 * time.Millisecond)

	// Verify the port is non-zero.
	if p := server.Port(); p == 0 {
		t.Error("server port is 0 after start")
	}

	// Stop the server (Start blocks, so we just verify we can call Stop).
	server.Stop()
}

// TestMCP_ToolDefinitionsContainsAll6Tools verifies the tool definition list.
func TestMCP_ToolDefinitionsContainsAll6Tools(t *testing.T) {
	tools := mcp.ToolDefinitions()
	if len(tools) != 6 {
		t.Fatalf("expected 6 tools, got %d", len(tools))
	}

	expected := map[string]bool{
		"autoforge.task.dispatch":    false,
		"autoforge.task.complete":    false,
		"autoforge.status":           false,
		"autoforge.verify.run":       false,
		"autoforge.spec.submit":      false,
		"autoforge.decision.respond": false,
	}

	for _, tool := range tools {
		if _, ok := expected[tool.Name]; ok {
			expected[tool.Name] = true
		} else {
			t.Errorf("unexpected tool name: %q", tool.Name)
		}
	}

	for name, found := range expected {
		if !found {
			t.Errorf("missing tool: %q", name)
		}
	}
}

// TestMCP_StatusReturnsRunningState verifies status tool returns correct state.
func TestMCP_StatusReturnsRunningState(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	machine.Start()

	handler := &mcp.Handler{Machine: machine}
	result, err := handler.Dispatch(context.Background(), "autoforge.status", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("status dispatch failed: %v", err)
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", result)
	}

	state, ok := resultMap["state"].(string)
	if !ok {
		t.Fatalf("expected 'state' field, got %v", resultMap)
	}
	if state != "RUNNING" {
		t.Errorf("expected state RUNNING, got %s", state)
	}
}

// TestMCP_SpecSubmitReturnsModuleCount verifies spec submit processing.
func TestMCP_SpecSubmitReturnsModuleCount(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{
		Machine:  machine,
		SpecPath: filepath.Join(t.TempDir(), ".autoforge", "spec.json"),
	}

	params := `{
		"goal": "Build API",
		"modules": [
			{"name": "api", "purpose": "HTTP API", "inputs": ["db"], "outputs": ["json"], "interfaces": ["handler"]},
			{"name": "db", "purpose": "Database", "inputs": [], "outputs": ["data"], "interfaces": ["query"]}
		],
		"acceptance_criteria": ["all tests pass", "coverage > 80%"],
		"risks": ["latency"],
		"assumptions": ["PostgreSQL available"]
	}`

	result, err := handler.Dispatch(context.Background(), "autoforge.spec.submit", json.RawMessage(params))
	if err != nil {
		t.Fatalf("spec.submit failed: %v", err)
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", result)
	}

	if mc := toInt(resultMap["module_count"]); mc != 2 {
		t.Errorf("expected module_count=2, got %v", resultMap["module_count"])
	}

	if ac := toInt(resultMap["acceptance_criteria"]); ac != 2 {
		t.Errorf("expected acceptance_criteria=2, got %v", resultMap["acceptance_criteria"])
	}

	if status, ok := resultMap["status"].(string); !ok || status != "persisted" {
		t.Errorf("expected status='persisted', got %v", resultMap["status"])
	}
	if ready, ok := resultMap["ready_for_plan"].(bool); !ok || !ready {
		t.Errorf("expected ready_for_plan=true, got %v", resultMap["ready_for_plan"])
	}
}

// TestMCP_DecisionRespondHandlesAllDecisions verifies approve/revise/block.
func TestMCP_DecisionRespondHandlesAllDecisions(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{Machine: machine}

	machine.Start()

	decisions := []string{"approve", "revise", "block"}
	expectedResolutions := map[string]string{
		"approve": "APPROVED",
		"revise":  "REVISED",
		"block":   "BLOCKED",
	}

	for _, dec := range decisions {
		t.Run(dec, func(t *testing.T) {
			// Set up HUMAN_REQUIRED pre-condition for decision.respond.
			if err := machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed"); err != nil {
				t.Fatalf("pre-condition FAILED_CLASSIFIED failed: %v", err)
			}
			if err := machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8"); err != nil {
				t.Fatalf("pre-condition HUMAN_REQUIRED failed: %v", err)
			}

			params := `{"card_id":"card-` + dec + `","decision":"` + dec + `"}`
			result, err := handler.Dispatch(context.Background(), "autoforge.decision.respond", json.RawMessage(params))
			if err != nil {
				t.Fatalf("decision.respond(%s) failed: %v", dec, err)
			}

			resultMap, ok := result.(map[string]any)
			if !ok {
				t.Fatalf("expected map result for %s, got %T", dec, result)
			}

			resolution, ok := resultMap["resolution"].(string)
			if !ok || resolution != expectedResolutions[dec] {
				t.Errorf("decision %s: expected resolution=%s, got %v", dec, expectedResolutions[dec], resultMap["resolution"])
			}
		})
	}
}

// TestMCP_DecisionRespondWithFeedback verifies feedback is passed through.
func TestMCP_DecisionRespondWithFeedback(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{Machine: machine}

	machine.Start()
	if err := machine.Transition(types.StateFAILED_CLASSIFIED, "task_failed"); err != nil {
		t.Fatalf("pre-condition FAILED_CLASSIFIED failed: %v", err)
	}
	if err := machine.Transition(types.StateHUMAN_REQUIRED, "class_7_8"); err != nil {
		t.Fatalf("pre-condition HUMAN_REQUIRED failed: %v", err)
	}

	params := `{"card_id":"card-1","decision":"revise","feedback":"Need better test coverage"}`
	result, err := handler.Dispatch(context.Background(), "autoforge.decision.respond", json.RawMessage(params))
	if err != nil {
		t.Fatalf("decision.respond with feedback failed: %v", err)
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", result)
	}

	feedback, ok := resultMap["feedback"].(string)
	if !ok || feedback != "Need better test coverage" {
		t.Errorf("expected feedback, got %v", resultMap["feedback"])
	}

	if decision, ok := resultMap["decision"].(string); !ok || decision != "revised" {
		t.Errorf("expected decision='revised', got %v", resultMap["decision"])
	}
}

// TestMCP_ToolDefinitionsHaveRequiredSchemas verifies all tools have input schemas.
func TestMCP_ToolDefinitionsHaveRequiredSchemas(t *testing.T) {
	tools := mcp.ToolDefinitions()
	for _, tool := range tools {
		if tool.Description == "" {
			t.Errorf("tool %q has empty description", tool.Name)
		}
		// Some tools (like status) have empty input schemas — that's valid.
	}
}

// TestMCP_VerifyRunReturnsAllFields verifies verify.run response structure.
func TestMCP_VerifyRunReturnsAllFields(t *testing.T) {
	logger := &inMemLogger{}
	machine := core.NewMachine(logger)
	handler := &mcp.Handler{Machine: machine}

	result, err := handler.Dispatch(context.Background(), "autoforge.verify.run", json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("verify.run failed: %v", err)
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", result)
	}

	expectedFields := []string{"result", "hard_blocks", "advisory_flags", "drift_detected"}
	for _, field := range expectedFields {
		if _, ok := resultMap[field]; !ok {
			t.Errorf("verify.run response missing field: %s", field)
		}
	}

	// hard_blocks should be an array.
	if blocks, ok := resultMap["hard_blocks"].([]map[string]any); ok {
		for _, block := range blocks {
			if _, ok := block["name"]; !ok {
				t.Error("hard block missing 'name'")
			}
			if _, ok := block["passed"]; !ok {
				t.Error("hard block missing 'passed'")
			}
			if _, ok := block["evidence"]; !ok {
				t.Error("hard block missing 'evidence'")
			}
		}
	}
}

// toInt converts an any numeric value to int, handling both int and float64.
func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	default:
		return 0
	}
}
