package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// Gateway implements the VerificationGateway interface for phase-gate verification.
// Each call to RunChecks evaluates up to 10 hard-block checks against the current
// project state and optional DAG.
type Gateway struct {
	// RootDir is the project root used for file-relative checks (README.md, go.mod,
	// .autoforge/event.log). When empty, os.Getwd() is used.
	RootDir string
	// EvidenceDir is the directory containing task completion evidence files.
	// When empty, ".autoforge/evidence/" under RootDir is used.
	EvidenceDir string
	// Handoff is the phase-gate handoff packet with acceptance criteria for
	// coverage gap detection (Check 7). When nil, the check is skipped.
	Handoff *Handoff
}

// Handoff represents a phase-gate handoff packet containing acceptance criteria
// that must be covered by task intents or completion checks.
type Handoff struct {
	AcceptanceCriteria []string `json:"acceptance_criteria"`
}

// RunChecks executes all 10 gate checks and returns an aggregate GateReport.
// Each check is now implemented as an exported function in binary_checks.go.
func (g *Gateway) RunChecks(dag *types.TaskDAG) *types.GateReport {
	root := g.RootDir
	if root == "" {
		root, _ = os.Getwd()
	}

	checks := []types.HardBlock{
		CheckTestFailure(root),
		CheckFileMissing(root),
		CheckDAGValid(dag),
		CheckLogIntegrity(root),
		CheckStateReplay(root),
		CheckEvidenceMissing(root, g.EvidenceDir),
		CheckCoverage(dag, g.Handoff),
		CheckTraceability(dag),
		CheckBuildFailure(root),
		CheckHumanDecisionRequired(root),
	}

	var drifts []types.AdvisoryFlag
	if dag == nil || len(dag.Tasks) == 0 {
		drifts = append(drifts, types.AdvisoryFlag{
			Name:        "No DAG loaded",
			Severity:    "medium",
			Description: "No task DAG available — drift detection skipped",
		})
	}
	drifts = append(drifts, generateAdvisoryFlags(dag, root)...)

	return AggregateResults(checks, drifts)
}

// --- Advisory flags ----------------------------------------------------------

// generateAdvisoryFlags produces up to 10 advisory flags assessing qualitative
// aspects of the project. These are non-blocking concerns appended to the
// GateReport alongside any existing drift detection flags.
func generateAdvisoryFlags(dag *types.TaskDAG, root string) []types.AdvisoryFlag {
	flags := []types.AdvisoryFlag{
		checkArchitectureDrift(root),
		checkModuleBoundaries(root),
		checkWeakAbstraction(root),
		checkSuspiciousComplexity(root),
		checkSecurityConcern(root),
		checkPerformanceRisk(root),
		{Name: "UX Concern", Severity: "low", Description: "Stub check — no UX review automated"},
		checkMaintainability(root),
		{Name: "Business Logic Ambiguity", Severity: "low", Description: "Stub check — no business logic ambiguity detection automated"},
		{Name: "Product Direction", Severity: "low", Description: "Stub check — product direction alignment not automated"},
	}
	return flags
}

func checkArchitectureDrift(root string) types.AdvisoryFlag {
	entries, err := os.ReadDir(root)
	if err != nil {
		return types.AdvisoryFlag{
			Name: "Architecture Drift", Severity: "medium",
			Description: "Could not read project root",
		}
	}

	expected := map[string]bool{
		"internal": true, "pkg": true, "cmd": true, "api": true,
		"web": true, "scripts": true, "deploy": true, "docs": true,
		"test": true, "hack": true, ".autoforge": true, ".claude": true, ".omc": true,
	}
	var unexpected []string
	for _, e := range entries {
		if e.IsDir() && !expected[e.Name()] && !strings.HasPrefix(e.Name(), ".") {
			unexpected = append(unexpected, e.Name())
		}
	}
	if len(unexpected) > 0 {
		return types.AdvisoryFlag{
			Name: "Architecture Drift", Severity: "medium",
			Description: fmt.Sprintf("Unexpected directories found: %s", strings.Join(unexpected, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Architecture Drift", Severity: "medium",
		Description: "No drift detected — all directories follow expected layout",
	}
}

func checkModuleBoundaries(root string) types.AdvisoryFlag {
	hasViolation := false
	filepath.Walk(filepath.Join(root, "pkg"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), `"github.com/autoforge/autoforge/internal/`) {
			hasViolation = true
			return filepath.SkipAll
		}
		return nil
	})
	if hasViolation {
		return types.AdvisoryFlag{
			Name: "Module Boundaries", Severity: "low",
			Description: "Possible cross-module imports detected (pkg -> internal)",
		}
	}
	return types.AdvisoryFlag{
		Name: "Module Boundaries", Severity: "low",
		Description: "No cross-module import violations detected",
	}
}

func checkWeakAbstraction(root string) types.AdvisoryFlag {
	found := false
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		lines := strings.Split(string(data), "\n")
		freq := make(map[string]int)
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if len(l) > 30 {
				freq[l]++
			}
		}
		for _, count := range freq {
			if count > 3 {
				found = true
				return filepath.SkipAll
			}
		}
		return nil
	})
	if found {
		return types.AdvisoryFlag{
			Name: "Weak Abstraction", Severity: "low",
			Description: "Duplicate code patterns suspected — repeated lines >30 chars detected",
		}
	}
	return types.AdvisoryFlag{
		Name: "Weak Abstraction", Severity: "low",
		Description: "No obvious duplicate code patterns detected",
	}
}

