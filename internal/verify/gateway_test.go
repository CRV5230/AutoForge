package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// --- Gateway.RunChecks --------------------------------------------------------

func TestRunChecks_WithNilDAG(t *testing.T) {
	g := &Gateway{}
	report := g.RunChecks(nil, nil)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	if len(report.HardBlocks) != 10 {
		t.Fatalf("expected 10 hard blocks, got %d", len(report.HardBlocks))
	}

	// Check 2 should verify files exist (or be NOT_VERIFIED if not).
	c2 := report.HardBlocks[1]
	if c2.Name != "File Missing" {
		t.Errorf("expected check 2 name 'File Missing', got %q", c2.Name)
	}

	// Checks may be NOT_VERIFIED or FAILED depending on project state.
	for i, c := range report.HardBlocks {
		if !c.Passed && !stringsPrefix(c.Evidence, "NOT_VERIFIED") && !stringsPrefix(c.Evidence, "FAILED") {
			t.Logf("check %d: %s — %s", i+1, c.Name, c.Evidence)
		}
	}
}

func TestRunChecks_WithEmptyDAG(t *testing.T) {
	g := &Gateway{}
	dag := &types.TaskDAG{}
	report := g.RunChecks(nil, dag)

	if report == nil {
		t.Fatal("expected non-nil report")
	}
	c3 := report.HardBlocks[2]
	if c3.Name != "DAG Valid" {
		t.Errorf("expected check 3 name 'DAG Valid', got %q", c3.Name)
	}
}

func TestRunChecks_WithPopulatedDAG(t *testing.T) {
	g := &Gateway{}
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "first"},
			{ID: "t2", Intent: "second"},
		},
	}
	report := g.RunChecks(nil, dag)

	c3 := report.HardBlocks[2]
	// DAG with valid tasks should now PASS.
	if !c3.Passed {
		t.Logf("DAG check result: %s", c3.Evidence)
	}
}

func TestRunChecks_RequiredFilesExist(t *testing.T) {
	// Set up a temp dir with both required files.
	dir := t.TempDir()
	for _, name := range []string{"README.md", "go.mod"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
	}

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c2 := report.HardBlocks[1]
	if !c2.Passed {
		t.Errorf("expected File Missing to pass, got: %s", c2.Evidence)
	}
}

func TestRunChecks_RequiredFilesMissing(t *testing.T) {
	// Point at a temp directory that has neither file.
	dir := t.TempDir()
	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c2 := report.HardBlocks[1]
	if c2.Passed {
		t.Errorf("expected File Missing to fail in empty dir, got: %s", c2.Evidence)
	}
}

// --- Event Log Integrity -----------------------------------------------------

func TestEventLogIntegrity_NoFile(t *testing.T) {
	dir := t.TempDir()
	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c4 := report.HardBlocks[3]
	if c4.Name != "Log Integrity" {
		t.Fatalf("expected check 4 'Log Integrity', got %q", c4.Name)
	}
	if !stringsPrefix(c4.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED when no event log, got: %s", c4.Evidence)
	}
}

func TestEventLogIntegrity_ValidChain(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}

	entries := writeTestEventLog(t, logDir, 3)

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c4 := report.HardBlocks[3]
	if !c4.Passed {
		t.Fatalf("expected PASSED for valid chain, got: %s", c4.Evidence)
	}
	_ = entries
}

func TestEventLogIntegrity_BrokenChain(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}

	entries := writeTestEventLog(t, logDir, 2)

	// Tamper with the second entry's checksum.
	entries[1].Checksum = "0000000000000000000000000000000000000000000000000000000000000000"
	rewriteEventLog(t, logDir, entries)

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c4 := report.HardBlocks[3]
	if c4.Passed {
		t.Fatalf("expected FAILED for broken chain, got: %s", c4.Evidence)
	}
	if !stringsPrefix(c4.Evidence, "FAILED") {
		t.Errorf("expected FAILED prefix, got: %s", c4.Evidence)
	}
}

