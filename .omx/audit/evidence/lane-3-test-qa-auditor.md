# Lane 3 — Test & QA Auditor Evidence (worker-2)

## Commands / evidence logs

- `go test ./...`: `.omx/audit/logs/worker-2-go-test-all.log`
- `go test -race ./...`: `.omx/audit/logs/worker-2-go-test-race.log`
- `go test ./... -coverprofile=.omx/audit/logs/worker-2-coverage.out`: `.omx/audit/logs/worker-2-coverage.log`
- Compile-only discovery: `.omx/audit/logs/worker-2-lint-quality.log`

## Evidence-backed findings

1. **Unit/integration/race baseline is green.**
   - `go test ./...` passed for all listed packages.
   - `go test -race ./...` passed for all listed packages.
   - Compile-only `go test -run TestDoesNotExist ./...` passed.

2. **Overall statement coverage is 66.9%, with important gaps in verification memory checks.**
   - Coverage total: `66.9%` (`.omx/audit/logs/worker-2-coverage.log`).
   - `internal/verify/memory_check.go` functions are all `0.0%`: `CheckEventLogIntegrity`, `CheckEventLogReplay`, `CheckProjectionConsistency`, `CheckGitEvidence`, `CheckRestartRecovery`, `CheckDecisionContextDrift` (`.omx/audit/logs/worker-2-coverage.log`).
   - These functions are central to event-log/source-of-truth and restart-recovery claims, so they need focused regression tests before a release-readiness claim.

3. **v0.5 release proof path was not fully exercised in this audit to avoid mutating target runtime state.**
   - Build + help smoke passed (`.omx/audit/logs/worker-2-build-cli-smoke.log`).
   - Disposable `init` + `status` passed (`.omx/audit/logs/worker-2-disposable-cli-smoke.log`).
   - Not exercised here: `run --run-id`, report JSON validation, `gate_result` event linkage, `status --report`, because those should be generated in a disposable release-smoke lane with preserved artifacts per `docs/release-evidence-checklist.md:21-55`.
