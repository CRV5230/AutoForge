package types

import "time"

const GateReportSchemaVersion = "autoforge.gate_report.v1"

// GateReportEnvelope is the durable, machine-readable verification report
// artifact. It intentionally wraps the existing GateReport without changing
// GateReport's JSON compatibility for current consumers.
type GateReportEnvelope struct {
	SchemaVersion       string            `json:"schema_version"`
	ReportID            string            `json:"report_id"`
	RunID               string            `json:"run_id,omitempty"`
	MachineState        string            `json:"machine_state,omitempty"`
	GateResult          string            `json:"gate_result"`
	Timestamp           time.Time         `json:"timestamp"`
	HardBlocks          []HardBlock       `json:"hard_blocks"`
	AdvisoryFlags       []AdvisoryFlag    `json:"advisory_flags"`
	DriftDetected       bool              `json:"drift_detected"`
	SourceEvidencePaths []string          `json:"source_evidence_paths,omitempty"`
	EventLogCheckpoint  *GateEventRef     `json:"event_log_checkpoint,omitempty"`
	Invocation          GateInvocation    `json:"invocation"`
	EvidenceRefs        []GateEvidenceRef `json:"evidence_refs,omitempty"`
}

// GateEvidenceRef identifies a source evidence artifact used to support a
// gate report. Reports are rebuildable artifacts; these references are not a
// replacement for the append-only event log.
type GateEvidenceRef struct {
	Kind string `json:"kind"`
	Path string `json:"path,omitempty"`
	ID   string `json:"id,omitempty"`
	Note string `json:"note,omitempty"`
}

// GateInvocation records grep-friendly command metadata for the report.
type GateInvocation struct {
	Command     string   `json:"command,omitempty"`
	Args        []string `json:"args,omitempty"`
	FlagArgs    []string `json:"flag_args,omitempty"`
	CWD         string   `json:"cwd,omitempty"`
	ProjectRoot string   `json:"project_root,omitempty"`
	ReportPath  string   `json:"report_path,omitempty"`
	JSONOutput  bool     `json:"json_output,omitempty"`
}

// GateEventRef links a report to an append-only event-log checkpoint without
// making the report file canonical state.
type GateEventRef struct {
	LogPath     string `json:"log_path,omitempty"`
	LastEventID string `json:"last_event_id,omitempty"`
	LastHash    string `json:"last_hash,omitempty"`
}
