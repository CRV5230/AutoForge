package confirm

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// QualityMetrics aggregates calibration statistics for the confirmation surface.
type QualityMetrics struct {
	RegretRate         float64
	SurpriseRate       float64
	ExpansionRate      float64
	InterventionRate   float64
	MissedRiskRate     float64
	AvgLatencyLowRisk  time.Duration
	AvgLatencyHighRisk time.Duration
	EvidenceUsefulness float64
	AuditPassRate      float64
}

// DecisionRecord is a single observed decision for quality tracking.
type DecisionRecord struct {
	CardID           string
	Status           string        // "CREATED", "APPROVED", "REVISED", "BLOCKED"
	RiskClass        string        // "low", "medium", "high"
	Outcome          string        // "approved", "revised", "blocked"
	Latency          time.Duration
	ExpandedEvidence bool
	HadRegret        bool
	HadSurprise      bool
}

// QualityTracker accumulates decision records and computes calibration metrics.
type QualityTracker struct {
	mu        sync.Mutex
	decisions []DecisionRecord
}

// fastApprovalThreshold is the maximum latency for a decision to be considered
// a "fast approval" — anything faster than this suggests rubber-stamping.
const fastApprovalThreshold = time.Second

// NewQualityTracker creates an empty QualityTracker.
func NewQualityTracker() *QualityTracker {
	return &QualityTracker{}
}

// RecordDecision appends a decision record to the tracker.
func (qt *QualityTracker) RecordDecision(record DecisionRecord) {
	qt.mu.Lock()
	defer qt.mu.Unlock()
	qt.decisions = append(qt.decisions, record)
}

// TotalDecisions returns the number of recorded decisions.
func (qt *QualityTracker) TotalDecisions() int {
	qt.mu.Lock()
	defer qt.mu.Unlock()
	return len(qt.decisions)
}

// RecordDecisionOnResolve records a resolution outcome with latency, if the
// surface has a tracker. Nil-safe.
func RecordDecisionOnResolve(s *Surface, cardID, outcome string, latency time.Duration) {
	if s == nil || s.Tracker == nil {
		return
	}
	s.Tracker.RecordDecision(DecisionRecord{
		CardID:  cardID,
		Status:  strings.ToUpper(outcome),
		Outcome: outcome,
		Latency: latency,
	})
}


// Compute computes all quality metrics from recorded decisions.
func (qt *QualityTracker) Compute() QualityMetrics {
	qt.mu.Lock()
	defer qt.mu.Unlock()
	return qt.computeLocked()
}

// computeLocked computes metrics assuming qt.mu is already held.
func (qt *QualityTracker) computeLocked() QualityMetrics {
	n := len(qt.decisions)
	if n == 0 {
		return QualityMetrics{}
	}

	var regretCount, surpriseCount, expansionCount, interventionCount int
	var missedRiskCount, evidenceUsefulCount, auditPassCount int
	var lowRiskTotal, highRiskTotal int
	var lowRiskLatencyNs, highRiskLatencyNs int64

	for _, d := range qt.decisions {
		if d.HadRegret {
			regretCount++
		}
		if d.HadSurprise {
			surpriseCount++
		}
		if d.ExpandedEvidence {
			expansionCount++
		}
		if d.Outcome != "approved" {
			interventionCount++
			if d.ExpandedEvidence {
				evidenceUsefulCount++
			}
		}
		// Missed risk: low-risk cards that resulted in a negative outcome
		if d.RiskClass == "low" && (d.Outcome == "blocked" || d.Outcome == "revised") {
			missedRiskCount++
		}
		// Audit pass: approved outcome with no regret
		if d.Outcome == "approved" && !d.HadRegret {
			auditPassCount++
		}

		if d.RiskClass == "low" {
			lowRiskTotal++
			lowRiskLatencyNs += d.Latency.Nanoseconds()
		} else if d.RiskClass == "high" {
			highRiskTotal++
			highRiskLatencyNs += d.Latency.Nanoseconds()
		}
	}

	m := QualityMetrics{
		RegretRate:       safeDiv(float64(regretCount), float64(n)),
		SurpriseRate:     safeDiv(float64(surpriseCount), float64(n)),
		ExpansionRate:    safeDiv(float64(expansionCount), float64(n)),
		InterventionRate: safeDiv(float64(interventionCount), float64(n)),
		MissedRiskRate:   safeDiv(float64(missedRiskCount), float64(n)),
		AuditPassRate:    safeDiv(float64(auditPassCount), float64(n)),
	}

	if lowRiskTotal > 0 {
		m.AvgLatencyLowRisk = time.Duration(lowRiskLatencyNs / int64(lowRiskTotal))
	}
	if highRiskTotal > 0 {
		m.AvgLatencyHighRisk = time.Duration(highRiskLatencyNs / int64(highRiskTotal))
	}
	if expansionCount > 0 {
		m.EvidenceUsefulness = safeDiv(float64(evidenceUsefulCount), float64(expansionCount))
	}

	return m
}

// IsHealthy returns false if the tracker detects unhealthy calibration patterns:
// regret > 10%, intervention < 5%, or 100% fast approval (rubber-stamping).
func (qt *QualityTracker) IsHealthy() bool {
	qt.mu.Lock()
	defer qt.mu.Unlock()

	if len(qt.decisions) == 0 {
		return true
	}

	m := qt.computeLocked()

	if m.RegretRate > 0.10 {
		return false
	}
	if m.InterventionRate < 0.05 {
		return false
	}
	if qt.allFastApprovalsLocked() {
		return false
	}
	return true
}

// WarningSignals returns a list of human-readable warnings about calibration.
func (qt *QualityTracker) WarningSignals() []string {
	qt.mu.Lock()
	defer qt.mu.Unlock()

	var warnings []string
	if len(qt.decisions) == 0 {
		return warnings
	}

	m := qt.computeLocked()

	if m.RegretRate > 0.10 {
		warnings = append(warnings, fmt.Sprintf(
			"Regret rate %.0f%% exceeds 10%% threshold", m.RegretRate*100))
	}
	if m.InterventionRate < 0.05 {
		warnings = append(warnings, fmt.Sprintf(
			"Intervention rate %.0f%% below 5%% threshold — possible over-trust in automated decisions",
			m.InterventionRate*100))
	}
	if qt.allFastApprovalsLocked() {
		warnings = append(warnings, "100% fast approval detected — possible rubber-stamping")
	}
	if m.MissedRiskRate > 0.05 {
		warnings = append(warnings, fmt.Sprintf(
			"Missed risk rate %.0f%% exceeds 5%% threshold", m.MissedRiskRate*100))
	}
	if m.EvidenceUsefulness < 0.1 && m.ExpansionRate > 0.5 {
		warnings = append(warnings,
			"Evidence expansion is high but usefulness is low — evidence may not be relevant")
	}

	return warnings
}

// allFastApprovalsLocked returns true when every recorded decision was approved
// in under the fast approval threshold. Requires qt.mu to be held.
func (qt *QualityTracker) allFastApprovalsLocked() bool {
	if len(qt.decisions) == 0 {
		return false
	}
	for _, d := range qt.decisions {
		if d.Outcome != "approved" || d.Latency >= fastApprovalThreshold {
			return false
		}
	}
	return true
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}
