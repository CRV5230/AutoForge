# Lane 3 — Test & QA Audit Evidence Summary

**Scope:** read-only audit of test layout, key test files, documented test commands, and existing audit/test artifacts.
**Repo:** `/home/crv/project/project/Hermes/projects/AutoForge_V2`
**Date:** 2026-05-14 Asia/Shanghai

## Test layout
- `cmd/autoforge/main_test.go:50-439` — top-level CLI wiring tests for version, status, init, interview, plan, run, mcp, verify, log, and memory-check paths.
- `internal/cli/*_test.go` — command-layer tests for gate/init/interview/log/mcp/memory/plan/root/run/status/stop/verify/version.
- `internal/core/*_test.go`, `internal/mcp/*_test.go`, `internal/memory/*_test.go`, `internal/plan/*_test.go`, `internal/spec/*_test.go`, `internal/verify/*_test.go`, `pkg/types/*_test.go` — subsystem unit tests.
- `test/integration/*_test.go` — integration/e2e-style coverage.

## Key test files
- `internal/cli/run_test.go:51-1105` — run-loop, bounded concurrency, stale-attempt retry, Codex lifecycle, missing/malformed plan, resume/replay.
- `internal/cli/verify_test.go:28-183` — gate report, non-zero gate results, JSON envelope, `--report` output.
- `internal/core/machine_test.go:35-977` — state machine transitions, failure routing, replay, concurrency, recovery.
- `internal/mcp/server_test.go:30-348` and `internal/mcp/handlers_test.go:72-283` — tool definitions, HTTP auth, dispatch, shutdown, outcome handling.
- `internal/memory/event_log_test.go:12-240` and `internal/memory/state_files_test.go:12-174` — append/replay, corruption detection, startup recovery, state projections.
- `internal/plan/dag_test.go:25-311`, `internal/plan/readiness_test.go:9-65`, `internal/plan/task_validator_test.go:5-193` — DAG/build/validation/readiness.
- `internal/spec/interview_test.go:10-430`, `internal/spec/readiness_test.go:10-71`, `internal/spec/landscape_test.go:9-116` — interview/spec readiness and output.
- `internal/verify/drift_test.go:14-271`, `internal/verify/gateway_test.go:18-868`, `internal/verify/report_test.go:10-75`, `internal/verify/results_test.go:9-35` — drift, gate semantics, report envelope, result-state contracts.
- `test/integration/e2e_test.go:20-257`, `test/integration/mcp_test.go:16-344`, `test/integration/memory_test.go:15-201`, `test/integration/state_machine_test.go:24-200` — integration coverage.

## Commands advertised in docs/Makefile
- `Makefile:5-21` — `build`, `test`, `test-cover`, `lint`, `vet`, `bench`, `clean`.
  - `build`: `go build -ldflags "-X main.Version=0.3.0" -o autoforge ./cmd/autoforge`
  - `test`: `go test -race ./...`
  - `test-cover`: `go test -cover ./...`
  - `lint`: `golangci-lint run ./...`
  - `vet`: `go vet ./...`
  - `bench`: `go test -bench=. -benchmem ./internal/memory/ ./internal/verify/`
- `README.md:41-55` — CLI docs list `version`, `init`, `interview`, `plan`, `run`, `stop`, `status`, `gate`, `verify`, `memory check`, `log`, `mcp`.
- `docs/release-evidence-checklist.md:5-49` — deterministic test commands, report contract proof, disposable smoke commands, and `status`/report inspection.
- `docs/v0.5.0-verification-gate-depth.md:60-83` — operator proof path with `init`, `run --run-id`, `verify --report`, `python -m json.tool`, `gate --report`, `status --run-id`, `status --report`, and `grep -F 'gate_result'`.

## Existing audit/test artifacts
- `.omx/audit/evidence/logs/comprehensive-audit-commands-20260513T213658Z.log:1819-1864` — captured `go test`, `go test -race`, `go vet`, `gofmt`, and `golangci-lint` command output.
- `.omx/audit/evidence/logs/runtime-smoke-20260513T2138.log:40-59` — runtime smoke with `File Missing`, `Traceability`, `Performance Risk`, and `Spec-Plan Drift` findings.
- `.omx/audit/evidence/logs/report-contract-smoke-20260513T2139.log:105-283` — report contract smoke, including `Performance Risk` and `Cannot check spec-plan consistency` entries.
- `.omx/audit/matrices/phase-completion-matrix.md:26-114` — matrix recording `go test`, `go test -race`, `go vet`, `gofmt -l`, and release/readiness status rows.
- `.omx/audit/evidence/project-inventory.md` — broader repository inventory and command evidence.

## Notes
- `find .omx/audit/qa` returned no files in this scan.
- This summary does not claim current pass/fail status beyond the evidence explicitly cited above.
