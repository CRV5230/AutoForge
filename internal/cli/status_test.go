package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
)

func TestStatusCmd(t *testing.T) {
	m := core.NewMachine(nil)
	rt := &Runtime{Machine: m}
	cmd := NewStatusCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "IDLE") {
		t.Errorf("expected 'IDLE', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	tracker.RecordDecision(confirm.DecisionRecord{
		CardID:  "card-1",
		Status:  "CREATED",
		Outcome: "approved",
		Latency: 2 * time.Second,
	})
	tracker.RecordDecision(confirm.DecisionRecord{
		CardID:  "card-2",
		Status:  "CREATED",
		Outcome: "revised",
		Latency: 10 * time.Second,
	})

	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Quality Metrics") {
		t.Errorf("expected 'Quality Metrics', got: %s", out)
	}
	if !strings.Contains(out, "2 decisions") {
		t.Errorf("expected '2 decisions', got: %s", out)
	}
	if !strings.Contains(out, "Regret Rate:") {
		t.Errorf("expected 'Regret Rate:', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_NoTracker(t *testing.T) {
	cs := &confirm.Surface{} // no tracker
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Quality tracking not enabled") {
		t.Errorf("expected 'Quality tracking not enabled', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_NoDecisions(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No decisions recorded yet") {
		t.Errorf("expected 'No decisions recorded yet', got: %s", out)
	}
}

func TestStatusCmd_QualityFlag_Unhealthy(t *testing.T) {
	tracker := confirm.NewQualityTracker()
	// Record 20 fast approvals to trigger rubber-stamping.
	for i := 0; i < 20; i++ {
		tracker.RecordDecision(confirm.DecisionRecord{
			CardID:  "card",
			Status:  "CREATED",
			Outcome: "approved",
			Latency: 100 * time.Millisecond,
		})
	}
	cs := &confirm.Surface{Tracker: tracker}
	rt := &Runtime{Machine: core.NewMachine(nil), ConfirmSurface: cs}

	cmd := NewStatusCmd(rt)
	cmd.Flags().Set("quality", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Unhealthy patterns") {
		t.Errorf("expected 'Unhealthy patterns', got: %s", out)
	}
}
