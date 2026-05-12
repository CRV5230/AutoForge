package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCmd(t *testing.T) {
	cmd := NewVersionCmd("1.2.3-test")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "autoforge version") {
		t.Errorf("expected 'autoforge version', got: %s", out)
	}
	if !strings.Contains(out, "1.2.3-test") {
		t.Errorf("expected '1.2.3-test', got: %s", out)
	}
}

func TestVersionCmd_DefaultVersion(t *testing.T) {
	cmd := NewVersionCmd("")
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.Run(cmd, nil)

	out := buf.String()
	if !strings.Contains(out, "autoforge version") {
		t.Errorf("expected 'autoforge version', got: %s", out)
	}
}
