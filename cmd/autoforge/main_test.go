package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/cli"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/pkg/types"
)

// mockPlanEngine implements core.PlanEngine for tests.
type mockPlanEngine struct{}

func (m *mockPlanEngine) BuildDAG(spec *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	return &types.TaskDAG{
		Tasks: []types.Task{
			{ID: "T1", Intent: "test task", Status: types.TaskPending},
		},
	}, nil
}
func (m *mockPlanEngine) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}
func (m *mockPlanEngine) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	return []types.Task{{ID: "T1", Intent: "test task", Status: types.TaskPending}}, nil
}

// mockVerifyGateway implements core.VerificationGateway for tests.
type mockVerifyGateway struct{}

func (m *mockVerifyGateway) RunChecks(handoff *core.SpecHandoffPacket, dag *types.TaskDAG) *types.GateReport {
	return &types.GateReport{}
}

// mockConfirmSurface implements core.ConfirmationSurface for tests.
type mockConfirmSurface struct{}

func (m *mockConfirmSurface) RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard {
	return &types.DecisionCard{ID: "card-1", Status: types.CardCREATED}
}

func TestVersionCommand(t *testing.T) {
	cmd := cli.NewVersionCmd("0.1.0-test")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "autoforge version") {
		t.Errorf("version output = %q, want containing 'autoforge version'", out)
	}
}

func TestStatusCommand(t *testing.T) {
	m := core.NewMachine(nil)
	cmd := cli.NewStatusCmd(&cli.Runtime{Machine: m})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "IDLE") {
		t.Errorf("status output = %q, want containing 'IDLE'", out)
	}
}

func TestInitDryRunCommand(t *testing.T) {
	cmd := cli.NewInitCmd(&cli.Runtime{})
	cmd.Flags().Set("dry-run", "true")

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dry run") {
		t.Errorf("init --dry-run output = %q, want containing 'Dry run'", out)
	}
}

func TestInitCreatesDirectories(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	cmd := cli.NewInitCmd(&cli.Runtime{ProjectDir: td})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Initialized") {
		t.Errorf("init output = %q, want containing 'Initialized'", out)
	}

	if _, err := os.Stat(".autoforge/event.log"); os.IsNotExist(err) {
		t.Errorf("event.log was not created")
	}
	if _, err := os.Stat(".autoforge/config.yaml"); os.IsNotExist(err) {
		t.Errorf("config.yaml was not created")
	}
	if _, err := os.Stat(".autoforge/state"); os.IsNotExist(err) {
		t.Errorf("state directory was not created")
	}
}

func TestInitIdempotent(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	// First init
	cmd1 := cli.NewInitCmd(&cli.Runtime{ProjectDir: td})
	buf1 := new(bytes.Buffer)
	cmd1.SetOut(buf1)
	cmd1.RunE(cmd1, nil)

	out1 := buf1.String()
	if !strings.Contains(out1, "Initialized") {
		t.Errorf("first init output = %q, want containing success message", out1)
	}

	// Second init should say Already initialized
	cmd2 := cli.NewInitCmd(&cli.Runtime{ProjectDir: td})
	buf2 := new(bytes.Buffer)
	cmd2.SetOut(buf2)
	cmd2.RunE(cmd2, nil)

	out2 := buf2.String()
	if !strings.Contains(out2, "Already initialized") {
		t.Errorf("second init output = %q, want containing 'Already initialized'", out2)
	}
}

func TestCommandsRegistered(t *testing.T) {
	m := core.NewMachine(nil)
	rootCmd := cli.NewRootCmd(&cli.Runtime{Machine: m, Version: "0.1.0"})

	names := make(map[string]bool)
	for _, cmd := range rootCmd.Commands() {
		names[cmd.Name()] = true
	}
	for _, want := range []string{"version", "init", "status", "gate", "memory", "interview", "plan", "run", "stop", "verify", "log", "mcp"} {
		if !names[want] {
			t.Errorf("command %q not registered under root", want)
		}
	}
}

