package confirm

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// Surface satisfies the core.ConfirmationSurface interface.
// It enforces single-card lifecycle: CREATED→PRESENTED→PENDING→RESOLVED/EXPIRED.
type Surface struct {
	mu          sync.Mutex
	pendingCard *types.DecisionCard
	Tracker     *QualityTracker
}

// RenderCard satisfies core.ConfirmationSurface by delegating to the standalone function
// and enforcing single-card semantics.
func (s *Surface) RenderCard(report *types.GateReport, currentState types.State) *types.DecisionCard {
	if report == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	// Single-card enforcement: only one card PENDING at a time.
	if s.pendingCard != nil && s.pendingCard.Status == types.CardPENDING {
		return nil // caller must check for nil — means "card already pending"
	}

	card := RenderCard(*report, currentState)
	card.Status = types.CardCREATED
	card.CreatedAt = time.Now()
	s.pendingCard = &card

	if s.Tracker != nil {
		s.Tracker.RecordDecision(DecisionRecord{
			CardID:  card.ID,
			Status:  "CREATED",
			Latency: 0,
		})
	}

	return &card
}

// PresentCard transitions a CREATED card to PRESENTED and sets the expiry.
func (s *Surface) PresentCard(cardID string, timeout time.Duration) (*types.DecisionCard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pendingCard == nil || s.pendingCard.ID != cardID {
		return nil, fmt.Errorf("card %q not found", cardID)
	}
	if s.pendingCard.Status != types.CardCREATED {
		return nil, fmt.Errorf("card %q is %s, expected CREATED", cardID, s.pendingCard.Status)
	}

	s.pendingCard.Status = types.CardPRESENTED
	s.pendingCard.ExpiresAt = time.Now().Add(timeout)
	return s.pendingCard, nil
}

// ActivateCard transitions a PRESENTED card to PENDING (awaiting human response).
func (s *Surface) ActivateCard(cardID string) (*types.DecisionCard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pendingCard == nil || s.pendingCard.ID != cardID {
		return nil, fmt.Errorf("card %q not found", cardID)
	}
	if s.pendingCard.Status != types.CardPRESENTED {
		return nil, fmt.Errorf("card %q is %s, expected PRESENTED", cardID, s.pendingCard.Status)
	}

	s.pendingCard.Status = types.CardPENDING
	return s.pendingCard, nil
}

// ResolveCard resolves a PENDING card with the given outcome.
func (s *Surface) ResolveCard(cardID string, outcome types.ResolutionOutcome) (*types.DecisionCard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pendingCard == nil || s.pendingCard.ID != cardID {
		return nil, fmt.Errorf("card %q not found", cardID)
	}
	if s.pendingCard.Status != types.CardPENDING {
		return nil, fmt.Errorf("card %q is %s, expected PENDING", cardID, s.pendingCard.Status)
	}

	s.pendingCard.Status = types.CardRESOLVED
	s.pendingCard.Resolution = outcome
	return s.pendingCard, nil
}

// CheckExpiry checks if the pending card has expired and transitions it.
// Returns true if the card was expired (caller should transition machine to BLOCKED).
func (s *Surface) CheckExpiry() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pendingCard == nil {
		return false
	}
	if s.pendingCard.Status != types.CardPENDING {
		return false
	}
	if time.Now().Before(s.pendingCard.ExpiresAt) {
		return false
	}

	s.pendingCard.Status = types.CardEXPIRED
	return true
}

// PendingCard returns the current pending card, or nil.
func (s *Surface) PendingCard() *types.DecisionCard {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pendingCard == nil {
		return nil
	}
	cp := *s.pendingCard
	return &cp
}

// RenderCard creates a 5-line DecisionCard from a GateReport and the current state.
// Pure function — no side effects, no event logging.
func RenderCard(report types.GateReport, currentState types.State) types.DecisionCard {
	passed := 0
	total := len(report.HardBlocks)
	for _, hb := range report.HardBlocks {
		if hb.Passed {
			passed++
		}
	}

	toState := deriveToState(report.Result, currentState)

	gateStr := fmt.Sprintf("Gate: %s → %s | %s | %d/%d checks passed",
		currentState, toState, report.Result, passed, total)

	changedStr := formatChanged(report)
	needsReviewStr := formatNeedsReview(report)
	riskStr := formatRisk(report)
	decisionStr := formatDecision(report)

	return types.DecisionCard{
		Gate:        gateStr,
		Changed:     changedStr,
		NeedsReview: needsReviewStr,
		Risk:        riskStr,
		Decision:    decisionStr,
	}
}

func deriveToState(result types.GateResult, current types.State) string {
	switch result {
	case types.GateVERIFIED:
		return "NEXT"
	case types.GateFAILED, types.GateREQUIRESHUMAN:
		return "BLOCKED"
	default:
		return current.String()
	}
}

func formatChanged(report types.GateReport) string {
	var parts []string
	if report.DriftDetected {
		parts = append(parts, "drift detected")
	}
	var failed []string
	for _, hb := range report.HardBlocks {
		if !hb.Passed {
			failed = append(failed, hb.Name)
		}
	}
	if len(failed) > 0 {
		parts = append(parts, "failures: "+strings.Join(failed, ", "))
	}
	if len(parts) == 0 {
		parts = append(parts, "no changes")
	}
	return "Changed: " + strings.Join(parts, "; ")
}

func formatNeedsReview(report types.GateReport) string {
	if len(report.AdvisoryFlags) == 0 {
		return "Needs review: none"
	}
	var items []string
	for _, af := range report.AdvisoryFlags {
		if af.Severity == "medium" || af.Severity == "high" {
			label := "yellow"
			if af.Severity == "high" {
				label = "red"
			}
			items = append(items, fmt.Sprintf("[%s] %s: %s", label, af.Name, af.Description))
		}
	}
	if len(items) == 0 {
		return "Needs review: none"
	}
	return "Needs review: " + strings.Join(items, "; ")
}

func formatRisk(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Risk: Low — all checks passed"
	case types.GateFAILED:
		return "Risk: High — gate checks failed"
	case types.GateREQUIRESHUMAN:
		return "Risk: High — human judgment required"
	case types.GateADVISORY:
		return "Risk: Medium — advisory flags present"
	default:
		return "Risk: Unknown"
	}
}

func formatDecision(report types.GateReport) string {
	switch report.Result {
	case types.GateVERIFIED:
		return "Decision: Approve transition"
	case types.GateFAILED:
		return "Decision: Fix failures / Request human review / Block transition"
	case types.GateREQUIRESHUMAN:
		return "Decision: Fix failures / Request human review / Block transition"
	case types.GateADVISORY:
		return "Decision: Revise yellow items / Approve with review"
	default:
		return "Decision: Review required"
	}
}