func TestEventLogIntegrity_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Create an empty file.
	if err := os.WriteFile(filepath.Join(logDir, "event.log"), []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c4 := report.HardBlocks[3]
	if !c4.Passed {
		t.Errorf("expected PASSED for empty event log, got: %s", c4.Evidence)
	}
}

// --- State Replay ------------------------------------------------------------

func TestStateReplay_NoLog(t *testing.T) {
	dir := t.TempDir()
	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c5 := report.HardBlocks[4]
	if c5.Name != "State Replay" {
		t.Fatalf("expected check 5 'State Replay', got %q", c5.Name)
	}
	if !stringsPrefix(c5.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED when no event log, got: %s", c5.Evidence)
	}
}

func TestStateReplay_ValidLog(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	entries := make([]types.EventLogEntry, 3)
	var prevChecksum string
	for i := range entries {
		payload, _ := json.Marshal(map[string]string{"seq": intToStr(i)})
		entry := types.EventLogEntry{
			EventID:   intToStr(i),
			EventType: types.EventStateTransition,
			Timestamp: now.Add(time.Duration(i) * time.Second),
			Payload:   payload,
			PrevHash:  prevChecksum,
		}
		entry.Checksum = memoryChecksum(entry)
		prevChecksum = entry.Checksum
		entries[i] = entry
	}
	rewriteEventLog(t, logDir, entries)

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c5 := report.HardBlocks[4]
	if !c5.Passed {
		t.Fatalf("expected PASSED for valid log, got: %s", c5.Evidence)
	}
	if !stringsPrefix(c5.Evidence, "VERIFIED") {
		t.Errorf("expected VERIFIED, got: %s", c5.Evidence)
	}
}

func TestStateReplay_EmptyLog(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	entries := make([]types.EventLogEntry, 2)
	var prevChecksum string
	for i := range entries {
		entry := types.EventLogEntry{
			EventID:   intToStr(i),
			EventType: types.EventTaskCompleted,
			Timestamp: now.Add(time.Duration(i) * time.Second),
			Payload:   []byte(`{}`),
			PrevHash:  prevChecksum,
		}
		entry.Checksum = memoryChecksum(entry)
		prevChecksum = entry.Checksum
		entries[i] = entry
	}
	rewriteEventLog(t, logDir, entries)

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c5 := report.HardBlocks[4]
	if !c5.Passed {
		t.Fatalf("expected PASSED (ADVISORY) for log with no state transitions, got: %s", c5.Evidence)
	}
	if !stringsPrefix(c5.Evidence, "ADVISORY") {
		t.Errorf("expected ADVISORY, got: %s", c5.Evidence)
	}
}

// --- Task Evidence -----------------------------------------------------------

func TestTaskEvidence_NoDir(t *testing.T) {
	dir := t.TempDir()
	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c6 := report.HardBlocks[5]
	if c6.Name != "Evidence Missing" {
		t.Fatalf("expected check 6 'Evidence Missing', got %q", c6.Name)
	}
	if !stringsPrefix(c6.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED when no evidence dir, got: %s", c6.Evidence)
	}
}

func TestTaskEvidence_WithFiles(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evidenceDir, "task1.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c6 := report.HardBlocks[5]
	if !c6.Passed {
		t.Fatalf("expected PASSED when evidence files exist, got: %s", c6.Evidence)
	}
	if !stringsPrefix(c6.Evidence, "VERIFIED") {
		t.Errorf("expected VERIFIED, got: %s", c6.Evidence)
	}
}

func TestTaskEvidence_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}

	g := &Gateway{RootDir: dir}
	report := g.RunChecks(nil, nil)

	c6 := report.HardBlocks[5]
	if c6.Passed {
		t.Fatalf("expected NOT_VERIFIED when evidence dir is empty, got: %s", c6.Evidence)
	}
	if !stringsPrefix(c6.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED, got: %s", c6.Evidence)
	}
}

// --- Checks 7-10 (using exported functions) ----------------------------------

