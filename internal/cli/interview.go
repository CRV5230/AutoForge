package cli

import (
	"bufio"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/spf13/cobra"
)

// NewInterviewCmd creates the "autoforge interview" cobra command.
func NewInterviewCmd(rt *Runtime) *cobra.Command {
	var nonInteractive bool

	cmd := &cobra.Command{
		Use:   "interview",
		Short: "Run the spec interview engine",
		Long: `Start a convergence-budgeted deep interview to build a project spec.

In non-interactive mode (--non-interactive), reads canned answers from stdin
to support testing and automation. Each answer should be on its own line.`,
		Run: func(cmd *cobra.Command, args []string) {
			if nonInteractive {
				runNonInteractive(cmd, rt.SpecEngine)
				return
			}

			// Interactive mode: launch the interview engine.
			cmd.Println("Interview engine started (convergence-budgeted, max 20 questions)")
			cmd.Printf("  Rounds: %d\n", rt.SpecEngine.RoundCount())
			cmd.Println("  Ready to hand off to Plan Engine: use 'autoforge plan' when ready")

			packet, err := rt.SpecEngine.RunInterview()
			if err != nil {
				cmd.PrintErrf("Interview failed: %v\n", err)
				return
			}
			if packet != nil {
				cmd.Printf("Interview complete: goal=%q, modules=%d\n", packet.Goal, len(packet.Modules))
			}
		},
	}

	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Read canned answers from stdin (for testing)")
	return cmd
}

// runNonInteractive reads canned answers from stdin and feeds them to the engine.
func runNonInteractive(cmd *cobra.Command, engine core.SpecEngine) {
	scanner := bufio.NewScanner(cmd.InOrStdin())
	var answers []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		answers = append(answers, line)
	}
	if err := scanner.Err(); err != nil {
		cmd.PrintErrf("Error reading stdin: %v\n", err)
		return
	}

	if len(answers) == 0 {
		cmd.PrintErrln("No input provided on stdin")
		return
	}

	// Feed answers to the engine (one per round).
	for _, answer := range answers {
		engine.Ask("", answer)
	}

	cmd.Printf("Interview complete: %d rounds, %d answers processed\n", engine.RoundCount(), len(answers))
	if engine.Convergence() {
		cmd.Println("Interview converged")
	}
}
