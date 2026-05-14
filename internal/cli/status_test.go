package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
)

func TestStatusCmd(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m}
	cmd := NewStatusCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "IDLE") {
		t.Errorf("expected 'IDLE', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	tracker.RecordDecision(confirm.DecisionRecord{
		CardID:  "card-1",
		Status:  "CREATED",
		Outcome: "approved",
		Latency: 2 * time.Second,
	})
	tracker.RecordDecision(confirm.DecisionRecord{
		CardID:  "card-2",
		Status:  "CREATED",
		Outcome: "revised",
		Latency: 10 * time.Second,
	})

	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Quality Metrics") {
		t.Errorf("expected 'Quality Metrics', got: %s", out)
	}
	if !strings.Contains(out, "2 decisions") {
		t.Errorf("expected '2 decisions', got: %s", out)
	}
	if !strings.Contains(out, "Regret Rate:") {
		t.Errorf("expected 'Regret Rate:', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_NoTracker(t *testing.T) {
	cs := &confirm.Surface{} // no tracker
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Quality tracking not enabled") {
		t.Errorf("expected 'Quality tracking not enabled', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_NoDecisions(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No decisions recorded yet") {
		t.Errorf("expected 'No decisions recorded yet', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_Unhealthy(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	// Record 20 fast approvals to trigger rubber-stamping.
	for i := 0; i < 20; i++ {
		tracker.RecordDecision(confirm.DecisionRecord{
			CardID:  "card",
			Status:  "CREATED",
			Outcome: "approved",
			Latency: 100 * time.Millisecond,
		})
	}
	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Unhealthy patterns") {
		t.Errorf("expected 'Unhealthy patterns', got: %s", out)
	}
}

func TestStatusCmd_ReportFlag(t *testing.T) {
	dir := t.TempDir()
	reportPath := dir + "/gate-report.json"
	writeJSON(t, reportPath, map[string]any{
		"report_id":   "report-123",
		"gate_result": "VERIFIED",
		"hard_blocks": []map[string]any{{
			"name":     "binary",
			"passed":   true,
			"evidence": "evidence/binary.json",
		}},
		"advisory_flags": []map[string]any{{
			"name":        "note",
			"severity":    "low",
			"description": "operator note",
		}},
		"evidence_refs": []map[string]any{{"path": "evidence/report.json"}},
	})

	rt := &Runtime{Machine: core.NewMachine(nil)}
	cmd := NewStatusCmd(rt)
	if err := cmd.Flags().Set("report", reportPath); err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"Report ID: report-123",
		"Result: VERIFIED",
		"Hard Blocks: 1",
		"Advisories: 1",
		"evidence/binary.json",
		"evidence/report.json",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestStatusCmd_LatestReportFlag(t *testing.T) {
	dir := t.TempDir()
	reportsDir := dir + "/.autoforge/reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, reportsDir+"/old.json", map[string]any{"report_id": "old", "result": "FAILED"})
	latestPath := reportsDir + "/latest.json"
	writeJSON(t, latestPath, map[string]any{"report_id": "latest", "result": "VERIFIED"})
	newer := time.Now().Add(time.Second)
	if err := os.Chtimes(latestPath, newer, newer); err != nil {
		t.Fatal(err)
	}

	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)}
	cmd := NewStatusCmd(rt)
	if err := cmd.Flags().Set("latest-report", "true"); err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Report ID: latest") {
		t.Fatalf("expected latest report, got:\n%s", out)
	}
}

func TestStatusCmd_LatestReportFlagEmptyReportsDirErrors(t *testing.T) {
	dir := t.TempDir()
	reportsDir := dir + "/.autoforge/reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		t.Fatal(err)
	}

	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)}
	cmd := NewStatusCmd(rt)
	if err := cmd.Flags().Set("latest-report", "true"); err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "no JSON gate reports found") {
		t.Fatalf("RunE error = %v, want no JSON gate reports found", err)
	}
}

func TestStatusCmd_LatestReportFlagMalformedReportErrors(t *testing.T) {
	dir := t.TempDir()
	reportsDir := dir + "/.autoforge/reports"
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		t.Fatal(err)
	}
	reportPath := reportsDir + "/bad.json"
	if err := os.WriteFile(reportPath, []byte("{not-json"), 0644); err != nil {
		t.Fatal(err)
	}

	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)}
	cmd := NewStatusCmd(rt)
	if err := cmd.Flags().Set("latest-report", "true"); err != nil {
		t.Fatal(err)
	}
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "parse gate report") {
		t.Fatalf("RunE error = %v, want parse gate report", err)
	}
}
