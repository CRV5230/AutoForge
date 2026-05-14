package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autoforge/autoforge/internal/confirm"
	"github.com/autoforge/autoforge/internal/core"
	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
)

// Handler dispatches MCP tool invocations to the appropriate core interfaces.
// It holds the dependencies needed to process tool calls.
type Handler struct {
	Machine        *core.Machine
	EventLog       core.EventLogger
	SpecEngine     core.SpecEngine
	PlanEngine     core.PlanEngine
	VerifyGateway  core.VerificationGateway
	ConfirmSurface core.ConfirmationSurface
	DAG            *types.TaskDAG
	Handoff        *core.SpecHandoffPacket
	// SpecPath is the durable .autoforge/spec.json path used by spec.submit.
	// When empty, it defaults to .autoforge/spec.json under the current working directory.
	SpecPath string
}

// NewHandler creates a new Handler with the given dependencies.
func NewHandler(
	machine *core.Machine,
	eventLog core.EventLogger,
	specEngine core.SpecEngine,
	planEngine core.PlanEngine,
	verifyGateway core.VerificationGateway,
	confirmSurface core.ConfirmationSurface,
) *Handler {
	return &Handler{
		Machine:        machine,
		EventLog:       eventLog,
		SpecEngine:     specEngine,
		PlanEngine:     planEngine,
		VerifyGateway:  verifyGateway,
		ConfirmSurface: confirmSurface,
	}
}

// ListTools returns all registered MCP tools with their JSON Schema definitions.
func (h *Handler) ListTools(ctx context.Context) ([]ToolDefinition, error) {
	return ToolDefinitions(), nil
}

// Dispatch routes a tool call by name to the appropriate handler method.
// Returns the result as a JSON-marshalable value or an error.
func (h *Handler) Dispatch(ctx context.Context, toolName string, params json.RawMessage) (any, error) {
	_ = ctx
	switch toolName {
	case "autoforge.task.dispatch":
		return h.handleTaskDispatch(params)
	case "autoforge.task.complete":
		return h.handleTaskComplete(params)
	case "autoforge.status":
		return h.handleStatus(params)
	case "autoforge.verify.run":
		return h.handleVerifyRun(params)
	case "autoforge.spec.submit":
		return h.handleSpecSubmit(params)
	case "autoforge.decision.respond":
		return h.handleDecisionRespond(params)
	default:
		return nil, fmt.Errorf("unknown tool: %q", toolName)
	}
}

// taskDispatchParams holds the parameters for autoforge.task.dispatch.
type taskDispatchParams struct {
	TaskID string `json:"task_id"`
}

// handleTaskDispatch dispatches a task from the DAG to Codex.
func (h *Handler) handleTaskDispatch(raw json.RawMessage) (any, error) {
	var p taskDispatchParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	if p.TaskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}

	if h.Machine.CurrentState() != types.StateRUNNING {
		return nil, fmt.Errorf("machine not running (current state: %s)", h.Machine.CurrentState())
	}

	if h.EventLog != nil {
		id, _ := generateEventID()
		payload, _ := json.Marshal(map[string]string{"task_id": p.TaskID})
		if err := h.EventLog.Append(types.EventLogEntry{
			EventID:   id,
			EventType: types.EventTaskDispatched,
			Timestamp: time.Now(),
			Payload:   payload,
		}); err != nil {
			return nil, fmt.Errorf("log task dispatch: %w", err)
		}
	}

	return map[string]any{
		"task_id": p.TaskID,
		"status":  "dispatched",
		"message": fmt.Sprintf("Task %q dispatched to Codex for execution", p.TaskID),
	}, nil
}

// taskCompleteParams holds the parameters for autoforge.task.complete.
type taskCompleteParams struct {
	TaskID   string `json:"task_id"`
	Evidence string `json:"evidence"`
}

