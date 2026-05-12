package cli

import (
	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewStatusCmd creates the "autoforge status" cobra command.
func NewStatusCmd(machine *core.Machine) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the current project state",
		Long:  "Display the state machine's current state, active tasks, and pending decisions.",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("Status: %s\n", machine.CurrentState())
		},
	}
}
