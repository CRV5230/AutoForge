// Package cli implements the AutoForge V2 CLI command tree using cobra.
// Each command is defined in its own file and exported as a constructor function
// (e.g., NewInitCmd, NewStatusCmd) that NewRootCmd calls to assemble the full
// command tree with dependency injection.
package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCmd assembles the full cobra command tree for the autoforge CLI.
func NewRootCmd(rt *Runtime) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "autoforge",
		Short: "Codex enhancement harness for large-project development",
		Long: `AutoForge V2 is a state-machine-driven project execution framework
that enhances Codex with structured spec generation, dependency-first
task decomposition, phase-gate verification, event-sourced memory,
and low-burden human confirmation cards.`,
	}

	rootCmd.PersistentFlags().StringVar(&rt.ProjectDir, "dir", "", "project directory (default: current working directory)")

	rootCmd.AddCommand(NewVersionCmd(rt.Version))
	rootCmd.AddCommand(NewInitCmd(rt))
	rootCmd.AddCommand(NewStatusCmd(rt))
	rootCmd.AddCommand(NewGateCmd(rt))
	rootCmd.AddCommand(NewMemoryCmd(rt))
	rootCmd.AddCommand(NewInterviewCmd(rt))
	rootCmd.AddCommand(NewPlanCmd(rt))
	rootCmd.AddCommand(NewRunCmd(rt))
	rootCmd.AddCommand(NewStopCmd(rt))
	rootCmd.AddCommand(NewVerifyCmd(rt))
	rootCmd.AddCommand(NewLogCmd(rt))
	rootCmd.AddCommand(NewMCPCmd(rt))
	rootCmd.AddCommand(NewReleaseCmd(rt))
	rootCmd.AddCommand(NewCodexCmd(rt))

	return rootCmd
}
