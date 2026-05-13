package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

func TestMemoryCmd_NoLog(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	cmd := NewMemoryCmd(&Runtime{ProjectDir: dir})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("expected 'NOT VERIFIED', got: %s", out)
	}
}

func TestMemoryCmd_EmptyLog(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte{}, 0644)

	cmd := NewMemoryCmd(&Runtime{ProjectDir: dir})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("expected 'NOT VERIFIED', got: %s", out)
	}
}

func TestMemoryCmd_ValidChain(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	entry1 := types.EventLogEntry{
		EventID:   "e1",
		EventType: types.EventStateTransition,
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{}`),
	}
	d1, _ := json.Marshal(entry1)
	h1 := sha256.Sum256(d1)
	entry1.Checksum = hex.EncodeToString(h1[:])
	d1w, _ := json.Marshal(entry1)

	entry2 := types.EventLogEntry{
		EventID:   "e2",
		EventType: types.EventTaskDispatched,
		Timestamp: time.Now(),
		Payload:   json.RawMessage(`{}`),
		PrevHash:  entry1.Checksum,
	}
	d2, _ := json.Marshal(entry2)
	h2 := sha256.Sum256(d2)
	entry2.Checksum = hex.EncodeToString(h2[:])
	d2w, _ := json.Marshal(entry2)

	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte(string(d1w)+"\n"+string(d2w)+"\n"), 0644)

	cmd := NewMemoryCmd(&Runtime{ProjectDir: dir})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "OK") {
		t.Errorf("expected 'OK', got: %s", out)
	}
}

func TestMemoryCmd_TamperedChain(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	entry1 := types.EventLogEntry{EventID: "e1", EventType: types.EventStateTransition, Timestamp: time.Now(), Payload: json.RawMessage(`{}`), Checksum: "bad1"}
	entry2 := types.EventLogEntry{EventID: "e2", EventType: types.EventTaskDispatched, Timestamp: time.Now(), Payload: json.RawMessage(`{}`), PrevHash: "mismatch", Checksum: "bad2"}

	d1w, _ := json.Marshal(entry1)
	d2w, _ := json.Marshal(entry2)
	os.WriteFile(filepath.Join(".autoforge", "event.log"), []byte(string(d1w)+"\n"+string(d2w)+"\n"), 0644)

	cmd := NewMemoryCmd(&Runtime{ProjectDir: dir})
	checkCmd := cmd.Commands()[0]
	buf := new(bytes.Buffer)
	checkCmd.SetOut(buf)
	checkCmd.RunE(checkCmd, nil)

	out := buf.String()
	if !strings.Contains(out, "NOT VERIFIED") {
		t.Errorf("expected 'NOT VERIFIED', got: %s", out)
	}
}
