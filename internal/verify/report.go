package verify

import (
	"errors"
	"time"

	"github.com/autoforge/autoforge/pkg/types"
)

// ReportMetadata carries runtime and operator context for a machine-readable
// gate report. All fields are explicit so tests and callers can keep report
// construction deterministic.
type ReportMetadata struct {
	ReportID            string
	RunID               string
	MachineState        string
	Timestamp           time.Time
	SourceEvidencePaths []string
	EventLogCheckpoint  *types.GateEventRef
	Invocation          types.GateInvocation
	EvidenceRefs        []types.GateEvidenceRef
}

// BuildGateReportEnvelope wraps an existing GateReport in the v0.5.0 durable
// report contract. It does not run checks or inspect files; event-log and
// source-evidence references must be supplied by the caller.
func BuildGateReportEnvelope(report *types.GateReport, meta ReportMetadata) (*types.GateReportEnvelope, error) {
	if report == nil {
		return nil, errors.New("gate report is required")
	}
	if meta.ReportID == "" {
		return nil, errors.New("report id is required")
	}
	if meta.Timestamp.IsZero() {
		return nil, errors.New("timestamp is required")
	}

	return &types.GateReportEnvelope{
		SchemaVersion:       types.GateReportSchemaVersion,
		ReportID:            meta.ReportID,
		RunID:               meta.RunID,
		MachineState:        meta.MachineState,
		GateResult:          report.Result.String(),
		Timestamp:           meta.Timestamp.UTC(),
		HardBlocks:          append([]types.HardBlock(nil), report.HardBlocks...),
		AdvisoryFlags:       append([]types.AdvisoryFlag(nil), report.AdvisoryFlags...),
		DriftDetected:       report.DriftDetected,
		SourceEvidencePaths: append([]string(nil), meta.SourceEvidencePaths...),
		EventLogCheckpoint:  cloneGateEventRef(meta.EventLogCheckpoint),
		Invocation: types.GateInvocation{
			Command:     meta.Invocation.Command,
			Args:        append([]string(nil), meta.Invocation.Args...),
			FlagArgs:    append([]string(nil), meta.Invocation.FlagArgs...),
			CWD:         meta.Invocation.CWD,
			ProjectRoot: meta.Invocation.ProjectRoot,
			ReportPath:  meta.Invocation.ReportPath,
			JSONOutput:  meta.Invocation.JSONOutput,
		},
		EvidenceRefs: append([]types.GateEvidenceRef(nil), meta.EvidenceRefs...),
	}, nil
}

func cloneGateEventRef(ref *types.GateEventRef) *types.GateEventRef {
	if ref == nil {
		return nil
	}
	clone := *ref
	return &clone
}
