package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// testEventLog implements core.EventLogger for stop CLI tests.
type testStopEventLog struct {
	entries []types.EventLogEntry
}

func (l *testStopEventLog) Append(entry types.EventLogEntry) error {
	l.entries = append(l.entries, entry)
	return nil
}
func (l *testStopEventLog) Replay(fromEventID string) ([]types.EventLogEntry, error) { return l.entries, nil }
func (l *testStopEventLog) Validate() error                                           { return nil }

func TestStopCmd_Idle(t *testing.T) {
	m := core.NewMachine(nil)
	cmd := NewStopCmd(m, nil)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "IDLE") {
		t.Errorf("expected 'IDLE', got: %s", out)
	}
}

func TestStopCmd_Running(t *testing.T) {
	log := &testStopEventLog{}
	m := core.NewMachine(log)
	m.Start()

	cmd := NewStopCmd(m, log)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "RECOVERED") {
		t.Errorf("expected 'RECOVERED', got: %s", out)
	}
}
