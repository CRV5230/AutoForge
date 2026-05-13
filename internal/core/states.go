package core

import "github.com/autoforge/autoforge/pkg/types"

// Transition defines a valid state transition with a trigger.
type Transition struct {
	From    types.State
	To      types.State
	Trigger string
}

// validTransitions maps each source state to its allowed transitions.
var validTransitions = map[types.State][]Transition{
	types.StateIDLE: {
		{From: types.StateIDLE, To: types.StateRUNNING, Trigger: "start"},
	},
	types.StateRUNNING: {
		{From: types.StateRUNNING, To: types.StateRUNNING, Trigger: "task_complete"},
		{From: types.StateRUNNING, To: types.StateFAILED_CLASSIFIED, Trigger: "task_failed"},
		{From: types.StateRUNNING, To: types.StateHUMAN_REQUIRED, Trigger: "phase_complete"},
		{From: types.StateRUNNING, To: types.StateRECOVERED, Trigger: "all_done"},
	},
	// StateFAILED_CLASSIFIED is a transient routing state. The machine never dwells
	// here — handleTaskFailure logs two sequential transitions (RUNNING→FAILED_CLASSIFIED
	// then FAILED_CLASSIFIED→recovery_target) while holding m.mu, then sets m.state
	// directly to the recovery target. The in-memory bypass is intentional: the event log
	// records both transitions for correct replay reconstruction via Replay(). No state
	// handler exists for FAILED_CLASSIFIED because it has zero dwell time.
	types.StateFAILED_CLASSIFIED: {
		{From: types.StateFAILED_CLASSIFIED, To: types.StateRETRYING, Trigger: "class_1_2"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateFIX_TASK_CREATED, Trigger: "class_2"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateBLOCKED, Trigger: "class_3"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateREPLAN_REQUIRED, Trigger: "class_4_5"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateSPEC_REVISION_REQUIRED, Trigger: "class_6"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateHUMAN_REQUIRED, Trigger: "class_7_8"},
		{From: types.StateFAILED_CLASSIFIED, To: types.StateABORTED, Trigger: "unrecoverable"},
	},
	types.StateRETRYING: {
		{From: types.StateRETRYING, To: types.StateRUNNING, Trigger: "retry_success"},
		{From: types.StateRETRYING, To: types.StateBLOCKED, Trigger: "retry_exhausted"},
	},
	types.StateFIX_TASK_CREATED: {
		{From: types.StateFIX_TASK_CREATED, To: types.StateRUNNING, Trigger: "fix_complete"},
	},
	types.StateREPLAN_REQUIRED: {
		{From: types.StateREPLAN_REQUIRED, To: types.StateHUMAN_REQUIRED, Trigger: "replan_ready"},
	},
	types.StateSPEC_REVISION_REQUIRED: {
		{From: types.StateSPEC_REVISION_REQUIRED, To: types.StateHUMAN_REQUIRED, Trigger: "spec_revise_ready"},
	},
	types.StateHUMAN_REQUIRED: {
		{From: types.StateHUMAN_REQUIRED, To: types.StateRUNNING, Trigger: "human_approved"},
		{From: types.StateHUMAN_REQUIRED, To: types.StateBLOCKED, Trigger: "human_blocked"},
	},
	types.StateBLOCKED: {
		{From: types.StateBLOCKED, To: types.StateRUNNING, Trigger: "unblocked"},
		{From: types.StateBLOCKED, To: types.StateABORTED, Trigger: "unrecoverable"},
	},
	types.StateABORTED: {},
	types.StateRECOVERED: {
		{From: types.StateRECOVERED, To: types.StateIDLE, Trigger: "session_start"},
	},
}

// IsValidTransition checks whether transitioning from `from` to `to` with the given `trigger` is valid.
func IsValidTransition(from, to types.State, trigger string) bool {
	transitions, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, t := range transitions {
		if t.To == to && t.Trigger == trigger {
			return true
		}
	}
	return false
}
