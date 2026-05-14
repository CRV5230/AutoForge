package core

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// Machine is the AutoForge V2 state machine.
type Machine struct {
	state           types.State
	mu              sync.Mutex
	eventLog        EventLogger
	transitionCount int
	planEngine      PlanEngine
}

// NewMachine creates a new Machine starting at the IDLE state.
func NewMachine(eventLog EventLogger) *Machine {
	return &Machine{
		state:    types.StateIDLE,
		eventLog: eventLog,
	}
}

// Start transitions from IDLE to RUNNING via the "start" trigger.
func (m *Machine) Start() error {
	return m.Transition(types.StateRUNNING, "start")
}

// Stop transitions from RUNNING to RECOVERED via the "all_done" trigger.
func (m *Machine) Stop() error {
	return m.Transition(types.StateRECOVERED, "all_done")
}

// CurrentState returns the current state of the machine.
func (m *Machine) CurrentState() types.State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// Transition attempts to transition to the given state with the given trigger.
// Returns an error if the transition is not valid from the current state.
func (m *Machine) Transition(to types.State, trigger string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	from := m.state
	if !IsValidTransition(from, to, trigger) {
		return fmt.Errorf("invalid transition from %s to %s with trigger %q", from, to, trigger)
	}

	m.state = to
	m.transitionCount++

	if m.eventLog != nil {
		if err := m.logTransition(from, to, trigger); err != nil {
			return err
		}
	}

	return nil
}

// logTransition creates and appends a state transition event log entry.
func (m *Machine) logTransition(from, to types.State, trigger string) error {
	if m.eventLog == nil {
		return nil
	}
	id, err := generateEventID()
	if err != nil {
		return fmt.Errorf("generate event id: %w", err)
	}

	payload := map[string]string{
		"from":    from.String(),
		"to":      to.String(),
		"trigger": trigger,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	entry := types.EventLogEntry{
		EventID:   id,
		EventType: types.EventStateTransition,
		Timestamp: time.Now(),
		Payload:   raw,
	}

	return m.eventLog.Append(entry)
}

// generateEventID returns a hex-encoded random 64-bit event identifier.
func generateEventID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CanTransition checks whether a transition to the given state with the given trigger
// is valid from the current state.
func (m *Machine) CanTransition(to types.State, trigger string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return IsValidTransition(m.state, to, trigger)
}

// Replay reconstructs the machine state by applying events in order.
// Replay is deterministic: no goroutines, no Codex, no verification, no new events,
// no wall-clock time dependencies, no external files beyond the event payloads.
func (m *Machine) Replay(events []types.EventLogEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, ev := range events {
		if err := m.apply(ev); err != nil {
			return fmt.Errorf("replay: event %d (%s): %w", i, ev.EventID, err)
		}
	}
	return nil
}

// apply dispatches a single event to its typed handler.
func (m *Machine) apply(ev types.EventLogEntry) error {
	switch ev.EventType {
	case types.EventStateTransition:
		return m.applyStateTransition(ev)
	case types.EventTaskDispatched, types.EventTaskDispatchRequested:
		return nil // acknowledged, no state change
	case types.EventTaskCompleted:
		return nil // acknowledged
	case types.EventTaskFailed:
		return nil // acknowledged
	case types.EventRunStarted, types.EventRunCompleted, types.EventRunRecoveryScanned:
		return nil // acknowledged
	case types.EventTaskAttemptStarted, types.EventTaskAttemptCompleted, types.EventTaskAttemptFailed,
		types.EventTaskAttemptTimedOut, types.EventTaskAttemptInterrupted,
		types.EventTaskAttemptRecoveryBlocked, types.EventTaskAttemptRetried:
		return nil // acknowledged
	case types.EventFailureClassified:
		return nil // acknowledged
	case types.EventRecoveryAction:
		return m.applyRecoveryAction(ev)
	case types.EventDecisionRequested, types.EventDecisionCardCreated:
		return nil // acknowledged
	case types.EventDecisionResponded, types.EventHumanDecision:
		return m.applyDecisionResponded(ev)
	case types.EventGateResult:
		return nil // acknowledged
	case types.EventReleaseEvidenceRecorded, types.EventReleaseDecisionRecorded:
		return nil // acknowledged
	case types.EventSpecChanged, types.EventPlanChanged:
		return nil // acknowledged
	case types.EventMemoryCheck, types.EventDriftDetected:
		return nil // acknowledged
	case types.EventCheckpoint:
		return nil // acknowledged
	case types.EventAllDone:
		return m.applyAllDone(ev)
	default:
		return fmt.Errorf("unknown event type: %s", ev.EventType)
	}
}

func (m *Machine) applyStateTransition(ev types.EventLogEntry) error {
	var payload struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal state transition: %w", err)
	}
	for s := types.State(0); s <= types.StateABORTED; s++ {
		if s.String() == payload.To {
			m.state = s
			m.transitionCount++
			return nil
		}
	}
	return fmt.Errorf("unknown target state: %s", payload.To)
}

