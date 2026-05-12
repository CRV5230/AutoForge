package cli

import (
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/spf13/cobra"
)

// NewVerifyCmd creates the "autoforge verify" cobra command.
func NewVerifyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: "Run gate verification checks",
		Run: func(cmd *cobra.Command, args []string) {
			g := &verify.Gateway{}
			report := g.RunChecks(nil)
			cmd.Printf("Gate: %s\n", report.Result)
			cmd.Println("Checks:")
			for _, hb := range report.HardBlocks {
				status := "PASS"
				if !hb.Passed {
					status = "FAIL"
				}
				cmd.Printf("  %s: %s [%s]\n", hb.Name, status, hb.Evidence)
			}
			if len(report.AdvisoryFlags) > 0 {
				cmd.Println("Advisory Flags:")
				for _, af := range report.AdvisoryFlags {
					cmd.Printf("  %s (%s): %s\n", af.Name, af.Severity, af.Description)
				}
			}
			cmd.Printf("Drift Detected: %t\n", report.DriftDetected)
		},
	}
}
