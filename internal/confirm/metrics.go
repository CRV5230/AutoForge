package confirm

// CalibratedConfirmationQuality tracks calibration statistics for the
// confirmation surface, delegating to a QualityTracker for computed metrics.
type CalibratedConfirmationQuality struct {
	tracker *QualityTracker
}

// NewCalibratedConfirmationQuality creates a CalibratedConfirmationQuality
// backed by the given QualityTracker. If tracker is nil, a new empty
// QualityTracker is created.
func NewCalibratedConfirmationQuality(tracker *QualityTracker) *CalibratedConfirmationQuality {
	if tracker == nil {
		tracker = NewQualityTracker()
	}
	return &CalibratedConfirmationQuality{tracker: tracker}
}

// RecordDecision records an outcome decision for quality tracking.
// Constructs a DecisionRecord and delegates to the underlying QualityTracker.
func (ccq *CalibratedConfirmationQuality) RecordDecision(outcome string) {
	ccq.tracker.RecordDecision(DecisionRecord{
		Outcome: outcome,
		Status:  outcome,
	})
}

// RegretRate returns the fraction of decisions that resulted in regret,
// computed from the underlying QualityTracker.
func (ccq *CalibratedConfirmationQuality) RegretRate() float64 {
	m := ccq.tracker.Compute()
	return m.RegretRate
}

// SurpriseRate returns the fraction of decisions that resulted in surprise,
// computed from the underlying QualityTracker.
func (ccq *CalibratedConfirmationQuality) SurpriseRate() float64 {
	m := ccq.tracker.Compute()
	return m.SurpriseRate
}

// TotalDecisions returns the total number of decisions recorded.
func (ccq *CalibratedConfirmationQuality) TotalDecisions() int {
	return ccq.tracker.TotalDecisions()
}