func TestGateCommand(t *testing.T) {
	m := core.NewMachine(nil)
	cmd := cli.NewGateCmd(&cli.Runtime{Machine: m})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 5 {
		t.Fatalf("expected 5 lines, got %d", len(lines))
	}

	if !strings.HasPrefix(lines[0], "Gate:") {
		t.Errorf("line 1 = %q, want 'Gate:' prefix", lines[0])
	}
	if !strings.HasPrefix(lines[1], "Changed:") {
		t.Errorf("line 2 = %q, want 'Changed:' prefix", lines[1])
	}
	if !strings.HasPrefix(lines[2], "Needs review:") {
		t.Errorf("line 3 = %q, want 'Needs review:' prefix", lines[2])
	}
	if !strings.HasPrefix(lines[3], "Risk:") {
		t.Errorf("line 4 = %q, want 'Risk:' prefix", lines[3])
	}
	if !strings.HasPrefix(lines[4], "Decision:") {
		t.Errorf("line 5 = %q, want 'Decision:' prefix", lines[4])
	}

	if !strings.Contains(out, "Gate:") {
		t.Errorf("gate output = %q, want containing .Gate:.", out)
	}
	if !strings.Contains(out, "Decision:") {
		t.Errorf("gate output = %q, want containing .Decision:.", out)
	}
}

func TestMemoryCheckNoLog(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	cmd := cli.NewMemoryCmd(&cli.Runtime{ProjectDir: td})
	// memory check is a subcommand of memory
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED: no event log found") {
		t.Errorf("output = %q, want 'NOT VERIFIED: no event log found'", out)
	}
}

func TestMemoryCheckEmptyLog(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(".autoforge/event.log", []byte{}, 0644)

	cmd := cli.NewMemoryCmd(&cli.Runtime{ProjectDir: td})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("output = %q, want containing 'NOT VERIFIED'", out)
	}
}

func TestMemoryCheckValidChain(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	// Build a valid 2-entry hash chain
	entry1 := types.EventLogEntry{
		EventID:   "e1",
		EventType: types.EventStateTransition,
		Payload:   json.RawMessage(`{}`),
		PrevHash:  "",
		Checksum:  "",
	}
	d1, _ := json.Marshal(entry1)
	h1 := sha256.Sum256(d1)
	entry1.Checksum = hex.EncodeToString(h1[:])
	d1w, _ := json.Marshal(entry1)

	entry2 := types.EventLogEntry{
		EventID:   "e2",
		EventType: types.EventTaskDispatched,
		Payload:   json.RawMessage(`{}`),
		PrevHash:  entry1.Checksum,
		Checksum:  "",
	}
	d2, _ := json.Marshal(entry2)
	h2 := sha256.Sum256(d2)
	entry2.Checksum = hex.EncodeToString(h2[:])
	d2w, _ := json.Marshal(entry2)

	logData := string(d1w) + "\n" + string(d2w) + "\n"
	os.WriteFile(".autoforge/event.log", []byte(logData), 0644)

	cmd := cli.NewMemoryCmd(&cli.Runtime{ProjectDir: td})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "OK") {
		t.Errorf("output = %q, want containing 'OK'", out)
	}
	if !strings.Contains(out, "2 entries") {
		t.Errorf("output = %q, want containing '2 entries'", out)
	}
}

func TestMemoryCheckTamperedChain(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	// Write two entries with a broken hash chain
	entry1 := types.EventLogEntry{
		EventID:   "e1",
		EventType: types.EventStateTransition,
		Payload:   json.RawMessage(`{}`),
		PrevHash:  "",
		Checksum:  "badchecksum",
	}
	d1w, _ := json.Marshal(entry1)

	entry2 := types.EventLogEntry{
		EventID:   "e2",
		EventType: types.EventTaskDispatched,
		Payload:   json.RawMessage(`{}`),
		PrevHash:  "mismatch",
		Checksum:  "badchecksum2",
	}
	d2w, _ := json.Marshal(entry2)

	logData := string(d1w) + "\n" + string(d2w) + "\n"
	os.WriteFile(".autoforge/event.log", []byte(logData), 0644)

	cmd := cli.NewMemoryCmd(&cli.Runtime{ProjectDir: td})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("output = %q, want containing 'NOT VERIFIED'", out)
	}
}

