package spec

import (
	"regexp"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// EntityType classifies the role of an extracted entity.
type EntityType int

const (
	EntityCore EntityType = iota
	EntitySupporting
	EntityExternal
)

func (et EntityType) String() string {
	switch et {
	case EntityCore:
		return "core"
	case EntitySupporting:
		return "supporting"
	case EntityExternal:
		return "external"
	default:
		return "unknown"
	}
}

// Confidence represents how certain the extraction is.
type Confidence int

const (
	ConfidenceExplicit   Confidence = iota // clearly stated in the text
	ConfidenceInferred                     // derived from context
	ConfidenceUnresolved                   // ambiguous or missing
)

func (c Confidence) String() string {
	switch c {
	case ConfidenceExplicit:
		return "explicit"
	case ConfidenceInferred:
		return "inferred"
	case ConfidenceUnresolved:
		return "unresolved"
	default:
		return "unknown"
	}
}

// ExtractionEvidence tags an entity with how it was extracted.
type ExtractionEvidence struct {
	SourceText string
	RuleName   string
	Confidence Confidence
}

// Entity represents a single concept extracted during the interview.
type Entity struct {
	Name          string
	Type          EntityType
	Fields        []string
	Relationships []string
	Evidence      ExtractionEvidence
}

// ExtractionResult represents entities and spec fields extracted from a single answer.
type ExtractionResult struct {
	Goal                string
	ModuleCandidates    []core.ModuleSpec
	InterfaceCandidates []string
	Risks               []string
	Assumptions         []string
	Criteria            []string
	Unresolved          []string
}

// QA records a single question-and-answer exchange.
type QA struct {
	Question string
	Answer   string
}

// InterviewEngine manages the deep interview process for spec generation.
type InterviewEngine struct {
	roundCount         int
	entities           []Entity
	convergence        bool
	previousEntities   []Entity
	previousGoal       string
	previousModules    int
	qaLog              []QA
	goal               string
	modules            []core.ModuleSpec
	acceptanceCriteria []string
	risks              []string
	assumptions        []string
	unresolved         []string
	lastExtraction     ExtractionResult
}

// sectionHeaderRe matches section headers like "Goal:", "Modules:", "Acceptance Criteria:", etc.
// Matches both standalone headers and headers with inline content on the same line.
var sectionHeaderRe = regexp.MustCompile(`(?m)^([A-Za-z][A-Za-z\s]*?):\s*`)

// goStructRe matches Go struct definitions like "type Xxx struct".
var goStructRe = regexp.MustCompile(`type\s+(\w+)\s+struct`)

// NewInterviewEngine creates a new InterviewEngine.
func NewInterviewEngine() *InterviewEngine {
	return &InterviewEngine{}
}

// Ask records a Q&A exchange, extracts entities, and checks for convergence.
// Returns true when convergence is detected.
func (ie *InterviewEngine) Ask(question, answer string) bool {
	ie.roundCount++
	ie.qaLog = append(ie.qaLog, QA{Question: question, Answer: answer})

	// Snapshot pre-round state for convergence comparison.
	prevGoal := ie.goal
	prevModules := len(ie.modules)
	ie.previousEntities = copyEntities(ie.entities)

	// Extract entities from the answer (simple heuristic extraction).
	ie.extractEntities(answer)

	// Non-interactive fallback: when question is empty (canned answers via stdin),
	// and no sections were parsed, apply heuristics for unstructured answers.
	if question == "" {
		ie.handleNonInteractiveAnswer(answer)
	}

	// Update spec fields based on answer content.
	ie.updateSpec(answer)

	// Check convergence: 2 consecutive rounds with no new P0/P1 entities,
	// no goal changes, and no new module boundaries.
	converged := ie.checkConvergence(prevGoal, prevModules)
	if converged {
		ie.convergence = true
	}

	return ie.convergence
}

// RunInterview returns the current spec as a SpecHandoffPacket.
// Satisfies the core.SpecEngine interface.
func (ie *InterviewEngine) RunInterview() (*core.SpecHandoffPacket, error) {
	return ie.HandoffPacket()
}

// ReadinessGate runs 8 readiness criteria against the spec and returns a GateReport.
// Satisfies the core.SpecEngine interface.
func (ie *InterviewEngine) ReadinessGate(spec *core.SpecHandoffPacket) *types.GateReport {
	return SpecReadinessGate(spec)
}

// HandoffPacket assembles the current interview state into a SpecHandoffPacket.
func (ie *InterviewEngine) HandoffPacket() (*core.SpecHandoffPacket, error) {
	return &core.SpecHandoffPacket{
		Goal:               ie.goal,
		Modules:            ie.modules,
		AcceptanceCriteria: ie.acceptanceCriteria,
		Risks:              ie.risks,
		Assumptions:        ie.assumptions,
		Unresolved:         ie.unresolved,
	}, nil
}

// RoundCount returns the number of interview rounds completed.
func (ie *InterviewEngine) RoundCount() int {
	return ie.roundCount
}

// Convergence returns whether the interview has converged.
func (ie *InterviewEngine) Convergence() bool {
	return ie.convergence
}

// Entities returns the current list of tracked entities.
func (ie *InterviewEngine) Entities() []Entity {
	return copyEntities(ie.entities)
}

// hasEntity checks if an entity with the given name already exists.
func (ie *InterviewEngine) hasEntity(name string) bool {
	for _, e := range ie.entities {
		if e.Name == name {
			return true
		}
	}
	return false
}

// addEntity appends an entity if one with the same name does not already exist.
func (ie *InterviewEngine) addEntity(e Entity) {
	if !ie.hasEntity(e.Name) {
		ie.entities = append(ie.entities, e)
	}
}

// metaAnswers are words that indicate end-of-input or boolean confirmations
// rather than spec content, when encountered in non-interactive mode.
var metaAnswers = map[string]bool{
	"done": true, "exit": true, "quit": true,
	"yes": true, "no": true, "y": true, "n": true,
}

// handleNonInteractiveAnswer applies heuristics when canned answers arrive without
// section headers (which is the norm for non-interactive stdin input). Without this,
// the section-based extractEntities parser places everything into Unresolved.
func (ie *InterviewEngine) handleNonInteractiveAnswer(answer string) {
	trimmed := strings.TrimSpace(answer)
	if trimmed == "" {
		return
	}
	if metaAnswers[strings.ToLower(trimmed)] {
		return
	}
	// Numeric answers like "2" or "3" are typically module counts; skip them.
	if len(trimmed) <= 2 && isNumeric(trimmed) {
		return
	}
	// If we still don't have a goal, use the first substantive answer.
	if ie.goal == "" {
		ie.goal = trimmed
		ie.modules = append(ie.modules, core.ModuleSpec{
			Name:    "main",
			Purpose: trimmed,
		})
		return
	}
	// Subsequent substantive answers become additional modules.
	if len(ie.modules) == 0 {
		ie.modules = append(ie.modules, core.ModuleSpec{
			Name:    "main",
			Purpose: ie.goal,
		})
	}
}

func isNumeric(s string) bool {
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return len(s) > 0
}

// HasBlockingAmbiguity returns true if the soft cap has been reached
// and there is still P0 ambiguity unresolved.
func (ie *InterviewEngine) HasBlockingAmbiguity() bool {
	if ie.roundCount < 20 {
		return false
	}
	// P0 ambiguity exists if goal is empty or no modules defined.
	return ie.goal == "" || len(ie.modules) == 0
}

// extractEntities performs deterministic heuristic extraction of entities from text.
// No NLP, no LLM calls — purely regex and string-based parsing.
func (ie *InterviewEngine) extractEntities(answer string) {
	result := ExtractionResult{}
	sections := parseSections(answer)

	for section, content := range sections {
		normalized := strings.ToLower(strings.TrimSpace(section))

		switch {
		case normalized == "goal":
			result.Goal = strings.TrimSpace(content)
			if result.Goal != "" {
				ie.addEntity(Entity{
					Name: result.Goal,
					Type: EntityCore,
					Evidence: ExtractionEvidence{
						SourceText: result.Goal,
						RuleName:   "section:goal",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "module"):
			items := parseListItems(content)
			for _, item := range items {
				mod := parseModuleSpec(item)
				result.ModuleCandidates = append(result.ModuleCandidates, mod)
				ie.addEntity(Entity{
					Name: mod.Name,
					Type: EntityCore,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:modules",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "component"):
			items := parseListItems(content)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntityCore,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:components",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "interface"):
			items := parseListItems(content)
			for _, item := range items {
				result.InterfaceCandidates = append(result.InterfaceCandidates, item)
				ie.addEntity(Entity{
					Name: item,
					Type: EntityExternal,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:interfaces",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "risk"):
			items := parseListItems(content)
			result.Risks = append(result.Risks, items...)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntitySupporting,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:risks",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "assumption"):
			items := parseListItems(content)
			result.Assumptions = append(result.Assumptions, items...)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntitySupporting,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:assumptions",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "acceptance") || strings.Contains(normalized, "criteria"):
			items := parseListItems(content)
			result.Criteria = append(result.Criteria, items...)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntitySupporting,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:acceptance_criteria",
						Confidence: ConfidenceExplicit,
					},
				})
			}

		case strings.Contains(normalized, "open question") || strings.Contains(normalized, "unresolved"):
			items := parseListItems(content)
			result.Unresolved = append(result.Unresolved, items...)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntitySupporting,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:open_questions",
						Confidence: ConfidenceUnresolved,
					},
				})
			}

		case strings.Contains(normalized, "non-goal"):
			// Non-goals are recorded but not treated as blocking entities.
			items := parseListItems(content)
			for _, item := range items {
				ie.addEntity(Entity{
					Name: item,
					Type: EntitySupporting,
					Evidence: ExtractionEvidence{
						SourceText: item,
						RuleName:   "section:non_goals",
						Confidence: ConfidenceExplicit,
					},
				})
			}
		}
	}

	// Extract Go struct names from the answer text.
	structMatches := goStructRe.FindAllStringSubmatch(answer, -1)
	for _, match := range structMatches {
		if len(match) >= 2 {
			structName := match[1]
			ie.addEntity(Entity{
				Name: structName,
				Type: EntityCore,
				Evidence: ExtractionEvidence{
					SourceText: match[0],
					RuleName:   "go_struct",
					Confidence: ConfidenceExplicit,
				},
			})
		}
	}

	// If no sections were parsed at all, treat the whole answer as unresolved.
	if len(sections) == 0 && len(structMatches) == 0 {
		trimmed := strings.TrimSpace(answer)
		if trimmed != "" {
			result.Unresolved = append(result.Unresolved, trimmed)
			ie.addEntity(Entity{
				Name: trimmed,
				Type: EntitySupporting,
				Evidence: ExtractionEvidence{
					SourceText: trimmed,
					RuleName:   "fallback:unresolved",
					Confidence: ConfidenceUnresolved,
				},
			})
		}
	}

	ie.lastExtraction = result
}

// parseSections splits text into named sections based on sectionHeaderRe.
// Returns a map of section name to content (trimmed).
func parseSections(text string) map[string]string {
	sections := make(map[string]string)

	// Find all section header positions.
	matches := sectionHeaderRe.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return sections
	}

	for i, match := range matches {
		// match[2:4] is the submatch for the capture group (section name).
		sectionName := text[match[2]:match[3]]

		// Content starts after the full match (which includes the colon and newline).
		contentStart := match[1]
		var contentEnd int
		if i+1 < len(matches) {
			contentEnd = matches[i+1][0]
		} else {
			contentEnd = len(text)
		}

		content := strings.TrimSpace(text[contentStart:contentEnd])
		sections[sectionName] = content
	}

	return sections
}

// parseListItems extracts individual items from section content.
// Supports: bullet lists (- or *), numbered lists (1. 2. etc), comma-separated values,
// and falls back to treating the entire content as a single item.
func parseListItems(content string) []string {
	if content == "" {
		return nil
	}

	// Check for bullet or numbered list patterns.
	hasBullets := false
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			hasBullets = true
			break
		}
		if matched, _ := regexp.MatchString(`^\d+\.\s`, trimmed); matched {
			hasBullets = true
			break
		}
	}

	if hasBullets {
		var items []string
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			// Strip bullet marker.
			if strings.HasPrefix(trimmed, "- ") {
				trimmed = strings.TrimPrefix(trimmed, "- ")
			} else if strings.HasPrefix(trimmed, "* ") {
				trimmed = strings.TrimPrefix(trimmed, "* ")
			} else if matched, _ := regexp.MatchString(`^\d+\.\s`, trimmed); matched {
				// Find the first space after the number.
				idx := strings.Index(trimmed, " ")
				if idx >= 0 {
					trimmed = strings.TrimSpace(trimmed[idx+1:])
				}
			}
			if trimmed != "" {
				items = append(items, trimmed)
			}
		}
		return items
	}

	// Try comma-separated values.
	if strings.Contains(content, ",") {
		parts := strings.Split(content, ",")
		var items []string
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				items = append(items, trimmed)
			}
		}
		// Only treat as comma-separated if we got multiple items.
		if len(items) > 1 {
			return items
		}
	}

	// Fallback: treat entire content as a single item.
	return []string{strings.TrimSpace(content)}
}

