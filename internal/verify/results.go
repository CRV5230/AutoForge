package verify

import (
	"strings"

	"github.com/autoforge/autoforge/pkg/types"
)

// ResultState mirrors the gate result classification for use within the verify package.
type ResultState int

const (
	ResultVerified      ResultState = iota // All hard blocks pass, no advisories
	ResultFailed                           // At least one hard block failed
	ResultAdvisory                         // All hard blocks pass, but advisories present
	ResultNotVerified                      // Some checks could not be verified
	ResultRequiresHuman                    // Human decision required
)

// String returns the human-readable name for the result state.
func (r ResultState) String() string {
	switch r {
	case ResultVerified:
		return "VERIFIED"
	case ResultFailed:
		return "FAILED"
	case ResultAdvisory:
		return "ADVISORY"
	case ResultNotVerified:
		return "NOT_VERIFIED"
	case ResultRequiresHuman:
		return "REQUIRES_HUMAN"
	default:
		return "UNKNOWN"
	}
}

// ResultStateFromGate converts a types.GateResult to a ResultState.
func ResultStateFromGate(g types.GateResult) ResultState {
	switch g {
	case types.GateVERIFIED:
		return ResultVerified
	case types.GateFAILED:
		return ResultFailed
	case types.GateADVISORY:
		return ResultAdvisory
	case types.GateNOTVERIFIED:
		return ResultNotVerified
	case types.GateREQUIRESHUMAN:
		return ResultRequiresHuman
	default:
		return ResultNotVerified
	}
}

// ResultStateToGate converts a ResultState to a types.GateResult.
func ResultStateToGate(r ResultState) types.GateResult {
	switch r {
	case ResultVerified:
		return types.GateVERIFIED
	case ResultFailed:
		return types.GateFAILED
	case ResultAdvisory:
		return types.GateADVISORY
	case ResultNotVerified:
		return types.GateNOTVERIFIED
	case ResultRequiresHuman:
		return types.GateREQUIRESHUMAN
	default:
		return types.GateNOTVERIFIED
	}
}

// AggregateResults collects HardBlock results and AdvisoryFlag results into a single GateReport.
// The overall result is computed as:
//   - FAILED if any hard block failed
//   - NOT_VERIFIED if any hard block is not verified (and none failed)
//   - ADVISORY if all hard blocks pass but advisories exist
//   - VERIFIED if all hard blocks pass and no advisories
func AggregateResults(blocks []types.HardBlock, flags []types.AdvisoryFlag) *types.GateReport {
	result := resultFromBlocks(blocks)

	driftDetected := false
	for _, f := range flags {
		if isActualDriftFlag(f) {
			driftDetected = true
			break
		}
	}

	if result == types.GateVERIFIED && len(flags) > 0 {
		result = types.GateADVISORY
	}

	return &types.GateReport{
		Result:        result,
		HardBlocks:    blocks,
		AdvisoryFlags: flags,
		DriftDetected: driftDetected,
	}
}

func isActualDriftFlag(f types.AdvisoryFlag) bool {
	name := strings.ToLower(f.Name)
	return strings.HasPrefix(name, "spec-plan drift:") ||
		strings.HasPrefix(name, "plan-task drift:") ||
		strings.HasPrefix(name, "task-memory drift:")
}

// resultFromBlocks computes the overall GateResult from a slice of hard blocks.
// Uses the Enforcement field to determine severity:
//   - "hard" → GateFAILED
//   - "advisory", "skip_if_missing" → GateNOTVERIFIED (never demotes VERIFIED)
//   - "" (legacy) → fallback to evidence-text heuristic
func resultFromBlocks(blocks []types.HardBlock) types.GateResult {
	result := types.GateVERIFIED
	for _, c := range blocks {
		if !c.Passed {
			switch c.Enforcement {
			case "hard":
				return types.GateFAILED
			case "advisory", "skip_if_missing":
				if result == types.GateVERIFIED {
					result = types.GateNOTVERIFIED
				}
			default: // "" legacy — fallback to evidence-text heuristic
				if strings.HasPrefix(c.Evidence, "NOT_VERIFIED") {
					if result == types.GateVERIFIED {
						result = types.GateNOTVERIFIED
					}
				} else {
					return types.GateFAILED
				}
			}
		}
	}
	return result
}
