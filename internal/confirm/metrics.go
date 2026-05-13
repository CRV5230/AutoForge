package confirm

// CalibratedConfirmationQuality tracks basic calibration statistics for the
// confirmation surface. It counts regret and surprise events to compute
// quality rates. MVP: both rates return 0 until calibration data is collected.
type CalibratedConfirmationQuality struct {
	regretCount    int
	surpriseCount  int
	totalDecisions int
}

// RecordDecision records an outcome decision for quality tracking.
// The outcome parameter describes the decision result (e.g. "approved", "revised", "blocked").
func (ccq *CalibratedConfirmationQuality) RecordDecision(outcome string) {
	ccq.totalDecisions++
	_ = outcome
}

// RegretRate returns the fraction of decisions that resulted in regret.
// MVP stub: always returns 0.
func (ccq *CalibratedConfirmationQuality) RegretRate() float64 {
	if ccq.totalDecisions == 0 {
		return 0
	}
	// MVP stub: regret tracking not yet implemented.
	return 0
}

// SurpriseRate returns the fraction of decisions that resulted in surprise.
// MVP stub: always returns 0.
func (ccq *CalibratedConfirmationQuality) SurpriseRate() float64 {
	if ccq.totalDecisions == 0 {
		return 0
	}
	// MVP stub: surprise tracking not yet implemented.
	return 0
}

// TotalDecisions returns the total number of decisions recorded.
func (ccq *CalibratedConfirmationQuality) TotalDecisions() int {
	return ccq.totalDecisions
}
