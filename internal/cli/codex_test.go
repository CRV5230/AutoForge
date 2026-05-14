package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCodexScaffoldRequiresOut(t *testing.T) {
	cmd := NewRootCmd(&Runtime{Version: "test"})
	cmd.SetArgs([]string{"codex", "scaffold"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "--out is required") {
		t.Fatalf("Execute error = %v, want missing --out", err)
	}
}

func TestCodexScaffoldCreatesPackageAndDoesNotWriteHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	outDir := filepath.Join(t.TempDir(), "plugin")

	cmd := NewRootCmd(&Runtime{Version: "0.6.0-test"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"codex", "scaffold", "--out", outDir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute: %v\n%s", err, buf.String())
	}

	for _, rel := range []string{
		".codex-plugin/plugin.json",
		"skills/autoforge-operator/SKILL.md",
		"hooks/session-start.template.sh",
		"hooks/stop.template.sh",
		"agents/autoforge-release-reviewer.md",
	} {
		if _, err := os.Stat(filepath.Join(outDir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("missing scaffolded file %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".codex")); !os.IsNotExist(err) {
		t.Fatalf("scaffold unexpectedly mutated HOME/.codex: %v", err)
	}
}

func TestCodexScaffoldRefusesOverwriteWithoutForce(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "plugin")
	if _, err := scaffoldCodexPackage(outDir, false, "test"); err != nil {
		t.Fatalf("first scaffold: %v", err)
	}
	if _, err := scaffoldCodexPackage(outDir, false, "test"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("second scaffold error = %v, want overwrite refusal", err)
	}
	if _, err := scaffoldCodexPackage(outDir, true, "test"); err != nil {
		t.Fatalf("force scaffold: %v", err)
	}
}

func TestCodexDoctorValidatesScaffoldOutputAndDoesNotCreateCodexHome(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "plugin")
	if _, err := scaffoldCodexPackage(outDir, false, "test"); err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	binDir := t.TempDir()
	codexPath := filepath.Join(binDir, "codex")
	if runtime.GOOS == "windows" {
		codexPath += ".bat"
	}
	if err := os.WriteFile(codexPath, []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo codex-cli-test 9.9.9; exit 0; fi\nif [ \"$1\" = \"exec\" ] && [ \"$2\" = \"--help\" ]; then echo 'Usage: codex exec --task <task>'; exit 0; fi\necho ok\n"), 0755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("shell-script codex stub is unix-only")
	}
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+oldPath)

	codexHome := filepath.Join(t.TempDir(), "codex-home")
	cmd := NewRootCmd(&Runtime{Version: "test"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"codex", "doctor", "--plugin-dir", outDir, "--codex-home", codexHome, "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("doctor execute: %v\n%s", err, buf.String())
	}
	var report codexDoctorReport
	if err := json.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatalf("doctor JSON: %v\n%s", err, buf.String())
	}
	if !report.OK {
		t.Fatalf("report.OK = false, want true: %s", buf.String())
	}
	if _, err := os.Stat(codexHome); !os.IsNotExist(err) {
		t.Fatalf("doctor unexpectedly created codex home: %v", err)
	}
}

func TestCodexDoctorMissingCodexReportsDiagnostic(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "plugin")
	if _, err := scaffoldCodexPackage(outDir, false, "test"); err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	cmd := NewRootCmd(&Runtime{Version: "test"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"codex", "doctor", "--plugin-dir", outDir, "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("doctor execute: %v\n%s", err, buf.String())
	}
	var report codexDoctorReport
	if err := json.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatalf("doctor JSON: %v\n%s", err, buf.String())
	}
	if report.OK {
		t.Fatalf("report.OK = true, want false when codex is missing: %s", buf.String())
	}
	if len(report.Warnings) == 0 || !strings.Contains(strings.Join(report.Warnings, "\n"), "codex_cli") {
		t.Fatalf("warnings = %v, want codex missing diagnostic", report.Warnings)
	}
}

func TestCodexScaffoldBuiltBinaryWorksOutsideRepo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary build smoke in short mode")
	}
	moduleRoot := findModuleRoot(t)
	binPath := filepath.Join(t.TempDir(), "autoforge")
	build := exec.Command("go", "build", "-o", binPath, "./cmd/autoforge")
	build.Dir = moduleRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	outsideRepo := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "plugin-outside")
	cmd := exec.Command(binPath, "codex", "scaffold", "--out", outDir)
	cmd.Dir = outsideRepo
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("binary scaffold: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(outDir, ".codex-plugin", "plugin.json")); err != nil {
		t.Fatalf("missing scaffolded manifest from built binary: %v", err)
	}
}

func TestCodexScaffoldArtifactsDeclareReleaseBoundaryAndAvoidOMX(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "plugin")
	if _, err := scaffoldCodexPackage(outDir, false, "test"); err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	releaseReviewer := mustReadFile(t, filepath.Join(outDir, "agents", "autoforge-release-reviewer.md"))
	if !strings.Contains(strings.ToLower(releaseReviewer), "tests green is not release approval") {
		t.Fatalf("release reviewer preset missing release boundary: %s", releaseReviewer)
	}
	if !strings.Contains(strings.ToLower(releaseReviewer), "human decision") || !strings.Contains(strings.ToLower(releaseReviewer), "release status") {
		t.Fatalf("release reviewer preset missing human decision/release status boundary: %s", releaseReviewer)
	}
	stopTemplate := mustReadFile(t, filepath.Join(outDir, "hooks", "stop.template.sh"))
	if strings.Contains(stopTemplate, ".omx") {
		t.Fatalf("stop template unexpectedly references .omx: %s", stopTemplate)
	}
}

func TestRootRegistersCodexCommand(t *testing.T) {
	cmd := NewRootCmd(&Runtime{Version: "test"})
	child, _, err := cmd.Find([]string{"codex"})
	if err != nil {
		t.Fatalf("Find codex: %v", err)
	}
	if child == nil || child.Name() != "codex" {
		t.Fatalf("codex command not registered")
	}
}

func TestEmbeddedCodexTemplatesPresent(t *testing.T) {
	files, err := listEmbeddedCodexTemplates()
	if err != nil {
		t.Fatalf("listEmbeddedCodexTemplates: %v", err)
	}
	if len(files) < 5 {
		t.Fatalf("embedded template count = %d, want >= 5", len(files))
	}
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func findModuleRoot(t *testing.T) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	cur := cwd
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(cur, "go.mod")); err == nil {
			return cur
		}
		next := filepath.Dir(cur)
		if next == cur {
			break
		}
		cur = next
	}
	t.Fatalf("could not find module root from %s", cwd)
	return ""
}
