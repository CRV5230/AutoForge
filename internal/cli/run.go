package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewRunCmd creates the "autoforge run" cobra command.
func NewRunCmd(rt *Runtime) *cobra.Command {
	var maxTasks int
	var useCodex bool
	var useLoop bool
	var maxLoops int
	var autoResume bool
	var runID string
	var stalePolicy string
	var maxConcurrency int
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the state machine execution loop",
		Long: `Start the state machine and drive a bounded execution loop that dispatches
tasks from the active frontier until N tasks complete or a phase boundary is reached.

Without --codex, task execution is simulated with synthetic success evidence.

With --codex, tasks are dispatched via an MCP subprocess client that calls
the autoforge MCP server in stdio mode, followed by real Codex CLI execution.
Requires the 'codex' CLI to be installed.

With --loop, after each execution pass the machine re-plans and continues
until the gate is VERIFIED and no tasks remain, or --max-loops is reached.

With --resume, AutoForge replays the event log and run/attempt projections
before starting a bounded pass. Stale in-flight task attempts block by default;
use --stale-policy=retry to explicitly mark stale attempts interrupted and
start new attempt ids.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(true); err != nil {
					return err
				}
			}
			planPath, err := rt.PlanPath()
			if err != nil {
				return err
			}
			evidenceDir, err := rt.EvidenceDir()
			if err != nil {
				return err
			}
			if err := os.MkdirAll(evidenceDir, 0755); err != nil {
				return fmt.Errorf("create evidence dir: %w", err)
			}

			if useCodex {
				version, err := checkCodexAvailable()
				if err != nil {
					return err
				}
				cmd.Printf("Codex CLI: %s\n", version)
			}

			if useLoop {
				return runLoop(cmd, rt, planPath, evidenceDir, maxTasks, maxConcurrency, useCodex, maxLoops, autoResume, runID, stalePolicy)
			}
			if err := ensureRunMachineReady(rt.Machine); err != nil {
				return err
			}
			return runOnce(cmd, rt, planPath, evidenceDir, maxTasks, maxConcurrency, useCodex, autoResume, runID, stalePolicy)
		},
	}

	cmd.Flags().IntVarP(&maxTasks, "max-tasks", "n", 0, "Maximum number of tasks to execute (0 = unlimited)")
	cmd.Flags().IntVar(&maxConcurrency, "max-concurrency", 1, "Maximum concurrent task attempts (must be > 0)")
	cmd.Flags().BoolVar(&useCodex, "codex", false, "Use real Codex CLI execution via MCP subprocess client")
	cmd.Flags().BoolVar(&useLoop, "loop", false, "Enable continuous autonomous execution loop")
	cmd.Flags().IntVar(&maxLoops, "max-loops", 10, "Maximum loop iterations (default 10)")
	cmd.Flags().BoolVar(&autoResume, "resume", false, "Resume a previous run by replaying run/attempt events")
	cmd.Flags().StringVar(&runID, "run-id", "", "Run id to create, resume, or inspect")
	cmd.Flags().StringVar(&stalePolicy, "stale-policy", "block", "Stale attempt policy: block or retry")
	return cmd
}

func ensureRunMachineReady(machine *core.Machine) error {
	if machine == nil {
		return fmt.Errorf("runtime machine not initialized")
	}
	switch state := machine.CurrentState(); state {
	case types.StateIDLE:
		if err := machine.Start(); err != nil {
			return fmt.Errorf("start failed: %w", err)
		}
	case types.StateRUNNING:
		return nil
	case types.StateRECOVERED:
		if err := machine.Transition(types.StateIDLE, "session_start"); err != nil {
			return fmt.Errorf("start new session from recovered state: %w", err)
		}
		if err := machine.Start(); err != nil {
			return fmt.Errorf("start recovered session failed: %w", err)
		}
	default:
		return fmt.Errorf("cannot run from machine state %s", state)
	}
	return nil
}

// runOnce executes a single pass of the task execution loop.
// Uses two-phase dispatch: Phase 1 runs evidence generation in parallel goroutines,
// Phase 2 processes completion results serially in the main goroutine.
func runOnce(cmd *cobra.Command, rt *Runtime, planPath, evidenceDir string, maxTasks, maxConcurrency int, useCodex, resume bool, runID, stalePolicy string) error {
	if maxConcurrency <= 0 {
		return fmt.Errorf("--max-concurrency must be > 0")
	}
	if stalePolicy != "block" && stalePolicy != "retry" {
		return fmt.Errorf("--stale-policy must be block or retry")
	}
	projectRoot, err := rt.ProjectRoot()
	if err != nil {
		return err
	}

	dag, err := loadOrBuildDAG(rt, planPath)
	if err != nil {
		return err
	}

	runCtx, err := prepareRunContext(cmd, rt, runID, resume, stalePolicy)
	if err != nil {
		return err
	}
	if runCtx != nil {
		applyRunTaskStatuses(dag, runCtx.run)
		cmd.Printf("Run ID: %s\n", runCtx.run.RunID)
	}

	if rt.Machine.CurrentState() != types.StateRUNNING {
		cmd.Printf("Machine stopped: %s\n", rt.Machine.CurrentState())
		return nil
	}

	completedIDs := completedTaskIDs(dag)
	frontier := dag.ActiveFrontier(completedIDs)
	if len(frontier) == 0 {
		cmd.Println("No runnable tasks — frontier empty")
		return nil
	}

	if maxTasks > 0 && len(frontier) > maxTasks {
		cmd.Printf("Reached max-tasks limit (%d)\n", maxTasks)
		frontier = frontier[:maxTasks]
	}

	// Phase 1: bounded evidence generation.
	type taskEvidence struct {
		index    int
		task     types.Task
		attempt  types.AttemptProjection
		evidence string // JSON string
		err      error
	}
	results := make(chan taskEvidence, len(frontier))
	var runMu sync.Mutex
	resultsByID := make(map[string]taskEvidence, len(frontier))
	started := 0
	running := 0

	startNext := func() {
		index := started
		task := frontier[index]
		started++
		running++
		cmd.Printf("Dispatching task: %s — %s\n", task.ID, task.Intent)
		if rt.EventLog != nil {
			if err := logDispatch(rt.EventLog, task.ID); err != nil {
				results <- taskEvidence{index: index, task: task, err: err}
				return
			}
		}
		go func(index int, t types.Task) {
			attempt, err := startTaskAttempt(rt, runCtx, &runMu, t, useCodex)
			if err != nil {
				results <- taskEvidence{index: index, task: t, err: err}
				return
			}
			ev, err := evidenceGenerator(useCodex, nil, t, projectRoot)
			results <- taskEvidence{index: index, task: t, attempt: attempt, evidence: ev, err: err}
		}(index, task)
	}

	// Drain every evidence result before completing any task. Evidence generation
	// remains parallel, but task completion is deterministic: process the original
	// frontier snapshot order rather than goroutine completion order.
	for started < len(frontier) && running < maxConcurrency {
		startNext()
	}
	for len(resultsByID) < len(frontier) {
		r := <-results
		running--
		resultsByID[r.task.ID] = r
		if started < len(frontier) {
			startNext()
		}
	}

	// Phase 2: serial completion. The loop iterates over the pre-snapshot frontier,
	// not a live DAG query. CompleteTaskAndAdvance internally recomputes
	// ActiveFrontier, but the outer loop does not re-read it.
	completed := 0
	for _, task := range frontier {
		r, ok := resultsByID[task.ID]
		if !ok {
			return fmt.Errorf("task %s evidence generation missing result", task.ID)
		}
		if r.err != nil {
			_ = finishTaskAttempt(rt, runCtx, &runMu, r.attempt, types.AttemptFailed, "", "execution_failed", r.err.Error())
			return fmt.Errorf("task %s evidence generation failed: %w", r.task.ID, r.err)
		}

		evidence := json.RawMessage(r.evidence)
		evidenceFile, err := writeTaskEvidence(evidenceDir, runCtx, r.task.ID, r.attempt.AttemptID, evidence, "ok", "")
		if err != nil {
			_ = finishTaskAttempt(rt, runCtx, &runMu, r.attempt, types.AttemptFailed, "", "evidence_write_failed", err.Error())
			return fmt.Errorf("write evidence file for task %s: %w", r.task.ID, err)
		}
		result, err := rt.Machine.CompleteTaskAndAdvance(r.task.ID, evidence, dag)
		if err != nil {
			_ = finishTaskAttempt(rt, runCtx, &runMu, r.attempt, types.AttemptFailed, evidenceFile, "state_machine_failed", err.Error())
			return fmt.Errorf("task %s failed: %w", r.task.ID, err)
		}
		cmd.Printf("  → %s, next: %s\n", r.task.ID, string(result.NextAction))
		if result.FailureClass != nil {
			_ = finishTaskAttempt(rt, runCtx, &runMu, r.attempt, types.AttemptFailed, evidenceFile, result.FailureClass.String(), "")
			return fmt.Errorf("task %s FAILURE: %s", r.task.ID, result.FailureClass)
		}
		if err := finishTaskAttempt(rt, runCtx, &runMu, r.attempt, types.AttemptCompleted, evidenceFile, "", ""); err != nil {
			return fmt.Errorf("finish task attempt for task %s: %w", r.task.ID, err)
		}

		completed++
	}

	if runCtx != nil && len(dag.ActiveFrontier(completedTaskIDs(dag))) == 0 {
		if err := completeRun(rt, runCtx, &runMu); err != nil {
			return fmt.Errorf("complete run projection: %w", err)
		}
	}

	cmd.Printf("Run pass complete: %d task(s) executed, machine state: %s\n", completed, rt.Machine.CurrentState())
	return nil
}

// evidenceGenerator is overridden by tests to force out-of-order parallel
// evidence results without invoking Codex.
var evidenceGenerator = generateEvidence

// generateEvidence produces evidence for a task. For simulated mode, evidence is a
// JSON string. For codex mode, it calls Codex CLI via the shared MCP client.
// This function is stateless and safe for concurrent invocation.
func generateEvidence(useCodex bool, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
	if useCodex {
		if mcpClient != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			return executeCodexTask(ctx, mcpClient, task, projectRoot)
		}
		return executeCodexTaskIsolated(task, projectRoot)
	}
	return fmt.Sprintf(`{"status":"ok","mode":"simulated","simulated":true,"release_evidence":false,"output":"simulated completion of %s"}`, task.ID), nil
}

// runLoop drives the continuous autonomous execution loop.
func runLoop(cmd *cobra.Command, rt *Runtime, planPath, evidenceDir string, maxTasks, maxConcurrency int, useCodex bool, maxLoops int, autoResume bool, runID, stalePolicy string) error {
	loopDir, err := rt.AutoforgeDir()
	if err != nil {
		return err
	}

	// Check for saved loop bookkeeping. This is intentionally not true crash
	// recovery: in-flight task execution is not restored.
	if autoResume {
		if state, err := loadLoopState(loopDir); err == nil {
			// Refuse resume if saved state is terminal.
			switch state.MachineState {
			case types.StateABORTED.String(), types.StateBLOCKED.String(), types.StateHUMAN_REQUIRED.String():
				return fmt.Errorf("cannot resume: machine was in terminal state %s", state.MachineState)
			}
			cmd.Printf("Loaded loop state after iteration %d/%d; starting a new bounded pass (not crash recovery)\n", state.CurrentIteration, state.MaxIterations)
		}
	}

	for i := 0; i < maxLoops; i++ {
		loopNum := i + 1
		cmd.Printf("=== Loop iteration %d/%d ===\n", loopNum, maxLoops)

		// Ensure machine is in RUNNING state for this iteration.
		st := rt.Machine.CurrentState()
		switch st {
		case types.StateRUNNING:
			// Continue
		case types.StateRECOVERED:
			cmd.Println("Machine recovered — loop complete")
			cleanupLoopState(loopDir)
			return nil
		case types.StateABORTED, types.StateBLOCKED, types.StateHUMAN_REQUIRED:
			return fmt.Errorf("machine in terminal state %s at iteration %d", st, loopNum)
		default:
			// Try to resume from non-terminal non-RUNNING states.
			if err := rt.Machine.Start(); err != nil {
				return fmt.Errorf("cannot resume from state %s at iteration %d: %w", st, loopNum, err)
			}
		}

		if err := runOnce(cmd, rt, planPath, evidenceDir, maxTasks, maxConcurrency, useCodex, autoResume, runID, stalePolicy); err != nil {
			return fmt.Errorf("loop iteration %d failed: %w", loopNum, err)
		}

		// Rebuild DAG for next iteration (new tasks may have been created).
		dag, _ := loadOrBuildDAG(rt, planPath)
		if dag != nil {
			completedIDs := completedTaskIDs(dag)
			frontier := dag.ActiveFrontier(completedIDs)
			if len(frontier) == 0 {
				cmd.Println("All tasks complete — loop finished")
				cleanupLoopState(loopDir)
				return nil
			}
		}

		// Save loop state for resume.
		state := &LoopState{
			CurrentIteration: loopNum,
			MaxIterations:    maxLoops,
			CompletedTaskIDs: completedTaskIDs(dag),
			MachineState:     rt.Machine.CurrentState().String(),
		}
		if err := saveLoopState(loopDir, state); err != nil {
			cmd.PrintErrf("Warning: failed to save loop state: %v\n", err)
		}

		// Re-plan: try to build a fresh DAG from spec.
		if i < maxLoops-1 {
			cmd.Println("Re-planning for next iteration...")
		}
	}

	return fmt.Errorf("max loops (%d) reached with tasks remaining", maxLoops)
}

// cleanupLoopState removes the saved loop state file.
func cleanupLoopState(dir string) {
	os.Remove(filepath.Join(dir, "loop.json"))
}

func executeCodexTaskIsolated(task types.Task, projectRoot string) (string, error) {
	binary, err := resolveAutoforgeBinary()
	if err != nil {
		return "", fmt.Errorf("resolve autoforge binary for --codex: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := []string{"mcp", "--stdio"}
	if projectRoot != "" {
		args = []string{"--dir", projectRoot, "mcp", "--stdio"}
	}
	client, err := mcp.StartClient(ctx, binary, args...)
	if err != nil {
		return "", fmt.Errorf("start per-task MCP client: %w", err)
	}
	defer client.Close()
	return executeCodexTask(ctx, client, task, projectRoot)
}

// executeCodexTask verifies the task-scoped MCP lifecycle, runs Codex CLI, and
// returns evidence to the parent-owned run kernel. The parent run loop is the
// sole owner of durable task dispatch/completion events for this path; do not
// call state-mutating MCP task tools here or the event log will double-record
// the same task.
func executeCodexTask(ctx context.Context, mcpClient *mcp.Client, task types.Task, projectRoot string) (string, error) {
	if mcpClient != nil {
		if _, err := mcpClient.CallTool(ctx, "autoforge.status", map[string]any{}); err != nil {
			return "", fmt.Errorf("MCP status failed: %w", err)
		}
	}

	codexArgs := []string{"exec"}
	if projectRoot != "" {
		codexArgs = append(codexArgs, "--cd", projectRoot)
	}
	codexArgs = append(codexArgs, buildCodexTaskPrompt(task))
	codexCmd := exec.CommandContext(ctx, "codex", codexArgs...)
	codexOutput, codexErr := codexCmd.Output()
	if codexErr != nil {
		return "", fmt.Errorf("codex exec failed: %w (output: %s)", codexErr, string(codexOutput))
	}

	evidence := strings.TrimSpace(string(codexOutput))
	if evidence == "" {
		evidence = fmt.Sprintf(`{"status":"codex_executed","task_id":"%s"}`, task.ID)
	}

	return evidence, nil
}

func buildCodexTaskPrompt(task types.Task) string {
	var b strings.Builder
	b.WriteString("Execute this AutoForge task and return concise JSON evidence.\n\n")
	b.WriteString("Task ID: ")
	b.WriteString(task.ID)
	b.WriteString("\nIntent: ")
	b.WriteString(task.Intent)
	if task.SpecRef != "" {
		b.WriteString("\nSpecRef: ")
		b.WriteString(task.SpecRef)
	}
	b.WriteString("\n\nDo not claim release approval from green tests. Include verification evidence or blockers.")
	return b.String()
}

// loadOrBuildDAG loads a DAG from disk or builds one from spec.
func loadOrBuildDAG(rt *Runtime, planPath string) (*types.TaskDAG, error) {
	if rt.PlanEngine != nil {
		if dag, err := rt.PlanEngine.BuildDAG(nil); err == nil && dag != nil && len(dag.Tasks) > 0 {
			return dag, nil
		}
	}
	data, readErr := os.ReadFile(planPath)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			return nil, fmt.Errorf("no valid plan found at %s; run autoforge plan first", planPath)
		}
		return nil, fmt.Errorf("read plan %s: %w", planPath, readErr)
	}
	dag := &types.TaskDAG{}
	if err := json.Unmarshal(data, dag); err != nil {
		return nil, fmt.Errorf("parse plan %s: %w", planPath, err)
	}
	if len(dag.Tasks) == 0 {
		return nil, fmt.Errorf("no valid plan found at %s; plan has no tasks", planPath)
	}
	return dag, nil
}

// completedTaskIDs returns the IDs of all completed tasks in the DAG.
func completedTaskIDs(dag *types.TaskDAG) []string {
	if dag == nil {
		return nil
	}
	var ids []string
	for _, t := range dag.Tasks {
		if t.Status == types.TaskCompleted {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

type runContext struct {
	store *memory.RunStore
	run   *types.RunProjection
}

func prepareRunContext(cmd *cobra.Command, rt *Runtime, requestedRunID string, resume bool, stalePolicy string) (*runContext, error) {
	if rt.EventLog == nil {
		return nil, nil
	}
	runsDir, err := rt.RunsDir()
	if err != nil {
		return nil, err
	}
	store := memory.NewRunStore(runsDir)
	runID := requestedRunID
	if resume && runID == "" {
		if latest, err := store.LatestRunID(); err == nil {
			runID = latest
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("find latest run: %w", err)
		}
	}
	if runID == "" {
		runID = generateRunID()
	}

	entries, err := rt.EventLog.Replay("")
	if err != nil {
		return nil, fmt.Errorf("replay run events: %w", err)
	}
	run, err := store.RebuildFromEvents(runID, entries)
	if err != nil {
		return nil, err
	}
	if run.StartedAt.IsZero() {
		now := time.Now()
		run = &types.RunProjection{
			RunID:     runID,
			Status:    "running",
			StartedAt: now,
			UpdatedAt: now,
			Attempts:  map[string]types.AttemptProjection{},
		}
		if err := appendRunEvent(rt.EventLog, types.EventRunStarted, map[string]any{
			"run_id": runID,
		}); err != nil {
			return nil, fmt.Errorf("log run started: %w", err)
		}
		if err := store.SaveRun(run); err != nil {
			return nil, fmt.Errorf("save run projection: %w", err)
		}
	}

	stale := memory.StaleAttempts(run)
	if len(stale) > 0 {
		payload := map[string]any{
			"run_id":         runID,
			"stale_attempts": stale,
			"policy":         stalePolicy,
		}
		_ = store.SaveRecovery(runID, payload)
		if err := appendRunEvent(rt.EventLog, types.EventRunRecoveryScanned, payload); err != nil {
			return nil, fmt.Errorf("log recovery scan: %w", err)
		}
		if stalePolicy != "retry" {
			for _, attempt := range stale {
				if err := appendRunEvent(rt.EventLog, types.EventTaskAttemptRecoveryBlocked, map[string]any{
					"run_id":        runID,
					"attempt_id":    attempt.AttemptID,
					"task_id":       attempt.TaskID,
					"error_class":   "recovery_blocked",
					"error_message": "stale attempt blocks automatic retry; rerun with --stale-policy=retry to create a new attempt",
				}); err != nil {
					return nil, fmt.Errorf("log recovery blocked: %w", err)
				}
			}
			entries, err = rt.EventLog.Replay("")
			if err != nil {
				return nil, fmt.Errorf("replay after recovery block: %w", err)
			}
			run, err = store.RebuildFromEvents(runID, entries)
			if err != nil {
				return nil, err
			}
			if err := store.SaveRun(run); err != nil {
				return nil, fmt.Errorf("save blocked run projection: %w", err)
			}
			cmd.Printf("Recovery blocked: %d stale attempt(s) in run %s\n", len(stale), runID)
			for _, attempt := range stale {
				cmd.Printf("  stale: task=%s attempt=%s status=%s started=%s\n", attempt.TaskID, attempt.AttemptID, attempt.Status, attempt.StartedAt.Format(time.RFC3339))
			}
			return nil, fmt.Errorf("stale attempts require explicit retry policy")
		}
		for _, attempt := range stale {
			if err := appendRunEvent(rt.EventLog, types.EventTaskAttemptInterrupted, map[string]any{
				"run_id":        runID,
				"attempt_id":    attempt.AttemptID,
				"task_id":       attempt.TaskID,
				"error_class":   "interrupted",
				"error_message": "marked interrupted by --stale-policy=retry",
			}); err != nil {
				return nil, fmt.Errorf("log stale attempt interrupted: %w", err)
			}
			if err := appendRunEvent(rt.EventLog, types.EventTaskAttemptRetried, map[string]any{
				"run_id":              runID,
				"previous_attempt_id": attempt.AttemptID,
				"task_id":             attempt.TaskID,
				"policy":              stalePolicy,
			}); err != nil {
				return nil, fmt.Errorf("log stale attempt retry decision: %w", err)
			}
		}
		entries, err = rt.EventLog.Replay("")
		if err != nil {
			return nil, fmt.Errorf("replay after stale retry: %w", err)
		}
		run, err = store.RebuildFromEvents(runID, entries)
		if err != nil {
			return nil, err
		}
	}

	if err := store.SaveRun(run); err != nil {
		return nil, fmt.Errorf("save run projection: %w", err)
	}
	return &runContext{store: store, run: run}, nil
}

func startTaskAttempt(rt *Runtime, ctx *runContext, mu *sync.Mutex, task types.Task, useCodex bool) (types.AttemptProjection, error) {
	if ctx == nil {
		return types.AttemptProjection{}, nil
	}
	mu.Lock()
	defer mu.Unlock()

	attemptID := memory.NextAttemptID(ctx.run, task.ID)
	mode := "local"
	if useCodex {
		mode = "codex"
	}
	now := time.Now()
	attempt := types.AttemptProjection{
		RunID:     ctx.run.RunID,
		AttemptID: attemptID,
		TaskID:    task.ID,
		Status:    types.AttemptStarted,
		Mode:      mode,
		StartedAt: now,
		UpdatedAt: now,
	}
	if err := appendRunEvent(rt.EventLog, types.EventTaskAttemptStarted, map[string]any{
		"run_id":     attempt.RunID,
		"attempt_id": attempt.AttemptID,
		"task_id":    attempt.TaskID,
		"mode":       attempt.Mode,
	}); err != nil {
		return attempt, err
	}
	ctx.run.Attempts[attempt.AttemptID] = attempt
	ctx.run.Status = "running"
	ctx.run.UpdatedAt = now
	if err := ctx.store.SaveAttempt(attempt); err != nil {
		return attempt, err
	}
	if err := ctx.store.SaveRun(ctx.run); err != nil {
		return attempt, err
	}
	return attempt, nil
}

func finishTaskAttempt(rt *Runtime, ctx *runContext, mu *sync.Mutex, attempt types.AttemptProjection, status types.AttemptStatus, evidencePath, errorClass, errorMessage string) error {
	if ctx == nil || attempt.AttemptID == "" {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	attempt.Status = status
	attempt.UpdatedAt = now
	attempt.FinishedAt = &now
	attempt.EvidencePath = evidencePath
	attempt.ErrorClass = errorClass
	attempt.ErrorMessage = errorMessage

	eventType := types.EventTaskAttemptCompleted
	switch status {
	case types.AttemptFailed:
		eventType = types.EventTaskAttemptFailed
	case types.AttemptTimedOut:
		eventType = types.EventTaskAttemptTimedOut
	case types.AttemptInterrupted:
		eventType = types.EventTaskAttemptInterrupted
	case types.AttemptBlocked:
		eventType = types.EventTaskAttemptRecoveryBlocked
	}
	if err := appendRunEvent(rt.EventLog, eventType, map[string]any{
		"run_id":        attempt.RunID,
		"attempt_id":    attempt.AttemptID,
		"task_id":       attempt.TaskID,
		"mode":          attempt.Mode,
		"evidence_path": evidencePath,
		"error_class":   errorClass,
		"error_message": errorMessage,
	}); err != nil {
		return err
	}
	ctx.run.Attempts[attempt.AttemptID] = attempt
	ctx.run.UpdatedAt = now
	if err := ctx.store.SaveAttempt(attempt); err != nil {
		return err
	}
	return ctx.store.SaveRun(ctx.run)
}

func completeRun(rt *Runtime, ctx *runContext, mu *sync.Mutex) error {
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	ctx.run.Status = "completed"
	ctx.run.CompletedAt = &now
	ctx.run.UpdatedAt = now
	if err := appendRunEvent(rt.EventLog, types.EventRunCompleted, map[string]any{
		"run_id": ctx.run.RunID,
	}); err != nil {
		return err
	}
	return ctx.store.SaveRun(ctx.run)
}

func writeTaskEvidence(evidenceDir string, ctx *runContext, taskID, attemptID string, evidence json.RawMessage, status, errorMessage string) (string, error) {
	payload := map[string]any{
		"task_id":    taskID,
		"attempt_id": attemptID,
		"status":     status,
		"evidence":   evidence,
	}
	if ctx != nil {
		payload["run_id"] = ctx.run.RunID
	}
	if errorMessage != "" {
		payload["error"] = errorMessage
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	data = redactEvidenceJSON(data)

	legacyPath := filepath.Join(evidenceDir, taskID+".json")
	if err := os.WriteFile(legacyPath, data, 0644); err != nil {
		return "", err
	}
	if ctx == nil {
		return legacyPath, nil
	}
	runEvidenceDir := ctx.store.EvidenceDir(ctx.run.RunID)
	if err := os.MkdirAll(runEvidenceDir, 0755); err != nil {
		return "", err
	}
	runPath := filepath.Join(runEvidenceDir, taskID+"-"+attemptID+".json")
	if err := os.WriteFile(runPath, data, 0644); err != nil {
		return "", err
	}
	return runPath, nil
}

func redactEvidenceJSON(data []byte) []byte {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return memory.FilterSecrets(data)
	}
	redacted := redactEvidenceValue(v)
	out, err := json.MarshalIndent(redacted, "", "  ")
	if err != nil {
		return memory.FilterSecrets(data)
	}
	return out
}

func redactEvidenceValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			if evidenceKeyLooksSensitive(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = redactEvidenceValue(child)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, child := range val {
			out[i] = redactEvidenceValue(child)
		}
		return out
	case string:
		return string(memory.FilterSecrets([]byte(val)))
	default:
		return val
	}
}

func evidenceKeyLooksSensitive(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(key, "-", "_"))
	sensitive := []string{"api_key", "apikey", "secret", "token", "password", "passwd", "credential", "authorization", "auth_token", "access_token", "refresh_token", "private_key", "ssh_key", "jwt", "bearer"}
	for _, marker := range sensitive {
		if normalized == marker || strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func applyRunTaskStatuses(dag *types.TaskDAG, run *types.RunProjection) {
	if dag == nil || run == nil {
		return
	}
	completed := map[string]bool{}
	inProgress := map[string]bool{}
	for _, attempt := range run.Attempts {
		switch attempt.Status {
		case types.AttemptCompleted:
			completed[attempt.TaskID] = true
			delete(inProgress, attempt.TaskID)
		case types.AttemptStarted:
			if !completed[attempt.TaskID] {
				inProgress[attempt.TaskID] = true
			}
		}
	}
	for i := range dag.Tasks {
		if completed[dag.Tasks[i].ID] {
			dag.Tasks[i].Status = types.TaskCompleted
		} else if inProgress[dag.Tasks[i].ID] {
			dag.Tasks[i].Status = types.TaskInProgress
		}
	}
}

func appendRunEvent(eventLog core.EventLogger, eventType types.EventType, payload map[string]any) error {
	if eventLog == nil {
		return nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return eventLog.Append(types.EventLogEntry{
		EventID:   generateShortID(),
		EventType: eventType,
		Timestamp: time.Now(),
		Payload:   raw,
	})
}

func generateRunID() string {
	return fmt.Sprintf("run-%s-%s", time.Now().UTC().Format("20060102T150405Z"), generateShortID())
}

// resolveAutoforgeBinary finds the autoforge binary for use as an MCP subprocess.
// Tries os.Executable() first; falls back to PATH lookup if the executable path
// contains "go-build" (indicating `go run`).
func resolveAutoforgeBinary() (string, error) {
	exe, err := os.Executable()
	if err == nil {
		if !strings.Contains(exe, "go-build") {
			return exe, nil
		}
	}
	// Fallback: search PATH.
	path, err := exec.LookPath("autoforge")
	if err == nil {
		return path, nil
	}
	// Last resort: assume ./autoforge in cwd.
	if _, err := os.Stat("./autoforge"); err == nil {
		return "./autoforge", nil
	}
	return "", fmt.Errorf("autoforge binary not found: build with 'go build -o autoforge ./cmd/autoforge/'")
}

// checkCodexAvailable verifies that the 'codex' CLI is installed and returns
// its version string. Returns an error if codex is not found or fails --version.
func checkCodexAvailable() (string, error) {
	codexPath, err := exec.LookPath("codex")
	if err != nil {
		return "", fmt.Errorf("codex CLI not found in PATH: install with 'npm install -g @openai/codex'")
	}
	out, err := exec.Command(codexPath, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("codex --version failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// LoopState persists autonomous loop execution state to .autoforge/loop.json.
type LoopState struct {
	CurrentIteration int      `json:"current_iteration"`
	MaxIterations    int      `json:"max_iterations"`
	CompletedTaskIDs []string `json:"completed_task_ids"`
	MachineState     string   `json:"machine_state"`
}

// saveLoopState writes the loop state to dir/loop.json.
func saveLoopState(dir string, state *LoopState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "loop.json"), data, 0644)
}

// loadLoopState reads loop.json from dir and returns the parsed state.
func loadLoopState(dir string) (*LoopState, error) {
	data, err := os.ReadFile(filepath.Join(dir, "loop.json"))
	if err != nil {
		return nil, err
	}
	var state LoopState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func logDispatch(eventLog core.EventLogger, taskID string) error {
	id := generateShortID()
	payload, _ := json.Marshal(map[string]string{"task_id": taskID})
	return eventLog.Append(types.EventLogEntry{
		EventID:   id,
		EventType: types.EventTaskDispatched,
		Timestamp: time.Now(),
		Payload:   payload,
	})
}

func generateShortID() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}
