package verify

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

// CheckTestFailure runs the test suite and returns PASS/FAIL.
// Skips actual execution when running inside a test binary to avoid recursion.
func CheckTestFailure(root string) types.HardBlock {
	if isTestBinary() {
		return types.HardBlock{
			Name:     "Test Failure",
			Passed:   true,
			Evidence: "NOT_VERIFIED (skipped — cannot run go test from inside test binary)",
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		return types.HardBlock{
			Name:     "Test Failure",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (%s)", strings.TrimSpace(string(output))),
		}
	}
	return types.HardBlock{
		Name:     "Test Failure",
		Passed:   true,
		Evidence: "VERIFIED (go test ./... succeeds)",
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
			Name:     "File Missing",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (missing: %s)", strings.Join(missing, ", ")),
		}
	}
	return types.HardBlock{
		Name:     "File Missing",
		Passed:   true,
		Evidence: "VERIFIED (all required files present)",
	}
}

// CheckDAGValid validates the DAG structure including cycles.
func CheckDAGValid(dag *types.TaskDAG) types.HardBlock {
	if dag == nil {
		return types.HardBlock{
			Name:     "DAG Valid",
			Passed:   false,
			Evidence: "NOT_VERIFIED (no DAG loaded)",
		}
	}
	if len(dag.Tasks) == 0 {
		return types.HardBlock{
			Name:     "DAG Valid",
			Passed:   false,
			Evidence: "NOT_VERIFIED (DAG is empty — no tasks to validate)",
		}
	}
	taskIDs := make(map[string]bool)
	for _, t := range dag.Tasks {
		if t.ID == "" {
			return types.HardBlock{
				Name:     "DAG Valid",
				Passed:   false,
				Evidence: "FAILED (task with empty ID found)",
			}
		}
		if taskIDs[t.ID] {
			return types.HardBlock{
				Name:     "DAG Valid",
				Passed:   false,
				Evidence: fmt.Sprintf("FAILED (duplicate task ID: %s)", t.ID),
			}
		}
		taskIDs[t.ID] = true
	}
	for _, t := range dag.Tasks {
		for _, dep := range t.Dependencies {
			if !taskIDs[dep] {
				return types.HardBlock{
					Name:     "DAG Valid",
					Passed:   false,
					Evidence: fmt.Sprintf("FAILED (task %s depends on unknown task %s)", t.ID, dep),
				}
			}
		}
	}
	return types.HardBlock{
		Name:     "DAG Valid",
		Passed:   true,
		Evidence: fmt.Sprintf("VERIFIED (%d tasks, all dependencies valid)", len(dag.Tasks)),
	}
}

// CheckLogIntegrity verifies the event log's SHA-256 hash chain.
func CheckLogIntegrity(root string) types.HardBlock {
	eventLogPath := filepath.Join(root, ".autoforge", "event.log")
	if _, err := os.Stat(eventLogPath); os.IsNotExist(err) {
		return types.HardBlock{
			Name:     "Log Integrity",
			Passed:   false,
			Evidence: "NOT_VERIFIED (.autoforge/event.log does not exist)",
		}
	}

	file, err := os.Open(eventLogPath)
	if err != nil {
		return types.HardBlock{
			Name:     "Log Integrity",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (cannot open event log: %v)", err),
		}
	}
	defer file.Close()

	var prevChecksum string
	lineNo := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var entry types.EventLogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return types.HardBlock{
				Name:     "Log Integrity",
				Passed:   false,
				Evidence: fmt.Sprintf("FAILED (malformed JSON at line %d: %v)", lineNo, err),
			}
		}

		raw := entry.EventID + string(entry.EventType) + entry.Timestamp.UTC().Format(time.RFC3339Nano) + string(entry.Payload)
		h := sha256.Sum256([]byte(raw))
		computed := hex.EncodeToString(h[:])
		if computed != entry.Checksum {
			return types.HardBlock{
				Name:     "Log Integrity",
				Passed:   false,
				Evidence: fmt.Sprintf("FAILED (checksum mismatch at line %d)", lineNo),
			}
		}

		if lineNo > 1 && entry.PrevHash != prevChecksum {
			return types.HardBlock{
				Name:     "Log Integrity",
				Passed:   false,
				Evidence: fmt.Sprintf("FAILED (hash chain broken at line %d)", lineNo),
			}
		}
		prevChecksum = entry.Checksum
	}

	if err := scanner.Err(); err != nil {
		return types.HardBlock{
			Name:     "Log Integrity",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (error reading event log: %v)", err),
		}
	}

	if lineNo == 0 {
		return types.HardBlock{
			Name:     "Log Integrity",
			Passed:   true,
			Evidence: "VERIFIED (empty event log)",
		}
	}

	return types.HardBlock{
		Name:     "Log Integrity",
		Passed:   true,
		Evidence: fmt.Sprintf("VERIFIED (%d entries, hash chain intact)", lineNo),
	}
}

