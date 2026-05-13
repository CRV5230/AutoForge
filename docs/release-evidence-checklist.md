# AutoForge V2 Release Evidence Checklist

Use this checklist for v0.5.0 and later release/promotion decisions. It intentionally separates implementation proof from release proof and merge approval.

## 1. Deterministic tests

- [ ] `GOCACHE=/tmp/autoforge-v2-v050-gocache GOPROXY=off go test -count=1 ./...`
- [ ] `GOCACHE=/tmp/autoforge-v2-v050-racecache GOPROXY=off go test -race -count=1 ./...`
- [ ] `GOCACHE=/tmp/autoforge-v2-v050-gocache GOPROXY=off go vet ./...`
- [ ] `gofmt -l $(find cmd internal pkg test -name '*.go' | sort)` prints nothing.

Record the command, exit status, and output location. Passing these commands means tests are green; it does not prove release readiness by itself.

## 2. Report contract proof

- [ ] `verify` and/or `gate` can write a machine-readable report artifact.
- [ ] The report artifact parses as JSON, for example with `python -m json.tool <report>`.
- [ ] The report includes report id, gate result, timestamp, hard blocks, advisory flags, drift flag, source evidence paths, and invocation metadata.
- [ ] Result semantics are tested for `VERIFIED`, `ADVISORY`, `FAILED`, `NOT_VERIFIED`, and `REQUIRES_HUMAN` where applicable.

## 3. Disposable project smoke

- [ ] Smoke uses a new temp directory, not the repository checkout.
- [ ] `autoforge init` succeeds in the disposable project.
- [ ] At least one `run --run-id <id>` execution produces run/attempt evidence.
- [ ] `verify` or `gate` writes a report under `.autoforge/reports/` or another documented path.
- [ ] The report artifact is valid JSON.
- [ ] Smoke paths are recorded so a reviewer can inspect artifacts before cleanup.

Suggested path variables:

```bash
TMPDIR=$(mktemp -d /tmp/autoforge-release-smoke-XXXXXX)
PROJECT="$TMPDIR/project"
RUN_ID="release-smoke-run"
REPORT="$PROJECT/.autoforge/reports/gate-release-smoke.json"
```

## 4. Run/status proof

- [ ] `status --run-id <id>` shows run id, machine status, attempt count, attempt statuses, and evidence path(s).
- [ ] Stale/interrupted/blocked attempts, if present, are visible and not hidden behind a green summary.
- [ ] Operator output is copied into the closeout evidence.

## 5. Verify/gate report proof

- [ ] The chosen CLI shape is recorded exactly, for example `verify --report <path>`, `verify --json --out <path>`, or `report gate --latest`.
- [ ] Operator inspection can display or locate the report without manually hunting raw logs.
- [ ] The displayed summary includes result, report id, hard-block count, advisory count, and evidence path(s).

## 6. Event-log integrity proof

- [ ] `.autoforge/event.log` contains a `gate_result` event for the smoke.
- [ ] The event includes report linkage (`report_id`, `report_path`, or equivalent evidence basis) when a report was written.
- [ ] Replay/status behavior remains deterministic if report files are treated as artifacts rather than canonical state.
- [ ] Projection/cache output is not used as the sole source of truth.

## 7. Human decision boundaries

- [ ] `FAILED`, `NOT_VERIFIED`, and `REQUIRES_HUMAN` are documented as release blockers.
- [ ] `ADVISORY` is documented as hard checks passed with review-required risk.
- [ ] Any human-gated decision is explicitly captured in the evidence file; no automatic promotion is inferred.

## 8. Release reviewer signoff

- [ ] Independent release/code review was run after implementation and smoke evidence were recorded.
- [ ] The reviewer returned no `REQUEST CHANGES` blocker.
- [ ] Remaining non-blocking notes are recorded with owner/follow-up decision.
- [ ] Merge is performed only after explicit user/maintainer confirmation.

## Final verdict template

```text
Verdict: NOT RELEASE READY | IMPLEMENTATION READY | RELEASE READY, NOT MERGED | MERGE READY
Commit: <sha>
Tests: <PASS/FAIL summary>
Smoke project: <path>
Report artifact: <path>
Event linkage: <event id or grep output reference>
Status/report inspection: <output reference>
Reviewer signoff: <verdict/reference>
Human decision: <explicit approval or blocker>
```