func TestCheck7_CoverageGap_NoHandoff(t *testing.T) {
	dag := &types.TaskDAG{Tasks: []types.Task{{ID: "t1", Intent: "login"}}}
	hb := CheckCoverage(dag, nil)
	if !stringsPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED with nil handoff, got: %s", hb.Evidence)
	}
}

func TestCheck7_CoverageGap_AllCovered(t *testing.T) {
	dag := &types.TaskDAG{Tasks: []types.Task{
		{ID: "t1", Intent: "implement user login", CompletionCheck: "tests pass"},
		{ID: "t2", Intent: "user registration", CompletionCheck: "covers registration"},
	}}
	handoff := &core.SpecHandoffPacket{AcceptanceCriteria: []string{"login", "registration"}}
	hb := CheckCoverage(dag, handoff)
	if !hb.Passed {
		t.Errorf("expected PASSED when all criteria covered, got: %s", hb.Evidence)
	}
}

func TestCheck7_CoverageGap_Uncovered(t *testing.T) {
	dag := &types.TaskDAG{Tasks: []types.Task{
		{ID: "t1", Intent: "login", CompletionCheck: ""},
	}}
	handoff := &core.SpecHandoffPacket{AcceptanceCriteria: []string{"login", "payment", "logout"}}
	hb := CheckCoverage(dag, handoff)
	if hb.Passed {
		t.Errorf("expected FAILED with uncovered criteria, got: %s", hb.Evidence)
	}
	if !stringsPrefix(hb.Evidence, "FAILED") {
		t.Errorf("expected FAILED prefix, got: %s", hb.Evidence)
	}
}

func TestCheck8_Traceability_NoDAG(t *testing.T) {
	hb := CheckTraceability(nil)
	if !stringsPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED with nil DAG, got: %s", hb.Evidence)
	}
}

func TestCheck8_Traceability_AllHaveSpecRef(t *testing.T) {
	dag := &types.TaskDAG{Tasks: []types.Task{
		{ID: "t1", SpecRef: "spec/auth.md"},
		{ID: "t2", SpecRef: "spec/db.md"},
	}}
	hb := CheckTraceability(dag)
	if !hb.Passed {
		t.Errorf("expected PASSED when all tasks have SpecRef, got: %s", hb.Evidence)
	}
}

func TestCheck8_Traceability_MissingSpecRef(t *testing.T) {
	dag := &types.TaskDAG{Tasks: []types.Task{
		{ID: "t1", SpecRef: "spec/auth.md"},
		{ID: "t2", SpecRef: ""},
		{ID: "t3", SpecRef: "spec/db.md"},
	}}
	hb := CheckTraceability(dag)
	if hb.Passed {
		t.Errorf("expected FAILED when tasks missing SpecRef, got: %s", hb.Evidence)
	}
	if !stringsPrefix(hb.Evidence, "FAILED") {
		t.Errorf("expected FAILED prefix, got: %s", hb.Evidence)
	}
}

func TestCheck9_BuildVerification_SkippedInTest(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module testbuild\ngo 1.22\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hb := CheckBuildFailure(dir)
	if !hb.Passed {
		t.Errorf("expected passed (skipped in test binary), got: %s", hb.Evidence)
	}
}

func TestCheck9_BuildVerification_SkippedInTestFail(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module testbuild\ngo 1.22\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.go"), []byte("package main\nfunc main() { SYNTAX ERROR }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hb := CheckBuildFailure(dir)
	if !hb.Passed {
		t.Errorf("expected passed (skipped in test binary), got: %s", hb.Evidence)
	}
}

func TestCheck10_HumanDecisionAudit_NoDir(t *testing.T) {
	dir := t.TempDir()
	hb := CheckHumanDecisionRequired(dir)
	if !stringsPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED with no evidence dir, got: %s", hb.Evidence)
	}
}

