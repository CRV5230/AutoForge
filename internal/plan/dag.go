package plan

import (
	"fmt"
	"sort"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/pkg/types"
)

// DAGBuilder constructs dependency-first task DAGs from spec handoff packets.
type DAGBuilder struct {
	MaxLevels       int
	CriticalPathMax int
}

// NewDAGBuilder creates a DAGBuilder with default limits.
func NewDAGBuilder() *DAGBuilder {
	return &DAGBuilder{
		MaxLevels:       4,
		CriticalPathMax: 10,
	}
}

// BuildDAG constructs a task DAG from a spec handoff packet using the
// Workstream/TaskCandidate pipeline:
//
//	Modules → workstreams, acceptance criteria → task candidates,
//	interfaces → cross-module dependencies, risks → spike/gated tasks,
//	merge similar candidates, split compound intents, validate structure.
func (b *DAGBuilder) BuildDAG(handoff *core.SpecHandoffPacket) (*types.TaskDAG, error) {
	if handoff == nil || len(handoff.Modules) == 0 {
		return nil, fmt.Errorf("spec handoff has no modules")
	}

	// Step 1: Create workstreams from modules
	workstreams := make(map[string]*Workstream)
	for _, mod := range handoff.Modules {
		workstreams[mod.Name] = &Workstream{ModuleName: mod.Name}
	}

	// Step 2: Acceptance criteria → task candidates
	for _, criterion := range handoff.AcceptanceCriteria {
		cand := candidateFromCriterion(criterion, handoff.Modules)
		ws := resolveWorkstream(workstreams, cand.ModuleArea)
		ws.Candidates = append(ws.Candidates, cand)
	}

	// Step 3: Each module gets impl + verify candidates
	for _, mod := range handoff.Modules {
		ws := workstreams[mod.Name]

		// Implementation candidate
		impl := TaskCandidate{
			Intent:       fmt.Sprintf("Implement %s: %s", mod.Name, mod.Purpose),
			ModuleArea:   mod.Name,
			SpecRef:      fmt.Sprintf("module:%s", mod.Name),
			Verification: fmt.Sprintf("go build ./internal/%s succeeds", mod.Name),
			RiskLevel:    "low",
			Interfaces:   mod.Interfaces,
		}
		ws.Candidates = append(ws.Candidates, impl)

		// Verify candidate if module has interfaces
		if len(mod.Interfaces) > 0 {
			verify := TaskCandidate{
				Intent:       fmt.Sprintf("Verify %s interfaces: %v", mod.Name, mod.Interfaces),
				ModuleArea:   mod.Name,
				SpecRef:      fmt.Sprintf("module:%s:interfaces", mod.Name),
				Verification: fmt.Sprintf("go test ./internal/%s passes", mod.Name),
				RiskLevel:    "low",
			}
			ws.Candidates = append(ws.Candidates, verify)
		}
	}

	// Step 4: Interfaces → cross-module dependencies (collected later as edges)
	crossModuleDeps := inferCrossModuleDeps(handoff)

	// Step 5: Risks → spike / gated / human-decision candidates
	for _, risk := range handoff.Risks {
		cand := candidateFromRisk(risk, handoff)
		// If the risk is vague/unresolved, create a spike task
		ws := findOrCreateWorkstream(workstreams, "risks")
		ws.Candidates = append(ws.Candidates, cand)
	}

	// Step 6: Merge candidates sharing same module + intent area + verification pattern
	for _, ws := range workstreams {
		ws.Candidates = mergeCandidates(ws.Candidates)
	}

	// Step 7: Split candidates with compound intents
	for _, ws := range workstreams {
		ws.Candidates = splitCandidates(ws.Candidates)
	}

	// Step 8: Convert candidates to Tasks and Edges
	tasks, _ := candidatesToTasks(workstreams)

	// Step 8a: Validate each task against the 8 rule checks (advisory only).
	for i := range tasks {
		pt := &PlanTask{
			Task:                   tasks[i],
			ReviewableDiffEstimate: 3,
			TestsIncluded:          true,
			IntentClarity:          "clear",
		}
		violations := ValidateTask(pt)
		for _, v := range violations {
			tasks[i].CompletionCheck = strings.TrimSpace(tasks[i].CompletionCheck + " [WARN: " + v + "]")
		}
	}

	edges := buildEdges(tasks, workstreams, crossModuleDeps, handoff)

	// Step 9: Validate DAG structure
	if _, err := topologicalSort(tasks, edges); err != nil {
		return nil, err
	}

	// Verify all dependencies reference existing tasks
	taskSet := make(map[string]bool)
	for _, t := range tasks {
		taskSet[t.ID] = true
	}
	for _, t := range tasks {
		for _, dep := range t.Dependencies {
			if !taskSet[dep] {
				return nil, fmt.Errorf("task %s depends on non-existent task %s", t.ID, dep)
			}
		}
	}

	// Topological sort
	topo, err := topologicalSort(tasks, edges)
	if err != nil {
		return nil, err
	}

	return &types.TaskDAG{
		Tasks:     tasks,
		Edges:     edges,
		TopoOrder: topo,
	}, nil
}

