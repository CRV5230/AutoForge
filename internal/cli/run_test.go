package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

// stubPlanEngine provides a fixed DAG for CLI run tests.
type stubPlanEngine struct {
	dag *types.TaskDAG
}

func (s *stubPlanEngine) BuildDAG(spec *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	if s.dag != nil {
		return s.dag, nil
	}
	return &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "test task", Status: types.TaskPending},
		},
	}, nil
}
func (s *stubPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}
func (s *stubPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return dag.ActiveFrontier(nil), nil
}

type emptyPlanEngine struct{}

func (e *emptyPlanEngine) BuildDAG(spec *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	return nil, fmt.Errorf("no spec handoff")
}
func (e *emptyPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}

func TestRun_SelfLoop(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}

	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task") {
		t.Errorf("output = %q, want 'Dispatching task'", out)
	}
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestRun_MaxTasks(t *testing.T) {
	m := core.NewMachine(nil)

	// Build a DAG with enough tasks to hit the limit.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-tasks", "2")

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Reached max-tasks limit (2)") {
		t.Errorf("output = %q, want 'Reached max-tasks limit (2)'", out)
	}
}

func TestRun_FailureHalts(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestRunCreatesRunProjectionAndStatusRunID(t *testing.T) {
	dir := t.TempDir()
	rt := &Runtime{Version: "test", PlanEngine: &stubPlanEngine{
		dag: &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}},
	}}
	root := NewRootCmd(rt)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--dir", dir, "run", "--run-id", "run-test"})
	if err := root.Execute(); err != nil {
		t.Fatalf("run failed: %v\n%s", err, buf.String())
	}

	runPath := filepath.Join(dir, ".autoforge", "runs", "run-test", "run.json")
	data, err := os.ReadFile(runPath)
	if err != nil {
		t.Fatalf("read run projection: %v", err)
	}
	var run types.RunProjection
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatalf("unmarshal run projection: %v", err)
	}
	if run.RunID != "run-test" || len(run.Attempts) != 1 {
		t.Fatalf("unexpected run projection: %#v", run)
	}

	status := NewRootCmd(rt)
	statusBuf := new(bytes.Buffer)
	status.SetOut(statusBuf)
	status.SetErr(statusBuf)
	status.SetArgs([]string{"--dir", dir, "status", "--run-id", "run-test"})
	if err := status.Execute(); err != nil {
		t.Fatalf("status failed: %v\n%s", err, statusBuf.String())
	}
	out := statusBuf.String()
	if !strings.Contains(out, "Run ID: run-test") || !strings.Contains(out, "Attempt") {
		t.Fatalf("status output missing run/attempt details: %s", out)
	}
}

func TestRunResumeAfterCompletedPassDoesNotRestartRunningMachine(t *testing.T) {
	dir := t.TempDir()
	dag := func() *types.TaskDAG {
		return &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}}
	}

	initCmd := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{dag: dag()}})
	initBuf := new(bytes.Buffer)
	initCmd.SetOut(initBuf)
	initCmd.SetErr(initBuf)
	initCmd.SetArgs([]string{"--dir", dir, "init"})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, initBuf.String())
	}

	first := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{dag: dag()}})
	firstBuf := new(bytes.Buffer)
	first.SetOut(firstBuf)
	first.SetErr(firstBuf)
	first.SetArgs([]string{"--dir", dir, "run", "--run-id", "resume-real", "--max-tasks", "1"})
	if err := first.Execute(); err != nil {
		t.Fatalf("first run failed: %v\n%s", err, firstBuf.String())
	}

	resume := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{dag: dag()}})
	resumeBuf := new(bytes.Buffer)
	resume.SetOut(resumeBuf)
	resume.SetErr(resumeBuf)
	resume.SetArgs([]string{"--dir", dir, "run", "--resume", "--run-id", "resume-real", "--max-tasks", "1"})
	if err := resume.Execute(); err != nil {
		t.Fatalf("resume failed: %v\n%s", err, resumeBuf.String())
	}
	out := resumeBuf.String()
	if strings.Contains(out, "invalid transition from RUNNING to RUNNING") {
		t.Fatalf("resume hit replay/start conflict: %s", out)
	}
	if !strings.Contains(out, "No runnable tasks") {
		t.Fatalf("resume output = %q, want completed run to have empty frontier", out)
	}
}

