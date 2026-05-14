package cli

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

//go:embed codex_templates/*
var codexTemplateFS embed.FS

type codexTemplateSpec struct {
	EmbedName  string
	OutputPath string
}

var codexTemplateSpecs = []codexTemplateSpec{
	{EmbedName: "codex_templates/plugin.json", OutputPath: ".codex-plugin/plugin.json"},
	{EmbedName: "codex_templates/plugin-readme.md", OutputPath: "README.md"},
	{EmbedName: "codex_templates/implementation-notes.md", OutputPath: "IMPLEMENTATION-NOTES.md"},
	{EmbedName: "codex_templates/skill.md", OutputPath: "skills/autoforge-operator/SKILL.md"},
	{EmbedName: "codex_templates/hooks-readme.md", OutputPath: "hooks/README.md"},
	{EmbedName: "codex_templates/hooks.json", OutputPath: "hooks.json"},
	{EmbedName: "codex_templates/hook-session-start.template.json", OutputPath: "hooks/session-start.template.json"},
	{EmbedName: "codex_templates/hook-user-prompt-submit.template.json", OutputPath: "hooks/user-prompt-submit.template.json"},
	{EmbedName: "codex_templates/hook-pre-tool-use.template.json", OutputPath: "hooks/pre-tool-use.template.json"},
	{EmbedName: "codex_templates/hook-post-tool-use.template.json", OutputPath: "hooks/post-tool-use.template.json"},
	{EmbedName: "codex_templates/hook-stop.template.json", OutputPath: "hooks/stop.template.json"},
	{EmbedName: "codex_templates/agent-planner.md", OutputPath: "agents/autoforge-planner.md"},
	{EmbedName: "codex_templates/agent-implementer.md", OutputPath: "agents/autoforge-implementer.md"},
	{EmbedName: "codex_templates/agent-verifier.md", OutputPath: "agents/autoforge-verifier.md"},
	{EmbedName: "codex_templates/agent-release-reviewer.md", OutputPath: "agents/autoforge-release-reviewer.md"},
}

type codexDoctorCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Path    string `json:"path,omitempty"`
}

type codexDoctorReport struct {
	OK       bool               `json:"ok"`
	Checks   []codexDoctorCheck `json:"checks"`
	Warnings []string           `json:"warnings,omitempty"`
}

func NewCodexCmd(rt *Runtime) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "codex",
		Short: "Scaffold and inspect Codex operator artifacts",
		Long: `Codex operator workflow helpers for AutoForge.

Scaffold writes a repo-local plugin package to an explicit destination.
Doctor performs read-only checks and never installs or mutates ~/.codex.`,
	}
	cmd.AddCommand(newCodexScaffoldCmd(rt))
	cmd.AddCommand(newCodexDoctorCmd(rt))
	return cmd
}

