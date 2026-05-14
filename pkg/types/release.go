package types

import "time"

const (
	ReleaseEvidenceSchemaVersion  = "autoforge.release_evidence.v1"
	ReleaseReadinessSchemaVersion = "autoforge.release_readiness.v1"
)

// ReleaseDecisionValue is a human-owned release decision. AutoForge may record
// and report the decision, but it must not infer approval from tests or CI.
type ReleaseDecisionValue string

const (
	ReleaseDecisionPending           ReleaseDecisionValue = "pending"
	ReleaseDecisionApproved          ReleaseDecisionValue = "approved"
	ReleaseDecisionApprovedWithRisks ReleaseDecisionValue = "approved-with-risks"
	ReleaseDecisionRejected          ReleaseDecisionValue = "rejected"
)

// ReleaseReadinessVerdict is AutoForge's product-native release readiness
// summary. It is not a tag/publish action.
type ReleaseReadinessVerdict string

const (
	ReleaseReadinessReady          ReleaseReadinessVerdict = "RELEASE_READY"
	ReleaseReadinessReadyWithRisks ReleaseReadinessVerdict = "RELEASE_READY_WITH_RISKS"
	ReleaseReadinessNotReady       ReleaseReadinessVerdict = "NOT_RELEASE_READY"
	ReleaseReadinessRequiresHuman  ReleaseReadinessVerdict = "REQUIRES_HUMAN"
)

// ReleaseEvidenceRef identifies a provider-neutral release evidence reference.
// Path and URL are operator-provided references; AutoForge does not fetch
// provider APIs or publish artifacts from them.
type ReleaseEvidenceRef struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Path       string    `json:"path,omitempty"`
	URL        string    `json:"url,omitempty"`
	Note       string    `json:"note,omitempty"`
	RecordedAt time.Time `json:"recorded_at"`
}

// ReleaseDecision records an explicit human release decision.
type ReleaseDecision struct {
	Decision   ReleaseDecisionValue `json:"decision"`
	Reviewer   string               `json:"reviewer,omitempty"`
	Evidence   []string             `json:"evidence,omitempty"`
	Note       string               `json:"note,omitempty"`
	RecordedAt time.Time            `json:"recorded_at"`
}

// ReleaseEvidenceBundle is the durable artifact under .autoforge/release.
// The append-only event log remains the source of truth; this bundle is an
// operator-friendly view/artifact.
type ReleaseEvidenceBundle struct {
	SchemaVersion string               `json:"schema_version"`
	Evidence      []ReleaseEvidenceRef `json:"evidence"`
	Decision      *ReleaseDecision     `json:"decision,omitempty"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

// ReleaseReadinessReport is the machine-readable product-native release
// readiness report.
type ReleaseReadinessReport struct {
	SchemaVersion string                  `json:"schema_version"`
	ReportID      string                  `json:"report_id"`
	Timestamp     time.Time               `json:"timestamp"`
	Verdict       ReleaseReadinessVerdict `json:"verdict"`
	Decision      *ReleaseDecision        `json:"decision,omitempty"`
	Evidence      []ReleaseEvidenceRef    `json:"evidence"`
	Missing       []string                `json:"missing,omitempty"`
	EventRefs     []GateEvidenceRef       `json:"event_refs,omitempty"`
	Invocation    GateInvocation          `json:"invocation"`
}
