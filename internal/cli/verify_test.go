package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// verifyTestGateway implements core.VerificationGateway for verify CLI tests.
type verifyTestGateway struct {
	report      *types.GateReport
	seenHandoff *core.SpecHandoffPacket
	seenDAG     *types.TaskDAG
}

func (g *verifyTestGateway) RunChecks(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport {
	g.seenHandoff = handoff
	g.seenDAG = dag
	return g.report
}

func TestVerifyCmd_GateReport(t *testing.T) {
	report := &types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "Test Failure", Passed: true, Evidence: "VERIFIED"},
			{Name: "File Missing", Passed: true, Evidence: "VERIFIED", Enforcement: ""}},
		AdvisoryFlags: []types.AdvisoryFlag{
			{Name: "Style Violation", Severity: "low", Description: "test"},
		},
		DriftDetected: false,
	}
	rt := &Runtime{VerifyGateway: &verifyTestGateway{report: report}}
	cmd := NewVerifyCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Gate:") {
		t.Errorf("expected 'Gate:', got: %s", out)
	}
	if !strings.Contains(out, "Checks:") {
		t.Errorf("expected 'Checks:', got: %s", out)
	}
	if !strings.Contains(out, "Test Failure") {
		t.Errorf("expected 'Test Failure' check name, got: %s", out)
	}
	if !strings.Contains(out, "Advisory Flags:") {
		t.Errorf("expected 'Advisory Flags:', got: %s", out)
	}
	if !strings.Contains(out, "Drift Detected:") {
		t.Errorf("expected 'Drift Detected:', got: %s", out)
	}
}

func TestVerifyCmd_GateFailed(t *testing.T) {
	report := &types.GateReport{
		Result: types.GateFAILED,
		HardBlocks: []types.HardBlock{
			{Name: "Test Failure", Passed: false, Evidence: "FAILED (build error)", Enforcement: ""}},
		DriftDetected: true,
	}
	rt := &Runtime{VerifyGateway: &verifyTestGateway{report: report}}
	cmd := NewVerifyCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Gate: FAILED") {
		t.Errorf("expected 'Gate: FAILED', got: %s", out)
	}
	if !strings.Contains(out, "Drift Detected: true") {
		t.Errorf("expected 'Drift Detected: true', got: %s", out)
	}
}

func TestVerifyCmd_LoadsSpecAndPlanFromProject(t *testing.T) {
	dir := t.TempDir()
	af := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(af, 0755); err != nil {
		t.Fatal(err)
	}
	spec := core.SpecHandoffPacket{Goal: "ship", AcceptanceCriteria: []string{"criterion"}}
	plan := types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "criterion", Status: types.TaskPending, SpecRef: "spec:criterion"}}}
	writeJSON(t, filepath.Join(af, "spec.json"), spec)
	writeJSON(t, filepath.Join(af, "plan.json"), plan)

	gw := &verifyTestGateway{report: &types.GateReport{Result: types.GateVERIFIED}}
	rt := &Runtime{ProjectDir: dir, VerifyGateway: gw}
	cmd := NewVerifyCmd(rt)
	cmd.SetOut(new(bytes.Buffer))
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE failed: %v", err)
	}
	if gw.seenHandoff == nil || gw.seenHandoff.Goal != "ship" {
		t.Fatalf("RunChecks handoff = %#v, want loaded spec", gw.seenHandoff)
	}
	if gw.seenDAG == nil || len(gw.seenDAG.Tasks) != 1 || gw.seenDAG.Tasks[0].ID != "T1" {
		t.Fatalf("RunChecks dag = %#v, want loaded plan", gw.seenDAG)
	}
}

func TestVerifyCmd_NonZeroForNotVerifiedAndRequiresHuman(t *testing.T) {
	for _, result := range []types.GateResult{types.GateNOTVERIFIED, types.GateREQUIRESHUMAN} {
		gw := &verifyTestGateway{report: &types.GateReport{Result: result}}
		cmd := NewVerifyCmd(&Runtime{VerifyGateway: gw})
		cmd.SetOut(new(bytes.Buffer))
		if err := cmd.RunE(cmd, nil); err == nil {
			t.Fatalf("RunE(%s) returned nil, want non-zero error", result)
		}
	}
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}