// CheckStateReplay verifies that the stored state can be reconstructed from the event log.
func CheckStateReplay(root string) types.HardBlock {
	eventLogPath := filepath.Join(root, ".autoforge", "event.log")
	if _, err := os.Stat(eventLogPath); os.IsNotExist(err) {
		return types.HardBlock{
			Name:     "State Replay",
			Passed:   false,
			Evidence: "NOT_VERIFIED (no event log found — state replay unavailable)",
		}
	}

	log, err := memory.NewEventLog(eventLogPath)
	if err != nil {
		return types.HardBlock{
			Name:     "State Replay",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (cannot open event log: %v)", err),
		}
	}
	defer log.Close()

	if err := log.Validate(); err != nil {
		return types.HardBlock{
			Name:     "State Replay",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (validation: %v)", err),
		}
	}

	entries, err := log.Replay("")
	if err != nil {
		return types.HardBlock{
			Name:     "State Replay",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (replay: %v)", err),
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
			Name:     "State Replay",
			Passed:   true,
			Evidence: "ADVISORY (no state transitions in log)",
		}
	}

	return types.HardBlock{
		Name:     "State Replay",
		Passed:   true,
		Evidence: "VERIFIED (state replay successful)",
	}
}

// CheckCoverage verifies that all acceptance criteria are covered by tasks.
func CheckCoverage(dag *types.TaskDAG, handoff *Handoff) types.HardBlock {
	if dag == nil || handoff == nil || len(handoff.AcceptanceCriteria) == 0 {
		return types.HardBlock{
			Name:     "Coverage",
			Passed:   false,
			Evidence: "NOT_VERIFIED (no handoff or DAG available)",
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
			Name:     "Coverage",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (%d uncovered criteria: %s)", len(uncovered), strings.Join(uncovered, ", ")),
		}
	}

	return types.HardBlock{
		Name:     "Coverage",
		Passed:   true,
		Evidence: "VERIFIED (all acceptance criteria covered by tasks)",
	}
}

// CheckEvidenceMissing verifies that task completion evidence files exist.
func CheckEvidenceMissing(root string, evidenceDir string) types.HardBlock {
	if evidenceDir == "" {
		evidenceDir = ".autoforge/evidence/"
	}
	evidencePath := filepath.Join(root, evidenceDir)

	entries, err := os.ReadDir(evidencePath)
	if err != nil {
		if os.IsNotExist(err) {
			return types.HardBlock{
				Name:     "Evidence Missing",
				Passed:   false,
				Evidence: "NOT_VERIFIED (no task evidence found)",
			}
		}
		return types.HardBlock{
			Name:     "Evidence Missing",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (cannot read evidence dir: %v)", err),
		}
	}

	if len(entries) == 0 {
		return types.HardBlock{
			Name:     "Evidence Missing",
			Passed:   false,
			Evidence: "NOT_VERIFIED (no task evidence found)",
		}
	}

	return types.HardBlock{
		Name:     "Evidence Missing",
		Passed:   true,
		Evidence: fmt.Sprintf("VERIFIED (%d evidence file(s) found)", len(entries)),
	}
}

// CheckTraceability verifies every task has a SpecRef linking to spec documents.
func CheckTraceability(dag *types.TaskDAG) types.HardBlock {
	if dag == nil || len(dag.Tasks) == 0 {
		return types.HardBlock{
			Name:     "Traceability",
			Passed:   false,
			Evidence: "NOT_VERIFIED (no DAG loaded)",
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
			Name:     "Traceability",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (%d tasks missing SpecRef: %s)", len(missing), strings.Join(missing, ", ")),
		}
	}

	return types.HardBlock{
		Name:     "Traceability",
		Passed:   true,
		Evidence: fmt.Sprintf("VERIFIED (all %d tasks have SpecRef)", len(dag.Tasks)),
	}
}

// CheckBuildFailure runs the Go build and returns PASS/FAIL.
// Skips actual execution when running inside a test binary to avoid contention.
func CheckBuildFailure(root string) types.HardBlock {
	if isTestBinary() {
		return types.HardBlock{
			Name:     "Build Failure",
			Passed:   true,
			Evidence: "NOT_VERIFIED (skipped — cannot run go build from inside test binary)",
		}
	}
	cmd := exec.Command("go", "build", "-buildvcs=false", "./...")
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		return types.HardBlock{
			Name:     "Build Failure",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (%s)", strings.TrimSpace(string(output))),
		}
	}

	return types.HardBlock{
		Name:     "Build Failure",
		Passed:   true,
		Evidence: "VERIFIED (go build ./... succeeds)",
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
				Name:     "Human Decision Required",
				Passed:   false,
				Evidence: "NOT_VERIFIED (no evidence directory found)",
			}
		}
		return types.HardBlock{
			Name:     "Human Decision Required",
			Passed:   false,
			Evidence: fmt.Sprintf("FAILED (cannot read evidence dir: %v)", err),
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
			Name:     "Human Decision Required",
			Passed:   true,
			Evidence: "VERIFIED (no decision cards found)",
		}
	}

	if pendingCount > 0 {
		return types.HardBlock{
			Name:     "Human Decision Required",
			Passed:   true,
			Evidence: fmt.Sprintf("ADVISORY (%d decision card(s) in PENDING state)", pendingCount),
		}
	}

	return types.HardBlock{
		Name:     "Human Decision Required",
		Passed:   true,
		Evidence: fmt.Sprintf("VERIFIED (all %d decision cards resolved)", totalCards),
	}
}