// ValidateDAG checks DAG structural properties by delegating to
// ValidateDAGConstraints and converting the result to a GateReport.
func (b *DAGBuilder) ValidateDAG(dag *types.TaskDAG) *types.GateReport {
	err := ValidateDAGConstraints(dag)
	if err != nil {
		return &types.GateReport{
			Result:     types.GateFAILED,
			HardBlocks: []types.HardBlock{{Name: "DAG Constraints", Passed: false, Evidence: fmt.Sprintf("FAILED (%v)", err), Enforcement: "hard"}},
		}
	}

	// Additional checks beyond basic constraints
	var checks []types.HardBlock

	// Depth check
	depth := CalculateDepth(dag)
	withinDepth := depth <= MaxDAGDepth
	checks = append(checks, types.HardBlock{
		Name:        "DAG Depth",
		Passed:      withinDepth,
		Evidence:    fmt.Sprintf("Depth %d (max %d)", depth, MaxDAGDepth),
		Enforcement: "hard",
	})

	// Critical path check
	_, cpLen := CriticalPath(dag)
	withinCP := cpLen <= MaxCriticalPath
	checks = append(checks, types.HardBlock{
		Name:        "Critical Path",
		Passed:      withinCP,
		Evidence:    fmt.Sprintf("Critical path %d (max %d)", cpLen, MaxCriticalPath),
		Enforcement: "hard",
	})

	// Overall result
	result := types.GateVERIFIED
	for _, c := range checks {
		if !c.Passed {
			result = types.GateFAILED
			break
		}
	}

	return &types.GateReport{
		Result:     result,
		HardBlocks: checks,
	}
}

// ActiveFrontier returns the first batch of runnable tasks by delegating
// to the topological ActiveFrontier, then converting IDs back to Task objects.
func (b *DAGBuilder) ActiveFrontier(dag *types.TaskDAG) ([]types.Task, error) {
	if dag == nil || len(dag.Tasks) == 0 {
		return nil, fmt.Errorf("DAG is empty")
	}

	// Collect completed task IDs
	var completed []string
	for _, t := range dag.Tasks {
		if t.Status == types.TaskCompleted {
			completed = append(completed, t.ID)
		}
	}

	// Delegate to topological ActiveFrontier (returns IDs)
	frontierIDs := ActiveFrontier(dag, completed)

	// Map IDs back to Task objects
	taskMap := make(map[string]types.Task, len(dag.Tasks))
	for _, t := range dag.Tasks {
		taskMap[t.ID] = t
	}

	var frontier []types.Task
	for _, id := range frontierIDs {
		if t, ok := taskMap[id]; ok {
			frontier = append(frontier, t)
		}
	}

	return frontier, nil
}

// ---------------------------------------------------------------------------
// Pipeline helpers used by BuildDAG
// ---------------------------------------------------------------------------

