# Deep Interview Spec — v0.5.0 AutoForge-native Release Workflow

## Metadata

- **Profile:** standard
- **Context type:** brownfield
- **Final ambiguity:** 12%
- **Threshold:** 20%
- **Context snapshot:** `.omx/context/v050-autoforge-native-gate-decision-20260514T104940Z.md`
- **Primary handoff:** `$autopilot`

## Intent

Build v0.5.0 as an AutoForge-native full release workflow that converts release readiness from scattered operator/audit notes into product-owned `.autoforge` evidence, event-log entries, reports, and status/gate decisions.

## Desired outcome

An operator can use AutoForge itself to assemble a release evidence bundle, record/inspect human release decisions, and receive a release readiness verdict without AutoForge depending on `.omx`, GitHub APIs, tag/publish automation, web UI, or SaaS.

## In scope

1. Product-native release evidence bundle under `.autoforge/**`.
2. Product-native release report or release section in existing gate report.
3. Event-log linkage for release evidence and human decisions.
4. Human decision event semantics: pending/approved/approved-with-risks/rejected.
5. Status/gate surfaces that can report release readiness from product-owned evidence.
6. External CI/vulnerability/smoke/review evidence as manually supplied refs/paths/URLs, not fetched from providers.
7. Tests and docs proving tests-green is not release-ready.

## Out of scope / non-goals

1. No `.omx/**` product dependency.
2. No GitHub API or `gh` dependency in product code.
3. No automatic `git tag`, tag push, GitHub Release creation, artifact publishing, or deployment.
4. No web UI, hosted dashboard, or SaaS approval system.
5. No SQLite, embedding search, product multi-agent runtime, or distributed release orchestration.

## Decision boundaries

Autopilot may decide implementation details inside existing conservative Go/Cobra architecture, including exact CLI flag naming, provided it preserves:

- `.autoforge/event.log` as source of truth;
- reports/evidence files as artifacts, not canonical state;
- no `.omx` reads/writes from product code;
- no external provider API dependency;
- no tag/publish automation.

Autopilot must not decide to expand into web UI, GitHub integration, or publish automation without renewed user approval.

## Constraints

- State machine first.
- Append-only event log over mutable state.
- Evidence gates, not confidence gates.
- Human-gated release decisions remain explicit.
- Conservative first: small product-native slice, minimal architectural churn.

## Testable acceptance criteria

1. A release evidence bundle/report can be created or updated under `.autoforge/**` using AutoForge CLI only.
2. Release readiness remains `NOT_RELEASE_READY` or equivalent when required evidence or human decision is missing, even if tests pass.
3. A human decision can be recorded as a product event in `.autoforge/event.log` with decision value and evidence refs.
4. `status` or `gate` can inspect/display the release readiness decision and evidence refs.
5. Product code has no `.omx` path dependency for release workflow behavior.
6. Product code has no GitHub/`gh` provider dependency for release workflow behavior.
7. Unit/integration tests cover missing evidence, approved decision, rejected decision, and evidence/report linkage.
8. Existing verification commands pass: `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `gofmt` check.

## Brownfield evidence notes

- Existing docs already define v0.5.0 gate/report/status depth using `.autoforge/reports/**` and `gate_result` linkage.
- Existing code already has gate report envelope types, status report inspection, confirmation surface, event log, and gate result constants.
- OMX audit artifacts are development evidence only and must not become product runtime inputs.

## Residual risks

- “Full release workflow” must stay provider-neutral; otherwise the slice can accidentally become GitHub-specific.
- Human decision semantics must be product-native but not equivalent to automatic release approval.
- Reports must remain artifacts; event log remains source of truth.