func (m *Machine) applyRecoveryAction(ev types.EventLogEntry) error {
	var payload struct {
		ToState string `json:"to_state"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal recovery action: %w", err)
	}
	for s := types.State(0); s <= types.StateABORTED; s++ {
		if s.String() == payload.ToState {
			m.state = s
			m.transitionCount++
			return nil
		}
	}
	return fmt.Errorf("unknown recovery target state: %s", payload.ToState)
}

func (m *Machine) applyDecisionResponded(ev types.EventLogEntry) error {
	var payload struct {
		Outcome string `json:"outcome"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshal decision response: %w", err)
	}
	switch payload.Outcome {
	case "approved", "approve":
		m.state = types.StateRUNNING
	case "blocked", "block":
		m.state = types.StateBLOCKED
	case "revised", "revise":
		m.state = types.StateRUNNING
	default:
		return fmt.Errorf("unknown decision outcome: %s", payload.Outcome)
	}
	m.transitionCount++
	return nil
}

func (m *Machine) applyAllDone(ev types.EventLogEntry) error {
	m.state = types.StateRECOVERED
	m.transitionCount++
	return nil
}

// CompleteTaskAndAdvance atomically completes a task, classifies any failure,
// and returns the next action. Synchronous: no goroutines, no Codex calls.
func (m *Machine) CompleteTaskAndAdvance(taskID string, evidence json.RawMessage, dag *types.TaskDAG) (*types.AdvanceResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state != types.StateRUNNING {
		return nil, fmt.Errorf("cannot complete task in state %s", m.state)
	}

	result := &types.AdvanceResult{NewState: m.state}

	// Determine success/failure from evidence content.
	var evPayload map[string]any
	if err := json.Unmarshal(evidence, &evPayload); err == nil {
		if status, ok := evPayload["status"].(string); ok && status == "failed" {
			return m.handleTaskFailure(taskID, evidence, result)
		}
	}

	// Success path.
	if err := m.logTaskEvent(types.EventTaskCompleted, taskID, evidence); err != nil {
		return nil, fmt.Errorf("log task completed: %w", err)
	}

	// Mark the task completed in the DAG so frontier recomputation works.
	if dag != nil {
		for i := range dag.Tasks {
			if dag.Tasks[i].ID == taskID {
				dag.Tasks[i].Status = types.TaskCompleted
				break
			}
		}
	}

	// If we have a DAG, recompute the active frontier.
	if dag != nil {
		completedIDs := completedTaskIDs(dag)
		frontier := dag.ActiveFrontier(completedIDs)
		if len(frontier) > 0 {
			next := frontier[0]
			result.NextAction = types.ActionDISPATCH_TASK
			result.NextTask = &next
			result.NewState = types.StateRUNNING
			if err := m.logTaskEvent(types.EventTaskDispatchRequested, next.ID, nil); err != nil {
				return nil, fmt.Errorf("log task dispatch: %w", err)
			}
			return result, nil
		}
	}

	// No tasks left — check if all done.
	result.NextAction = types.ActionRUN_VERIFICATION
	result.NewState = types.StateRUNNING
	return result, nil
}

