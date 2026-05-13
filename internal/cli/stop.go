package cli

import (
	"fmt"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewStopCmd creates the "autoforge stop" cobra command.
// It accepts a Runtime in production. The optional legacy machine/event-log
// form is retained for older unit tests that exercise the command directly.
func NewStopCmd(rtOrMachine any, legacyEventLog ...core.EventLogger) *cobra.Command {
	rt, ok := rtOrMachine.(*Runtime)
	if !ok {
		machine, _ := rtOrMachine.(*core.Machine)
		var eventLog core.EventLogger
		if len(legacyEventLog) > 0 {
			eventLog = legacyEventLog[0]
		}
		rt = &Runtime{Machine: machine, EventLog: eventLog}
	}
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the state machine and close the event log",
		RunE: func(cmd *cobra.Command, args []string) error {
			if rt.boundProjectRoot == "" && rt.ProjectDir != "" || rt.Machine == nil {
				if err := rt.BindProjectRuntime(false); err != nil {
					return err
				}
			}
			if err := rt.Machine.Stop(); err != nil {
				cmd.Printf("Stop failed: %v\n", err)
				return fmt.Errorf("stop failed: %w", err)
			}
			cmd.Printf("State machine stopped: %s\n", rt.Machine.CurrentState())
			if err := rt.Close(); err != nil {
				cmd.Printf("Error closing event log: %v\n", err)
				return fmt.Errorf("error closing event log: %w", err)
			}
			return nil
		},
	}
}
