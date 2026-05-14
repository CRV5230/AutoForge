# RALPLAN — Post-remediation Release Readiness Autopilot

## RALPLAN-DR Summary

### Principles
1. Evidence gates over confidence: no finding closure without command/file evidence.
2. Tests green is not release approval.
3. Conservative MVP: close release-risk gaps without adding post-MVP features.
4. Audit artifacts must reflect current code truth after remediation.
5. Security and release evidence paths must be machine-readable and reproducible.

### Decision Drivers
1. The seven BLOCKER/HIGH findings have code fixes and evidence, but audit reports still show OPEN/RED.
2. Remaining release-impacting medium/watch gaps are mostly evidence, CI/docs, negative tests, and redaction policy.
3. Release gate needs a clean or explicitly approved baseline and retained verification logs.

### Viable Options
| Option | Description | Pros | Cons | Verdict |
|---|---|---|---|---|
| A | Documentation-only audit status update. | Fast; low risk. | Leaves release-impacting code/test gaps open. | Rejected: insufficient for user step 3. |
| B | Update audit status and fix bounded non-BLOCKER release risks. | Improves release readiness without scope expansion. | More code/test work. | Chosen. |
| C | New version feature work. | Advances roadmap. | Violates current release-hardening priority. | Rejected. |

## PRD

### Scope
- Re-run post-remediation verification.
- Update audit ledger/report for F-001/F-002/F-003/F-004/F-005/F-012/F-014 as fixed with evidence and release approval pending.
- Address remaining non-BLOCKER/HIGH release-impacting gaps where local repo changes are sufficient:
  - F-006: simulated run evidence must be machine-readable and excluded from release proof.
  - F-008: add local CI/release gate workflow or equivalent repo-local automation.
  - F-010: add malformed/empty status latest-report tests.
  - F-013: add memory verify failure-path coverage.
  - F-015: define and enforce task evidence artifact redaction policy where feasible.
- Preserve unknowns for external tracker, human release approval, performance profiling, and external vulnerability tooling if unavailable.

### Non-goals
- No release approval.
- No UI/SQLite/embedding/product multi-agent expansion.
- No external tracker reconciliation without export.
- No broad performance optimization beyond recommendations/evidence capture.

## Test Spec
- `git status --short --branch`
- `go test -count=1 ./...`
- `go test -race -count=1 ./...`
- `go vet ./...`
- `gofmt -l $(find cmd internal pkg test -name '*.go' | sort)`
- focused tests for F-006/F-010/F-013/F-015 if code changes are made.
- release gate smoke: disposable project verify/gate reports and status inspection where applicable.

## ADR

Decision: continue v0.4.0 release-hardening branch with bounded remediation and audit status update, not a new version line.

Drivers: current status is post-BLOCKER/HIGH green but not release-approved; remaining release-impacting gaps are local and bounded.

Alternatives considered: docs-only update; new version feature work; full release approval. Rejected because they either under-fix or overstep authority.

Consequences: more tests/docs/CI artifacts may be added, but release remains pending human gate.

## Ralph Handoff
1. Run verification baseline and save logs under `.omx/audit/remediation/logs/`.
2. Implement bounded fixes for F-006/F-008/F-010/F-013/F-015 where supported locally.
3. Update `.omx/audit/findings/findings-ledger.md` and add a post-remediation release gate report.
4. Re-run full verification and persist evidence.
5. Do not approve release.
