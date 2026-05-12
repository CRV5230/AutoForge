package plan

import "strings"

// Workstream groups task candidates by module area.
type Workstream struct {
	ModuleName string
	Candidates []TaskCandidate
}

// TaskCandidate is a pre-validation task with traceability fields.
// It is merged and split before being promoted to types.Task.
type TaskCandidate struct {
	Intent          string   // derived intent string
	ModuleArea      string   // owning module
	SpecRef         string   // traceability back to spec
	Verification    string   // completion check string
	RiskLevel       string   // "low", "medium", "high"
	Interfaces      []string // cross-module interface names
	IsSpike         bool     // indicates a spike/research task
	IsGated         bool     // requires manual gate approval
	IsHumanDecision bool     // requires human decision
}

// intrinsicKey returns a merge key for candidates sharing the same module,
// intent area, verification pattern, and spec reference prefix.
// Criteria-based candidates (SpecRef starting with "criterion:") are never
// merged with each other because each represents a distinct requirement.
func (c TaskCandidate) intrinsicKey() string {
	base := c.ModuleArea + "|" + intentArea(c.Intent) + "|" + verificationPattern(c.Verification)
	// Criteria candidates each get their own key to prevent merging
	if strings.HasPrefix(c.SpecRef, "criterion:") {
		return base + "|" + c.SpecRef
	}
	return base
}

// intentArea extracts the coarse intent area from a candidate intent string.
// e.g. "Implement core state machine" → "impl", "Migrate database" → "migration"
func intentArea(intent string) string {
	lower := strings.ToLower(strings.TrimSpace(intent))
	switch {
	case strings.HasPrefix(lower, "implement"), strings.HasPrefix(lower, "add"):
		return "impl"
	case strings.HasPrefix(lower, "migrate"), strings.HasPrefix(lower, "convert"):
		return "migration"
	case strings.HasPrefix(lower, "refactor"):
		return "refactor"
	case strings.HasPrefix(lower, "test"), strings.HasPrefix(lower, "verify"):
		return "verify"
	case strings.HasPrefix(lower, "spike"), strings.HasPrefix(lower, "research"):
		return "spike"
	case strings.HasPrefix(lower, "document"):
		return "docs"
	case strings.HasPrefix(lower, "security"), strings.HasPrefix(lower, "harden"):
		return "security"
	default:
		return "general"
	}
}

// verificationPattern extracts the pattern from a verification/completion check.
func verificationPattern(verification string) string {
	lower := strings.ToLower(strings.TrimSpace(verification))
	switch {
	case strings.Contains(lower, "go build"):
		return "build"
	case strings.Contains(lower, "go test"):
		return "test"
	case strings.Contains(lower, "go vet"):
		return "vet"
	case strings.Contains(lower, "review"), strings.Contains(lower, "human"):
		return "review"
	case strings.Contains(lower, "lint"):
		return "lint"
	default:
		if verification == "" {
			return "none"
		}
		return "custom"
	}
}

// isCompound checks whether the candidate intent mixes different
// intent areas that should be split.
func (c TaskCandidate) isCompound() bool {
	lower := strings.ToLower(c.Intent)
	indicators := 0
	if strings.Contains(lower, " and ") {
		indicators++
	}
	if strings.Contains(lower, " + ") {
		indicators++
	}
	return indicators > 0
}

// split splits a compound candidate into separate candidates when the
// intent mixes different areas (impl+migration, impl+security, etc.).
func (c TaskCandidate) split() []TaskCandidate {
	if !c.isCompound() {
		return []TaskCandidate{c}
	}

	// Split on " and " or " + "
	lower := strings.ToLower(c.Intent)
	var parts []string
	if strings.Contains(lower, " and ") {
		parts = strings.Split(c.Intent, " and ")
	} else if strings.Contains(lower, " + ") {
		parts = strings.Split(c.Intent, " + ")
	}

	var result []TaskCandidate
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		result = append(result, TaskCandidate{
			Intent:          p,
			ModuleArea:      c.ModuleArea,
			SpecRef:         c.SpecRef,
			Verification:    c.Verification,
			RiskLevel:       c.RiskLevel,
			Interfaces:      c.Interfaces,
			IsSpike:         c.IsSpike,
			IsGated:         c.IsGated,
			IsHumanDecision: c.IsHumanDecision,
		})
	}
	return result
}