// handleTaskComplete marks a dispatched task as completed with evidence.
func (h *Handler) handleTaskComplete(raw json.RawMessage) (any, error) {
	var p taskCompleteParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	if p.TaskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}
	if p.Evidence == "" {
		return nil, fmt.Errorf("evidence is required")
	}

	result, err := h.Machine.CompleteTaskAndAdvance(p.TaskID, json.RawMessage(p.Evidence), h.DAG)
	if err != nil {
		return nil, fmt.Errorf("complete task: %w", err)
	}

	response := map[string]any{
		"task_id":     p.TaskID,
		"new_state":   result.NewState.String(),
		"next_action": string(result.NextAction),
	}
	if result.NextTask != nil {
		response["next_task"] = result.NextTask.ID
	}
	if result.FailureClass != nil {
		response["failure_class"] = result.FailureClass.String()
	}
	if result.RecoveryStrategy != nil {
		response["recovery_action"] = result.RecoveryStrategy.Action
	}
	return response, nil
}

// handleStatus returns the current state machine status.
func (h *Handler) handleStatus(_ json.RawMessage) (any, error) {
	status := map[string]any{
		"state": h.Machine.CurrentState().String(),
	}

	return status, nil
}

// verifyRunParams holds the parameters for autoforge.verify.run.
type verifyRunParams struct {
	CheckNames []string `json:"check_names"`
}

// handleVerifyRun runs gate verification checks.
func (h *Handler) handleVerifyRun(raw json.RawMessage) (any, error) {
	var p verifyRunParams
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("invalid params: %w", err)
		}
	}

	var report *types.GateReport
	if h.VerifyGateway != nil {
		report = h.VerifyGateway.RunChecks(h.Handoff, h.DAG)
	} else {
		report = (&verify.Gateway{}).RunChecks(h.Handoff, h.DAG)
	}
	if len(p.CheckNames) > 0 {
		var err error
		report, err = filterGateReport(report, p.CheckNames)
		if err != nil {
			return nil, err
		}
	}

	// Convert report to a map for the MCP response.
	hardBlocks := make([]map[string]any, 0, len(report.HardBlocks))
	for _, hb := range report.HardBlocks {
		hardBlocks = append(hardBlocks, map[string]any{
			"name":     hb.Name,
			"passed":   hb.Passed,
			"evidence": hb.Evidence,
		})
	}

	advisoryFlags := make([]map[string]any, 0, len(report.AdvisoryFlags))
	for _, af := range report.AdvisoryFlags {
		advisoryFlags = append(advisoryFlags, map[string]any{
			"name":        af.Name,
			"severity":    af.Severity,
			"description": af.Description,
		})
	}

	result := map[string]any{
		"result":         report.Result.String(),
		"hard_blocks":    hardBlocks,
		"advisory_flags": advisoryFlags,
		"drift_detected": report.DriftDetected,
		"checks_run":     append(reportCheckNames(report.HardBlocks), advisoryCheckNames(report.AdvisoryFlags)...),
	}

	return result, nil
}

func filterGateReport(report *types.GateReport, requested []string) (*types.GateReport, error) {
	if report == nil {
		return report, nil
	}
	wanted := make(map[string]bool, len(requested))
	for _, name := range requested {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("check_names must not contain empty names")
		}
		wanted[name] = false
	}

	filtered := &types.GateReport{
		Result:        report.Result,
		DriftDetected: report.DriftDetected,
	}
	for _, hb := range report.HardBlocks {
		if _, ok := wanted[hb.Name]; ok {
			wanted[hb.Name] = true
			filtered.HardBlocks = append(filtered.HardBlocks, hb)
		}
	}
	for _, af := range report.AdvisoryFlags {
		if _, ok := wanted[af.Name]; ok {
			wanted[af.Name] = true
			filtered.AdvisoryFlags = append(filtered.AdvisoryFlags, af)
		}
	}

	var unknown []string
	for name, found := range wanted {
		if !found {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("unknown check_names: %s", strings.Join(unknown, ", "))
	}
	filtered.Result = aggregateFilteredResult(filtered)
	return filtered, nil
}

