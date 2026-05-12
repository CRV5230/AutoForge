package confirm

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRecordAndCompute(t *testing.T) {
	qt := NewQualityTracker()

	decisions := []DecisionRecord{
		{CardID: "1", RiskClass: "low", Outcome: "approved", Latency: 2 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
		{CardID: "2", RiskClass: "high", Outcome: "approved", Latency: 30 * time.Second, ExpandedEvidence: true, HadRegret: false, HadSurprise: false},
		{CardID: "3", RiskClass: "medium", Outcome: "revised", Latency: 10 * time.Second, ExpandedEvidence: true, HadRegret: false, HadSurprise: true},
		{CardID: "4", RiskClass: "low", Outcome: "blocked", Latency: 5 * time.Second, ExpandedEvidence: true, HadRegret: true, HadSurprise: false},
		{CardID: "5", RiskClass: "high", Outcome: "approved", Latency: 60 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
		{CardID: "6", RiskClass: "low", Outcome: "approved", Latency: 1 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
		{CardID: "7", RiskClass: "high", Outcome: "revised", Latency: 45 * time.Second, ExpandedEvidence: true, HadRegret: true, HadSurprise: false},
		{CardID: "8", RiskClass: "medium", Outcome: "approved", Latency: 8 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
		{CardID: "9", RiskClass: "low", Outcome: "approved", Latency: 3 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
		{CardID: "10", RiskClass: "high", Outcome: "approved", Latency: 20 * time.Second, ExpandedEvidence: false, HadRegret: false, HadSurprise: false},
	}

	for _, d := range decisions {
		qt.RecordDecision(d)
	}

	m := qt.Compute()

	// 2 regret / 10 = 0.2
	if m.RegretRate != 0.2 {
		t.Errorf("RegretRate = %f, want 0.2", m.RegretRate)
	}
	// 1 surprise / 10 = 0.1
	if m.SurpriseRate != 0.1 {
		t.Errorf("SurpriseRate = %f, want 0.1", m.SurpriseRate)
	}
	// 4 expanded / 10 = 0.4 (cards 2,3,4,7)
	if m.ExpansionRate != 0.4 {
		t.Errorf("ExpansionRate = %f, want 0.4", m.ExpansionRate)
	}
	// 3 interventions (revised or blocked) / 10 = 0.3 (cards 3,4,7)
	if m.InterventionRate != 0.3 {
		t.Errorf("InterventionRate = %f, want 0.3", m.InterventionRate)
	}
	// MissedRiskRate: low risk + negative outcome = card 4 only → 1/10 = 0.1
	if m.MissedRiskRate != 0.1 {
		t.Errorf("MissedRiskRate = %f, want 0.1", m.MissedRiskRate)
	}

	lowAvgNs := (2 + 5 + 1 + 3) * int(time.Second) / 4
	if m.AvgLatencyLowRisk != time.Duration(lowAvgNs) {
		t.Errorf("AvgLatencyLowRisk = %v, want %v", m.AvgLatencyLowRisk, time.Duration(lowAvgNs))
	}
	highAvgNs := (30 + 60 + 45 + 20) * int(time.Second) / 4
	if m.AvgLatencyHighRisk != time.Duration(highAvgNs) {
		t.Errorf("AvgLatencyHighRisk = %v, want %v", m.AvgLatencyHighRisk, time.Duration(highAvgNs))
	}

	// EvidenceUsefulness: expanded=true + non-approved / expanded=true
	// Expanded=true: cards 2,3,4,7 (4 total). Non-approved among those: 3,4,7 (3 total) → 3/4 = 0.75
	if m.EvidenceUsefulness != 0.75 {
		t.Errorf("EvidenceUsefulness = %f, want 0.75", m.EvidenceUsefulness)
	}

	// AuditPassRate: approved + no regret / total = cards 1,2,5,6,8,9,10 (7) / 10 = 0.7
	if m.AuditPassRate != 0.7 {
		t.Errorf("AuditPassRate = %f, want 0.7", m.AuditPassRate)
	}
}

func TestHealthyTracker(t *testing.T) {
	qt := NewQualityTracker()

	if !qt.IsHealthy() {
		t.Error("new empty tracker should be healthy")
	}

	// Record varied decisions — some approved, some not, with varying latency
	qt.RecordDecision(DecisionRecord{
		CardID: "1", RiskClass: "low", Outcome: "approved", Latency: 2 * time.Second,
		ExpandedEvidence: true, HadRegret: false, HadSurprise: false,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "2", RiskClass: "high", Outcome: "approved", Latency: 30 * time.Second,
		ExpandedEvidence: true, HadRegret: false, HadSurprise: false,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "3", RiskClass: "medium", Outcome: "revised", Latency: 10 * time.Second,
		ExpandedEvidence: true, HadRegret: false, HadSurprise: false,
	})

	if !qt.IsHealthy() {
		t.Error("tracker with varied decisions (regret=0, intervention=33%, not all fast) should be healthy")
	}
}

func TestUnhealthyTracker_AllFastApprovals(t *testing.T) {
	qt := NewQualityTracker()

	qt.RecordDecision(DecisionRecord{
		CardID: "1", RiskClass: "low", Outcome: "approved", Latency: 100 * time.Millisecond,
		ExpandedEvidence: false, HadRegret: false, HadSurprise: false,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "2", RiskClass: "low", Outcome: "approved", Latency: 200 * time.Millisecond,
		ExpandedEvidence: false, HadRegret: false, HadSurprise: false,
	})

	if qt.IsHealthy() {
		t.Error("100% fast approvals should be unhealthy (rubber-stamping)")
	}
}

func TestUnhealthyTracker_HighRegret(t *testing.T) {
	qt := NewQualityTracker()

	// 20 decisions, 3 with regret = 15% > 10%
	for i := 0; i < 20; i++ {
		qt.RecordDecision(DecisionRecord{
			CardID:           fmt.Sprintf("card-%d", i),
			RiskClass:        "low",
			Outcome:          "approved",
			Latency:          10 * time.Second,
			ExpandedEvidence: false,
			HadRegret:        i < 3,
			HadSurprise:      false,
		})
	}

	if qt.IsHealthy() {
		t.Error("tracker with >10% regret should be unhealthy")
	}
}

func TestWarningSignals(t *testing.T) {
	qt := NewQualityTracker()

	// Empty tracker produces no warnings
	warnings := qt.WarningSignals()
	if len(warnings) != 0 {
		t.Errorf("expected 0 warnings for empty tracker, got %d: %v", len(warnings), warnings)
	}

	// Single fast approval triggers rubber-stamping warning
	qt.RecordDecision(DecisionRecord{
		CardID: "1", RiskClass: "low", Outcome: "approved", Latency: 100 * time.Millisecond,
		ExpandedEvidence: false, HadRegret: false, HadSurprise: false,
	})

	warnings = qt.WarningSignals()
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "rubber-stamping") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected rubber-stamping warning for fast approvals, got: %v", warnings)
	}
}

func TestLatencyByRiskClass(t *testing.T) {
	qt := NewQualityTracker()

	qt.RecordDecision(DecisionRecord{
		CardID: "low-1", RiskClass: "low", Outcome: "approved", Latency: 1 * time.Second,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "low-2", RiskClass: "low", Outcome: "approved", Latency: 2 * time.Second,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "high-1", RiskClass: "high", Outcome: "revised", Latency: 60 * time.Second,
	})
	qt.RecordDecision(DecisionRecord{
		CardID: "high-2", RiskClass: "high", Outcome: "approved", Latency: 30 * time.Second,
	})

	m := qt.Compute()

	expectedLow := time.Duration((1 + 2) * int(time.Second) / 2)
	if m.AvgLatencyLowRisk != expectedLow {
		t.Errorf("AvgLatencyLowRisk = %v, want %v", m.AvgLatencyLowRisk, expectedLow)
	}

	expectedHigh := time.Duration((60 + 30) * int(time.Second) / 2)
	if m.AvgLatencyHighRisk != expectedHigh {
		t.Errorf("AvgLatencyHighRisk = %v, want %v", m.AvgLatencyHighRisk, expectedHigh)
	}

	if m.AvgLatencyHighRisk <= m.AvgLatencyLowRisk {
		t.Error("high risk avg latency should exceed low risk avg latency")
	}
}