func TestMemoryCheckInvalidJSON(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(".autoforge/event.log", []byte("{invalid json}\n"), 0644)

	cmd := cli.NewMemoryCmd(&cli.Runtime{ProjectDir: td})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("output = %q, want containing 'NOT VERIFIED'", out)
	}
}

func TestInterviewCommand(t *testing.T) {
	engine := spec.NewInterviewEngine()
	cmd := cli.NewInterviewCmd(&cli.Runtime{SpecEngine: engine})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Interview engine started") {
		t.Errorf("output = %q, want containing 'Interview engine started'", out)
	}
}

func TestPlanCommand(t *testing.T) {
	cmd := cli.NewPlanCmd(&cli.Runtime{SpecEngine: spec.NewInterviewEngine(), PlanEngine: &mockPlanEngine{}})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No spec handoff available") {
		t.Errorf("output = %q, want containing 'No spec handoff available'", out)
	}
}

func TestRunCommand(t *testing.T) {
	m := core.NewMachine(nil)
	cmd := cli.NewRunCmd(&cli.Runtime{Machine: m, PlanEngine: &mockPlanEngine{}})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dispatching task") {
		t.Errorf("output = %q, want containing 'Dispatching task'", out)
	}
}

func TestMcpCommand(t *testing.T) {
	m := core.NewMachine(nil)
	cmd := cli.NewMCPCmd(&cli.Runtime{Machine: m, SpecEngine: spec.NewInterviewEngine(), PlanEngine: &mockPlanEngine{}, VerifyGateway: &mockVerifyGateway{}, ConfirmSurface: &mockConfirmSurface{}})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	// Verify command is wired and has --help output.
	cmd.SetArgs([]string{"--help"})
	cmd.Execute()

	out := buf.String()
	if !strings.Contains(out, "JSON-RPC") {
		t.Errorf("output = %q, want containing 'JSON-RPC'", out)
	}
}

func TestVerifyCommand(t *testing.T) {
	cmd := cli.NewVerifyCmd(&cli.Runtime{VerifyGateway: &mockVerifyGateway{}})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Gate:") {
		t.Errorf("verify output = %q, want containing 'Gate:'", out)
	}
	if !strings.Contains(out, "Checks:") {
		t.Errorf("verify output = %q, want containing 'Checks:'", out)
	}
	if !strings.Contains(out, "Drift Detected") {
		t.Errorf("verify output = %q, want containing 'Drift Detected'", out)
	}
}

func TestLogCommandNoLog(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	cmd := cli.NewLogCmd(&cli.Runtime{ProjectDir: td})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No event log found") {
		t.Errorf("output = %q, want containing 'No event log found'", out)
	}
}

func TestLogCommandWithEntries(t *testing.T) {
	td := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(td)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	now := time.Now()
	entries := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Timestamp: now, Payload: json.RawMessage(`{}`)},
		{EventID: "e2", EventType: types.EventTaskDispatched, Timestamp: now.Add(time.Second), Payload: json.RawMessage(`{}`)},
		{EventID: "e3", EventType: types.EventTaskCompleted, Timestamp: now.Add(2 * time.Second), Payload: json.RawMessage(`{}`)},
	}

	var lines []string
	for _, e := range entries {
		d, _ := json.Marshal(e)
		lines = append(lines, string(d))
	}
	os.WriteFile(".autoforge/event.log", []byte(strings.Join(lines, "\n")+"\n"), 0644)

	cmd := cli.NewLogCmd(&cli.Runtime{ProjectDir: td})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "e1") || !strings.Contains(out, "e3") {
		t.Errorf("output = %q, want containing entry IDs e1 and e3", out)
	}
	if !strings.Contains(out, "state_transition") {
		t.Errorf("output = %q, want containing 'state_transition'", out)
	}
}
