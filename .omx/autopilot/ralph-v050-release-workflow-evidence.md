# Ralph Evidence — v0.5.0 AutoForge-native Release Workflow

## Implemented behavior

- Added `autoforge release` product command group.
- Added `release evidence` to record provider-neutral release evidence refs under `.autoforge/release/evidence.json` and append `release_evidence_recorded` events.
- Added `release decide` to record explicit human release decisions and append `release_decision_recorded` events.
- Added `release status` to derive release readiness from product event log / bundle artifact and optionally write `.autoforge/reports/release-readiness.json`.
- Added product types for release evidence bundles, release decisions, and readiness reports.
- Machine replay now acknowledges release evidence/decision events.
- Updated v0.5.0 docs with product-native release workflow boundaries.

## Product boundaries preserved

- No `.omx/**` product dependency.
- No GitHub API / `gh` product dependency.
- No tag/publish automation.
- No web UI/SaaS.

## Verification evidence

- `.omx/autopilot/logs/v050-release-workflow-final-verification-20260514T1134Z.log`
  - `go test -count=1 ./...` PASS
  - `go test -race -count=1 ./...` PASS
  - `go vet ./...` PASS
  - `gofmt -l ...` empty
- `.omx/autopilot/logs/v050-release-workflow-smoke-20260514T1131Z.log`
  - Disposable project release evidence recorded
  - Missing decision reports `REQUIRES_HUMAN`
  - `approved-with-risks` reports `RELEASE_READY_WITH_RISKS`
  - JSON report validates
  - event log contains release evidence and decision events

## Changed files

- `pkg/types/event.go`
- `pkg/types/release.go`
- `internal/core/machine.go`
- `internal/cli/root.go`
- `internal/cli/release.go`
- `internal/cli/release_test.go`
- `docs/v0.5.0-verification-gate-depth.md`
