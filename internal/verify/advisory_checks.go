package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// FlagStyleViolation checks for code style issues (e.g. trailing whitespace, tabs vs spaces).
func FlagStyleViolation(root string) types.AdvisoryFlag {
	var issues []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		content := string(data)
		if strings.Contains(content, "\t") && strings.Contains(content, "    ") {
			rel, _ := filepath.Rel(root, path)
			issues = append(issues, rel)
		}
		return nil
	})
	if len(issues) > 0 {
		return types.AdvisoryFlag{
			Name: "Style Violation", Severity: "low",
			Description: fmt.Sprintf("Mixed tabs/spaces in: %s", strings.Join(issues, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Style Violation", Severity: "low",
		Description: "No mixed indentation style violations detected",
	}
}

// FlagDocGap checks for exported symbols without doc comments.
func FlagDocGap(root string) types.AdvisoryFlag {
	var missing []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "func ") && i > 0 {
				upper := strings.ToUpper(trimmed[5:])
				if upper[0] >= 'A' && upper[0] <= 'Z' {
					prevLine := strings.TrimSpace(lines[i-1])
					if !strings.HasPrefix(prevLine, "//") {
						rel, _ := filepath.Rel(root, path)
						missing = append(missing, fmt.Sprintf("%s:%d", rel, i+1))
					}
				}
			}
		}
		return nil
	})
	if len(missing) > 0 {
		if len(missing) > 5 {
			missing = missing[:5]
		}
		return types.AdvisoryFlag{
			Name: "Doc Gap", Severity: "low",
			Description: fmt.Sprintf("Exported functions without doc comments: %s", strings.Join(missing, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Doc Gap", Severity: "low",
		Description: "No documentation gaps detected",
	}
}

// FlagTestGap checks for source files without corresponding test files.
func FlagTestGap(root string) types.AdvisoryFlag {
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
		if len(untested) > 5 {
			untested = untested[:5]
		}
		return types.AdvisoryFlag{
			Name: "Test Gap", Severity: "medium",
			Description: fmt.Sprintf("Files without tests: %s", strings.Join(untested, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Test Gap", Severity: "medium",
		Description: "All source files have corresponding test files",
	}
}

// FlagPerformanceConcern checks for performance anti-patterns like missing benchmarks.
func FlagPerformanceConcern(root string) types.AdvisoryFlag {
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
			Name: "Performance Concern", Severity: "low",
			Description: "No benchmark functions found — performance regression risk",
		}
	}
	return types.AdvisoryFlag{
		Name: "Performance Concern", Severity: "low",
		Description: "Benchmark functions present",
	}
}

// FlagSecurityAdvisory checks for security-related patterns in source files.
func FlagSecurityAdvisory(root string) types.AdvisoryFlag {
	findings := securityFindings(root)
	if len(findings) > 0 {
		return types.AdvisoryFlag{
			Name: "Security Advisory", Severity: "high",
			Description: fmt.Sprintf("Potential security issues in: %s", strings.Join(findings, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Security Advisory", Severity: "high",
		Description: "No obvious security concerns detected",
	}
}

var securityConcernPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\btodo\b\s*:?\s*security`),
	regexp.MustCompile(`(?i)\bfixme\b\s*:?\s*auth`),
	regexp.MustCompile(`(?i)hardcoded(?:[-_\s]+(?:password|secret|token|credential))?`),
	regexp.MustCompile(`(?i)\bpassword\b\s*[:=]\s*["'][^"']+["']`),
	regexp.MustCompile(`(?i)\b(?:secret|api[_-]?key|token)\b\s*[:=]\s*["'][^"']+["']`),
}

func securityFindings(root string) []string {
	findings := make(map[string]bool)
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if shouldSkipSecurityScanDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".go" && ext != ".yaml" && ext != ".yml" && ext != ".json" && ext != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		content := string(data)
		for _, pattern := range securityConcernPatterns {
			if pattern.MatchString(content) {
				rel, relErr := filepath.Rel(root, path)
				if relErr != nil {
					rel = path
				}
				findings[rel] = true
				break
			}
		}
		return nil
	})

	ordered := make([]string, 0, len(findings))
	for finding := range findings {
		ordered = append(ordered, finding)
	}
	sort.Strings(ordered)
	return ordered
}

func shouldSkipSecurityScanDir(name string) bool {
	switch name {
	case ".git", ".omx", ".autoforge", "vendor", "node_modules", "dist", "build":
		return true
	default:
		return false
	}
}

// FlagTechDebt checks for TODO/FIXME/HACK markers indicating technical debt.
func FlagTechDebt(root string) types.AdvisoryFlag {
	count := 0
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		content := string(data)
		count += strings.Count(content, "TODO")
		count += strings.Count(content, "FIXME")
		count += strings.Count(content, "HACK")
		return nil
	})
	if count > 0 {
		return types.AdvisoryFlag{
			Name: "Tech Debt", Severity: "medium",
			Description: fmt.Sprintf("Found %d TODO/FIXME/HACK markers", count),
		}
	}
	return types.AdvisoryFlag{
		Name: "Tech Debt", Severity: "medium",
		Description: "No TODO/FIXME/HACK markers found",
	}
}

// FlagComplexityWarning checks for files exceeding reasonable size limits.
func FlagComplexityWarning(root string) types.AdvisoryFlag {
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
			Name: "Complexity Warning", Severity: "medium",
			Description: fmt.Sprintf("Files exceeding 500 lines: %s", strings.Join(largeFiles, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Complexity Warning", Severity: "medium",
		Description: "No files exceed 500 lines",
	}
}

// FlagDuplicateFound checks for suspicious duplicate code patterns.
func FlagDuplicateFound(root string) types.AdvisoryFlag {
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
			Name: "Duplicate Found", Severity: "low",
			Description: "Duplicate code patterns suspected — repeated lines >30 chars detected",
		}
	}
	return types.AdvisoryFlag{
		Name: "Duplicate Found", Severity: "low",
		Description: "No obvious duplicate code patterns detected",
	}
}

// FlagIncompleteCommentary checks for functions with substantial logic but no inline comments.
func FlagIncompleteCommentary(root string) types.AdvisoryFlag {
	var incomplete []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		lines := strings.Split(string(data), "\n")
		longestNoComment := 0
		current := 0
		inFunc := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "func ") {
				inFunc = true
				current = 0
				continue
			}
			if inFunc && trimmed == "}" {
				inFunc = false
				if current > longestNoComment {
					longestNoComment = current
				}
				current = 0
				continue
			}
			if inFunc {
				if strings.HasPrefix(trimmed, "//") || trimmed == "" {
					current = 0
				} else {
					current++
				}
			}
		}
		if longestNoComment > 30 {
			rel, _ := filepath.Rel(root, path)
			incomplete = append(incomplete, fmt.Sprintf("%s (%d lines)", rel, longestNoComment))
		}
		return nil
	})
	if len(incomplete) > 0 {
		if len(incomplete) > 3 {
			incomplete = incomplete[:3]
		}
		return types.AdvisoryFlag{
			Name: "Incomplete Commentary", Severity: "low",
			Description: fmt.Sprintf("Functions with long uncommented blocks: %s", strings.Join(incomplete, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Incomplete Commentary", Severity: "low",
		Description: "Comments appear adequate",
	}
}

// FlagOptimizationOpportunity checks for patterns that suggest optimization potential.
func FlagOptimizationOpportunity(root string) types.AdvisoryFlag {
	var hints []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, _ := os.ReadFile(path)
		content := string(data)
		if strings.Contains(content, "for _, ") && strings.Contains(content, "append") {
			rel, _ := filepath.Rel(root, path)
			hints = append(hints, fmt.Sprintf("%s (loop+append pattern)", rel))
		}
		return nil
	})
	if len(hints) > 0 {
		if len(hints) > 3 {
			hints = hints[:3]
		}
		return types.AdvisoryFlag{
			Name: "Optimization Opportunity", Severity: "low",
			Description: fmt.Sprintf("Potential pre-allocation opportunities in: %s", strings.Join(hints, ", ")),
		}
	}
	return types.AdvisoryFlag{
		Name: "Optimization Opportunity", Severity: "low",
		Description: "No obvious optimization opportunities detected",
	}
}
