// Package types defines shared data structures for all AutoForge V2 modules.
// No package imports any other AutoForge package — this is the foundation layer.
package types

// State represents the machine's current state in the 11-state model.
type State int

const (
	StateIDLE State = iota
	StateRUNNING
	StateFAILED_CLASSIFIED
	StateRETRYING
	StateFIX_TASK_CREATED
	StateREPLAN_REQUIRED
	StateSPEC_REVISION_REQUIRED
	StateHUMAN_REQUIRED
	StateBLOCKED
	StateRECOVERED
	StateABORTED
)

var stateNames = map[State]string{
	StateIDLE:                   "IDLE",
	StateRUNNING:                "RUNNING",
	StateFAILED_CLASSIFIED:      "FAILED_CLASSIFIED",
	StateRETRYING:               "RETRYING",
	StateFIX_TASK_CREATED:       "FIX_TASK_CREATED",
	StateREPLAN_REQUIRED:        "REPLAN_REQUIRED",
	StateSPEC_REVISION_REQUIRED: "SPEC_REVISION_REQUIRED",
	StateHUMAN_REQUIRED:         "HUMAN_REQUIRED",
	StateBLOCKED:                "BLOCKED",
	StateRECOVERED:              "RECOVERED",
	StateABORTED:                "ABORTED",
}

func (s State) String() string {
	if name, ok := stateNames[s]; ok {
		return name
	}
	return "UNKNOWN"
}

// NextAction is the deterministic action the state machine returns after a transition.
type NextAction string

const (
	ActionNONE                   NextAction = "NONE"
	ActionDISPATCH_TASK          NextAction = "DISPATCH_TASK"
	ActionRUN_VERIFICATION       NextAction = "RUN_VERIFICATION"
	ActionOPEN_DECISION          NextAction = "OPEN_DECISION"
	ActionRETRY_TASK             NextAction = "RETRY_TASK"
	ActionCREATE_FIX_TASK        NextAction = "CREATE_FIX_TASK"
	ActionREPLAN_REQUIRED        NextAction = "REPLAN_REQUIRED"
	ActionSPEC_REVISION_REQUIRED NextAction = "SPEC_REVISION_REQUIRED"
	ActionBLOCKED                NextAction = "BLOCKED"
	ActionHUMAN_REQUIRED         NextAction = "HUMAN_REQUIRED"
	ActionMEMORY_CORRUPTED       NextAction = "MEMORY_CORRUPTED"
)

// AdvanceResult is returned by CompleteTaskAndAdvance with the full transition outcome.
type AdvanceResult struct {
	NewState         State             `json:"new_state"`
	NextAction       NextAction        `json:"next_action"`
	NextTask         *Task             `json:"next_task,omitempty"`
	GateReport       *GateReport       `json:"gate_report,omitempty"`
	DecisionCard     *DecisionCard     `json:"decision_card,omitempty"`
	FailureClass     *FailureClass     `json:"failure_class,omitempty"`
	RecoveryStrategy *RecoveryStrategy `json:"recovery_strategy,omitempty"`
}