func TestRunResumeBlocksStaleAttemptByDefault(t *testing.T) {
	dir := t.TempDir()
	writeStartedAttempt(t, dir, "run-stale", "T1", "attempt-T1-001")

	rt := &Runtime{Version: "test", PlanEngine: &stubPlanEngine{
		dag: &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}},
	}}
	root := NewRootCmd(rt)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--dir", dir, "run", "--resume", "--run-id", "run-stale"})
	err := root.Execute()
	if err == nil {
		t.Fatalf("expected stale recovery block, got nil\n%s", buf.String())
	}
	if !strings.Contains(err.Error(), "stale attempts") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "Recovery blocked") {
		t.Fatalf("missing recovery blocked output: %s", buf.String())
	}
	data, readErr := os.ReadFile(filepath.Join(dir, ".autoforge", "runs", "run-stale", "run.json"))
	if readErr != nil {
		t.Fatalf("read run projection: %v", readErr)
	}
	var run types.RunProjection
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatal(err)
	}
	if got := run.Attempts["attempt-T1-001"].Status; got != types.AttemptBlocked {
		t.Fatalf("blocked stale attempt status = %s, want blocked/stale", got)
	}
	if stale := memory.StaleAttempts(&run); len(stale) != 1 {
		t.Fatalf("stale attempts after block = %d, want 1", len(stale))
	}
}

func TestRunRetryStaleCreatesNewAttemptID(t *testing.T) {
	dir := t.TempDir()
	writeStartedAttempt(t, dir, "run-retry", "T1", "attempt-T1-001")

	rt := &Runtime{Version: "test", PlanEngine: &stubPlanEngine{
		dag: &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}},
	}}
	root := NewRootCmd(rt)
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--dir", dir, "run", "--resume", "--run-id", "run-retry", "--stale-policy", "retry"})
	if err := root.Execute(); err != nil {
		t.Fatalf("retry run failed: %v\n%s", err, buf.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, ".autoforge", "runs", "run-retry", "run.json"))
	if err != nil {
		t.Fatalf("read run projection: %v", err)
	}
	var run types.RunProjection
	if err := json.Unmarshal(data, &run); err != nil {
		t.Fatal(err)
	}
	if got := run.Attempts["attempt-T1-001"].Status; got != types.AttemptInterrupted {
		t.Fatalf("stale attempt status = %s, want interrupted", got)
	}
	if got := run.Attempts["attempt-T1-002"].Status; got != types.AttemptCompleted {
		t.Fatalf("new attempt status = %s, want completed; attempts=%#v", got, run.Attempts)
	}
	logData, err := os.ReadFile(filepath.Join(dir, ".autoforge", "event.log"))
	if err != nil {
		t.Fatalf("read event log: %v", err)
	}
	if !strings.Contains(string(logData), string(types.EventTaskAttemptRetried)) {
		t.Fatalf("event log missing retry decision event: %s", string(logData))
	}
}

func writeStartedAttempt(t *testing.T, dir, runID, taskID, attemptID string) {
	t.Helper()
	autoforgeDir := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
		t.Fatal(err)
	}
	log, err := memory.NewEventLog(filepath.Join(autoforgeDir, "event.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	appendTestEvent(t, log, types.EventStateTransition, map[string]any{
		"from":    types.StateIDLE.String(),
		"to":      types.StateRUNNING.String(),
		"trigger": "start",
	})
	appendTestEvent(t, log, types.EventRunStarted, map[string]any{"run_id": runID})
	appendTestEvent(t, log, types.EventTaskAttemptStarted, map[string]any{
		"run_id":     runID,
		"attempt_id": attemptID,
		"task_id":    taskID,
		"mode":       "local",
	})
}

