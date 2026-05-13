package memory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// RunStore writes rebuildable run/attempt projections under .autoforge/runs.
// The append-only event log remains the source of truth; these files are
// operator views and caches for status/resume.
type RunStore struct {
	runsDir string
}

func NewRunStore(runsDir string) *RunStore {
	return &RunStore{runsDir: runsDir}
}

func (s *RunStore) RunDir(runID string) string {
	return filepath.Join(s.runsDir, runID)
}

func (s *RunStore) AttemptDir(runID string) string {
	return filepath.Join(s.RunDir(runID), "attempts")
}

func (s *RunStore) EvidenceDir(runID string) string {
	return filepath.Join(s.RunDir(runID), "evidence")
}

func (s *RunStore) RecoveryPath(runID string) string {
	return filepath.Join(s.RunDir(runID), "recovery.json")
}

func (s *RunStore) SaveRun(run *types.RunProjection) error {
	if run == nil || run.RunID == "" {
		return fmt.Errorf("run projection missing run_id")
	}
	run.UpdatedAt = time.Now()
	return atomicJSONWrite(filepath.Join(s.RunDir(run.RunID), "run.json"), run)
}

func (s *RunStore) SaveAttempt(attempt types.AttemptProjection) error {
	if attempt.RunID == "" || attempt.AttemptID == "" {
		return fmt.Errorf("attempt projection missing run_id or attempt_id")
	}
	attempt.UpdatedAt = time.Now()
	return atomicJSONWrite(filepath.Join(s.AttemptDir(attempt.RunID), attempt.AttemptID+".json"), attempt)
}

func (s *RunStore) LoadRun(runID string) (*types.RunProjection, error) {
	data, err := os.ReadFile(filepath.Join(s.RunDir(runID), "run.json"))
	if err != nil {
		return nil, err
	}
	var run types.RunProjection
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, err
	}
	if run.Attempts == nil {
		run.Attempts = map[string]types.AttemptProjection{}
	}
	return &run, nil
}

func (s *RunStore) LatestRunID() (string, error) {
	entries, err := os.ReadDir(s.runsDir)
	if err != nil {
		return "", err
	}
	type candidate struct {
		id      string
		updated time.Time
	}
	var candidates []candidate
	for _, e := range entries {
		if e.IsDir() {
			updated := time.Time{}
			if run, err := s.LoadRun(e.Name()); err == nil {
				updated = run.UpdatedAt
			}
			if updated.IsZero() {
				if info, err := os.Stat(s.RunDir(e.Name())); err == nil {
					updated = info.ModTime()
				}
			}
			candidates = append(candidates, candidate{id: e.Name(), updated: updated})
		}
	}
	if len(candidates) == 0 {
		return "", os.ErrNotExist
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].updated.Equal(candidates[j].updated) {
			return candidates[i].id < candidates[j].id
		}
		return candidates[i].updated.Before(candidates[j].updated)
	})
	return candidates[len(candidates)-1].id, nil
}

func (s *RunStore) SaveRecovery(runID string, payload any) error {
	if runID == "" {
		return fmt.Errorf("run_id required")
	}
	return atomicJSONWrite(s.RecoveryPath(runID), payload)
}

