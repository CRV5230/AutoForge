# Context Snapshot — v0.5.0 AutoForge-native gate/decision depth

## Task statement
Clarify and then execute v0.5.0 work after correcting the product boundary: OMX is a development/audit harness and must not become an AutoForge product runtime dependency.

## Desired outcome
Produce an execution-ready v0.5.0 spec for AutoForge-native gate/report/status/human-decision capabilities, then hand off to autopilot.

## Stated solution
Run deep-interview first, then autopilot.

## Probable intent hypothesis
The user wants v0.5.0 to productize the useful release-gate evidence lessons from the audit, while keeping all product state and runtime behavior inside AutoForge-owned surfaces such as `.autoforge/event.log`, `.autoforge/reports/**`, `.autoforge/evidence/**`, and CLI commands.

## Known facts/evidence
- `docs/v0.5.0-verification-gate-depth.md` already frames v0.5.0 as verification/report/status depth and says release proof uses `.autoforge/reports/` plus `gate_result` event linkage.
- `docs/release-evidence-checklist.md` separates tests-green, report proof, disposable smoke, event-log integrity, human boundaries, and reviewer signoff.
- Current repo has existing product surfaces in `internal/cli/{gate,status,verify,report}.go`, `internal/confirm/**`, `internal/core/**`, and `pkg/types/{gate,report,event}.go`.
- `.omx/**` is development/audit workflow state, not product runtime state.
- Current worktree has a modified `.omx/audit/reports/human-release-decision-v0.4.0.md`; this is release-process evidence, not product source.

## Constraints
- Do not make AutoForge read or write `.omx/**` as a product feature.
- Use `.autoforge/**` and event-log-first design for product state.
- Preserve conservative MVP boundaries: no web UI, SQLite, embedding search, or product multi-agent runtime.
- Human decisions must remain explicit, not inferred from tests or reports.

## Unknowns/open questions
- Whether v0.5.0 should include a new product CLI for recording human decisions, or only schema/status/report hardening.
- Whether release-specific semantics should be a product-level concept now or remain operator docs plus generic gate/human-decision events.
- Exact acceptance criteria for autopilot implementation.

## Decision-boundary unknowns
- How much CLI surface may be added autonomously.
- Whether `confirm` should own the human decision product API or whether `gate/status` should remain read-only and report-oriented.

## Likely codebase touchpoints
- `internal/cli/gate.go`, `internal/cli/status.go`, `internal/cli/verify.go`, `internal/cli/report.go`
- `internal/confirm/**`
- `internal/core/machine.go`, `internal/core/interfaces.go`
- `pkg/types/gate.go`, `pkg/types/report.go`, `pkg/types/event.go`, `pkg/types/confirm.go`
- `docs/v0.5.0-verification-gate-depth.md`, `docs/release-evidence-checklist.md`

## Prompt-safe initial-context summary status
not_needed
