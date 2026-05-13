package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/memory"
	"github.com/autoforge/autoforge/pkg/types"
)

// Runtime consolidates all engine references for CLI command constructors.
//
// Path contract:
//   - ProjectDir/ProjectRoot is the user project root selected by --dir or cwd.
//   - AutoforgeDir is <project-root>/.autoforge.
//   - Stateful paths must be derived from helper methods after Cobra parses flags.
//
// Do not capture path strings in command constructors; persistent flags are not
// final until Run/RunE starts.
type Runtime struct {
	// ProjectDir is the raw persistent --dir flag value. Empty means cwd.
	ProjectDir string

	Machine        *core.Machine
	EventLog       core.EventLogger
	SpecEngine     core.SpecEngine
	PlanEngine     core.PlanEngine
	VerifyGateway  core.VerificationGateway
	ConfirmSurface core.ConfirmationSurface
	Version        string

	boundProjectRoot string
}

// ProjectRoot returns the absolute project root selected by --dir or cwd.
func (rt *Runtime) ProjectRoot() (string, error) {
	dir := rt.ProjectDir
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		dir = cwd
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return abs, nil
}

// AutoforgeDir returns <project-root>/.autoforge.
func (rt *Runtime) AutoforgeDir() (string, error) {
	root, err := rt.ProjectRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".autoforge"), nil
}

func (rt *Runtime) EventLogPath() (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "event.log"), nil
}

func (rt *Runtime) SpecPath() (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "spec.json"), nil
}

func (rt *Runtime) PlanPath() (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "plan.json"), nil
}

func (rt *Runtime) EvidenceDir() (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "evidence"), nil
}

func (rt *Runtime) RunsDir() (string, error) {
	dir, err := rt.AutoforgeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "runs"), nil
}

func (rt *Runtime) RunDir(runID string) (string, error) {
	dir, err := rt.RunsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, runID), nil
}

func (rt *Runtime) RunProjectionPath(runID string) (string, error) {
	dir, err := rt.RunDir(runID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "run.json"), nil
}

func (rt *Runtime) AttemptDir(runID string) (string, error) {
	dir, err := rt.RunDir(runID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "attempts"), nil
}

func (rt *Runtime) AttemptProjectionPath(runID, attemptID string) (string, error) {
	dir, err := rt.AttemptDir(runID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, attemptID+".json"), nil
}

func (rt *Runtime) RunEvidenceDir(runID string) (string, error) {
	dir, err := rt.RunDir(runID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "evidence"), nil
}

func (rt *Runtime) RecoveryProjectionPath(runID string) (string, error) {
	dir, err := rt.RunDir(runID)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "recovery.json"), nil
}

// LoadGateContext loads the persisted spec and plan from <project-root>/.autoforge.
// Missing files are not errors; callers still receive nil context so the gateway
// can report honest NOT_VERIFIED checks.
func (rt *Runtime) LoadGateContext() (*core.SpecHandoffPacket, *types.TaskDAG, error) {
	specPath, err := rt.SpecPath()
	if err != nil {
		return nil, nil, err
	}
	planPath, err := rt.PlanPath()
	if err != nil {
		return nil, nil, err
	}

	var handoff *core.SpecHandoffPacket
	if data, err := os.ReadFile(specPath); err == nil {
		var loaded core.SpecHandoffPacket
		if err := json.Unmarshal(data, &loaded); err != nil {
			return nil, nil, fmt.Errorf("load spec.json: %w", err)
		}
		handoff = &loaded
	} else if !os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("read spec.json: %w", err)
	}

	var dag *types.TaskDAG
	if data, err := os.ReadFile(planPath); err == nil {
		var loaded types.TaskDAG
		if err := json.Unmarshal(data, &loaded); err != nil {
			return nil, nil, fmt.Errorf("load plan.json: %w", err)
		}
		dag = &loaded
	} else if !os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("read plan.json: %w", err)
	}

	return handoff, dag, nil
}

// BindProjectRuntime rebinds the event log and machine to the parsed project root.
// If create is true, <project-root>/.autoforge is created before opening event.log.
// If create is false and .autoforge does not exist, the runtime remains usable with
// a nil EventLog and a fresh IDLE machine.
func (rt *Runtime) BindProjectRuntime(create bool) error {
	root, err := rt.ProjectRoot()
	if err != nil {
		return fmt.Errorf("resolve project root: %w", err)
	}
	autoforgeDir := filepath.Join(root, ".autoforge")

	if rt.boundProjectRoot == root && rt.Machine != nil {
		return nil
	}

	var eventLog core.EventLogger
	if create {
		if err := os.MkdirAll(autoforgeDir, 0755); err != nil {
			return fmt.Errorf("create .autoforge dir: %w", err)
		}
	}
	if info, err := os.Stat(autoforgeDir); err == nil && info.IsDir() {
		el, err := memory.NewEventLog(filepath.Join(autoforgeDir, "event.log"))
		if err != nil {
			return fmt.Errorf("open event log: %w", err)
		}
		eventLog = el
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("stat .autoforge dir: %w", err)
	}

	if closer, ok := rt.EventLog.(interface{ Close() error }); ok && rt.EventLog != eventLog {
		_ = closer.Close()
	}

	machine := core.NewMachine(eventLog)
	if rt.PlanEngine != nil {
		machine.SetPlanEngine(rt.PlanEngine)
	}
	if eventLog != nil {
		entries, err := eventLog.Replay("")
		if err != nil {
			return fmt.Errorf("replay event log: %w", err)
		}
		if len(entries) > 0 {
			if err := machine.Replay(entries); err != nil {
				return fmt.Errorf("replay machine: %w", err)
			}
		}
	}

	rt.EventLog = eventLog
	rt.Machine = machine
	rt.boundProjectRoot = root
	return nil
}

func (rt *Runtime) Close() error {
	if closer, ok := rt.EventLog.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}