// candidateFromCriterion creates a TaskCandidate from an acceptance criterion.
func candidateFromCriterion(criterion string, modules []core.ModuleSpec) TaskCandidate {
	moduleName := matchModuleFromText(criterion, modules)
	return TaskCandidate{
		Intent:       fmt.Sprintf("Fulfill: %s", criterion),
		ModuleArea:   moduleName,
		SpecRef:      fmt.Sprintf("criterion:%s", criterion),
		Verification: fmt.Sprintf("Acceptance: %s", criterion),
		RiskLevel:    "low",
	}
}

// candidateFromRisk creates a TaskCandidate from a risk item.
func candidateFromRisk(risk string, handoff *core.SpecHandoffPacket) TaskCandidate {
	cand := TaskCandidate{
		Intent:    fmt.Sprintf("Mitigate risk: %s", risk),
		SpecRef:   fmt.Sprintf("risk:%s", risk),
		RiskLevel: "medium",
	}

	// Vague/unresolved risks → spike tasks
	isUnresolved := false
	for _, u := range handoff.Unresolved {
		if strings.Contains(strings.ToLower(u), strings.ToLower(risk)) {
			isUnresolved = true
			break
		}
	}
	if isUnresolved || isVagueRisk(risk) {
		cand.Intent = fmt.Sprintf("Spike: investigate %s", risk)
		cand.IsSpike = true
		cand.Verification = fmt.Sprintf("Write research notes on %s", risk)
		cand.RiskLevel = "high"
		return cand
	}

	// High-risk keywords → gated tasks
	if isHighRiskKeyword(risk) {
		cand.IsGated = true
		cand.RiskLevel = "high"
		cand.Verification = "Gate review passed"
		return cand
	}

	// Generic risk → human-decision task
	cand.IsHumanDecision = true
	cand.Verification = "Human decision received"
	return cand
}

// isVagueRisk returns true if the risk text suggests ambiguity.
func isVagueRisk(risk string) bool {
	lower := strings.ToLower(risk)
	vagueIndicators := []string{"unclear", "unknown", "vague", "uncertain", "?", "maybe", "possibly", "potential"}
	for _, ind := range vagueIndicators {
		if strings.Contains(lower, ind) {
			return true
		}
	}
	return false
}