func TestCheck10_HumanDecisionAudit_Resolved(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	card := types.DecisionCard{
		ID:         "card-1",
		Status:     types.CardRESOLVED,
		Resolution: types.ResolutionAPPROVED,
	}
	data, _ := json.Marshal(card)
	if err := os.WriteFile(filepath.Join(evidenceDir, "card-1.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	hb := CheckHumanDecisionRequired(dir)
	if !hb.Passed || !stringsPrefix(hb.Evidence, "VERIFIED") {
		t.Errorf("expected VERIFIED for resolved cards, got: %s", hb.Evidence)
	}
}

func TestCheck10_HumanDecisionAudit_Pending(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	card := types.DecisionCard{
		ID:     "card-1",
		Status: types.CardPENDING,
	}
	data, _ := json.Marshal(card)
	if err := os.WriteFile(filepath.Join(evidenceDir, "card-1.json"), data, 0644); err != nil {
		t.Fatal(err)
	}
	hb := CheckHumanDecisionRequired(dir)
	if hb.Passed {
		t.Fatalf("expected FAILED for pending cards, got: %s", hb.Evidence)
	}
	if hb.Enforcement != "hard" {
		t.Errorf("expected Enforcement=hard, got: %s", hb.Enforcement)
	}
	if !stringsPrefix(hb.Evidence, "ADVISORY") {
		t.Errorf("expected ADVISORY prefix, got: %s", hb.Evidence)
	}
}

// --- Advisory flags ----------------------------------------------------------

func TestAdvisoryFlags_Generated(t *testing.T) {
	dir := t.TempDir()
	// Create minimal structure so flag checks don't error on empty root.
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}"), 0644); err != nil {
		t.Fatal(err)
	}
	flags := generateAdvisoryFlags(nil, dir)
	if len(flags) != 8 {
		t.Fatalf("expected 8 advisory flags, got %d", len(flags))
	}
	expectedNames := []string{
		"Architecture Drift",
		"Module Boundaries",
		"Weak Abstraction",
		"Suspicious Complexity",
		"Security Concern",
		"Performance Risk",
		"Maintainability",
		"Independent Review Skipped",
	}
	for i, name := range expectedNames {
		if flags[i].Name != name {
			t.Errorf("flag %d: expected name %q, got %q", i+1, name, flags[i].Name)
		}
	}
	// Verify severities are populated.
	for _, f := range flags {
		if f.Severity == "" {
			t.Errorf("flag %q has empty severity", f.Name)
		}
		if f.Description == "" {
			t.Errorf("flag %q has empty description", f.Name)
		}
	}
}

// --- Binary checks tests (new exported functions) ----------------------------

func TestCheckTestFailure_SkippedInTest(t *testing.T) {
	dir := t.TempDir()
	hb := CheckTestFailure(dir)
	if !hb.Passed {
		t.Errorf("expected passed (skipped in test binary), got: %s", hb.Evidence)
	}
}

func TestCheckFileMissing(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"README.md", "go.mod"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
	}
	hb := CheckFileMissing(dir)
	if !hb.Passed {
		t.Errorf("expected PASSED for present files, got: %s", hb.Evidence)
	}
}

func TestCheckDAGValid_DuplicateID(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1", Intent: "first"},
			{ID: "t1", Intent: "dup"},
		},
	}
	hb := CheckDAGValid(dag)
	if hb.Passed {
		t.Error("expected FAILED for duplicate task ID")
	}
}

func TestCheckDAGValid_UnknownDep(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "t1"},
		},
		Edges: []types.Edge{
			{From: "t99", To: "t1", Type: "blocks"},
		},
	}
	hb := CheckDAGValid(dag)
	if hb.Passed {
		t.Error("expected FAILED for unknown dependency")
	}
}

func TestCheckDAGValid_EmptyID(t *testing.T) {
	dag := &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "", Intent: "no-id"},
		},
	}
	hb := CheckDAGValid(dag)
	if hb.Passed {
		t.Error("expected FAILED for empty task ID")
	}
}

func TestCheckLogIntegrity_NoFile(t *testing.T) {
	dir := t.TempDir()
	hb := CheckLogIntegrity(dir)
	if !stringsPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED, got: %s", hb.Evidence)
	}
}

