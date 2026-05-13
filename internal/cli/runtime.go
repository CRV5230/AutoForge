package cli

import (
	"github.com/autoforge/autoforge/internal/core"
)

// Runtime consolidates all engine references for CLI command constructors.
// Fields use core interfaces to prevent import cycles.
type Runtime struct {
	ProjectDir     string
	Machine        *core.Machine
	EventLog       core.EventLogger
	SpecEngine     core.SpecEngine
	PlanEngine     core.PlanEngine
	VerifyGateway  core.VerificationGateway
	ConfirmSurface core.ConfirmationSurface
	Version        string
}
