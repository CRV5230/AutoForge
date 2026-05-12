package memory

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// stateSnapshot is the on-disk state projection saved alongside the event log.
type stateSnapshot struct {
	State        types.State `json:"state"`
	LastEventID  string      `json:"last_event_id"`
	LastChecksum string      `json:"last_checksum"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// stateFromName maps the state name strings produced by State.String() back
// to their State enum values for event-log reconstruction.
var stateFromName = map[string]types.State{
	"IDLE":                   types.StateIDLE,
	"RUNNING":                types.StateRUNNING,
	"FAILED_CLASSIFIED":      types.StateFAILED_CLASSIFIED,
	"RETRYING":               types.StateRETRYING,
	"FIX_TASK_CREATED":       types.StateFIX_TASK_CREATED,
	"REPLAN_REQUIRED":        types.StateREPLAN_REQUIRED,
	"SPEC_REVISION_REQUIRED": types.StateSPEC_REVISION_REQUIRED,
	"HUMAN_REQUIRED":         types.StateHUMAN_REQUIRED,
	"BLOCKED":                types.StateBLOCKED,
	"RECOVERED":              types.StateRECOVERED,
	"ABORTED":                types.StateABORTED,
}

// StateProjection provides save/load of the current State with integrity
// verification against the event log hash chain, and fallback reconstruction
// by replaying the log from scratch.
type StateProjection struct {
	statePath string
	logPath   string
}

// NewStateProjection creates a StateProjection bound to the given paths.
func NewStateProjection(statePath, logPath string) *StateProjection {
	return &StateProjection{statePath: statePath, logPath: logPath}
}

// Save persists the current state together with the last event-log checksum
// so the snapshot can be validated on subsequent loads.
func (sp *StateProjection) Save(state types.State) error {
	ev, err := lastEntryChecksum(sp.logPath)
	if err != nil {
		return fmt.Errorf("read event log for save: %w", err)
	}

	snap := stateSnapshot{
		State:        state,
		LastEventID:  extractLastEventID(sp.logPath),
		LastChecksum: ev,
		UpdatedAt:    time.Now(),
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}

	if err := os.WriteFile(sp.statePath, data, 0644); err != nil {
		return fmt.Errorf("write state file: %w", err)
	}
	return nil
}

// Load reads the state projection file, validates it against the event log,
// and returns the current State. If the file is missing, empty, or fails
// validation the event log is replayed to reconstruct the state.
func (sp *StateProjection) Load() (types.State, error) {
	// Attempt to load and validate the snapshot.
	data, err := os.ReadFile(sp.statePath)
	if err == nil && len(data) > 0 {
		var snap stateSnapshot
		if err := json.Unmarshal(data, &snap); err == nil {
			valid, valErr := sp.validateSnapshot(snap)
			if valid {
				return snap.State, nil
			}
			return sp.reconstructState(valErr)
		}
	}

	// File missing, empty, or unreadable — reconstruct.
	return sp.reconstructState(nil)
}

// validateSnapshot checks that the snapshot's LastChecksum matches the last
// entry in the event log and that the log's hash chain is intact.
func (sp *StateProjection) validateSnapshot(snap stateSnapshot) (bool, error) {
	log, err := NewEventLog(sp.logPath)
	if err != nil {
		return false, fmt.Errorf("open event log: %w", err)
	}
	defer log.Close()

	if err := log.Validate(); err != nil {
		return false, fmt.Errorf("event log invalid: %w", err)
	}

	lastHash, err := lastEntryChecksum(sp.logPath)
	if err != nil {
		return false, fmt.Errorf("read last checksum: %w", err)
	}

	if snap.LastChecksum != lastHash {
		return false, fmt.Errorf("state file checksum %q != event log checksum %q",
			snap.LastChecksum, lastHash)
	}
	return true, nil
}

// reconstructState replays the full event log to rebuild the current state.
// It applies EventStateTransition entries to advance the state machine and
// returns StateIDLE if no transitions are found or if the log is empty.
func (sp *StateProjection) reconstructState(cause error) (types.State, error) {
	log, err := NewEventLog(sp.logPath)
	if err != nil {
		return types.StateIDLE, fmt.Errorf("open log for reconstruction: %w", err)
	}
	defer log.Close()

	entries, err := log.Replay("")
	if err != nil {
		return types.StateIDLE, fmt.Errorf("replay for reconstruction: %w", err)
	}

	state := types.StateIDLE
	for _, e := range entries {
		if e.EventType == types.EventStateTransition {
			s := extractTargetState(e.Payload)
			if s != nil {
				state = *s
			}
		}
	}

	if cause != nil {
		return state, fmt.Errorf("loaded from replay (snapshot invalid: %v)", cause)
	}
	return state, nil
}

// extractTargetState parses an EventStateTransition payload's "to" field and
// returns the corresponding State value, or nil if it cannot be parsed.
func extractTargetState(payload json.RawMessage) *types.State {
	var v struct {
		To string `json:"to"`
	}
	if err := json.Unmarshal(payload, &v); err != nil {
		return nil
	}
	s, ok := stateFromName[v.To]
	if !ok {
		return nil
	}
	return &s
}

// extractLastEventID reads the final entry's EventID from the log file.
func extractLastEventID(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	var lastID string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var v struct {
			EventID string `json:"event_id"`
		}
		if err := json.Unmarshal(line, &v); err == nil && v.EventID != "" {
			lastID = v.EventID
		}
	}
	return lastID
}
