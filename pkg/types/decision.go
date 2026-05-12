package types

import "time"

// DecisionCardStatus tracks the lifecycle of a human decision card.
type DecisionCardStatus int

const (
	CardCREATED   DecisionCardStatus = iota
	CardPRESENTED
	CardPENDING
	CardEXPIRED
	CardRESOLVED
	CardCANCELLED
)

func (s DecisionCardStatus) String() string {
	switch s {
	case CardCREATED:
		return "CREATED"
	case CardPRESENTED:
		return "PRESENTED"
	case CardPENDING:
		return "PENDING"
	case CardEXPIRED:
		return "EXPIRED"
	case CardRESOLVED:
		return "RESOLVED"
	case CardCANCELLED:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// ResolutionOutcome is the human's decision on a card.
type ResolutionOutcome int

const (
	ResolutionAPPROVED ResolutionOutcome = iota
	ResolutionREVISED
	ResolutionBLOCKED
)

func (r ResolutionOutcome) String() string {
	switch r {
	case ResolutionAPPROVED:
		return "APPROVED"
	case ResolutionREVISED:
		return "REVISED"
	case ResolutionBLOCKED:
		return "BLOCKED"
	default:
		return "UNKNOWN"
	}
}

// DecisionCard is the 5-line structured confirmation surface.
type DecisionCard struct {
	ID          string             `json:"id"`
	Status      DecisionCardStatus `json:"status"`
	Gate        string             `json:"gate"`         // "Phase 2 → Phase 3 | CONDITIONAL PASS | 8/10 checks passed"
	Changed     string             `json:"changed"`      // What changed since last approval
	NeedsReview string             `json:"needs_review"` // Yellow/red items only
	Risk        string             `json:"risk"`         // Overall risk assessment
	Decision    string             `json:"decision"`     // "Approve / Revise / Block"
	CreatedAt   time.Time          `json:"created_at"`
	ExpiresAt   time.Time          `json:"expires_at"`
	Resolution  ResolutionOutcome  `json:"resolution,omitempty"`
}