func aggregateFilteredResult(report *types.GateReport) types.GateResult {
	for _, hb := range report.HardBlocks {
		if !hb.Passed {
			return types.GateFAILED
		}
	}
	if len(report.AdvisoryFlags) > 0 {
		return types.GateADVISORY
	}
	return types.GateVERIFIED
}

func reportCheckNames(blocks []types.HardBlock) []string {
	names := make([]string, 0, len(blocks))
	for _, block := range blocks {
		names = append(names, block.Name)
	}
	return names
}

func advisoryCheckNames(flags []types.AdvisoryFlag) []string {
	names := make([]string, 0, len(flags))
	for _, flag := range flags {
		names = append(names, flag.Name)
	}
	return names
}

// specSubmitParams holds the parameters for autoforge.spec.submit.
type specSubmitParams struct {
	Goal               string        `json:"goal"`
	Modules            []moduleParam `json:"modules"`
	AcceptanceCriteria []string      `json:"acceptance_criteria"`
	Risks              []string      `json:"risks"`
	Assumptions        []string      `json:"assumptions"`
}

type moduleParam struct {
	Name       string   `json:"name"`
	Purpose    string   `json:"purpose"`
	Inputs     []string `json:"inputs"`
	Outputs    []string `json:"outputs"`
	Interfaces []string `json:"interfaces"`
}

// handleSpecSubmit processes a submitted spec and prepares it for planning.
func (h *Handler) handleSpecSubmit(raw json.RawMessage) (any, error) {
	var p specSubmitParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	p.Goal = strings.TrimSpace(p.Goal)
	if p.Goal == "" {
		return nil, fmt.Errorf("goal is required")
	}

	modules := make([]core.ModuleSpec, len(p.Modules))
	for i, m := range p.Modules {
		m.Name = strings.TrimSpace(m.Name)
		if m.Name == "" {
			return nil, fmt.Errorf("modules[%d].name is required when modules are provided", i)
		}
		modules[i] = core.ModuleSpec{
			Name:       m.Name,
			Purpose:    m.Purpose,
			Inputs:     m.Inputs,
			Outputs:    m.Outputs,
			Interfaces: m.Interfaces,
		}
	}

	packet := &core.SpecHandoffPacket{
		Goal:               p.Goal,
		Modules:            modules,
		AcceptanceCriteria: p.AcceptanceCriteria,
		Risks:              p.Risks,
		Assumptions:        p.Assumptions,
	}

	specPath, err := h.persistSpecHandoff(packet)
	if err != nil {
		return nil, err
	}
	h.Handoff = packet

	warnings := specSubmitWarnings(packet)
	readyForPlan := len(warnings) == 0
	message := "Spec validated and persisted for explicit plan generation. Run 'autoforge plan' to build the task DAG."
	if !readyForPlan {
		message = "Spec validated and persisted, but additional detail is needed before plan generation."
	}

	_ = h.SpecEngine // Future: delegate to injected spec engine
	_ = h.PlanEngine // Future: trigger plan generation

	return map[string]any{
		"status":              "persisted",
		"goal":                packet.Goal,
		"module_count":        len(packet.Modules),
		"acceptance_criteria": len(packet.AcceptanceCriteria),
		"risks":               len(packet.Risks),
		"spec_path":           specPath,
		"validated":           true,
		"ready_for_plan":      readyForPlan,
		"warnings":            warnings,
		"message":             message,
	}, nil
}

func (h *Handler) persistSpecHandoff(packet *core.SpecHandoffPacket) (string, error) {
	specPath := h.SpecPath
	if specPath == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve working directory: %w", err)
		}
		specPath = filepath.Join(wd, ".autoforge", "spec.json")
	}
	if err := os.MkdirAll(filepath.Dir(specPath), 0o755); err != nil {
		return "", fmt.Errorf("create spec directory: %w", err)
	}
	data, err := json.MarshalIndent(packet, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal spec handoff: %w", err)
	}
	if err := os.WriteFile(specPath, append(data, '\n'), 0o644); err != nil {
		return "", fmt.Errorf("write spec handoff: %w", err)
	}
	return specPath, nil
}