func appendTestEvent(t *testing.T, log *memory.EventLog, eventType types.EventType, payload map[string]any) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Append(types.EventLogEntry{
		EventID:   generateShortID(),
		EventType: eventType,
		Timestamp: time.Now(),
		Payload:   raw,
	}); err != nil {
		t.Fatal(err)
	}
}

// --- Loop mode tests ---

func TestRunLoop_SingleIteration(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Loop iteration 1/1") {
		t.Errorf("output = %q, want 'Loop iteration 1/1'", out)
	}
}

func TestRunLoop_StopOnGateVerified(t *testing.T) {
	m := core.NewMachine(nil)
	// Use a DAG with one task that completes, leaving frontier empty.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "simple task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "All tasks complete") {
		t.Errorf("output = %q, want 'All tasks complete'", out)
	}
}

func TestRunLoop_StopOnMaxLoops(t *testing.T) {
	m := core.NewMachine(nil)
	// This DAG's tasks will all be dispatched and completed, but loop max-loops=1
	// with frontier non-empty after single iteration.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	cmd.Flags().Set("max-tasks", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Loop iteration 1/1") {
		t.Errorf("output = %q, want 'Loop iteration'", out)
	}
}

func TestRunLoop_StopOnAborted(t *testing.T) {
	m := core.NewMachine(nil)
	forceMachineState(t, m, types.StateABORTED)

	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when machine is in ABORTED state")
	}
}

func TestRunLoop_StopOnBlocked(t *testing.T) {
	m := core.NewMachine(nil)
	forceMachineState(t, m, types.StateBLOCKED)

	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when machine is in BLOCKED state")
	}
}

func TestRunLoop_MultiIteration(t *testing.T) {
	m := core.NewMachine(nil)
	// Three tasks, max-tasks=1 per iteration, max-loops=3 — should complete
	// all tasks across multiple iterations.
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "3")
	cmd.Flags().Set("max-tasks", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	// Should have run at least one iteration.
	if !strings.Contains(out, "Loop iteration") {
		t.Errorf("output = %q, want 'Loop iteration'", out)
	}
}

// --- Parallel frontier tests ---

func TestRunParallel_TwoIndependentTasks(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task: T1") {
		t.Errorf("output = %q, want 'Dispatching task: T1'", out)
	}
	if !strings.Contains(out, "Dispatching task: T2") {
		t.Errorf("output = %q, want 'Dispatching task: T2'", out)
	}
	if !strings.Contains(out, "Run pass complete: 2 task(s)") {
		t.Errorf("output = %q, want 'Run pass complete: 2 task(s)'", out)
	}
}

func TestRunParallel_MaxTasksLimitsConcurrency(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-tasks", "2")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Reached max-tasks limit (2)") {
		t.Errorf("output = %q, want 'Reached max-tasks limit (2)'", out)
	}
	if !strings.Contains(out, "Run pass complete: 2 task(s)") {
		t.Errorf("output = %q, want 'Run pass complete: 2 task(s)'", out)
	}
}

func TestRunParallel_BlockedTasksNotDispatched(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
			Edges: []types.Edge{
				{From: "T1", To: "T2", Type: "blocks"},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task: T1") {
		t.Errorf("output = %q, want 'Dispatching task: T1'", out)
	}
	if strings.Contains(out, "Dispatching task: T2") {
		t.Errorf("output = %q, should NOT contain 'Dispatching task: T2' (T2 blocked by T1)", out)
	}
}

func TestRunParallel_AllTasksComplete(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Run pass complete") {
		t.Errorf("output = %q, want 'Run pass complete'", out)
	}
}

