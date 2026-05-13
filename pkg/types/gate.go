package types

// GateResult represents the outcome of a single gate check run.
type GateResult int

const (
	GateVERIFIED GateResult = iota
	GateFAILED
	GateADVISORY
	GateNOTVERIFIED
	GateREQUIRESHUMAN
)

func (g GateResult) String() string {
	switch g {
	case GateVERIFIED:
		return "VERIFIED"
	case GateFAILED:
		return "FAILED"
	case GateADVISORY:
		return "ADVISORY"
	case GateNOTVERIFIED:
		return "NOT_VERIFIED"
	case GateREQUIRESHUMAN:
		return "REQUIRES_HUMAN"
	default:
		return "UNKNOWN"
	}
}

// HardBlock represents a binary (pass/fail) gate check.
type HardBlock struct {
	Name        string `json:"name"`
	Passed      bool   `json:"passed"`
	Evidence    string `json:"evidence"`
	Enforcement string `json:"enforcement,omitempty"`
}

// AdvisoryFlag represents a qualitative concern that does not block.
type AdvisoryFlag struct {
	Name        string `json:"name"`
	Severity    string `json:"severity"` // "low", "medium", "high"
	Description string `json:"description"`
}

// GateReport aggregates the result of running all gate checks.
type GateReport struct {
	Result        GateResult     `json:"result"`
	HardBlocks    []HardBlock    `json:"hard_blocks"`
	AdvisoryFlags []AdvisoryFlag `json:"advisory_flags"`
	DriftDetected bool           `json:"drift_detected"`
}
