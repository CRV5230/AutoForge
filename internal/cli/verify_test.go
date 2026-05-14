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

func TestVerifyCmd_JSONOutputEmitsReportEnvelope(t *testing.T) {
	report := &types.GateReport{
		Result: types.GateVERIFIED,
		HardBlocks: []types.HardBlock{
			{Name: "Test Failure", Passed: true, Evidence: "VERIFIED", Enforcement: "hard"},
		},
	}
	cmd := NewVerifyCmd(&Runtime{VerifyGateway: &verifyTestGateway{report: report}})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	var envelope types.GateReportEnvelope
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		t.Fatalf("verify --json did not emit valid report JSON: %v\n%s", err, buf.String())
	}
	if envelope.SchemaVersion != types.GateReportSchemaVersion {
		t.Fatalf("schema_version = %q, want %q", envelope.SchemaVersion, types.GateReportSchemaVersion)
	}
	if envelope.ReportID == "" {
		t.Fatal("report_id is empty")
	}
	if envelope.GateResult != "VERIFIED" {
		t.Fatalf("gate_result = %q, want VERIFIED", envelope.GateResult)
	}
	if envelope.Invocation.Command != "verify" {
		t.Fatalf("invocation.command = %q, want verify", envelope.Invocation.Command)
	}
	if len(envelope.HardBlocks) != 1 {
		t.Fatalf("hard_blocks length = %d, want 1", len(envelope.HardBlocks))
	}
}

func TestVerifyCmd_ReportFlagWritesReportEnvelope(t *testing.T) {
	report := &types.GateReport{
		Result: types.GateADVISORY,
		HardBlocks: []types.HardBlock{
			{Name: "Test Failure", Passed: true, Evidence: "VERIFIED", Enforcement: "hard"},
		},
		AdvisoryFlags: []types.AdvisoryFlag{{Name: "Independent Review Skipped", Severity: "medium", Description: "test"}},
	}
	reportPath := filepath.Join(t.TempDir(), "reports", "gate.json")
	cmd := NewVerifyCmd(&Runtime{VerifyGateway: &verifyTestGateway{report: report}})
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetArgs([]string{"--report", reportPath})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var envelope types.GateReportEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatalf("report file is not valid JSON: %v\n%s", err, string(data))
	}
	if envelope.GateResult != "ADVISORY" {
		t.Fatalf("gate_result = %q, want ADVISORY", envelope.GateResult)
	}
	if len(envelope.AdvisoryFlags) != 1 {
		t.Fatalf("advisory_flags length = %d, want 1", len(envelope.AdvisoryFlags))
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

func TestVerifyCmd_ReportInvocationIncludesRuntimeContext(t *testing.T) {
	projectDir := t.TempDir()
	reportPath := filepath.Join(projectDir, ".autoforge", "reports", "verify.json")
	report := &types.GateReport{Result: types.GateVERIFIED}
	rt := &Runtime{VerifyGateway: &verifyTestGateway{report: report}, Version: "test"}
	cmd := NewRootCmd(rt)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetArgs([]string{"--dir", projectDir, "verify", "--json", "--report", reportPath})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var envelope types.GateReportEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		t.Fatalf("report file is not valid JSON: %v\n%s", err, string(data))
	}
	if envelope.Invocation.Command != "autoforge verify" {
		t.Fatalf("invocation.command = %q, want autoforge verify", envelope.Invocation.Command)
	}
	if envelope.Invocation.ProjectRoot != projectDir {
		t.Fatalf("invocation.project_root = %q, want %q", envelope.Invocation.ProjectRoot, projectDir)
	}
	if envelope.Invocation.ReportPath != reportPath {
		t.Fatalf("invocation.report_path = %q, want %q", envelope.Invocation.ReportPath, reportPath)
	}
	if !envelope.Invocation.JSONOutput {
		t.Fatal("invocation.json_output = false, want true")
	}
	joined := strings.Join(envelope.Invocation.FlagArgs, " ")
	for _, want := range []string{"--dir " + projectDir, "--json", "--report " + reportPath} {
		if !strings.Contains(joined, want) {
			t.Fatalf("invocation.flag_args = %q, missing %q", joined, want)
		}
	}
}