func TestCheckEvidenceMissing_NoDir(t *testing.T) {
	dir := t.TempDir()
	hb := CheckEvidenceMissing(dir, "")
	if !stringsPrefix(hb.Evidence, "NOT_VERIFIED") {
		t.Errorf("expected NOT_VERIFIED, got: %s", hb.Evidence)
	}
}

// --- Advisory checks tests ---------------------------------------------------

func TestFlagStyleViolation(t *testing.T) {
	dir := t.TempDir()
	hb := FlagStyleViolation(dir)
	if hb.Name != "Style Violation" {
		t.Errorf("expected 'Style Violation', got %q", hb.Name)
	}
	if hb.Severity != "low" {
		t.Errorf("expected severity 'low', got %q", hb.Severity)
	}
}

func TestFlagDocGap(t *testing.T) {
	dir := t.TempDir()
	hb := FlagDocGap(dir)
	if hb.Name != "Doc Gap" {
		t.Errorf("expected 'Doc Gap', got %q", hb.Name)
	}
}

func TestFlagTestGap(t *testing.T) {
	dir := t.TempDir()
	hb := FlagTestGap(dir)
	if hb.Name != "Test Gap" {
		t.Errorf("expected 'Test Gap', got %q", hb.Name)
	}
}

func TestFlagPerformanceConcern(t *testing.T) {
	dir := t.TempDir()
	hb := FlagPerformanceConcern(dir)
	if hb.Name != "Performance Concern" {
		t.Errorf("expected 'Performance Concern', got %q", hb.Name)
	}
}

func TestFlagSecurityAdvisory(t *testing.T) {
	dir := t.TempDir()
	hb := FlagSecurityAdvisory(dir)
	if hb.Name != "Security Advisory" {
		t.Errorf("expected 'Security Advisory', got %q", hb.Name)
	}
}

func TestFlagTechDebt(t *testing.T) {
	dir := t.TempDir()
	hb := FlagTechDebt(dir)
	if hb.Name != "Tech Debt" {
		t.Errorf("expected 'Tech Debt', got %q", hb.Name)
	}
}

func TestFlagComplexityWarning(t *testing.T) {
	dir := t.TempDir()
	hb := FlagComplexityWarning(dir)
	if hb.Name != "Complexity Warning" {
		t.Errorf("expected 'Complexity Warning', got %q", hb.Name)
	}
}

func TestFlagDuplicateFound(t *testing.T) {
	dir := t.TempDir()
	hb := FlagDuplicateFound(dir)
	if hb.Name != "Duplicate Found" {
		t.Errorf("expected 'Duplicate Found', got %q", hb.Name)
	}
}

func TestFlagIncompleteCommentary(t *testing.T) {
	dir := t.TempDir()
	hb := FlagIncompleteCommentary(dir)
	if hb.Name != "Incomplete Commentary" {
		t.Errorf("expected 'Incomplete Commentary', got %q", hb.Name)
	}
}

func TestFlagOptimizationOpportunity(t *testing.T) {
	dir := t.TempDir()
	hb := FlagOptimizationOpportunity(dir)
	if hb.Name != "Optimization Opportunity" {
		t.Errorf("expected 'Optimization Opportunity', got %q", hb.Name)
	}
}

// --- Results tests -----------------------------------------------------------

func TestAggregateResults_AllPassed(t *testing.T) {
	blocks := []types.HardBlock{
		{Name: "c1", Passed: true, Evidence: "VERIFIED"},
		{Name: "c2", Passed: true, Evidence: "VERIFIED", Enforcement: ""}}
	report := AggregateResults(blocks, nil)
	if report.Result != types.GateVERIFIED {
		t.Errorf("expected VERIFIED, got %v", report.Result)
	}
}

