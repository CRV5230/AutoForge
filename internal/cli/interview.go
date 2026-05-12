package cli

import (
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/spf13/cobra"
)

// NewInterviewCmd creates the "autoforge interview" cobra command.
func NewInterviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "interview",
		Short: "Run the spec interview engine",
		Long:  "Start a convergence-budgeted deep interview to build a project spec.",
		Run: func(cmd *cobra.Command, args []string) {
			engine := spec.NewInterviewEngine()
			cmd.Println("Interview engine started (convergence-budgeted, max 20 questions)")
			cmd.Printf("  Rounds: %d\n", engine.RoundCount())
			cmd.Println("  Ready to hand off to Plan Engine: use 'autoforge plan' when ready")
			cmd.Println("  (Structured Q&A requires interactive session — stub mode active)")
		},
	}
}