// parseModuleSpec attempts to parse a module description into a ModuleSpec.
// Expected formats:
//   - "module-name: purpose description"
//   - "module-name"
func parseModuleSpec(item string) core.ModuleSpec {
	parts := strings.SplitN(item, ":", 2)
	name := strings.TrimSpace(parts[0])
	purpose := ""
	if len(parts) > 1 {
		purpose = strings.TrimSpace(parts[1])
	}
	return core.ModuleSpec{
		Name:    name,
		Purpose: purpose,
		Inputs:  []string{},
		Outputs: []string{},
	}
}

// updateSpec processes answer content to populate spec fields.
// Calls extractEntities to get a SpecDelta, then merges idempotently (no duplicates).
func (ie *InterviewEngine) updateSpec(answer string) {
	extracted := ie.lastExtraction

	// Merge Goal: only update if non-empty and changed.
	if extracted.Goal != "" {
		ie.goal = extracted.Goal
	}

	// Merge module candidates (idempotent: no duplicate names).
	for _, mod := range extracted.ModuleCandidates {
		found := false
		for _, existing := range ie.modules {
			if strings.EqualFold(existing.Name, mod.Name) {
				found = true
				// Update purpose if the new one is more specific.
				if mod.Purpose != "" && existing.Purpose == "" {
					for i := range ie.modules {
						if strings.EqualFold(ie.modules[i].Name, mod.Name) {
							ie.modules[i].Purpose = mod.Purpose
							break
						}
					}
				}
				break
			}
		}
		if !found {
			ie.modules = append(ie.modules, mod)
		}
	}

	// Merge acceptance criteria (idempotent: no duplicates).
	for _, ac := range extracted.Criteria {
		if !stringInSlice(ie.acceptanceCriteria, ac) {
			ie.acceptanceCriteria = append(ie.acceptanceCriteria, ac)
		}
	}

	// Merge risks (idempotent: no duplicates).
	for _, r := range extracted.Risks {
		if !stringInSlice(ie.risks, r) {
			ie.risks = append(ie.risks, r)
		}
	}

	// Merge assumptions (idempotent: no duplicates).
	for _, a := range extracted.Assumptions {
		if !stringInSlice(ie.assumptions, a) {
			ie.assumptions = append(ie.assumptions, a)
		}
	}

	// Merge unresolved items (idempotent: no duplicates).
	for _, u := range extracted.Unresolved {
		if !stringInSlice(ie.unresolved, u) {
			ie.unresolved = append(ie.unresolved, u)
		}
	}
}

// stringInSlice checks if a string exists in a slice (case-sensitive).
func stringInSlice(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// entityStable checks if the entity list is unchanged between rounds.
func (ie *InterviewEngine) entityStable() bool {
	if len(ie.entities) != len(ie.previousEntities) {
		return false
	}
	for i := range ie.entities {
		if ie.entities[i].Name != ie.previousEntities[i].Name ||
			ie.entities[i].Type != ie.previousEntities[i].Type {
			return false
		}
	}
	return true
}

// checkConvergence determines whether the interview has converged.
func (ie *InterviewEngine) checkConvergence(prevGoal string, prevModules int) bool {
	if ie.roundCount < 2 {
		return false
	}
	goalUnchanged := ie.goal == prevGoal
	modulesUnchanged := len(ie.modules) == prevModules
	entitiesStable := ie.entityStable()

	return goalUnchanged && modulesUnchanged && entitiesStable
}

// copyEntities returns a deep copy of the entity slice.
func copyEntities(src []Entity) []Entity {
	dst := make([]Entity, len(src))
	copy(dst, src)
	return dst
}
