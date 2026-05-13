package cli

import (
	"fmt"

	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
)

// NewVerifyCmd creates the "autoforge verify" cobra command.
func NewVerifyCmd(rt *Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "verify",
		Short: "Run gate verification checks",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.HasParent() {
				if err := rt.BindProjectRuntime(false); err != nil {
					return err
				}
			}
			evidenceDir, err := rt.EvidenceDir()
			if err != nil {
				return err
			}
			// Configure Gateway with EvidenceDir if it supports it.
			if gw, ok := rt.VerifyGateway.(*verify.Gateway); ok {
				root, err := rt.ProjectRoot()
				if err != nil {
					return err
				}
				gw.RootDir = root
				gw.EvidenceDir = evidenceDir
			}
			handoff, dag, err := rt.LoadGateContext()
			if err != nil {
				return err
			}
			report := rt.VerifyGateway.RunChecks(handoff, dag)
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
			switch report.Result {
			case types.GateFAILED, types.GateNOTVERIFIED, types.GateREQUIRESHUMAN:
				return fmt.Errorf("gate verification %s", report.Result)
			case types.GateVERIFIED, types.GateADVISORY:
				return nil
			default:
				return fmt.Errorf("gate verification %s", report.Result)
			}
		},
	}
}
