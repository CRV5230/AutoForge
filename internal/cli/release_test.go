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

func TestReleaseEvidenceRecordsBundleAndEvent(t *testing.T) {
	dir := t.TempDir()
	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)}
	cmd := NewRootCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--dir", dir, "release", "evidence", "--kind", "ci", "--path", ".autoforge/reports/ci.log", "--note", "ci passed", "--id", "ci-1"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("release evidence: %v", err)
	}

	bundlePath := filepath.Join(dir, ".autoforge", "release", "evidence.json")
	data, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatalf("read bundle: %v", err)
	}
	var bundle types.ReleaseEvidenceBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		t.Fatalf("bundle JSON: %v", err)
	}
	if bundle.SchemaVersion != types.ReleaseEvidenceSchemaVersion {
		t.Fatalf("schema_version = %q", bundle.SchemaVersion)
	}
	if len(bundle.Evidence) != 1 || bundle.Evidence[0].ID != "ci-1" {
		t.Fatalf("bundle evidence = %#v", bundle.Evidence)
	}

	logData, err := os.ReadFile(filepath.Join(dir, ".autoforge", "event.log"))
	if err != nil {
		t.Fatalf("read event log: %v", err)
	}
	if !strings.Contains(string(logData), string(types.EventReleaseEvidenceRecorded)) {
		t.Fatalf("event log missing release evidence event:\n%s", string(logData))
	}
}

func TestReleaseStatusRequiresHumanUntilDecision(t *testing.T) {
	dir := t.TempDir()
	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)}
	cmd := NewRootCmd(rt)
	cmd.SetArgs([]string{"--dir", dir, "release", "evidence", "--kind", "smoke", "--path", ".autoforge/reports/smoke.json", "--id", "smoke-1"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("release evidence: %v", err)
	}

	status := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	buf := new(bytes.Buffer)
	status.SetOut(buf)
	status.SetArgs([]string{"--dir", dir, "release", "status"})
	if err := status.Execute(); err != nil {
		t.Fatalf("release status: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Release Readiness: REQUIRES_HUMAN") || !strings.Contains(out, "Human Decision: missing") {
		t.Fatalf("unexpected status:\n%s", out)
	}
}

func TestReleaseDecisionApprovedProducesReadyReport(t *testing.T) {
	dir := t.TempDir()
	cmd := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	cmd.SetArgs([]string{"--dir", dir, "release", "evidence", "--kind", "vuln", "--path", ".autoforge/reports/govulncheck.log", "--id", "vuln-1"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("release evidence: %v", err)
	}

	decide := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	decide.SetArgs([]string{"--dir", dir, "release", "decide", "--decision", "approved", "--reviewer", "release-owner", "--evidence", "vuln-1"})
	if err := decide.Execute(); err != nil {
		t.Fatalf("release decide: %v", err)
	}

	reportPath := filepath.Join(dir, ".autoforge", "reports", "release-readiness.json")
	status := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	buf := new(bytes.Buffer)
	status.SetOut(buf)
	status.SetArgs([]string{"--dir", dir, "release", "status", "--report", reportPath})
	if err := status.Execute(); err != nil {
		t.Fatalf("release status: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Release Readiness: RELEASE_READY") || !strings.Contains(out, "Human Decision: approved") {
		t.Fatalf("unexpected status:\n%s", out)
	}

	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var report types.ReleaseReadinessReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("report JSON: %v", err)
	}
	if report.SchemaVersion != types.ReleaseReadinessSchemaVersion {
		t.Fatalf("schema_version = %q", report.SchemaVersion)
	}
	if report.Verdict != types.ReleaseReadinessReady {
		t.Fatalf("verdict = %q", report.Verdict)
	}
	if len(report.EventRefs) == 0 {
		t.Fatal("release readiness report should include event refs")
	}
}

func TestReleaseDecisionRejectedIsNotReady(t *testing.T) {
	dir := t.TempDir()
	cmd := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	cmd.SetArgs([]string{"--dir", dir, "release", "evidence", "--kind", "review", "--path", ".autoforge/reports/review.md", "--id", "review-1"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("release evidence: %v", err)
	}
	decide := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	decide.SetArgs([]string{"--dir", dir, "release", "decide", "--decision", "rejected", "--reviewer", "release-owner"})
	if err := decide.Execute(); err != nil {
		t.Fatalf("release decide: %v", err)
	}
	status := NewRootCmd(&Runtime{ProjectDir: dir, Machine: core.NewMachine(nil)})
	buf := new(bytes.Buffer)
	status.SetOut(buf)
	status.SetArgs([]string{"--dir", dir, "release", "status"})
	if err := status.Execute(); err != nil {
		t.Fatalf("release status: %v", err)
	}
	if !strings.Contains(buf.String(), "Release Readiness: NOT_RELEASE_READY") {
		t.Fatalf("unexpected status:\n%s", buf.String())
	}
}

func TestReleaseProductCodeDoesNotDependOnOMX(t *testing.T) {
	data, err := os.ReadFile("release.go")
	if err != nil {
		t.Fatalf("read release.go: %v", err)
	}
	if strings.Contains(string(data), ".omx") {
		t.Fatal("release product code must not depend on .omx paths")
	}
}
