// Package cli implements the AutoForge V2 CLI command tree using cobra.
// Each command is defined in its own file and exported as a constructor function
// (e.g., NewInitCmd, NewStatusCmd) that NewRootCmd calls to assemble the full
// command tree with dependency injection.
package cli

import (
	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewRootCmd assembles the full cobra command tree for the autoforge CLI.
// It accepts all dependencies needed by subcommands and wires them together.
func NewRootCmd(
	machine *core.Machine,
	eventLog core.EventLogger,
	specEngine core.SpecEngine,
	planEngine core.PlanEngine,
	verifyGateway core.VerificationGateway,
	confirmSurface core.ConfirmationSurface,
	version string,
) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "autoforge",
		Short: "Codex enhancement harness for large-project development",
		Long: `AutoForge V2 is a state-machine-driven project execution framework
that enhances Codex with structured spec generation, dependency-first
task decomposition, phase-gate verification, event-sourced memory,
and low-burden human confirmation cards.`,
	}

	// Build subcommands. Unused parameters are accepted for future wiring
	// but not yet consumed by all commands.
	_ = specEngine
	_ = planEngine
	_ = verifyGateway
	_ = confirmSurface

	rootCmd.AddCommand(NewVersionCmd(version))
	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewStatusCmd(machine))
	rootCmd.AddCommand(NewGateCmd(machine))
	rootCmd.AddCommand(NewMemoryCmd())
	rootCmd.AddCommand(NewInterviewCmd())
	rootCmd.AddCommand(NewPlanCmd())
	rootCmd.AddCommand(NewRunCmd(machine))
	rootCmd.AddCommand(NewStopCmd(machine, eventLog))
	rootCmd.AddCommand(NewVerifyCmd())
	rootCmd.AddCommand(NewLogCmd())
	rootCmd.AddCommand(NewMCPCmd())

	return rootCmd
}
