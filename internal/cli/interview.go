package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(true); err != nil {
					return err
				}
			}
			specPath, err := rt.SpecPath()
			if err != nil {
				return err
			}
			if nonInteractive {
				if err := runNonInteractive(cmd, rt.SpecEngine); err != nil {
					return err
				}
			} else {
				// Interactive mode: launch the interview engine.
				cmd.Println("Interview engine started (convergence-budgeted, max 20 questions)")
				cmd.Printf("  Rounds: %d\n", rt.SpecEngine.RoundCount())
				cmd.Println("  Ready to hand off to Plan Engine: use 'autoforge plan' when ready")

				packet, err := rt.SpecEngine.RunInterview()
				if err != nil {
					cmd.PrintErrf("Interview failed: %v\n", err)
					return fmt.Errorf("interview failed: %w", err)
				}
				if packet != nil {
					cmd.Printf("Interview complete: goal=%q, modules=%d\n", packet.Goal, len(packet.Modules))
				}
			}

			// Persist spec snapshot after interview.
			handoff, err := rt.SpecEngine.HandoffPacket()
			if err != nil || handoff == nil {
				return nil // nothing to persist
			}
			if err := os.MkdirAll(filepath.Dir(specPath), 0755); err != nil {
				return fmt.Errorf("create .autoforge dir: %w", err)
			}
			data, err := json.MarshalIndent(handoff, "", "  ")
			if err != nil {
				return fmt.Errorf("marshal spec: %w", err)
			}
			if err := os.WriteFile(specPath, data, 0644); err != nil {
				return fmt.Errorf("write spec.json: %w", err)
			}
			cmd.Printf("Spec persisted to %s\n", specPath)
			return nil
		},
	}

	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Read canned answers from stdin (for testing)")
	return cmd
}

// runNonInteractive reads canned answers from stdin and feeds them to the engine.
func runNonInteractive(cmd *cobra.Command, engine core.SpecEngine) error {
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
		return fmt.Errorf("error reading stdin: %w", err)
	}

	if len(answers) == 0 {
		cmd.PrintErrln("No input provided on stdin")
		return fmt.Errorf("no input provided on stdin")
	}

	// Feed answers to the engine (one per round).
	for _, answer := range answers {
		engine.Ask("", answer)
	}

	cmd.Printf("Interview complete: %d rounds, %d answers processed\n", engine.RoundCount(), len(answers))
	if engine.Convergence() {
		cmd.Println("Interview converged")
	}
	return nil
}
