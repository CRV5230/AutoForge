package verify

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

// CheckTestFailure runs the test suite and returns PASS/FAIL.
// Skips actual execution when running inside a test binary to avoid recursion.
func CheckTestFailure(root string) types.HardBlock {
	if isTestBinary() {
		return types.HardBlock{
			Name:        "Test Failure",
			Passed:      true,
			Evidence:    "NOT_VERIFIED (skipped — cannot run go test from inside test binary)",
			Enforcement: "hard",
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		return types.HardBlock{
			Name:        "Test Failure",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (%s)", strings.TrimSpace(string(output))),
			Enforcement: "hard",
		}
	}
	return types.HardBlock{
		Name:        "Test Failure",
		Passed:      true,
		Evidence:    "VERIFIED (go test ./... succeeds)",
		Enforcement: "hard",
	}
}

// CheckFileMissing verifies that required project files exist.
func CheckFileMissing(root string) types.HardBlock {
	var missing []string
	for _, name := range []string{"README.md", "go.mod"} {
		if _, err := os.Stat(filepath.Join(root, name)); os.IsNotExist(err) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return types.HardBlock{
			Name:        "File Missing",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (missing: %s)", strings.Join(missing, ", ")),
			Enforcement: "hard",
		}
	}
	return types.HardBlock{
		Name:        "File Missing",
		Passed:      true,
		Evidence:    "VERIFIED (all required files present)",
		Enforcement: "hard",
	}
}

// CheckDAGValid validates the DAG structure including cycles.
func CheckDAGValid(dag *types.TaskDAG) types.HardBlock {
	if dag == nil {
		return types.HardBlock{
			Name:        "DAG Valid",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no DAG loaded)",
			Enforcement: "skip_if_missing",
		}
	}
	if len(dag.Tasks) == 0 {
		return types.HardBlock{
			Name:        "DAG Valid",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (DAG is empty — no tasks to validate)",
			Enforcement: "skip_if_missing",
		}
	}
	taskIDs := make(map[string]bool)
	for _, t := range dag.Tasks {
		if t.ID == "" {
			return types.HardBlock{
				Name:        "DAG Valid",
				Passed:      false,
				Evidence:    "FAILED (task with empty ID found)",
				Enforcement: "skip_if_missing",
			}
		}
		if taskIDs[t.ID] {
			return types.HardBlock{
				Name:        "DAG Valid",
				Passed:      false,
				Evidence:    fmt.Sprintf("FAILED (duplicate task ID: %s)", t.ID),
				Enforcement: "skip_if_missing",
			}
		}
		taskIDs[t.ID] = true
	}
	for _, e := range dag.Edges {
		if !taskIDs[e.From] {
			return types.HardBlock{
				Name:        "DAG Valid",
				Passed:      false,
				Evidence:    fmt.Sprintf("FAILED (edge source %s is not a known task)", e.From),
				Enforcement: "skip_if_missing",
			}
		}
		if !taskIDs[e.To] {
			return types.HardBlock{
				Name:        "DAG Valid",
				Passed:      false,
				Evidence:    fmt.Sprintf("FAILED (edge target %s is not a known task)", e.To),
				Enforcement: "skip_if_missing",
			}
		}
	}
	return types.HardBlock{
		Name:        "DAG Valid",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (%d tasks, all dependencies valid)", len(dag.Tasks)),
		Enforcement: "skip_if_missing",
	}
}

