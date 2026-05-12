package cli

import (
	"os"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/spf13/cobra"
)

// NewGateCmd creates the "autoforge gate" cobra command.
func NewGateCmd(rt *Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "gate",
		Short: "Evaluate and display a gate summary",
		Long:  "Run gate checks and display a 5-line DecisionCard summary for the current state.",
		Run: func(cmd *cobra.Command, args []string) {
			dir, err := os.Getwd()
			if err != nil {
				cmd.Printf("Error getting working directory: %v\n", err)
				return
			}
			g := &verify.Gateway{RootDir: dir}
			report := g.RunChecks(nil, nil)
			card := confirm.RenderCard(*report, rt.Machine.CurrentState())
			cmd.Println(card.Gate)
			cmd.Println(card.Changed)
			cmd.Println(card.NeedsReview)
			cmd.Println(card.Risk)
			cmd.Println(card.Decision)
		},
	}
}
