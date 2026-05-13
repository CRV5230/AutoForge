package cli

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewRunCmd creates the "autoforge run" cobra command.
func NewRunCmd(rt *Runtime) *cobra.Command {
	var maxTasks int
	planPath := filepath.Join(rt.ProjectDir, ".autoforge", "plan.json")
	evidenceDir := filepath.Join(rt.ProjectDir, ".autoforge", "evidence")

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the state machine execution loop",
		Long: `ALPHA NOTICE: This is an alpha-quality release (0.1.0-alpha). Task execution is
simulated with synthetic evidence. Do not run against production repositories.
Full Codex integration is planned for the beta release.

Start the state machine and drive a bounded execution loop that dispatches
tasks from the active frontier until N tasks complete or a phase boundary is reached.

In Alpha, task execution is simulated: each task is immediately completed with
synthetic success evidence. Beta will integrate with real Codex execution.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rt.Machine.Start(); err != nil {
				return fmt.Errorf("start failed: %w", err)
			}

			// Build or load the DAG.
			dag, err := rt.PlanEngine.BuildDAG(nil)
			if err != nil || dag == nil || len(dag.Tasks) == 0 {
				// Fallback: try to load plan from file.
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

			if err := os.MkdirAll(evidenceDir, 0755); err != nil {
				return fmt.Errorf("create evidence dir: %w", err)
			}

			completed := 0
			for {
				if maxTasks > 0 && completed >= maxTasks {
					cmd.Printf("Reached max-tasks limit (%d)\n", maxTasks)
					break
				}
				if rt.Machine.CurrentState() != types.StateRUNNING {
					cmd.Printf("Machine stopped: %s\n", rt.Machine.CurrentState())
					break
				}

				frontier := core.ActiveFrontier(dag)
				if len(frontier) == 0 {
					cmd.Println("No runnable tasks — frontier empty")
					break
				}

				task := frontier[0]
				cmd.Printf("Dispatching task: %s — %s\n", task.ID, task.Intent)

				// Log dispatch event.
				if rt.EventLog != nil {
					logDispatch(rt.EventLog, task.ID)
				}

				// Simulate successful task completion.
				evidence := json.RawMessage(fmt.Sprintf(`{"status":"ok","output":"simulated completion of %s"}`, task.ID))
				result, err := rt.Machine.CompleteTaskAndAdvance(task.ID, evidence, dag)
				if err != nil {
					return fmt.Errorf("task %s failed: %w", task.ID, err)
				}

				// Persist evidence.
				evidenceFile := filepath.Join(evidenceDir, task.ID+".json")
				evData, _ := json.MarshalIndent(map[string]any{
					"task_id":  task.ID,
					"status":   "ok",
					"evidence": string(evidence),
					"result":   result,
				}, "", "  ")
				os.WriteFile(evidenceFile, evData, 0644)

				cmd.Printf("  → %s, next: %s\n", task.ID, string(result.NextAction))
				if result.NextTask != nil {
					cmd.Printf("  → next task: %s\n", result.NextTask.ID)
				}
				if result.FailureClass != nil {
					return fmt.Errorf("task %s FAILURE: %s", task.ID, result.FailureClass)
				}

				completed++
			}

			cmd.Printf("Run complete: %d task(s) executed, machine state: %s\n", completed, rt.Machine.CurrentState())
			return nil
		},
	}

	cmd.Flags().IntVarP(&maxTasks, "max-tasks", "n", 0, "Maximum number of tasks to execute (0 = unlimited)")
	return cmd
}

// buildDemoDAG creates a simple 3-task linear DAG for self-loop demonstration.
func buildDemoDAG() *types.TaskDAG {
	return &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "demo-1", Intent: "Initialize project structure", Status: types.TaskPending, Dependencies: nil},
			{ID: "demo-2", Intent: "Implement core logic", Status: types.TaskPending, Dependencies: []string{"demo-1"}},
			{ID: "demo-3", Intent: "Run verification checks", Status: types.TaskPending, Dependencies: []string{"demo-2"}},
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