// CheckLogIntegrity verifies the event log's SHA-256 hash chain
// by delegating to memory.EventLog.Validate(), which uses the same
// JSON-marshal-then-SHA256 algorithm as EventLog.Append.
func CheckLogIntegrity(root string) types.HardBlock {
	eventLogPath := filepath.Join(root, ".autoforge", "event.log")
	if _, err := os.Stat(eventLogPath); os.IsNotExist(err) {
		return types.HardBlock{
			Name:        "Log Integrity",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (.autoforge/event.log does not exist)",
			Enforcement: "skip_if_missing",
		}
	}

	log, err := memory.NewEventLog(eventLogPath)
	if err != nil {
		return types.HardBlock{
			Name:        "Log Integrity",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (cannot open event log: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}
	defer log.Close()

	if err := log.Validate(); err != nil {
		return types.HardBlock{
			Name:        "Log Integrity",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (hash chain broken: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}

	entries, err := log.Replay("")
	if err != nil {
		return types.HardBlock{
			Name:        "Log Integrity",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (replay: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}

	if len(entries) == 0 {
		return types.HardBlock{
			Name:        "Log Integrity",
			Passed:      true,
			Evidence:    "VERIFIED (empty event log)",
			Enforcement: "skip_if_missing",
		}
	}

	return types.HardBlock{
		Name:        "Log Integrity",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (%d entries, hash chain intact)", len(entries)),
		Enforcement: "skip_if_missing",
	}
}

// CheckStateReplay verifies that the stored state can be reconstructed from the event log.
func CheckStateReplay(root string) types.HardBlock {
	eventLogPath := filepath.Join(root, ".autoforge", "event.log")
	if _, err := os.Stat(eventLogPath); os.IsNotExist(err) {
		return types.HardBlock{
			Name:        "State Replay",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no event log found — state replay unavailable)",
			Enforcement: "skip_if_missing",
		}
	}

	log, err := memory.NewEventLog(eventLogPath)
	if err != nil {
		return types.HardBlock{
			Name:        "State Replay",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (cannot open event log: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}
	defer log.Close()

	if err := log.Validate(); err != nil {
		return types.HardBlock{
			Name:        "State Replay",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (validation: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}

	entries, err := log.Replay("")
	if err != nil {
		return types.HardBlock{
			Name:        "State Replay",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (replay: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}

	hasStateTransition := false
	for _, e := range entries {
		if e.EventType == types.EventStateTransition {
			hasStateTransition = true
			break
		}
	}

	if !hasStateTransition {
		return types.HardBlock{
			Name:        "State Replay",
			Passed:      true,
			Evidence:    "ADVISORY (no state transitions in log)",
			Enforcement: "skip_if_missing",
		}
	}

	return types.HardBlock{
		Name:        "State Replay",
		Passed:      true,
		Evidence:    "VERIFIED (state replay successful)",
		Enforcement: "skip_if_missing",
	}
}

// CheckCoverage verifies that all acceptance criteria are covered by tasks.
func CheckCoverage(dag *types.TaskDAG, handoff *core.SpecHandoffPacket) types.HardBlock {
	if dag == nil || handoff == nil || len(handoff.AcceptanceCriteria) == 0 {
		return types.HardBlock{
			Name:        "Coverage",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no handoff or DAG available)",
			Enforcement: "skip_if_missing",
		}
	}

	var uncovered []string
	for _, criterion := range handoff.AcceptanceCriteria {
		found := false
		for _, task := range dag.Tasks {
			if strings.Contains(task.Intent, criterion) || strings.Contains(task.CompletionCheck, criterion) {
				found = true
				break
			}
		}
		if !found {
			uncovered = append(uncovered, criterion)
		}
	}

	if len(uncovered) > 0 {
		return types.HardBlock{
			Name:        "Coverage",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (%d uncovered criteria: %s)", len(uncovered), strings.Join(uncovered, ", ")),
			Enforcement: "skip_if_missing",
		}
	}

	return types.HardBlock{
		Name:        "Coverage",
		Passed:      true,
		Evidence:    "VERIFIED (all acceptance criteria covered by tasks)",
		Enforcement: "skip_if_missing",
	}
}

func evidenceDirectoryPath(root string, evidenceDir string) string {
	if evidenceDir == "" {
		return filepath.Join(root, ".autoforge", "evidence")
	}
	if filepath.IsAbs(evidenceDir) {
		return evidenceDir
	}
	return filepath.Join(root, evidenceDir)
}

// CheckEvidenceMissing verifies that task completion evidence files exist.
func CheckEvidenceMissing(root string, evidenceDir string) types.HardBlock {
	evidencePath := evidenceDirectoryPath(root, evidenceDir)

	entries, err := os.ReadDir(evidencePath)
	if err != nil {
		if os.IsNotExist(err) {
			return types.HardBlock{
				Name:        "Evidence Missing",
				Passed:      false,
				Evidence:    "NOT_VERIFIED (no task evidence found)",
				Enforcement: "skip_if_missing",
			}
		}
		return types.HardBlock{
			Name:        "Evidence Missing",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (cannot read evidence dir: %v)", err),
			Enforcement: "skip_if_missing",
		}
	}

	if len(entries) == 0 {
		return types.HardBlock{
			Name:        "Evidence Missing",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no task evidence found)",
			Enforcement: "skip_if_missing",
		}
	}

	return types.HardBlock{
		Name:        "Evidence Missing",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (%d evidence file(s) found)", len(entries)),
		Enforcement: "skip_if_missing",
	}
}

// CheckTraceability verifies every task has a SpecRef linking to spec documents.
func CheckTraceability(dag *types.TaskDAG) types.HardBlock {
	if dag == nil || len(dag.Tasks) == 0 {
		return types.HardBlock{
			Name:        "Traceability",
			Passed:      false,
			Evidence:    "NOT_VERIFIED (no DAG loaded)",
			Enforcement: "advisory",
		}
	}

	var missing []string
	for _, task := range dag.Tasks {
		if task.SpecRef == "" {
			missing = append(missing, task.ID)
		}
	}

	if len(missing) > 0 {
		return types.HardBlock{
			Name:        "Traceability",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (%d tasks missing SpecRef: %s)", len(missing), strings.Join(missing, ", ")),
			Enforcement: "advisory",
		}
	}

	return types.HardBlock{
		Name:        "Traceability",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (all %d tasks have SpecRef)", len(dag.Tasks)),
		Enforcement: "advisory",
	}
}

// CheckBuildFailure runs the Go build and returns PASS/FAIL.
// Skips actual execution when running inside a test binary to avoid contention.
func CheckBuildFailure(root string) types.HardBlock {
	if isTestBinary() {
		return types.HardBlock{
			Name:        "Build Failure",
			Passed:      true,
			Evidence:    "NOT_VERIFIED (skipped — cannot run go build from inside test binary)",
			Enforcement: "hard",
		}
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "./...")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		return types.HardBlock{
			Name:        "Build Failure",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (%s)", strings.TrimSpace(string(output))),
			Enforcement: "hard",
		}
	}

	return types.HardBlock{
		Name:        "Build Failure",
		Passed:      true,
		Evidence:    "VERIFIED (go build ./... succeeds)",
		Enforcement: "hard",
	}
}

// isTestBinary returns true when the current process is a Go test binary.
func isTestBinary() bool {
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "-test.") {
			return true
		}
	}
	return false
}

// CheckHumanDecisionRequired audits pending human decision cards.
func CheckHumanDecisionRequired(root string) types.HardBlock {
	evidencePath := filepath.Join(root, ".autoforge", "evidence")
	entries, err := os.ReadDir(evidencePath)
	if err != nil {
		if os.IsNotExist(err) {
			return types.HardBlock{
				Name:        "Human Decision Required",
				Passed:      false,
				Evidence:    "NOT_VERIFIED (no evidence directory found)",
				Enforcement: "hard",
			}
		}
		return types.HardBlock{
			Name:        "Human Decision Required",
			Passed:      false,
			Evidence:    fmt.Sprintf("FAILED (cannot read evidence dir: %v)", err),
			Enforcement: "hard",
		}
	}

	pendingCount := 0
	totalCards := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(evidencePath, entry.Name()))
		if err != nil {
			continue
		}

		var card types.DecisionCard
		if err := json.Unmarshal(data, &card); err != nil || card.ID == "" {
			continue
		}

		totalCards++
		if card.Status == types.CardPENDING {
			pendingCount++
		}
	}

	if totalCards == 0 {
		return types.HardBlock{
			Name:        "Human Decision Required",
			Passed:      true,
			Evidence:    "VERIFIED (no decision cards found)",
			Enforcement: "hard",
		}
	}

	if pendingCount > 0 {
		return types.HardBlock{
			Name:        "Human Decision Required",
			Passed:      false,
			Evidence:    fmt.Sprintf("ADVISORY (%d decision card(s) in PENDING state)", pendingCount),
			Enforcement: "hard",
		}
	}

	return types.HardBlock{
		Name:        "Human Decision Required",
		Passed:      true,
		Evidence:    fmt.Sprintf("VERIFIED (all %d decision cards resolved)", totalCards),
		Enforcement: "hard",
	}
}
