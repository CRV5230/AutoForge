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
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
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

With --resume, the loop loads .autoforge/loop.json bookkeeping before
starting a new bounded pass. It is not crash recovery and does not restore
in-flight task execution.`,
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
			if err := rt.Machine.Start(); err != nil {
				return fmt.Errorf("start failed: %w", err)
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
				return runLoop(cmd, rt, planPath, evidenceDir, maxTasks, useCodex, maxLoops, autoResume)
			}
			return runOnce(cmd, rt, planPath, evidenceDir, maxTasks, useCodex)
		},
	}

	cmd.Flags().IntVarP(&maxTasks, "max-tasks", "n", 0, "Maximum number of tasks to execute (0 = unlimited)")
	cmd.Flags().BoolVar(&useCodex, "codex", false, "Use real Codex CLI execution via MCP subprocess client")
	cmd.Flags().BoolVar(&useLoop, "loop", false, "Enable continuous autonomous execution loop")
	cmd.Flags().IntVar(&maxLoops, "max-loops", 10, "Maximum loop iterations (default 10)")
	cmd.Flags().BoolVar(&autoResume, "resume", false, "Load saved loop bookkeeping before starting (not crash recovery)")
	return cmd
}

// runOnce executes a single pass of the task execution loop.
// Uses two-phase dispatch: Phase 1 runs evidence generation in parallel goroutines,
// Phase 2 processes completion results serially in the main goroutine.
func runOnce(cmd *cobra.Command, rt *Runtime, planPath, evidenceDir string, maxTasks int, useCodex bool) error {
	dag, err := loadOrBuildDAG(rt, planPath)
	if err != nil {
		return err
	}

	var mcpClient *mcp.Client
	if useCodex {
		binary, err := resolveAutoforgeBinary()
		if err != nil {
			return fmt.Errorf("resolve autoforge binary for --codex: %w", err)
		}
		ctx := context.Background()
		mcpClient, err = mcp.StartClient(ctx, binary, "mcp", "--stdio")
		if err != nil {
			return fmt.Errorf("start MCP client: %w", err)
		}
		defer mcpClient.Close()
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

	// Phase 1: parallel evidence generation.
	type taskEvidence struct {
		task     types.Task
		evidence string // JSON string
		err      error
	}
	results := make(chan taskEvidence, len(frontier))

	for _, task := range frontier {
		cmd.Printf("Dispatching task: %s — %s\n", task.ID, task.Intent)
		if rt.EventLog != nil {
			logDispatch(rt.EventLog, task.ID)
		}
		go func(t types.Task) {
			ev, err := evidenceGenerator(useCodex, mcpClient, t)
			results <- taskEvidence{t, ev, err}
		}(task)
	}

	// Drain every evidence result before completing any task. Evidence generation
	// remains parallel, but task completion is deterministic: process the original
	// frontier snapshot order rather than goroutine completion order.
	resultsByID := make(map[string]taskEvidence, len(frontier))
	for i := 0; i < len(frontier); i++ {
		r := <-results
		resultsByID[r.task.ID] = r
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
			return fmt.Errorf("task %s evidence generation failed: %w", r.task.ID, r.err)
		}

		evidence := json.RawMessage(r.evidence)
		result, err := rt.Machine.CompleteTaskAndAdvance(r.task.ID, evidence, dag)
		if err != nil {
			return fmt.Errorf("task %s failed: %w", r.task.ID, err)
		}
		cmd.Printf("  → %s, next: %s\n", r.task.ID, string(result.NextAction))
		if result.FailureClass != nil {
			return fmt.Errorf("task %s FAILURE: %s", r.task.ID, result.FailureClass)
		}

		evidenceFile := filepath.Join(evidenceDir, r.task.ID+".json")
		evData, err := json.MarshalIndent(map[string]any{
			"task_id":  r.task.ID,
			"status":   "ok",
			"evidence": evidence,
		}, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal evidence file for task %s: %w", r.task.ID, err)
		}
		if err := os.WriteFile(evidenceFile, evData, 0644); err != nil {
			return fmt.Errorf("write evidence file for task %s: %w", r.task.ID, err)
		}

		completed++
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
func generateEvidence(useCodex bool, mcpClient *mcp.Client, task types.Task) (string, error) {
	if useCodex {
		return executeCodexTask(mcpClient, task)
	}
	return fmt.Sprintf(`{"status":"ok","output":"simulated completion of %s"}`, task.ID), nil
}

// runLoop drives the continuous autonomous execution loop.
func runLoop(cmd *cobra.Command, rt *Runtime, planPath, evidenceDir string, maxTasks int, useCodex bool, maxLoops int, autoResume bool) error {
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

		if err := runOnce(cmd, rt, planPath, evidenceDir, maxTasks, useCodex); err != nil {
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

// executeCodexTask dispatches a task via MCP, runs Codex CLI, and completes via MCP.
func executeCodexTask(mcpClient *mcp.Client, task types.Task) (string, error) {
	_, err := mcpClient.CallTool(context.Background(), "autoforge.task.dispatch", map[string]any{
		"task_id": task.ID,
	})
	if err != nil {
		return "", fmt.Errorf("MCP dispatch failed: %w", err)
	}

	codexOutput, codexErr := exec.Command("codex", "exec", "--task", task.Intent).Output()
	if codexErr != nil {
		return "", fmt.Errorf("codex exec failed: %w (output: %s)", codexErr, string(codexOutput))
	}

	evidence := strings.TrimSpace(string(codexOutput))
	if evidence == "" {
		evidence = fmt.Sprintf(`{"status":"codex_executed","task_id":"%s"}`, task.ID)
	}

	_, err = mcpClient.CallTool(context.Background(), "autoforge.task.complete", map[string]any{
		"task_id":  task.ID,
		"evidence": evidence,
	})
	if err != nil {
		return "", fmt.Errorf("MCP complete failed: %w", err)
	}

	return evidence, nil
}

// loadOrBuildDAG loads a DAG from disk or builds one from spec.
func loadOrBuildDAG(rt *Runtime, planPath string) (*types.TaskDAG, error) {
	dag, err := rt.PlanEngine.BuildDAG(nil)
	if err != nil || dag == nil || len(dag.Tasks) == 0 {
		data, readErr := os.ReadFile(planPath)
		if readErr == nil {
			dag = &types.TaskDAG{}
			if json.Unmarshal(data, dag) != nil {
				dag = buildDemoDAG()
			}
		} else {
			dag = buildDemoDAG()
		}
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

// buildDemoDAG creates a simple 3-task linear DAG for self-loop demonstration.
func buildDemoDAG() *types.TaskDAG {
	return &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "demo-1", Intent: "Initialize project structure", Status: types.TaskPending},
			{ID: "demo-2", Intent: "Implement core logic", Status: types.TaskPending},
			{ID: "demo-3", Intent: "Run verification checks", Status: types.TaskPending},
		},
		Edges: []types.Edge{
			{From: "demo-1", To: "demo-2", Type: "blocks"},
			{From: "demo-2", To: "demo-3", Type: "blocks"},
		},
	}
}

func logDispatch(eventLog core.EventLogger, taskID string) {
	id := generateShortID()
	payload, _ := json.Marshal(map[string]string{"task_id": taskID})
	eventLog.Append(types.EventLogEntry{
		EventID:   id,
		EventType: types.EventTaskDispatched,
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