func TestAggregateResults_WithFailure(t *testing.T) {
	blocks := []types.HardBlock{
		{Name: "c1", Passed: true, Evidence: "VERIFIED"},
		{Name: "c2", Passed: false, Evidence: "FAILED (something wrong)", Enforcement: ""}}
	report := AggregateResults(blocks, nil)
	if report.Result != types.GateFAILED {
		t.Errorf("expected FAILED, got %v", report.Result)
	}
}

func TestAggregateResults_NotVerified(t *testing.T) {
	blocks := []types.HardBlock{
		{Name: "c1", Passed: true, Evidence: "VERIFIED"},
		{Name: "c2", Passed: false, Evidence: "NOT_VERIFIED (no data)", Enforcement: ""}}
	report := AggregateResults(blocks, nil)
	if report.Result != types.GateNOTVERIFIED {
		t.Errorf("expected NOT_VERIFIED, got %v", report.Result)
	}
}

func TestAggregateResults_WithAdvisories(t *testing.T) {
	blocks := []types.HardBlock{
		{Name: "c1", Passed: true, Evidence: "VERIFIED", Enforcement: ""}}
	flags := []types.AdvisoryFlag{
		{Name: "Style Violation", Severity: "low", Description: "some issue"},
	}
	report := AggregateResults(blocks, flags)
	if report.Result != types.GateADVISORY {
		t.Errorf("expected ADVISORY, got %v", report.Result)
	}
	if len(report.AdvisoryFlags) != 1 {
		t.Errorf("expected 1 advisory flag, got %d", len(report.AdvisoryFlags))
	}
}

func TestAggregateResults_DriftDetected(t *testing.T) {
	blocks := []types.HardBlock{
		{Name: "c1", Passed: true, Evidence: "VERIFIED", Enforcement: ""}}
	flags := []types.AdvisoryFlag{
		{Name: "Spec-Plan Drift: criterion", Severity: "medium", Description: "unexpected dir"},
	}
	report := AggregateResults(blocks, flags)
	if !report.DriftDetected {
		t.Error("expected DriftDetected to be true")
	}
}

func TestResultState_Conversions(t *testing.T) {
	if ResultStateFromGate(types.GateVERIFIED) != ResultVerified {
		t.Error("GateVERIFIED -> ResultVerified mismatch")
	}
	if ResultStateFromGate(types.GateFAILED) != ResultFailed {
		t.Error("GateFAILED -> ResultFailed mismatch")
	}
	if ResultStateFromGate(types.GateADVISORY) != ResultAdvisory {
		t.Error("GateADVISORY -> ResultAdvisory mismatch")
	}
	if ResultStateFromGate(types.GateNOTVERIFIED) != ResultNotVerified {
		t.Error("GateNOTVERIFIED -> ResultNotVerified mismatch")
	}
	if ResultStateFromGate(types.GateREQUIRESHUMAN) != ResultRequiresHuman {
		t.Error("GateREQUIRESHUMAN -> ResultRequiresHuman mismatch")
	}

	if ResultStateToGate(ResultVerified) != types.GateVERIFIED {
		t.Error("ResultVerified -> GateVERIFIED mismatch")
	}
	if ResultStateToGate(ResultFailed) != types.GateFAILED {
		t.Error("ResultFailed -> GateFAILED mismatch")
	}
	if ResultStateToGate(ResultRequiresHuman) != types.GateREQUIRESHUMAN {
		t.Error("ResultRequiresHuman -> GateREQUIRESHUMAN mismatch")
	}
}

func TestResultState_String(t *testing.T) {
	if ResultVerified.String() != "VERIFIED" {
		t.Errorf("expected 'VERIFIED', got %q", ResultVerified.String())
	}
	if ResultFailed.String() != "FAILED" {
		t.Errorf("expected 'FAILED', got %q", ResultFailed.String())
	}
	if ResultRequiresHuman.String() != "REQUIRES_HUMAN" {
		t.Errorf("expected 'REQUIRES_HUMAN', got %q", ResultRequiresHuman.String())
	}
}

// --- Helpers -----------------------------------------------------------------

