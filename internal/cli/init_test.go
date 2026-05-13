package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestInitCmd_DryRun(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	rt := &Runtime{ProjectDir: dir}
	cmd := NewInitCmd(rt)
	cmd.Flags().Set("dry-run", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dry run") {
		t.Errorf("expected 'Dry run', got: %s", out)
	}
}

func TestInitCmd_CreatesProjectDir(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	rt := &Runtime{ProjectDir: dir}
	cmd := NewInitCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Initialized") {
		t.Errorf("expected initialization message, got: %s", out)
	}

	if _, err := os.Stat(".autoforge/event.log"); os.IsNotExist(err) {
		t.Error("event.log was not created")
	}
	if _, err := os.Stat(".autoforge/config.yaml"); os.IsNotExist(err) {
		t.Error("config.yaml was not created")
	}
}

func TestInitCmd_AlreadyInitialized(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)

	rt := &Runtime{ProjectDir: dir}
	cmd := NewInitCmd(rt)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Already initialized") {
		t.Errorf("expected 'Already initialized', got: %s", out)
	}
}

func TestInitCmd_DryRun_WithExistingDir(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(orig)

	os.MkdirAll(".autoforge", 0755)
	os.WriteFile(".autoforge/event.log", []byte("old"), 0644)

	rt := &Runtime{ProjectDir: dir}
	cmd := NewInitCmd(rt)
	cmd.Flags().Set("dry-run", "true")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.RunE(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "Dry run") {
		t.Errorf("expected 'Dry run', got: %s", out)
	}
}