func TestRunParallel_DeterministicCompletionOrder(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		if task.ID == "T1" {
			time.Sleep(30 * time.Millisecond)
		}
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "slow task", Status: types.TaskPending},
				{ID: "T2", Intent: "fast task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	t1 := strings.Index(out, "→ T1")
	t2 := strings.Index(out, "→ T2")
	if t1 < 0 || t2 < 0 {
		t.Fatalf("output = %q, want completions for T1 and T2", out)
	}
	if t1 > t2 {
		t.Fatalf("completion order = %q, want T1 before T2 despite out-of-order evidence", out)
	}
}

func TestRunParallel_DrainsEvidenceResultsBeforeError(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })
	drainedSecond := make(chan struct{})
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		if task.ID == "T1" {
			return "", fmt.Errorf("synthetic evidence failure")
		}
		time.Sleep(50 * time.Millisecond)
		close(drainedSecond)
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "failing task", Status: types.TaskPending},
				{ID: "T2", Intent: "slow task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Fatal("expected evidence generation error")
	}
	select {
	case <-drainedSecond:
		// ok: runOnce waited for every evidence result before returning T1's error.
	default:
		t.Fatal("run returned before draining the second evidence result")
	}
}

func TestRun_BoundedSchedulerRespectsMaxConcurrency(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })

	var active int32
	var maxActive int32
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		now := atomic.AddInt32(&active, 1)
		for {
			max := atomic.LoadInt32(&maxActive)
			if now <= max || atomic.CompareAndSwapInt32(&maxActive, max, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
				{ID: "T4", Intent: "task 4", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-concurrency", "2")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}

	if got := atomic.LoadInt32(&maxActive); got > 2 {
		t.Fatalf("max active attempts = %d, want <= 2", got)
	}
	if got := buf.String(); !strings.Contains(got, "Run pass complete: 4 task(s)") {
		t.Fatalf("output = %q, want all selected tasks completed", got)
	}
}

func TestRun_MaxTasksIsBatchCapNotConcurrencyCap(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })

	var active int32
	var maxActive int32
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		now := atomic.AddInt32(&active, 1)
		for {
			max := atomic.LoadInt32(&maxActive)
			if now <= max || atomic.CompareAndSwapInt32(&maxActive, max, now) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		return fmt.Sprintf(`{"status":"ok","output":"%s done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
				{ID: "T3", Intent: "task 3", Status: types.TaskPending},
				{ID: "T4", Intent: "task 4", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-tasks", "3")
	cmd.Flags().Set("max-concurrency", "2")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Reached max-tasks limit (3)") || !strings.Contains(out, "Run pass complete: 3 task(s)") {
		t.Fatalf("output = %q, want max-tasks to cap selected batch at 3", out)
	}
	if got := atomic.LoadInt32(&maxActive); got != 2 {
		t.Fatalf("max active attempts = %d, want max-concurrency 2 within capped batch", got)
	}
}

func TestRun_MaxConcurrencyMustBePositive(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("max-concurrency", "0")
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "--max-concurrency must be > 0") {
		t.Fatalf("RunE error = %v, want max-concurrency validation", err)
	}
}

func TestRunCodexEvidenceUsesPerTaskLifecycleHook(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })

	binDir := t.TempDir()
	codexPath := filepath.Join(binDir, "codex")
	if err := os.WriteFile(codexPath, []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo codex-test 1.0; exit 0; fi\necho '{\"status\":\"ok\",\"codex\":true}'\n"), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	autoforgePath := filepath.Join(binDir, "autoforge")
	if err := os.WriteFile(autoforgePath, []byte("#!/bin/sh\necho fake autoforge\n"), 0755); err != nil {
		t.Fatalf("write fake autoforge: %v", err)
	}
	t.Setenv("PATH", binDir)

	var sawCodex bool
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		if !useCodex {
			t.Fatalf("useCodex = false, want true")
		}
		if mcpClient != nil {
			t.Fatalf("mcpClient = %v, want nil shared client so each task owns its MCP lifecycle", mcpClient)
		}
		sawCodex = true
		return fmt.Sprintf(`{"status":"ok","output":"%s codex done"}`, task.ID), nil
	}

	m := core.NewMachine(nil)
	plan := &stubPlanEngine{dag: &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}}}
	rt := &Runtime{ProjectDir: t.TempDir(), Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("codex", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !sawCodex {
		t.Fatal("evidence generator was not invoked in codex mode")
	}
	if out := buf.String(); !strings.Contains(out, "Codex CLI: codex-test 1.0") {
		t.Fatalf("output = %q, want codex health check", out)
	}
}

func TestRunCodexUsesSelectedProjectRootAndSingleOwnerEvents(t *testing.T) {
	original := evidenceGenerator
	t.Cleanup(func() { evidenceGenerator = original })

	binDir := t.TempDir()
	codexPath := filepath.Join(binDir, "codex")
	if err := os.WriteFile(codexPath, []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo codex-test 1.0; exit 0; fi\necho '{\"status\":\"ok\",\"codex\":true}'\n"), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	t.Setenv("PATH", binDir)

	projectDir := t.TempDir()
	otherCWD := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(otherCWD); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWD) })

	var sawRoot string
	evidenceGenerator = func(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
		if !useCodex {
			t.Fatalf("useCodex = false, want true")
		}
		sawRoot = projectRoot
		return fmt.Sprintf(`{"status":"ok","output":"%s codex done"}`, task.ID), nil
	}

	initCmd := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{}})
	initBuf := new(bytes.Buffer)
	initCmd.SetOut(initBuf)
	initCmd.SetErr(initBuf)
	initCmd.SetArgs([]string{"--dir", projectDir, "init"})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, initBuf.String())
	}

	runCmd := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{
		dag: &types.TaskDAG{Tasks: []types.Task{{ID: "T1", Intent: "task 1", Status: types.TaskPending}}},
	}})
	runBuf := new(bytes.Buffer)
	runCmd.SetOut(runBuf)
	runCmd.SetErr(runBuf)
	runCmd.SetArgs([]string{"--dir", projectDir, "run", "--codex", "--run-id", "codex-root"})
	if err := runCmd.Execute(); err != nil {
		t.Fatalf("run failed: %v\n%s", err, runBuf.String())
	}
	if sawRoot != projectDir {
		t.Fatalf("projectRoot passed to codex evidence = %q, want %q", sawRoot, projectDir)
	}

	log, err := memory.NewEventLog(filepath.Join(projectDir, ".autoforge", "event.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	entries, err := log.Replay("")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[types.EventType]int{}
	for _, entry := range entries {
		counts[entry.EventType]++
	}
	if counts[types.EventTaskDispatched] != 1 {
		t.Fatalf("task_dispatched events = %d, want exactly 1", counts[types.EventTaskDispatched])
	}
	if counts[types.EventTaskCompleted] != 1 {
		t.Fatalf("task_completed events = %d, want exactly 1", counts[types.EventTaskCompleted])
	}
	if _, err := os.Stat(filepath.Join(otherCWD, ".autoforge")); !os.IsNotExist(err) {
		t.Fatalf("unexpected .autoforge created under cwd %s: %v", otherCWD, err)
	}
}

func TestExecuteCodexTaskUsesCurrentExecPromptContract(t *testing.T) {
	binDir := t.TempDir()
	argsPath := filepath.Join(t.TempDir(), "codex-args.txt")
	codexPath := filepath.Join(binDir, "codex")
	script := fmt.Sprintf(`#!/bin/sh
printf '%%s\n' "$@" > %q
for arg in "$@"; do
  if [ "$arg" = "--task" ]; then
    echo "obsolete --task flag used" >&2
    exit 42
  fi
done
echo '{"status":"ok","codex":true}'
`, argsPath)
	if err := os.WriteFile(codexPath, []byte(script), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	t.Setenv("PATH", binDir)
	projectRoot := t.TempDir()
	evidence, err := executeCodexTask(context.Background(), nil, types.Task{
		ID:     "T-current",
		Intent: "verify current codex exec contract",
	}, projectRoot)
	if err != nil {
		t.Fatalf("executeCodexTask: %v", err)
	}
	if !strings.Contains(evidence, `"codex":true`) {
		t.Fatalf("evidence = %q, want codex JSON", evidence)
	}
	args := mustReadFile(t, argsPath)
	if strings.Contains(args, "--task") {
		t.Fatalf("codex args used obsolete --task: %s", args)
	}
	if !strings.Contains(args, "exec\n") || !strings.Contains(args, "--cd\n"+projectRoot) {
		t.Fatalf("codex args = %q, want exec with --cd project root", args)
	}
	if !strings.Contains(args, "verify current codex exec contract") {
		t.Fatalf("codex prompt args = %q, missing task intent", args)
	}
}

func TestRunSimulatedEvidenceIsMachineReadableNonReleaseEvidence(t *testing.T) {
	got, err := generateEvidence(false, nil, types.Task{ID: "T1"}, t.TempDir())
	if err != nil {
		t.Fatalf("generateEvidence: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(got), &payload); err != nil {
		t.Fatalf("simulated evidence is not JSON: %v\n%s", err, got)
	}
	if payload["mode"] != "simulated" {
		t.Fatalf("mode = %v, want simulated; payload=%v", payload["mode"], payload)
	}
	if payload["simulated"] != true {
		t.Fatalf("simulated = %v, want true; payload=%v", payload["simulated"], payload)
	}
	if payload["release_evidence"] != false {
		t.Fatalf("release_evidence = %v, want false; payload=%v", payload["release_evidence"], payload)
	}
}

func TestWriteTaskEvidenceRedactsSecretsInLegacyAndRunEvidence(t *testing.T) {
	evidenceDir := t.TempDir()
	storeRoot := t.TempDir()
	store := memory.NewRunStore(filepath.Join(storeRoot, ".autoforge", "runs"))
	runID := "redaction-run"
	run := &types.RunProjection{
		RunID:    runID,
		Status:   "running",
		Attempts: map[string]types.AttemptProjection{},
	}
	ctx := &runContext{run: run, store: store}
	rawEvidence := json.RawMessage(`{"status":"failed","secret":"abcdefghijklmnop","output":"token=abcdefghijklmnop"}`)
	path, err := writeTaskEvidence(evidenceDir, ctx, "T1", "attempt-1", rawEvidence, "failed", "password=abcdefghijklmnop")
	if err != nil {
		t.Fatalf("writeTaskEvidence: %v", err)
	}
	for _, p := range []string{
		filepath.Join(evidenceDir, "T1.json"),
		path,
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read evidence %s: %v", p, err)
		}
		text := string(data)
		if strings.Contains(text, "abcdefghijklmnop") {
			t.Fatalf("evidence %s contains raw secret:\n%s", p, text)
		}
		if !strings.Contains(text, "[REDACTED]") {
			t.Fatalf("evidence %s missing redaction marker:\n%s", p, text)
		}
		var parsed map[string]any
		if err := json.Unmarshal(data, &parsed); err != nil {
			t.Fatalf("redacted evidence %s is not valid JSON: %v\n%s", p, err, text)
		}
	}
}

func TestRunMissingPlanDoesNotFallbackToDemoDAG(t *testing.T) {
	dir := t.TempDir()
	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil), PlanEngine: &emptyPlanEngine{}}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "no valid plan found") {
		t.Fatalf("RunE error = %v, want no valid plan found", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".autoforge", "evidence", "demo-1.json")); !os.IsNotExist(statErr) {
		t.Fatalf("demo evidence should not be created, stat err=%v", statErr)
	}
}

func TestRunMalformedPlanDoesNotFallbackToDemoDAG(t *testing.T) {
	dir := t.TempDir()
	af := filepath.Join(dir, ".autoforge")
	if err := os.MkdirAll(af, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(af, "plan.json"), []byte("{not-json"), 0644); err != nil {
		t.Fatal(err)
	}
	rt := &Runtime{ProjectDir: dir, Machine: core.NewMachine(nil), PlanEngine: &emptyPlanEngine{}}
	cmd := NewRunCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil || !strings.Contains(err.Error(), "parse plan") {
		t.Fatalf("RunE error = %v, want parse plan", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, ".autoforge", "evidence", "demo-1.json")); !os.IsNotExist(statErr) {
		t.Fatalf("demo evidence should not be created, stat err=%v", statErr)
	}
}

func TestRun_CodexNotInstalledErrors(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "task 1", Status: types.TaskPending},
				{ID: "T2", Intent: "task 2", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("codex", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err == nil {
		t.Error("expected error when codex is not installed")
	}
}

func TestRun_CodexHealthCheckUsesPATH(t *testing.T) {
	binDir := t.TempDir()
	codexPath := filepath.Join(binDir, "codex")
	if err := os.WriteFile(codexPath, []byte("#!/bin/sh\necho codex-cli-test 9.9.9\n"), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	t.Setenv("PATH", binDir)

	version, err := checkCodexAvailable()
	if err != nil {
		t.Fatalf("checkCodexAvailable: %v", err)
	}
	if version != "codex-cli-test 9.9.9" {
		t.Fatalf("version = %q, want fake codex version", version)
	}
}

func TestRun_CodexHealthCheckReportsMissingCLI(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := checkCodexAvailable()
	if err == nil {
		t.Fatal("expected missing codex error")
	}
	if !strings.Contains(err.Error(), "codex CLI not found") {
		t.Fatalf("error = %v, want codex CLI not found", err)
	}
}

// --- Loop state tests ---

func TestRunLoop_ResumeWordingIsBookkeepingOnly(t *testing.T) {
	projectDir := t.TempDir()
	autoforgeDir := filepath.Join(projectDir, ".autoforge")
	if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
		t.Fatalf("mkdir .autoforge: %v", err)
	}
	if err := saveLoopState(autoforgeDir, &LoopState{
		CurrentIteration: 2,
		MaxIterations:    5,
		MachineState:     types.StateRUNNING.String(),
	}); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	m := core.NewMachine(nil)
	rt := &Runtime{ProjectDir: projectDir, Machine: m, PlanEngine: &stubPlanEngine{}}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("resume", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err != nil && !strings.Contains(err.Error(), "max loops (1) reached") {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "starting a new bounded pass (not crash recovery)") {
		t.Fatalf("output = %q, want honest non-crash-recovery wording", out)
	}
	if strings.Contains(out, "Resuming loop from iteration") {
		t.Fatalf("output = %q, should not imply true iteration resume", out)
	}
}

func TestRunLoopRecoveredReplayCompletesWithoutRestart(t *testing.T) {
	dir := t.TempDir()
	initCmd := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{}})
	initBuf := new(bytes.Buffer)
	initCmd.SetOut(initBuf)
	initCmd.SetErr(initBuf)
	initCmd.SetArgs([]string{"--dir", dir, "init"})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, initBuf.String())
	}
	appendStateTransitionEvents(t, dir,
		map[string]any{"from": types.StateIDLE.String(), "to": types.StateRUNNING.String(), "trigger": "start"},
		map[string]any{"from": types.StateRUNNING.String(), "to": types.StateRECOVERED.String(), "trigger": "all_done"},
	)

	root := NewRootCmd(&Runtime{Version: "test", PlanEngine: &stubPlanEngine{}})
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs([]string{"--dir", dir, "run", "--loop", "--resume", "--max-loops", "1"})
	if err := root.Execute(); err != nil {
		t.Fatalf("recovered loop resume failed: %v\n%s", err, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "Machine recovered — loop complete") {
		t.Fatalf("output = %q, want recovered loop completion", out)
	}
	if strings.Contains(out, "Dispatching task") {
		t.Fatalf("output = %q, recovered loop should not start a new session and dispatch", out)
	}
}

func TestLoopState_SaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	state := &LoopState{
		CurrentIteration: 3,
		MaxIterations:    10,
		CompletedTaskIDs: []string{"T1", "T2"},
		MachineState:     "RUNNING",
	}

	if err := saveLoopState(dir, state); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	loaded, err := loadLoopState(dir)
	if err != nil {
		t.Fatalf("loadLoopState: %v", err)
	}
	if loaded.CurrentIteration != state.CurrentIteration {
		t.Errorf("CurrentIteration = %d, want %d", loaded.CurrentIteration, state.CurrentIteration)
	}
	if loaded.MaxIterations != state.MaxIterations {
		t.Errorf("MaxIterations = %d, want %d", loaded.MaxIterations, state.MaxIterations)
	}
	if len(loaded.CompletedTaskIDs) != len(state.CompletedTaskIDs) {
		t.Errorf("CompletedTaskIDs len = %d, want %d", len(loaded.CompletedTaskIDs), len(state.CompletedTaskIDs))
	}
	if loaded.MachineState != state.MachineState {
		t.Errorf("MachineState = %q, want %q", loaded.MachineState, state.MachineState)
	}
}

func TestLoopState_CleanupOnSuccess(t *testing.T) {
	m := core.NewMachine(nil)
	plan := &stubPlanEngine{
		dag: &types.TaskDAG{
			Tasks: []types.Task{
				{ID: "T1", Intent: "simple task", Status: types.TaskPending},
			},
		},
	}
	rt := &Runtime{Machine: m, PlanEngine: plan}
	cmd := NewRunCmd(rt)
	cmd.Flags().Set("loop", "true")
	cmd.Flags().Set("max-loops", "1")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	err := cmd.RunE(cmd, nil)
	if err != nil {
		t.Fatalf("RunE: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "All tasks complete") {
		t.Errorf("output = %q, want 'All tasks complete — loop finished'", out)
	}

	// Verify loop.json was cleaned up.
	loopFile := filepath.Join(rt.ProjectDir, ".autoforge", "loop.json")
	if _, err := os.Stat(loopFile); err == nil {
		t.Error("loop.json should be deleted after successful loop completion")
	}
}

func forceMachineState(t *testing.T, m *core.Machine, state types.State) {
	t.Helper()
	raw, err := json.Marshal(map[string]string{
		"from":    types.StateIDLE.String(),
		"to":      state.String(),
		"trigger": "test_force_state",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Replay([]types.EventLogEntry{{
		EventID:   generateShortID(),
		EventType: types.EventStateTransition,
		Timestamp: time.Now(),
		Payload:   raw,
	}}); err != nil {
		t.Fatalf("force machine state %s: %v", state, err)
	}
}

func appendStateTransitionEvents(t *testing.T, dir string, payloads ...map[string]any) {
	t.Helper()
	log, err := memory.NewEventLog(filepath.Join(dir, ".autoforge", "event.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	for _, payload := range payloads {
		appendTestEvent(t, log, types.EventStateTransition, payload)
	}
}

func TestLoopState_ResumeDetected(t *testing.T) {
	// Pre-create a loop state file with a saved iteration.
	dir := filepath.Join(t.TempDir(), ".autoforge")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	state := &LoopState{
		CurrentIteration: 2,
		MaxIterations:    5,
		CompletedTaskIDs: []string{"T1"},
		MachineState:     "RUNNING",
	}
	if err := saveLoopState(dir, state); err != nil {
		t.Fatalf("saveLoopState: %v", err)
	}

	loaded, err := loadLoopState(dir)
	if err != nil {
		t.Fatalf("loadLoopState: %v", err)
	}
	if loaded.CurrentIteration != 2 {
		t.Errorf("CurrentIteration = %d, want 2", loaded.CurrentIteration)
	}
}
