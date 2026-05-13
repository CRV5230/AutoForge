package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestLogCmd_NoLog(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	cmd := NewLogCmd(&Runtime{ProjectDir: dir})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No event log found") {
		t.Errorf("expected 'No event log found', got: %s", out)
	}
}

func TestLogCmd_WithEntries(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	now := time.Now()
	entries := []types.EventLogEntry{
		{EventID: "e1", EventType: types.EventStateTransition, Timestamp: now, Payload: json.RawMessage(`{}`)},
		{EventID: "e2", EventType: types.EventTaskDispatched, Timestamp: now.Add(time.Second), Payload: json.RawMessage(`{}`)},
	}

	var lines []string
	for _, e := range entries {
		d, _ := json.Marshal(e)
		lines = append(lines, string(d))
	}
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte(strings.Join(lines, "\n")+"\n"), 0644)

	cmd := NewLogCmd(&Runtime{ProjectDir: dir})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "e1") || !strings.Contains(out, "e2") {
		t.Errorf("expected entry IDs e1 and e2, got: %s", out)
	}
	if !strings.Contains(out, "state_transition") {
		t.Errorf("expected 'state_transition', got: %s", out)
	}
}

func TestLogCmd_EmptyLog(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte(""), 0644)

	cmd := NewLogCmd(&Runtime{ProjectDir: dir})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "No entries found") {
		t.Errorf("expected 'No entries found', got: %s", out)
	}
}

func TestLogCmd_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte("{invalid}\n"), 0644)

	cmd := NewLogCmd(&Runtime{ProjectDir: dir})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Error:") {
		t.Errorf("expected 'Error:', got: %s", out)
	}
}

func TestLogCmd_ManyEntries(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	var lines []string
	for i := 0; i < 15; i++ {
		e := types.EventLogEntry{
			EventID:   "entry-" + string(rune('a'+i)),
			EventType: types.EventStateTransition,
			Timestamp: time.Now(),
			Payload:   json.RawMessage(`{}`),
		}
		d, _ := json.Marshal(e)
		lines = append(lines, string(d))
	}
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte(strings.Join(lines, "\n")+"\n"), 0644)

	cmd := NewLogCmd(&Runtime{ProjectDir: dir})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	count := strings.Count(out, "\n")
	if count > 10 {
		t.Errorf("expected at most 10 entries, got %d lines", count)
	}
}