// isHighRiskKeyword returns true if the risk text contains high-risk keywords.
func isHighRiskKeyword(risk string) bool {
	lower := strings.ToLower(risk)
	keywords := []string{"security", "data loss", "corruption", "auth", "permission", "concurrency", "race condition", "deadlock", "migration", "breaking change"}
	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// matchModuleFromText finds the module whose name or purpose best matches the text.
func matchModuleFromText(text string, modules []core.ModuleSpec) string {
	lower := strings.ToLower(text)
	for _, mod := range modules {
		if strings.Contains(lower, strings.ToLower(mod.Name)) {
			return mod.Name
		}
	}
	for _, mod := range modules {
		if mod.Purpose != "" && strings.Contains(lower, strings.ToLower(mod.Purpose)) {
			return mod.Name
		}
	}
	return "general"
}

// resolveWorkstream returns the workstream for moduleName, creating if needed.
func resolveWorkstream(workstreams map[string]*Workstream, moduleName string) *Workstream {
	if ws, ok := workstreams[moduleName]; ok {
		return ws
	}
	ws := &Workstream{ModuleName: moduleName}
	workstreams[moduleName] = ws
	return ws
}

// findOrCreateWorkstream gets or creates a workstream for the given module name.
func findOrCreateWorkstream(workstreams map[string]*Workstream, name string) *Workstream {
	if ws, ok := workstreams[name]; ok {
		return ws
	}
	ws := &Workstream{ModuleName: name}
	workstreams[name] = ws
	return ws
}

// inferCrossModuleDeps builds a map of module → list of modules it depends on
// based on Inputs/Outputs matching in the spec.
func inferCrossModuleDeps(handoff *core.SpecHandoffPacket) map[string][]string {
	deps := make(map[string][]string)
	for _, mod := range handoff.Modules {
		for _, input := range mod.Inputs {
			for _, other := range handoff.Modules {
				if other.Name == mod.Name {
					continue
				}
				for _, out := range other.Outputs {
					if out == input {
						deps[mod.Name] = append(deps[mod.Name], other.Name)
					}
				}
			}
		}
	}
	return deps
}

// mergeCandidates merges candidates that share the same intrinsic key
// (module + intent area + verification pattern).
func mergeCandidates(candidates []TaskCandidate) []TaskCandidate {
	if len(candidates) <= 1 {
		return candidates
	}

	groups := make(map[string][]TaskCandidate)
	for _, c := range candidates {
		key := c.intrinsicKey()
		groups[key] = append(groups[key], c)
	}

	var merged []TaskCandidate
	for _, group := range groups {
		// Use the first candidate as the representative
		rep := group[0]
		// Merge interfaces and spec refs
		seenSpecRef := make(map[string]bool)
		rep.SpecRef = mergeSpecRefs(group, seenSpecRef)
		rep.Interfaces = mergeInterfaces(group)
		merged = append(merged, rep)
	}
	return merged
}

// splitCandidates splits compound candidates into individual candidates.
func splitCandidates(candidates []TaskCandidate) []TaskCandidate {
	var result []TaskCandidate
	for _, c := range candidates {
		result = append(result, c.split()...)
	}
	return result
}

// candidatesToTasks converts TaskCandidates to types.Task and assigns IDs.
// High-risk tasks are front-loaded (processed first) to satisfy the
// readiness gate requirement that high-risk items appear early.
// Returns tasks and a map from module area to task IDs.
func candidatesToTasks(workstreams map[string]*Workstream) ([]types.Task, map[string][]string) {
	// Flatten candidates, ordering high-risk first
	type indexedCandidate struct {
		cand    TaskCandidate
		modName string
	}
	var flat []indexedCandidate
	for name, ws := range workstreams {
		for _, cand := range ws.Candidates {
			flat = append(flat, indexedCandidate{cand: cand, modName: name})
		}
	}

	// Sort: high-risk first, then medium, then low
	riskOrder := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.SliceStable(flat, func(i, j int) bool {
		ri := riskOrder[flat[i].cand.RiskLevel]
		rj := riskOrder[flat[j].cand.RiskLevel]
		if ri != rj {
			return ri < rj // high first
		}
		return flat[i].modName < flat[j].modName // tie-break: module name
	})

	var tasks []types.Task
	taskID := 1
	modTaskIDs := make(map[string][]string)

	for _, ic := range flat {
		cand := ic.cand
		modName := ic.modName
		id := fmt.Sprintf("T%d", taskID)
		taskID++

		riskLevel := cand.RiskLevel
		if riskLevel == "" {
			riskLevel = "low"
		}

		// Spike tasks have "spike" in their intent area
		intentPrefix := ""
		if cand.IsSpike {
			intentPrefix = "[SPIKE] "
		} else if cand.IsGated {
			intentPrefix = "[GATED] "
		} else if cand.IsHumanDecision {
			intentPrefix = "[DECISION] "
		}

		t := types.Task{
			ID:              id,
			Intent:          intentPrefix + cand.Intent,
			ModuleArea:      modName,
			Status:          types.TaskPending,
			CompletionCheck: cand.Verification,
			RiskLevel:       riskLevel,
			Reversible:      riskLevel != "high",
			SpecRef:         cand.SpecRef,
		}
		tasks = append(tasks, t)
		modTaskIDs[modName] = append(modTaskIDs[modName], id)
	}

	return tasks, modTaskIDs
}

// buildEdges creates dependency edges between tasks based on:
//   - Intra-module: verify depends on impl (within same module)
//   - Cross-module: from crossModuleDeps map
func buildEdges(tasks []types.Task, workstreams map[string]*Workstream, crossModuleDeps map[string][]string, handoff *core.SpecHandoffPacket) []types.Edge {
	var edges []types.Edge

	// Build ID map for task lookup
	taskByModule := make(map[string][]types.Task)
	for _, t := range tasks {
		taskByModule[t.ModuleArea] = append(taskByModule[t.ModuleArea], t)
	}

	// Intra-module edges: verify depends on impl
	for _, ws := range workstreams {
		modTasks := taskByModule[ws.ModuleName]
		var implID, verifyID string
		for _, t := range modTasks {
			if strings.Contains(t.Intent, "Implement") || strings.Contains(t.Intent, "Fulfill") || strings.Contains(t.Intent, "Mitigate") || isSpikeTask(t) {
				if implID == "" {
					implID = t.ID
				}
			}
			if strings.Contains(t.Intent, "Verify") {
				verifyID = t.ID
			}
		}
		if implID != "" && verifyID != "" {
			edges = append(edges, types.Edge{From: implID, To: verifyID, Type: "blocks"})
		}
	}

	// Cross-module edges
	for modName, depMods := range crossModuleDeps {
		modTasks := taskByModule[modName]
		for _, depMod := range depMods {
			depTasks := taskByModule[depMod]
			if len(depTasks) > 0 && len(modTasks) > 0 {
				// First task of dependent module depends on last task of dependency module
				edges = append(edges, types.Edge{
					From: depTasks[len(depTasks)-1].ID,
					To:   modTasks[0].ID,
					Type: "blocks",
				})
			}
		}
	}

	// Add dedup: skip duplicate edges
	seen := make(map[string]bool)
	var deduped []types.Edge
	for _, e := range edges {
		key := e.From + "->" + e.To
		if !seen[key] {
			seen[key] = true
			deduped = append(deduped, e)
		}
	}

	return deduped
}

// mergeSpecRefs combines spec refs from multiple candidates.
func mergeSpecRefs(group []TaskCandidate, seen map[string]bool) string {
	if len(group) == 1 {
		return group[0].SpecRef
	}
	var refs []string
	for _, c := range group {
		if c.SpecRef != "" && !seen[c.SpecRef] {
			seen[c.SpecRef] = true
			refs = append(refs, c.SpecRef)
		}
	}
	return strings.Join(refs, ", ")
}

// mergeInterfaces combines deduplicated interface names from multiple candidates.
func mergeInterfaces(group []TaskCandidate) []string {
	if len(group) == 1 {
		return group[0].Interfaces
	}
	seen := make(map[string]bool)
	var result []string
	for _, c := range group {
		for _, iface := range c.Interfaces {
			if !seen[iface] {
				seen[iface] = true
				result = append(result, iface)
			}
		}
	}
	return result
}

// isSpikeTask returns true if the task is a spike/research task.
func isSpikeTask(t types.Task) bool {
	return strings.HasPrefix(t.Intent, "[SPIKE]")
}

// topologicalSort implements Kahn's algorithm.
func topologicalSort(tasks []types.Task, edges []types.Edge) ([]string, error) {
	inDegree := make(map[string]int)
	adj := make(map[string][]string)

	for _, t := range tasks {
		inDegree[t.ID] = 0
	}

	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e.To)
		inDegree[e.To]++
	}

	var queue []string
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}

	var result []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)

		for _, neighbor := range adj[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(result) != len(tasks) {
		return nil, fmt.Errorf("DAG contains a cycle: %d tasks, %d sorted", len(tasks), len(result))
	}

	return result, nil
}

func computeDepth(dag *types.TaskDAG) int {
	if len(dag.Tasks) == 0 {
		return 0
	}
	depth := make(map[string]int)
	for _, t := range dag.Tasks {
		depth[t.ID] = 0
	}
	changed := true
	for changed {
		changed = false
		for _, e := range dag.Edges {
			if depth[e.To] < depth[e.From]+1 {
				depth[e.To] = depth[e.From] + 1
				changed = true
			}
		}
	}
	maxD := 0
	for _, d := range depth {
		if d > maxD {
			maxD = d
		}
	}
	return maxD
}

func criticalPath(dag *types.TaskDAG) int {
	return computeDepth(dag) + 1
}
