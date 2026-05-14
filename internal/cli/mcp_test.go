package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/mcp"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// mcpSpecEngine implements core.SpecEngine for MCP CLI tests.
type mcpSpecEngine struct{}

func (s *mcpSpecEngine) RunInterview() (*core.SpecHandoffPacket, error) { return nil, nil }
func (s *mcpSpecEngine) ReadinessGate(sp *core.SpecHandoffPacket) *types.GateReport {
	return &types.GateReport{}
}
func (s *mcpSpecEngine) HandoffPacket() (*core.SpecHandoffPacket, error) { return nil, nil }
func (s *mcpSpecEngine) Ask(q, a string) bool                            { return false }
func (s *mcpSpecEngine) RoundCount() int                                 { return 0 }
func (s *mcpSpecEngine) Convergence() bool                               { return false }

// mcpPlanEngine implements core.PlanEngine for MCP CLI tests.
type mcpPlanEngine struct{}

func (s *mcpPlanEngine) BuildDAG(sp *core.SpecHandoffPacket) (*types.TaskDAG, error) { return nil, nil }
func (s *mcpPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport            { return &types.GateReport{} }
func (s *mcpPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return nil, nil
}

// mcpVerifyGateway implements core.VerificationGateway for MCP CLI tests.
type mcpVerifyGateway struct{}

func (s *mcpVerifyGateway) RunChecks(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}

// mcpConfirmSurface implements core.ConfirmationSurface for MCP CLI tests.
type mcpConfirmSurface struct{}

func (s *mcpConfirmSurface) RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard {
	return &types.DecisionCard{ID: "card-1", Status: types.CardCREATED}
}

// stubEventLog implements core.EventLogger for MCP CLI tests.
type stubEventLog struct {
	entries []types.EventLogEntry
}

func (l *stubEventLog) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *stubEventLog) Replay(fromEventID string) ([]types.EventLogEntry, error) {
	return l.entries, nil
}
func (l *stubEventLog) Validate() error { return nil }

func TestMCPCLI_HelpShowsJSONRPC(t *testing.T) {
	m := core.NewMachine(nil)
	log := &stubEventLog{}
	cmd := NewMCPCmd(&Runtime{Machine: m, EventLog: log, SpecEngine: &mcpSpecEngine{}, PlanEngine: &mcpPlanEngine{}, VerifyGateway: &mcpVerifyGateway{}, ConfirmSurface: &mcpConfirmSurface{}})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--help"})
	cmd.Execute()

	out := buf.String()
	if !strings.Contains(out, "JSON-RPC") {
		t.Errorf("output = %q, want containing 'JSON-RPC'", out)
	}
}

func TestMCPCLI_DefaultPortIsZero(t *testing.T) {
	m := core.NewMachine(nil)
	log := &stubEventLog{}
	cmd := NewMCPCmd(&Runtime{Machine: m, EventLog: log, SpecEngine: &mcpSpecEngine{}, PlanEngine: &mcpPlanEngine{}, VerifyGateway: &mcpVerifyGateway{}, ConfirmSurface: &mcpConfirmSurface{}})

	// Run the command without starting the actual server — just verify wiring.
	// Use --help to avoid actual server startup.
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--help"})
	cmd.Execute()

	// Default port flag should be 0.
	port, _ := cmd.Flags().GetInt("port")
	if port != 0 {
		t.Errorf("default port = %d, want 0", port)
	}
}

func TestMCPCLI_PortFlag(t *testing.T) {
	m := core.NewMachine(nil)
	log := &stubEventLog{}
	cmd := NewMCPCmd(&Runtime{Machine: m, EventLog: log, SpecEngine: &mcpSpecEngine{}, PlanEngine: &mcpPlanEngine{}, VerifyGateway: &mcpVerifyGateway{}, ConfirmSurface: &mcpConfirmSurface{}})

	cmd.Flags().Set("port", "9999")
	port, _ := cmd.Flags().GetInt("port")
	if port != 9999 {
		t.Errorf("port = %d, want 9999", port)
	}

	// Use --help to avoid actual server startup.
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--help"})
	cmd.Execute()
}

func TestMCPCLI_EventLogIntegration(t *testing.T) {
	m := core.NewMachine(nil)
	log := &stubEventLog{}
	cmd := NewMCPCmd(&Runtime{Machine: m, EventLog: log, SpecEngine: &mcpSpecEngine{}, PlanEngine: &mcpPlanEngine{}, VerifyGateway: &mcpVerifyGateway{}, ConfirmSurface: &mcpConfirmSurface{}})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--help"})
	cmd.Execute()

	out := buf.String()
	if !strings.Contains(out, "JSON-RPC") {
		t.Errorf("output = %q, want containing 'JSON-RPC'", out)
	}

	// Event log should still be empty (no server started in --help).
	if len(log.entries) != 0 {
		t.Errorf("expected 0 log entries from --help, got %d", len(log.entries))
	}
}

func TestLoadHandlerContextSetsSpecPath(t *testing.T) {
	projectDir := t.TempDir()
	handler := &mcp.Handler{}

	loadHandlerContext(handler, projectDir)

	want := filepath.Join(projectDir, ".autoforge", "spec.json")
	if handler.SpecPath != want {
		t.Fatalf("SpecPath = %q, want %q", handler.SpecPath, want)
	}
}