func (s *RunStore) RebuildFromEvents(runID string, events []types.EventLogEntry) (*types.RunProjection, error) {
	run := &types.RunProjection{
		RunID:    runID,
		Status:   "unknown",
		Attempts: map[string]types.AttemptProjection{},
	}
	for _, ev := range events {
		var payload map[string]any
		if len(ev.Payload) > 0 {
			_ = json.Unmarshal(ev.Payload, &payload)
		}
		eventRunID, _ := payload["run_id"].(string)
		if eventRunID == "" || eventRunID != runID {
			continue
		}
		ts := ev.Timestamp
		if ts.IsZero() {
			ts = time.Now()
		}
		switch ev.EventType {
		case types.EventRunStarted:
			run.Status = "running"
			run.StartedAt = ts
			run.UpdatedAt = ts
		case types.EventRunCompleted:
			run.Status = "completed"
			run.CompletedAt = &ts
			run.UpdatedAt = ts
		case types.EventTaskAttemptStarted:
			attempt := attemptFromPayload(payload, ts)
			attempt.Status = types.AttemptStarted
			attempt.EventID = ev.EventID
			run.Attempts[attempt.AttemptID] = attempt
			run.Status = "running"
			if run.StartedAt.IsZero() {
				run.StartedAt = ts
			}
			run.UpdatedAt = ts
		case types.EventTaskAttemptCompleted:
			s.updateAttempt(run, payload, types.AttemptCompleted, ts, ev.EventID)
		case types.EventTaskAttemptFailed:
			s.updateAttempt(run, payload, types.AttemptFailed, ts, ev.EventID)
		case types.EventTaskAttemptTimedOut:
			s.updateAttempt(run, payload, types.AttemptTimedOut, ts, ev.EventID)
		case types.EventTaskAttemptInterrupted:
			s.updateAttempt(run, payload, types.AttemptInterrupted, ts, ev.EventID)
		case types.EventTaskAttemptRecoveryBlocked:
			s.updateAttempt(run, payload, types.AttemptBlocked, ts, ev.EventID)
		}
	}
	if run.RunID == "" {
		run.RunID = runID
	}
	return run, nil
}

func (s *RunStore) updateAttempt(run *types.RunProjection, payload map[string]any, status types.AttemptStatus, ts time.Time, eventID string) {
	attemptID, _ := payload["attempt_id"].(string)
	if attemptID == "" {
		return
	}
	attempt := run.Attempts[attemptID]
	if attempt.AttemptID == "" {
		attempt = attemptFromPayload(payload, ts)
	}
	attempt.Status = status
	attempt.UpdatedAt = ts
	attempt.FinishedAt = &ts
	attempt.EventID = eventID
	if p, _ := payload["evidence_path"].(string); p != "" {
		attempt.EvidencePath = p
	}
	if c, _ := payload["error_class"].(string); c != "" {
		attempt.ErrorClass = c
	}
	if m, _ := payload["error_message"].(string); m != "" {
		attempt.ErrorMessage = m
	}
	run.Attempts[attemptID] = attempt
	run.UpdatedAt = ts
}

func attemptFromPayload(payload map[string]any, ts time.Time) types.AttemptProjection {
	runID, _ := payload["run_id"].(string)
	attemptID, _ := payload["attempt_id"].(string)
	taskID, _ := payload["task_id"].(string)
	mode, _ := payload["mode"].(string)
	if mode == "" {
		mode = "local"
	}
	return types.AttemptProjection{
		RunID:     runID,
		AttemptID: attemptID,
		TaskID:    taskID,
		Mode:      mode,
		StartedAt: ts,
		UpdatedAt: ts,
	}
}

func StaleAttempts(run *types.RunProjection) []types.AttemptProjection {
	if run == nil {
		return nil
	}
	var stale []types.AttemptProjection
	for _, attempt := range run.Attempts {
		if !attempt.Status.Terminal() {
			stale = append(stale, attempt)
		}
	}
	sort.Slice(stale, func(i, j int) bool {
		if stale[i].TaskID == stale[j].TaskID {
			return stale[i].AttemptID < stale[j].AttemptID
		}
		return stale[i].TaskID < stale[j].TaskID
	})
	return stale
}

func TerminalTaskIDs(run *types.RunProjection) []string {
	if run == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, attempt := range run.Attempts {
		if attempt.Status == types.AttemptCompleted && attempt.TaskID != "" {
			seen[attempt.TaskID] = true
		}
	}
	var ids []string
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func NextAttemptID(run *types.RunProjection, taskID string) string {
	seq := 1
	prefix := "attempt-" + sanitizeID(taskID) + "-"
	if run != nil {
		for id := range run.Attempts {
			if strings.HasPrefix(id, prefix) {
				seq++
			}
		}
	}
	return fmt.Sprintf("%s%03d", prefix, seq)
}

func atomicJSONWrite(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func sanitizeID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return "task"
	}
	var b strings.Builder
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return b.String()
}
