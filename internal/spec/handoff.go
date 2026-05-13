package spec

import (
	"fmt"
	"strings"

	"github.com/autoforge/autoforge/internal/core"
)

// AssembleHandoff constructs a SpecHandoffPacket from individual spec components.
// All string slices may be nil or empty; the handoff packet ensures each field
// is initialized to an empty slice rather than nil for consistent serialization.
func AssembleHandoff(goal string, modules []core.ModuleSpec, criteria, risks, assumptions, unresolved []string) *core.SpecHandoffPacket {
	// Ensure slices are never nil for consistent JSON serialization.
	mods := modules
	if mods == nil {
		mods = make([]core.ModuleSpec, 0)
	}
	ac := criteria
	if ac == nil {
		ac = make([]string, 0)
	}
	rs := risks
	if rs == nil {
		rs = make([]string, 0)
	}
	as := assumptions
	if as == nil {
		as = make([]string, 0)
	}
	ur := unresolved
	if ur == nil {
		ur = make([]string, 0)
	}

	return &core.SpecHandoffPacket{
		Goal:               goal,
		Modules:            mods,
		AcceptanceCriteria: ac,
		Risks:              rs,
		Assumptions:        as,
		Unresolved:         ur,
	}
}

// ValidateHandoff checks a SpecHandoffPacket for completeness and returns
// an error describing the first validation failure, or nil if valid.
func ValidateHandoff(packet *core.SpecHandoffPacket) error {
	if packet == nil {
		return fmt.Errorf("handoff packet is nil")
	}

	if strings.TrimSpace(packet.Goal) == "" {
		return fmt.Errorf("goal must be non-empty")
	}

	if len(packet.Modules) == 0 {
		return fmt.Errorf("at least one module must be defined")
	}

	// Validate each module.
	moduleNames := make(map[string]bool)
	for i, mod := range packet.Modules {
		if strings.TrimSpace(mod.Name) == "" {
			return fmt.Errorf("module %d: name must be non-empty", i)
		}
		if strings.TrimSpace(mod.Purpose) == "" {
			return fmt.Errorf("module %q: purpose must be non-empty", mod.Name)
		}
		if len(mod.Inputs) == 0 {
			return fmt.Errorf("module %q: at least one input must be specified", mod.Name)
		}
		if len(mod.Outputs) == 0 {
			return fmt.Errorf("module %q: at least one output must be specified", mod.Name)
		}
		if moduleNames[mod.Name] {
			return fmt.Errorf("duplicate module name: %q", mod.Name)
		}
		moduleNames[mod.Name] = true
	}

	// Validate acceptance criteria (advisory only — empty is OK).
	for i, ac := range packet.AcceptanceCriteria {
		if strings.TrimSpace(ac) == "" {
			return fmt.Errorf("acceptance criterion %d: must be non-empty", i)
		}
	}

	// Validate risks (advisory — empty is OK, non-empty entries must be valid).
	for i, r := range packet.Risks {
		if strings.TrimSpace(r) == "" {
			return fmt.Errorf("risk %d: must be non-empty", i)
		}
	}

	// Validate assumptions.
	for i, a := range packet.Assumptions {
		if strings.TrimSpace(a) == "" {
			return fmt.Errorf("assumption %d: must be non-empty", i)
		}
	}

	return nil
}