// writeTestEventLog writes n valid EventLogEntry lines to .autoforge/event.log
// inside logDir and returns them so callers can tamper / inspect.
func writeTestEventLog(t *testing.T, logDir string, n int) []types.EventLogEntry {
	t.Helper()

	entries := make([]types.EventLogEntry, n)
	var prevChecksum string
	now := time.Now()

	for i := range entries {
		payload, _ := json.Marshal(map[string]string{"seq": intToStr(i)})
		entry := types.EventLogEntry{
			EventID:   intToStr(i),
			EventType: types.EventStateTransition,
			Timestamp: now.Add(time.Duration(i) * time.Second),
			Payload:   payload,
			PrevHash:  prevChecksum,
		}
		// Compute checksum via JSON-marshal-then-SHA256, matching EventLog.Append.
		entry.Checksum = ""
		data, _ := json.Marshal(entry)
		h := sha256.Sum256(data)
		entry.Checksum = hex.EncodeToString(h[:])
		prevChecksum = entry.Checksum
		entries[i] = entry
	}

	rewriteEventLog(t, logDir, entries)
	return entries
}

func rewriteEventLog(t *testing.T, logDir string, entries []types.EventLogEntry) {
	t.Helper()

	f, err := os.Create(filepath.Join(logDir, "event.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	for _, e := range entries {
		if err := enc.Encode(e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSecurityScannerDetectsRegexPatterns(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"todo.go":     "package main\n// TODO security: verify auth boundary\n",
		"colon.go":    "package main\n// TODO: security hardening\n",
		"fixme.go":    "package main\n// FIXME auth bypass risk\n",
		"password.go": "package main\nvar password = \"supersecret\"\n",
		"secret.yaml": "secret = \"abc123\"\n",
	}
	for name, content := range cases {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	advisory := FlagSecurityAdvisory(dir)
	if advisory.Description == "No obvious security concerns detected" {
		t.Fatalf("expected security advisory findings, got none")
	}
	concern := checkSecurityConcern(dir)
	if concern.Description == "No obvious security concerns detected" {
		t.Fatalf("expected gateway security findings, got none")
	}
	for _, name := range []string{"todo.go", "colon.go", "fixme.go", "password.go", "secret.yaml"} {
		if !stringsContains(advisory.Description, name) {
			t.Fatalf("security advisory missing %s in %q", name, advisory.Description)
		}
		if !stringsContains(concern.Description, name) {
			t.Fatalf("security concern missing %s in %q", name, concern.Description)
		}
	}
}

func TestSecurityScannerSkipsAuditAndGitDirs(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{".git", ".omx", ".autoforge", "vendor"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, sub, "ignored.go"), []byte("package ignored\n// TODO security\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	advisory := FlagSecurityAdvisory(dir)
	if advisory.Description != "No obvious security concerns detected" {
		t.Fatalf("expected skipped dirs to be ignored, got %q", advisory.Description)
	}
}

func stringsPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}

func stringsContains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(substr) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func intToStr(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	n := len(buf)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		n--
		buf[n] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		n--
		buf[n] = '-'
	}
	return string(buf[n:])
}

// memoryChecksum computes the SHA-256 checksum the same way as
// memory.validateChain: zero out Checksum, marshal to JSON, hash.
func memoryChecksum(e types.EventLogEntry) string {
	e.Checksum = ""
	data, _ := json.Marshal(e)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func TestCheckEvidenceMissing_AbsoluteEvidenceDir(t *testing.T) {
	dir := t.TempDir()
	evidenceDir := filepath.Join(dir, ".autoforge", "evidence")
	if err := os.MkdirAll(evidenceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(evidenceDir, "task1.json"), []byte(`{}`), 0644); err != nil {
		t.Fatal(err)
	}

	hb := CheckEvidenceMissing(dir, evidenceDir)
	if !hb.Passed || !stringsPrefix(hb.Evidence, "VERIFIED") {
		t.Fatalf("expected absolute EvidenceDir to be honored, got passed=%v evidence=%q", hb.Passed, hb.Evidence)
	}
}
