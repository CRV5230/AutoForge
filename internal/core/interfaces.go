package core

import "github.com/autoforge/autoforge/pkg/types"

// EventLogger is the append-only event log interface.
// Implementations must provide atomic append, replay, and integrity validation.
type EventLogger interface {
	Append(entry types.EventLogEntry) error
	Replay(fromEventID string) ([]types.EventLogEntry, error)
	Validate() error
}

// SpecEngine is the deep interview and spec generation interface.
type SpecEngine interface {
	RunInterview() (*SpecHandoffPacket, error)
	ReadinessGate(spec *SpecHandoffPacket) *types.GateReport
	HandoffPacket() (*SpecHandoffPacket, error)
	Ask(question, answer string) bool
	RoundCount() int
	Convergence() bool
}

// SpecHandoffPacket is the compact spec snapshot passed to the Plan Engine.
type SpecHandoffPacket struct {
	Goal         string              `json:"goal" yaml:"goal"`
	Modules      []ModuleSpec        `json:"modules" yaml:"modules"`
	AcceptanceCriteria []string      `json:"acceptance_criteria" yaml:"acceptance_criteria"`
	Risks        []string            `json:"risks" yaml:"risks"`
	Assumptions  []string            `json:"assumptions" yaml:"assumptions"`
	Unresolved   []string            `json:"unresolved" yaml:"unresolved"`
}

// ModuleSpec describes a single module within the spec.
type ModuleSpec struct {
	Name        string   `json:"name" yaml:"name"`
	Purpose     string   `json:"purpose" yaml:"purpose"`
	Inputs      []string `json:"inputs" yaml:"inputs"`
	Outputs     []string `json:"outputs" yaml:"outputs"`
	Interfaces  []string `json:"interfaces" yaml:"interfaces"`
}

// PlanEngine is the DAG construction and task validation interface.
type PlanEngine interface {
	BuildDAG(spec *SpecHandoffPacket) (*types.TaskDAG, error)
	ValidateDAG(dag *types.TaskDAG) *types.GateReport
	ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error)
}

// VerificationGateway is the phase-gate verification interface.
type VerificationGateway interface {
	RunChecks(handoff *SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport
}

// ConfirmationSurface is the human decision card rendering interface.
type ConfirmationSurface interface {
	RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard
}