func checkSuspiciousComplexity(root string) types.AdvisoryFlag {
	var largeFiles []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		lines := strings.Count(string(data), "\n")
		if lines > 500 {
			rel, _ := filepath.Rel(root, path)
			largeFiles = append(largeFiles, rel)
		}
		return nil
	})
	if len(largeFiles) > 0 {
		return types.AdvisoryFlag{
			Name: "Suspicious Complexity", Severity: "medium",
			Description: fmt.Sprintf("Files exceeding 500 lines: %s", strings.Join(largeFiles, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Suspicious Complexity", Severity: "medium",
		Description: "No files exceed 500 lines",
	}
}

func checkSecurityConcern(root string) types.AdvisoryFlag {
	patterns := []string{"TODO.*security", "FIXME.*auth", "hardcoded"}
	var findings []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".yaml" && ext != ".yml" && ext != ".json" && ext != ".md" {
			return nil
		}
		data, _ := os.ReadFile(path)
		content := string(data)
		for _, pat := range patterns {
			if strings.Contains(content, pat) {
				rel, _ := filepath.Rel(root, path)
				findings = append(findings, rel)
			}
		}
		return nil
	})
	if len(findings) > 0 {
		return types.AdvisoryFlag{
			Name: "Security Concern", Severity: "high",
			Description: fmt.Sprintf("Potential security issues found in: %s", strings.Join(findings, "; ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Security Concern", Severity: "high",
		Description: "No obvious security concerns detected",
	}
}

func checkPerformanceRisk(root string) types.AdvisoryFlag {
	hasBenchmarks := false
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), "Benchmark") {
			hasBenchmarks = true
			return filepath.SkipAll
		}
		return nil
	})
	if !hasBenchmarks {
		return types.AdvisoryFlag{
			Name: "Performance Risk", Severity: "low",
			Description: "No benchmark files found — performance regression risk",
		}
	}
	return types.AdvisoryFlag{
		Name: "Performance Risk", Severity: "low",
		Description: "Benchmark files found",
	}
}

func checkMaintainability(root string) types.AdvisoryFlag {
	srcFiles := make(map[string]bool)
	testFiles := make(map[string]bool)
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		base := strings.TrimSuffix(rel, ".go")
		if strings.HasSuffix(rel, "_test.go") {
			testFiles[strings.TrimSuffix(base, "_test")] = true
		} else if !strings.Contains(rel, "vendor") && !strings.Contains(rel, "mock") {
			srcFiles[base] = true
		}
		return nil
	})
	var untested []string
	for f := range srcFiles {
		if !testFiles[f] {
			untested = append(untested, f+".go")
		}
	}
	if len(untested) > 0 {
		if len(untested) > 10 {
			untested = append(untested[:10], "...")
		}
		return types.AdvisoryFlag{
			Name: "Maintainability", Severity: "medium",
			Description: fmt.Sprintf("Files without tests: %s", strings.Join(untested, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Maintainability", Severity: "medium",
		Description: "All source files have corresponding tests",
	}
}

// --- Aggregate gate helpers ---------------------------------------------------

// SpecReadinessGate returns a GateReport with all 10 spec-readiness checks set to
// NOT_VERIFIED. Placeholder until the SpecEngine wires real validation.
func SpecReadinessGate() *types.GateReport {
	return notVerifiedReport("Spec Check")
}

// PlanReadinessGate returns a GateReport with all 10 plan-readiness checks set to
// NOT_VERIFIED. Placeholder until the PlanEngine wires real validation.
func PlanReadinessGate() *types.GateReport {
	return notVerifiedReport("Plan Check")
}

func notVerifiedReport(prefix string) *types.GateReport {
	blocks := make([]types.HardBlock, 10)
	for i := range blocks {
		blocks[i] = types.HardBlock{
			Name:   fmt.Sprintf("%s %d", prefix, i+1),
			Passed: false,
			Evidence: "NOT_VERIFIED",
		}
	}
	return &types.GateReport{
		Result:     types.GateNOTVERIFIED,
		HardBlocks: blocks,
	}
}
