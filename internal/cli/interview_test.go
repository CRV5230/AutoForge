package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// stubSpecEngine implements core.SpecEngine for interview CLI tests.
type stubSpecEngine struct {
	roundCount  int
	convergence bool
	answers     []string
}

func (s *stubSpecEngine) RunInterview() (*core.SpecHandoffPacket, error) {
	return &core.SpecHandoffPacket{Goal: "test", Modules: []core.ModuleSpec{
		{Name: "m1", Purpose: "test module"},
	}}, nil
}
func (s *stubSpecEngine) ReadinessGate(sp *core.SpecHandoffPacket) *types.GateReport {
	return &types.GateReport{}
}
func (s *stubSpecEngine) HandoffPacket() (*core.SpecHandoffPacket, error) { return nil, nil }
func (s *stubSpecEngine) Ask(q, a string) bool {
	s.answers = append(s.answers, a)
	s.roundCount++
	return s.convergence
}
func (s *stubSpecEngine) RoundCount() int   { return s.roundCount }
func (s *stubSpecEngine) Convergence() bool { return s.convergence }

func TestInterviewCLI_ConvergenceDetection(t *testing.T) {
	engine := &stubSpecEngine{convergence: true}
	cmd := NewInterviewCmd(&Runtime{SpecEngine: engine})

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Interview engine started") {
		t.Errorf("output = %q, want 'Interview engine started'", out)
	}
}

func TestInterviewCLI_NonInteractive(t *testing.T) {
	engine := &stubSpecEngine{}
	cmd := NewInterviewCmd(&Runtime{SpecEngine: engine})
	cmd.Flags().Set("non-interactive", "true")

	// Feed answers via stdin.
	stdin := strings.NewReader("answer1\nanswer2\nanswer3\n")
	cmd.SetIn(stdin)

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "3 rounds") {
		t.Errorf("output = %q, want '3 rounds'", out)
	}
	if !strings.Contains(out, "3 answers processed") {
		t.Errorf("output = %q, want '3 answers processed'", out)
	}
	if strings.Contains(out, "converged") {
		t.Errorf("output = %q, should not contain 'converged' for non-convergent engine", out)
	}
}

func TestInterviewCLI_NonInteractive_Converged(t *testing.T) {
	engine := &stubSpecEngine{convergence: true}
	cmd := NewInterviewCmd(&Runtime{SpecEngine: engine})
	cmd.Flags().Set("non-interactive", "true")

	stdin := strings.NewReader("answer1\n")
	cmd.SetIn(stdin)

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "converged") {
		t.Errorf("output = %q, want 'converged'", out)
	}
}

func TestInterviewCLI_NonInteractive_EmptyInput(t *testing.T) {
	engine := &stubSpecEngine{}
	cmd := NewInterviewCmd(&Runtime{SpecEngine: engine})
	cmd.Flags().Set("non-interactive", "true")

	stdin := strings.NewReader("")
	cmd.SetIn(stdin)

	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	// Also set Stderr since PrintErrln writes there.
	errBuf := new(bytes.Buffer)
	cmd.SetErr(errBuf)
	cmd.RunE(cmd, nil)

	errOut := errBuf.String()
	if !strings.Contains(errOut, "No input provided") {
		t.Errorf("stderr = %q, want 'No input provided'", errOut)
	}
}