func newCodexScaffoldCmd(rt *Runtime) *cobra.Command {
	var outDir string
	var force bool
	var printNextSteps bool
	var allowCodexHomeOutput bool
	cmd := &cobra.Command{
		Use:   "scaffold",
		Short: "Scaffold the AutoForge Codex operator package",
		RunE: func(cmd *cobra.Command, args []string) error {
			if outDir == "" {
				return fmt.Errorf("--out is required")
			}
			version := strings.TrimSpace(rt.Version)
			if version == "" {
				version = "dev"
			}
			written, err := scaffoldCodexPackage(outDir, force, version, allowCodexHomeOutput)
			if err != nil {
				return err
			}
			cmd.Printf("Scaffolded AutoForge Codex package to %s\n", outDir)
			for _, path := range written {
				cmd.Printf("- %s\n", path)
			}
			if printNextSteps {
				cmd.Printf("\nNext steps:\n")
				cmd.Printf("1. Inspect %s manually before installation.\n", outDir)
				cmd.Printf("2. Copy the package into your Codex plugin/workflow location manually.\n")
				cmd.Printf("3. Roll back by deleting the scaffolded directory; no global Codex config was modified.\n")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&outDir, "out", "", "explicit output directory for the scaffolded package")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing output directory")
	cmd.Flags().BoolVar(&printNextSteps, "print-next-steps", true, "print manual install and rollback guidance")
	cmd.Flags().BoolVar(&allowCodexHomeOutput, "allow-codex-home-output", false, "allow writing directly under $HOME/.codex (dangerous; manual install only)")
	return cmd
}

func newCodexDoctorCmd(rt *Runtime) *cobra.Command {
	var pluginDir string
	var codexHome string
	var jsonOut bool
	var activeProbe bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Run read-only Codex environment checks",
		RunE: func(cmd *cobra.Command, args []string) error {
			report := runCodexDoctor(pluginDir, codexHome, activeProbe)
			if jsonOut {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(report)
			}
			for _, check := range report.Checks {
				label := strings.ToUpper(check.Status)
				if check.Path != "" {
					cmd.Printf("[%s] %s: %s (%s)\n", label, check.Name, check.Message, check.Path)
				} else {
					cmd.Printf("[%s] %s: %s\n", label, check.Name, check.Message)
				}
			}
			for _, warning := range report.Warnings {
				cmd.Printf("[WARN] %s\n", warning)
			}
			if report.OK {
				cmd.Println("Codex doctor completed without required failures.")
			} else {
				cmd.Println("Codex doctor found required failures; inspect the report above.")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&pluginDir, "plugin-dir", "", "plugin directory to inspect (default: current working directory)")
	cmd.Flags().StringVar(&codexHome, "codex-home", "", "optional Codex home path to inspect only; never created")
	cmd.Flags().BoolVar(&jsonOut, "json", false, "emit machine-readable JSON")
	cmd.Flags().BoolVar(&activeProbe, "active-probe", false, "execute the discovered codex binary for version/exec compatibility checks")
	return cmd
}

func scaffoldCodexPackage(outDir string, force bool, version string, allowCodexHomeOutput bool) ([]string, error) {
	cleanOut := filepath.Clean(outDir)
	if cleanOut == "." || cleanOut == "" {
		return nil, fmt.Errorf("--out must point to a destination directory")
	}
	if !allowCodexHomeOutput {
		if err := rejectCodexHomeOutput(cleanOut); err != nil {
			return nil, err
		}
	}
	if info, err := os.Stat(cleanOut); err == nil {
		if !force {
			return nil, fmt.Errorf("output directory already exists: %s (use --force to overwrite)", cleanOut)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("output path exists and is not a directory: %s", cleanOut)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("stat output directory: %w", err)
	}
	if err := os.MkdirAll(cleanOut, 0755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	written := make([]string, 0, len(codexTemplateSpecs))
	for _, spec := range codexTemplateSpecs {
		data, err := codexTemplateFS.ReadFile(spec.EmbedName)
		if err != nil {
			return nil, fmt.Errorf("read embedded template %s: %w", spec.EmbedName, err)
		}
		content := strings.ReplaceAll(string(data), "{{VERSION}}", version)
		target := filepath.Join(cleanOut, filepath.FromSlash(spec.OutputPath))
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return nil, fmt.Errorf("create parent dir for %s: %w", spec.OutputPath, err)
		}
		if err := os.WriteFile(target, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("write %s: %w", spec.OutputPath, err)
		}
		written = append(written, filepath.ToSlash(spec.OutputPath))
	}
	sort.Strings(written)
	return written, nil
}

func rejectCodexHomeOutput(outDir string) error {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return nil
	}
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}
	codexHome := filepath.Join(home, ".codex")
	absCodexHome, err := filepath.Abs(codexHome)
	if err != nil {
		return fmt.Errorf("resolve codex home: %w", err)
	}
	rel, err := filepath.Rel(absCodexHome, absOut)
	if err != nil {
		return nil
	}
	if rel == "." || (!strings.HasPrefix(rel, ".."+string(os.PathSeparator)) && rel != "..") {
		return fmt.Errorf("--out must not write inside %s without --allow-codex-home-output", absCodexHome)
	}
	return nil
}

func runCodexDoctor(pluginDir, codexHome string, activeProbe bool) codexDoctorReport {
	report := codexDoctorReport{}
	pluginDir = resolveDoctorPluginDir(pluginDir)
	report.Checks = append(report.Checks, checkCodexBinary(activeProbe))
	report.Checks = append(report.Checks, checkPluginManifest(pluginDir))
	report.Checks = append(report.Checks, checkHookTemplates(pluginDir))
	report.Checks = append(report.Checks, checkAgentPresets(pluginDir))
	report.Checks = append(report.Checks, checkAutoforgeExecutable())
	if codexHome != "" {
		report.Checks = append(report.Checks, checkCodexHome(codexHome))
	}
	for _, check := range report.Checks {
		if check.Status == "warn" {
			report.Warnings = append(report.Warnings, check.Name+": "+check.Message)
		}
		if check.Status == "fail" || (check.Status == "warn" && check.Name != "codex_home") {
			report.OK = false
		}
	}
	if len(report.Checks) == 0 {
		report.OK = false
	} else if !hasRequiredNonPassCodexCheck(report.Checks) {
		report.OK = true
	}
	return report
}

func hasRequiredNonPassCodexCheck(checks []codexDoctorCheck) bool {
	for _, check := range checks {
		if check.Status == "fail" || (check.Status == "warn" && check.Name != "codex_home") {
			return true
		}
	}
	return false
}

func resolveDoctorPluginDir(pluginDir string) string {
	if strings.TrimSpace(pluginDir) != "" {
		return pluginDir
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}

func checkCodexBinary(activeProbe bool) codexDoctorCheck {
	path, err := exec.LookPath("codex")
	if err != nil {
		return codexDoctorCheck{Name: "codex_cli", Status: "warn", Message: "codex not found in PATH", Path: "codex"}
	}
	if !activeProbe {
		return codexDoctorCheck{Name: "codex_cli", Status: "pass", Message: "codex found; active probe skipped", Path: path}
	}
	out, err := exec.Command(path, "--version").CombinedOutput()
	if err != nil {
		return codexDoctorCheck{Name: "codex_cli", Status: "warn", Message: fmt.Sprintf("codex --version failed: %v", err), Path: path}
	}
	check := codexDoctorCheck{Name: "codex_cli", Status: "pass", Message: strings.TrimSpace(string(out)), Path: path}
	if helpOut, err := exec.Command(path, "exec", "--help").CombinedOutput(); err == nil {
		if !bytes.Contains(helpOut, []byte("codex exec")) || !bytes.Contains(helpOut, []byte("[PROMPT]")) || !bytes.Contains(helpOut, []byte("--cd")) {
			check.Status = "warn"
			check.Message = check.Message + "; codex exec --help did not expose prompt/--cd contract"
		}
	}
	return check
}

func checkPluginManifest(pluginDir string) codexDoctorCheck {
	manifestPath := filepath.Join(pluginDir, ".codex-plugin", "plugin.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return codexDoctorCheck{Name: "plugin_manifest", Status: "fail", Message: err.Error(), Path: manifestPath}
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		return codexDoctorCheck{Name: "plugin_manifest", Status: "fail", Message: fmt.Sprintf("invalid JSON: %v", err), Path: manifestPath}
	}
	for _, key := range []string{"name", "version", "description", "skills", "interface"} {
		if _, ok := payload[key]; !ok {
			return codexDoctorCheck{Name: "plugin_manifest", Status: "fail", Message: "missing required field: " + key, Path: manifestPath}
		}
	}
	return codexDoctorCheck{Name: "plugin_manifest", Status: "pass", Message: "manifest parsed with required fields", Path: manifestPath}
}

func checkHookTemplates(pluginDir string) codexDoctorCheck {
	hookDir := filepath.Join(pluginDir, "hooks")
	hooksManifest := filepath.Join(pluginDir, "hooks.json")
	if data, err := os.ReadFile(hooksManifest); err != nil {
		return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: err.Error(), Path: hooksManifest}
	} else if !json.Valid(data) {
		return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: "invalid hooks.json", Path: hooksManifest}
	}
	required := []string{
		"README.md",
		"session-start.template.json",
		"user-prompt-submit.template.json",
		"pre-tool-use.template.json",
		"post-tool-use.template.json",
		"stop.template.json",
	}
	for _, name := range required {
		path := filepath.Join(hookDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: err.Error(), Path: path}
		}
		if name != "README.md" && !json.Valid(data) {
			return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: "invalid hook template JSON", Path: path}
		}
		if name != "README.md" && !strings.Contains(string(data), "autoforge") {
			return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: "template does not mention autoforge", Path: path}
		}
		if name != "README.md" && hookTemplateUsesMutatingGate(string(data)) {
			return codexDoctorCheck{Name: "hook_templates", Status: "fail", Message: "advisory hook calls event-log-mutating gate without --no-log", Path: path}
		}
	}
	return codexDoctorCheck{Name: "hook_templates", Status: "pass", Message: "hook templates exist and mention autoforge", Path: hookDir}
}