func (m *Machine) handleTaskFailure(taskID string, evidence json.RawMessage, result *types.AdvanceResult) (*types.AdvanceResult, error) {
	if err := m.logTaskEvent(types.EventTaskFailed, taskID, evidence); err != nil {
		return nil, fmt.Errorf("log task failed: %w", err)
	}

	errMsg := ""
	var evPayload map[string]any
	if err := json.Unmarshal(evidence, &evPayload); err == nil {
		if msg, ok := evPayload["error"].(string); ok {
			errMsg = msg
		}
	}

	redactedEvidence := redactSecrets(string(evidence))
	redactedErrMsg := redactSecrets(errMsg)
	fi := ClassifyFailure(fmt.Errorf("%s", redactedErrMsg), redactedEvidence, taskID)
	rs := RecoveryStrategyFor(fi.Class)

	if err := m.logFailureClassified(fi, rs); err != nil {
		return nil, fmt.Errorf("log failure classified: %w", err)
	}

	result.FailureClass = &fi.Class
	result.RecoveryStrategy = &rs

	// Map FailureClass to transition trigger (from states.go:23-31)
	triggerMap := map[types.FailureClass]string{
		types.FailureTransient:            "class_1_2",
		types.FailureDeterministic:        "class_2",
		types.FailureTaskDefinition:       "class_3",
		types.FailurePlanStructural:       "class_4_5",
		types.FailureSpecContradiction:    "class_6",
		types.FailureVerificationGap:      "class_2",
		types.FailureMemoryCorruption:     "class_7_8",
		types.FailureHighRiskIrreversible: "class_7_8",
	}

	trigger, ok := triggerMap[fi.Class]
	if !ok {
		trigger = "class_1_2"
	}

	var targetState types.State
	switch fi.Class {
	case types.FailureTransient:
		targetState = types.StateRETRYING
		result.NextAction = types.ActionRETRY_TASK
	case types.FailureDeterministic:
		targetState = types.StateFIX_TASK_CREATED
		result.NextAction = types.ActionCREATE_FIX_TASK
	case types.FailureTaskDefinition:
		targetState = types.StateBLOCKED
		result.NextAction = types.ActionBLOCKED
	case types.FailurePlanStructural:
		targetState = types.StateREPLAN_REQUIRED
		result.NextAction = types.ActionREPLAN_REQUIRED
	case types.FailureSpecContradiction:
		targetState = types.StateSPEC_REVISION_REQUIRED
		result.NextAction = types.ActionSPEC_REVISION_REQUIRED
	case types.FailureVerificationGap:
		targetState = types.StateFIX_TASK_CREATED
		result.NextAction = types.ActionCREATE_FIX_TASK
	case types.FailureMemoryCorruption:
		targetState = types.StateHUMAN_REQUIRED
		result.NextAction = types.ActionMEMORY_CORRUPTED
	case types.FailureHighRiskIrreversible:
		targetState = types.StateHUMAN_REQUIRED
		result.NextAction = types.ActionHUMAN_REQUIRED
	default:
		targetState = types.StateRETRYING
		result.NextAction = types.ActionRETRY_TASK
	}

	// Log two valid transitions (2-step model):
	// 1. RUNNING -> FAILED_CLASSIFIED
	if err := m.logTransition(types.StateRUNNING, types.StateFAILED_CLASSIFIED, "task_failed"); err != nil {
		return nil, fmt.Errorf("log failure entry transition: %w", err)
	}
	// 2. FAILED_CLASSIFIED -> target_state
	if err := m.logTransition(types.StateFAILED_CLASSIFIED, targetState, trigger); err != nil {
		return nil, fmt.Errorf("log failure routing transition: %w", err)
	}

	m.state = targetState
	result.NewState = m.state
	return result, nil
}

func (m *Machine) logTaskEvent(et types.EventType, taskID string, evidence json.RawMessage) error {
	if m.eventLog == nil {
		return nil
	}
	id, err := generateEventID()
	if err != nil {
		return fmt.Errorf("generate event id: %w", err)
	}
	payload, err := json.Marshal(map[string]any{
		"task_id":  taskID,
		"evidence": redactSecrets(string(evidence)),
	})
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	entry := types.EventLogEntry{
		EventID:   id,
		EventType: et,
		Timestamp: time.Now(),
		Payload:   payload,
	}
	return m.eventLog.Append(entry)
}

func (m *Machine) logFailureClassified(fi FailureInfo, rs types.RecoveryStrategy) error {
	if m.eventLog == nil {
		return nil
	}
	id, err := generateEventID()
	if err != nil {
		return fmt.Errorf("generate event id: %w", err)
	}
	payload, err := json.Marshal(map[string]any{
		"class":        fi.Class.String(),
		"message":      redactSecrets(fi.Message),
		"task_id":      fi.TaskID,
		"auto_recover": rs.AutoRecover,
		"action":       rs.Action,
	})
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	entry := types.EventLogEntry{
		EventID:   id,
		EventType: types.EventFailureClassified,
		Timestamp: time.Now(),
		Payload:   payload,
	}
	return m.eventLog.Append(entry)
}

// SetPlanEngine injects a PlanEngine for frontier delegation in CompleteTaskAndAdvance.
func (m *Machine) SetPlanEngine(pe PlanEngine) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.planEngine = pe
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
