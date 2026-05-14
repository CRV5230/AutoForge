# Ralplan — v0.5.0 AutoForge-native Release Workflow

## Source of truth

- Deep interview spec: `.omx/specs/deep-interview-v050-autoforge-native-release-workflow.md`
- Product boundary correction: `.omx/**` is development/audit state only; AutoForge product runtime must use `.autoforge/**` and event log.

## PRD

### Problem

AutoForge can produce gate reports and event-log evidence, but release readiness remains an operator/audit process stitched together outside the product. v0.5.0 should make release readiness a product-native evidence bundle plus decision workflow without depending on provider APIs or release publication automation.

### Goals

1. Add AutoForge-native release evidence bundle/report under `.autoforge/**`.
2. Record human release decisions as append-only product events in `.autoforge/event.log`.
3. Provide status/inspection output for release readiness and evidence refs.
4. Keep external CI/vulnerability/review/smoke evidence provider-neutral as manually supplied refs.
5. Preserve `tests green != release ready` semantics.

### Non-goals

- No `.omx/**` product dependency.
- No GitHub API / `gh` product dependency.
- No automatic tag/publish/release/deploy actions.
- No web UI/SaaS.
- No SQLite/embedding/product multi-agent expansion.

### Proposed CLI shape

Conservative additive command group:

```bash
autoforge release evidence --kind <kind> --path <path-or-url> --note <note>
autoforge release decide --decision pending|approved|approved-with-risks|rejected --reviewer <name> --evidence <ref> --note <note>
autoforge release status [--report <path>]
```

Implementation may choose minimal flag details, but it must remain provider-neutral and `.autoforge`-native.

### Product state

- Evidence artifact: `.autoforge/release/evidence.json`
- Optional release report: `.autoforge/reports/release-readiness.json`
- Source of truth: `.autoforge/event.log`
- Event types:
  - `release_evidence_recorded`
  - `release_decision_recorded`

### Release readiness semantics

- Missing human decision => `REQUIRES_HUMAN`
- Rejected decision => `NOT_RELEASE_READY`
- Approved / approved-with-risks plus evidence refs => `RELEASE_READY` / `RELEASE_READY_WITH_RISKS`
- Tests/gate report evidence alone must not imply release approval.

## Test spec

Required tests:

1. `release evidence` appends release evidence event and persists provider-neutral evidence refs under `.autoforge/release/evidence.json`.
2. `release decide --decision approved` appends human decision event and does not use `.omx` paths.
3. `release status` reports `REQUIRES_HUMAN` when evidence exists but no decision exists.
4. `release status` reports approved/rejected states based on event log replay.
5. `release status --report` writes/inspects release readiness report JSON under `.autoforge/reports`.
6. Regression check: source contains no `.omx` dependency in product release workflow files.

## Verification commands

```bash
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
gofmt -l $(find cmd internal pkg test -name '*.go' | sort)
```

## Stop conditions

- Do not implement external CI fetching.
- Do not implement tag/publish.
- Do not read/write `.omx/**` in product code.
- If release workflow requires broad state-machine refactor, stop and return to planning.