func specSubmitWarnings(packet *core.SpecHandoffPacket) []string {
	var warnings []string
	if len(packet.Modules) == 0 {
		warnings = append(warnings, "no modules provided; autoforge plan requires at least one module")
	}
	if len(packet.AcceptanceCriteria) == 0 {
		warnings = append(warnings, "no acceptance_criteria provided; generated plan may lack coverage targets")
	}
	return warnings
}

// decisionRespondParams holds the parameters for autoforge.decision.respond.
type decisionRespondParams struct {
	CardID   string `json:"card_id"`
	Decision string `json:"decision"`
	Feedback string `json:"feedback"`
}

// handleDecisionRespond processes a human response to a decision card.
func (h *Handler) handleDecisionRespond(raw json.RawMessage) (any, error) {
	var p decisionRespondParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	if p.CardID == "" {
		return nil, fmt.Errorf("card_id is required")
	}
	if p.Decision == "" {
		return nil, fmt.Errorf("decision is required")
	}

	var resolution types.ResolutionOutcome
	var canonicalDecision string
	switch p.Decision {
	case "approve", "approved":
		resolution = types.ResolutionAPPROVED
		canonicalDecision = "approved"
	case "revise", "revised":
		resolution = types.ResolutionREVISED
		canonicalDecision = "revised"
	case "block", "blocked":
		resolution = types.ResolutionBLOCKED
		canonicalDecision = "blocked"
	default:
		return nil, fmt.Errorf("invalid decision %q: must be one of: approve, revise, block, approved, revised, blocked", p.Decision)
	}

	recordedAt := time.Now()

	// Log the decision event.
	if h.EventLog != nil {
		id, _ := generateEventID()
		payload, _ := json.Marshal(map[string]string{
			"card_id":  p.CardID,
			"outcome":  canonicalDecision,
			"feedback": p.Feedback,
		})
		if err := h.EventLog.Append(types.EventLogEntry{
			EventID:   id,
			EventType: types.EventDecisionResponded,
			Timestamp: time.Now(),
			Payload:   payload,
		}); err != nil {
			return nil, fmt.Errorf("log decision response: %w", err)
		}
	}

	// Record decision in quality tracker if the surface has one.
	if s, ok := h.ConfirmSurface.(*confirm.Surface); ok && s.Tracker != nil {
		if pending := s.PendingCard(); pending != nil {
			latency := recordedAt.Sub(pending.CreatedAt)
			confirm.RecordDecisionOnResolve(s, p.CardID, canonicalDecision, latency)
		}
	}

	// Drive the machine based on the decision outcome.
	switch resolution {
	case types.ResolutionAPPROVED:
		if err := h.Machine.Transition(types.StateRUNNING, "human_approved"); err != nil {
			return nil, fmt.Errorf("transition to RUNNING: %w", err)
		}
	case types.ResolutionBLOCKED:
		if err := h.Machine.Transition(types.StateBLOCKED, "human_blocked"); err != nil {
			return nil, fmt.Errorf("transition to BLOCKED: %w", err)
		}
	case types.ResolutionREVISED:
		if err := h.Machine.Transition(types.StateRUNNING, "human_approved"); err != nil {
			return nil, fmt.Errorf("transition to RUNNING: %w", err)
		}
	}

	response := map[string]any{
		"card_id":    p.CardID,
		"decision":   canonicalDecision,
		"resolution": resolution.String(),
		"new_state":  h.Machine.CurrentState().String(),
		"message":    fmt.Sprintf("Decision card %q resolved as %s", p.CardID, canonicalDecision),
	}

	if p.Feedback != "" {
		response["feedback"] = p.Feedback
	}

	return response, nil
}

// generateEventID returns a hex-encoded random 64-bit event identifier.
func generateEventID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
