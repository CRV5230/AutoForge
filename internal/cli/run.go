package cli

import (
	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewRunCmd creates the "autoforge run" cobra command.
func NewRunCmd(machine *core.Machine) *cobra.Command {
	return &cobra.Command{
		Use:   "run",
		Short: "Run the state machine",
		Run: func(cmd *cobra.Command, args []string) {
			if err := machine.Start(); err != nil {
				cmd.Printf("Start failed: %v\n", err)
			} else {
				cmd.Printf("State machine started: %s\n", machine.CurrentState())
			}
		},
	}
}