func hookTemplateUsesMutatingGate(template string) bool {
	if !strings.Contains(template, "autoforge") || !strings.Contains(template, "gate") {
		return false
	}
	if strings.Contains(template, "--no-log") {
		return false
	}
	return strings.Contains(template, "autoforge gate") ||
		strings.Contains(template, " gate ") ||
		strings.Contains(template, " gate\"") ||
		strings.Contains(template, " gate\\")
}

func checkAgentPresets(pluginDir string) codexDoctorCheck {
	agentDir := filepath.Join(pluginDir, "agents")
	required := []string{
		"autoforge-planner.md",
		"autoforge-implementer.md",
		"autoforge-verifier.md",
		"autoforge-release-reviewer.md",
	}
	for _, name := range required {
		path := filepath.Join(agentDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			return codexDoctorCheck{Name: "agent_presets", Status: "fail", Message: err.Error(), Path: path}
		}
		text := string(data)
		if !strings.Contains(strings.ToLower(text), "evidence") {
			return codexDoctorCheck{Name: "agent_presets", Status: "fail", Message: "preset missing evidence boundary", Path: path}
		}
	}
	return codexDoctorCheck{Name: "agent_presets", Status: "pass", Message: "agent presets exist with evidence language", Path: agentDir}
}

func checkAutoforgeExecutable() codexDoctorCheck {
	exe, err := os.Executable()
	if err != nil {
		return codexDoctorCheck{Name: "autoforge_binary", Status: "warn", Message: err.Error()}
	}
	info, err := os.Stat(exe)
	if err != nil {
		return codexDoctorCheck{Name: "autoforge_binary", Status: "warn", Message: err.Error(), Path: exe}
	}
	if info.Mode()&0111 == 0 {
		return codexDoctorCheck{Name: "autoforge_binary", Status: "warn", Message: "current executable is not marked executable", Path: exe}
	}
	return codexDoctorCheck{Name: "autoforge_binary", Status: "pass", Message: "current executable is present", Path: exe}
}

func checkCodexHome(codexHome string) codexDoctorCheck {
	if _, err := os.Stat(codexHome); err != nil {
		if os.IsNotExist(err) {
			return codexDoctorCheck{Name: "codex_home", Status: "warn", Message: "path absent; doctor did not create it", Path: codexHome}
		}
		return codexDoctorCheck{Name: "codex_home", Status: "warn", Message: err.Error(), Path: codexHome}
	}
	return codexDoctorCheck{Name: "codex_home", Status: "pass", Message: "path exists", Path: codexHome}
}

func listEmbeddedCodexTemplates() ([]string, error) {
	entries, err := fs.ReadDir(codexTemplateFS, "codex_templates")
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Name())
	}
	sort.Strings(paths)
	return paths, nil
}
