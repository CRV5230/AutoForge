package spec

import (
	"github.com/autoforge/autoforge/internal/core"
)

// Landscape represents the projected project landscape derived from a spec handoff.
type Landscape struct {
	Goal       string
	Modules    []core.ModuleSpec
	Interfaces []string
	Risks      []string
	Milestones []string
}

// SpecDelta captures the differences between two SpecHandoffPackets.
type SpecDelta struct {
	Added   []string
	Removed []string
	Changed []string
}

// BuildLandscape constructs a Landscape from a SpecHandoffPacket.
func BuildLandscape(handoff *core.SpecHandoffPacket) *Landscape {
	ls := &Landscape{
		Goal:       handoff.Goal,
		Modules:    handoff.Modules,
		Interfaces: make([]string, 0),
		Risks:      handoff.Risks,
		Milestones: make([]string, 0),
	}

	// Collect all interfaces from modules.
	seen := make(map[string]bool)
	for _, mod := range handoff.Modules {
		for _, iface := range mod.Interfaces {
			if !seen[iface] {
				ls.Interfaces = append(ls.Interfaces, iface)
				seen[iface] = true
			}
		}
	}

	// Derive milestones from acceptance criteria.
	for _, ac := range handoff.AcceptanceCriteria {
		ls.Milestones = append(ls.Milestones, ac)
	}

	return ls
}

// DiffSpecs compares two SpecHandoffPackets and returns the delta.
func DiffSpecs(old, new *core.SpecHandoffPacket) *SpecDelta {
	delta := &SpecDelta{
		Added:   make([]string, 0),
		Removed: make([]string, 0),
		Changed: make([]string, 0),
	}

	// Compare goals.
	if old.Goal != new.Goal {
		if old.Goal == "" {
			delta.Added = append(delta.Added, "goal: "+new.Goal)
		} else if new.Goal == "" {
			delta.Removed = append(delta.Removed, "goal: "+old.Goal)
		} else {
			delta.Changed = append(delta.Changed, "goal: \""+old.Goal+"\" -> \""+new.Goal+"\"")
		}
	}

	// Compare modules.
	oldMods := make(map[string]core.ModuleSpec)
	newMods := make(map[string]core.ModuleSpec)
	for _, m := range old.Modules {
		oldMods[m.Name] = m
	}
	for _, m := range new.Modules {
		newMods[m.Name] = m
	}

	for name := range newMods {
		if _, exists := oldMods[name]; !exists {
			delta.Added = append(delta.Added, "module: "+name)
		}
	}
	for name := range oldMods {
		if _, exists := newMods[name]; !exists {
			delta.Removed = append(delta.Removed, "module: "+name)
		}
	}
	for name := range newMods {
		if oldMod, exists := oldMods[name]; exists {
			if moduleChanged(oldMod, newMods[name]) {
				delta.Changed = append(delta.Changed, "module: "+name)
			}
		}
	}

	// Compare acceptance criteria sets.
	acDiff := stringSliceDelta(old.AcceptanceCriteria, new.AcceptanceCriteria)
	delta.Added = append(delta.Added, prefixSlice("ac: ", acDiff.added)...)
	delta.Removed = append(delta.Removed, prefixSlice("ac: ", acDiff.removed)...)

	// Compare risk sets.
	riskDiff := stringSliceDelta(old.Risks, new.Risks)
	delta.Added = append(delta.Added, prefixSlice("risk: ", riskDiff.added)...)
	delta.Removed = append(delta.Removed, prefixSlice("risk: ", riskDiff.removed)...)

	// Compare assumption sets.
	assumeDiff := stringSliceDelta(old.Assumptions, new.Assumptions)
	delta.Added = append(delta.Added, prefixSlice("assumption: ", assumeDiff.added)...)
	delta.Removed = append(delta.Removed, prefixSlice("assumption: ", assumeDiff.removed)...)

	// Compare unresolved sets.
	unresDiff := stringSliceDelta(old.Unresolved, new.Unresolved)
	delta.Added = append(delta.Added, prefixSlice("unresolved: ", unresDiff.added)...)
	delta.Removed = append(delta.Removed, prefixSlice("unresolved: ", unresDiff.removed)...)

	return delta
}

// moduleChanged checks if two ModuleSpecs differ.
func moduleChanged(a, b core.ModuleSpec) bool {
	return a.Purpose != b.Purpose ||
		!stringSliceEqual(a.Inputs, b.Inputs) ||
		!stringSliceEqual(a.Outputs, b.Outputs) ||
		!stringSliceEqual(a.Interfaces, b.Interfaces)
}

type sliceDiffResult struct {
	added   []string
	removed []string
}

func stringSliceDelta(old, new []string) sliceDiffResult {
	oldSet := make(map[string]int)
	newSet := make(map[string]int)
	for _, s := range old {
		oldSet[s]++
	}
	for _, s := range new {
		newSet[s]++
	}

	result := sliceDiffResult{
		added:   make([]string, 0),
		removed: make([]string, 0),
	}

	for s := range newSet {
		if oldSet[s] == 0 {
			result.added = append(result.added, s)
		}
	}
	for s := range oldSet {
		if newSet[s] == 0 {
			result.removed = append(result.removed, s)
		}
	}

	return result
}

func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func prefixSlice(prefix string, items []string) []string {
	res := make([]string, len(items))
	for i, item := range items {
		res[i] = prefix + item
	}
	return res
}
