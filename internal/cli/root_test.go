package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/plan"
	"github.com/autoforge/autoforge/internal/spec"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
)

func TestRootDirFlag_InitUsesDisposableProjectRoot(t *testing.T) {
	repoLikeCWD := t.TempDir()
	projectRoot := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(repoLikeCWD); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)

	rt := newRootDirTestRuntime()
	cmd := NewRootCmd(rt)
	cmd.SetArgs([]string{"--dir", projectRoot, "init"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute init: %v", err)
	}

	if _, err := os.Stat(filepath.Join(projectRoot, ".autoforge", "event.log")); err != nil {
		t.Fatalf("expected disposable project event log: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoLikeCWD, ".autoforge")); !os.IsNotExist(err) {
		t.Fatalf("repo-local .autoforge should not exist after --dir init, err=%v", err)
	}
}

func TestRootDirFlag_RunAndStatusBindParsedRoot(t *testing.T) {
	repoLikeCWD := t.TempDir()
	projectRoot := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(repoLikeCWD); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(orig)

	initCmd := NewRootCmd(newRootDirTestRuntime())
	initCmd.SetArgs([]string{"--dir", projectRoot, "init"})
	if err := initCmd.Execute(); err != nil {
		t.Fatalf("execute init: %v", err)
	}
	planPath := filepath.Join(projectRoot, ".autoforge", "plan.json")
	if err := os.WriteFile(planPath, []byte(`{"tasks":[{"id":"T1","intent":"root-bound task","status":0}],"edges":[]}`), 0644); err != nil {
		t.Fatalf("write test plan: %v", err)
	}

	runCmd := NewRootCmd(newRootDirTestRuntime())
	runCmd.SetArgs([]string{"--dir", projectRoot, "run", "--max-tasks", "1"})
	if err := runCmd.Execute(); err != nil {
		t.Fatalf("execute run: %v", err)
	}

	logPath := filepath.Join(projectRoot, ".autoforge", "event.log")
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read disposable event log: %v", err)
	}
	if !strings.Contains(string(data), string(types.EventStateTransition)) {
		t.Fatalf("expected state transition in disposable event log, got %s", string(data))
	}
	if _, err := os.Stat(filepath.Join(projectRoot, ".autoforge", "evidence", "T1.json")); err != nil {
		t.Fatalf("expected disposable evidence file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoLikeCWD, ".autoforge")); !os.IsNotExist(err) {
		t.Fatalf("repo-local .autoforge should not exist after --dir run, err=%v", err)
	}

	statusCmd := NewRootCmd(newRootDirTestRuntime())
	buf := new(bytes.Buffer)
	statusCmd.SetOut(buf)
	statusCmd.SetArgs([]string{"--dir", projectRoot, "status"})
	if err := statusCmd.Execute(); err != nil {
		t.Fatalf("execute status: %v", err)
	}
	if !strings.Contains(buf.String(), "Status: RUNNING") {
		t.Fatalf("expected status replay from disposable event log, got %q", buf.String())
	}
}

func newRootDirTestRuntime() *Runtime {
	planEngine := plan.NewDAGBuilder()
	machine := core.NewMachine(nil)
	machine.SetPlanEngine(planEngine)
	return &Runtime{
		Machine:        machine,
		SpecEngine:     spec.NewInterviewEngine(),
		PlanEngine:     planEngine,
		VerifyGateway:  &verify.Gateway{},
		ConfirmSurface: &confirm.Surface{Tracker: confirm.NewQualityTracker()},
		Version:        "test",
	}
}
