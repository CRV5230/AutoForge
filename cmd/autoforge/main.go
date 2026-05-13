// Package main is the entry point for the AutoForge V2 CLI and MCP server.
//
// AutoForge V2 is a Codex enhancement harness — "State-machine-driven execution,
// memory-backed continuity, human-gated decisions, Codex-powered implementation."
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/autoforge/autoforge/internal/cli"
	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/mcp"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/internal/verify"
)

// Version is set via ldflags at build time.
var Version = "0.1.0-alpha"

func main() {
	// Resolve project directory (default to current working directory).
	projectDir := ".autoforge"
	if _, err := os.Stat(projectDir); err != nil {
		cwd, err := os.Getwd()
		if err == nil {
			projectDir = filepath.Join(cwd, ".autoforge")
		}
	}
	eventLogPath := filepath.Join(projectDir, "event.log")

	// 2. Initialize event log (first — everything depends on it).
	var eventLog core.EventLogger
	if info, err := os.Stat(projectDir); err == nil && info.IsDir() {
		if el, err := memory.NewEventLog(eventLogPath); err == nil {
			eventLog = el
		}
	}

	// 3. Create the state machine backed by the event log.
	machine := core.NewMachine(eventLog)

	// 3a. Replay the event log to restore prior machine state.
	if eventLog != nil {
		entries, err := eventLog.Replay("")
		if err == nil && len(entries) > 0 {
			if err := machine.Replay(entries); err != nil {
				fmt.Fprintf(os.Stderr, "replay warning: %v\n", err)
			}
		}
	}

	// 4. Initialize spoke engines.
	//    Each depends on event log for persistence but not on each other.
	specEngine := spec.NewInterviewEngine()
	planEngine := plan.NewDAGBuilder()
	verifyGateway := &verify.Gateway{}
	qualityTracker := confirm.NewQualityTracker()
	confirmSurface := &confirm.Surface{Tracker: qualityTracker}

	// Inject PlanEngine into Machine for frontier delegation.
	machine.SetPlanEngine(planEngine)

	// 5. Wire engines to CLI or MCP server based on mode.
	rt := &cli.Runtime{
		ProjectDir:     projectDir,
		Machine:        machine,
		EventLog:       eventLog,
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

	// 6. Clean up the event log if it was opened.
	if closer, ok := eventLog.(interface{ Close() error }); ok {
		closer.Close()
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
