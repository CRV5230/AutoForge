package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// verifyTestGateway implements core.VerificationGateway for verify CLI tests.
type verifyTestGateway struct {
	report *types.GateReport
}

func (g *verifyTestGateway) RunChecks(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport {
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
