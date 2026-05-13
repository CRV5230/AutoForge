// Package main is the entry point for the AutoForge V2 CLI and MCP server.
//
// AutoForge V2 is a Codex enhancement harness — "State-machine-driven execution,
// memory-backed continuity, human-gated decisions, Codex-powered implementation."
package main

import (
	"fmt"
	"os"

	"github.com/autoforge/autoforge/internal/cli"
	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/internal/verify"
)

// Version is set via ldflags at build time.
var Version = "0.2.0-beta"

func main() {
	// Engines are constructed path-independently. Project-root dependent
	// event-log and machine replay binding happens inside command RunE after
	// Cobra has parsed the persistent --dir flag.
	specEngine := spec.NewInterviewEngine()
	planEngine := plan.NewDAGBuilder()
	verifyGateway := &verify.Gateway{}
	qualityTracker := confirm.NewQualityTracker()
	confirmSurface := &confirm.Surface{Tracker: qualityTracker}
	machine := core.NewMachine(nil)
	machine.SetPlanEngine(planEngine)

	rt := &cli.Runtime{
		Machine:        machine,
		SpecEngine:     specEngine,
		PlanEngine:     planEngine,
		VerifyGateway:  verifyGateway,
		ConfirmSurface: confirmSurface,
		Version:        Version,
	}
	rootCmd := cli.NewRootCmd(rt)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := rt.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close event log: %v\n", err)
	}
}

// NewMCPServer creates an MCP server wired to all engines.
func NewMCPServer(addr string, machine *core.Machine, eventLog core.EventLogger,
	specEngine core.SpecEngine, planEngine core.PlanEngine,
	verifyGateway core.VerificationGateway, confirmSurface core.ConfirmationSurface,
) *mcp.MCPServer {
	handler := mcp.NewHandler(machine, eventLog, specEngine, planEngine, verifyGateway, confirmSurface)
	return mcp.NewMCPServer(addr, handler)
}
