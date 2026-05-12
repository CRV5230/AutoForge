package cli

import (
	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewStopCmd creates the "autoforge stop" cobra command.
func NewStopCmd(machine *core.Machine, eventLog core.EventLogger) *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the state machine and close the event log",
		Run: func(cmd *cobra.Command, args []string) {
			if err := machine.Stop(); err != nil {
				cmd.Printf("Stop failed: %v\n", err)
			} else {
				cmd.Printf("State machine stopped: %s\n", machine.CurrentState())
			}
			if closer, ok := eventLog.(interface{ Close() error }); ok {
				if err := closer.Close(); err != nil {
					cmd.Printf("Error closing event log: %v\n", err)
				}
			}
		},
	}
}
