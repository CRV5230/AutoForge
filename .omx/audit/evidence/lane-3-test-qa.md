# Lane 3 — Test & QA Auditor Evidence

Scope: AutoForge V2 test coverage, gaps, flaky/e2e risk, and regression verification. Target repository was inspected read-only except this audit artifact and logs under `.omx/audit/**`.

## Verification commands

| Check | Result | Evidence |
|---|---:|---|
| Unit/integration suite | PASS | `.omx/audit/evidence/logs/go-test-count1.log:2-14` (`go test -count=1 ./...`) |
| Race suite | PASS | `.omx/audit/evidence/logs/go-test-race.log:2-14` (`go test -race -count=1 ./...`) |
| Vet | PASS | `.omx/audit/evidence/logs/go-vet.log:2-3` (`go vet ./...`) |
| Build | PASS | `.omx/audit/evidence/logs/go-build-tmp.log:2-3` (`go build -o /tmp/autoforge-v2-audit-autoforge ./cmd/autoforge`) |
| gofmt | PASS after corrected command | `.omx/audit/evidence/logs/gofmt-list-rerun.log:2-3` (`find ... -print0 | xargs -0 gofmt -l`, empty output, exit 0) |
| Coverage | PASS command, coverage gaps remain | `.omx/audit/evidence/logs/go-test-cover.log:2-14` |
| Linter | BLOCKED by environment | `.omx/audit/evidence/logs/golangci-lint.log:2-3` (`golangci-lint: command not found`) |

Note: `.omx/audit/evidence/logs/gofmt-list.log` is not used as verdict evidence because my first shell wrapper expanded newline-separated filenames into a malformed script and exited 126. The corrected NUL-delimited rerun above is the authoritative gofmt evidence.

## Existing test surface

- Test files found: 49 `*_test.go` files across `cmd/autoforge`, `internal/*`, `pkg/types`, and `test/integration` (`find ... -name '*_test.go'` command captured in worker terminal output during this lane).
- Integration package covers drift, e2e, MCP, memory, and state-machine scenarios: `test/integration/drift_test.go:17`, `test/integration/e2e_test.go:20`, `test/integration/mcp_test.go:16`, `test/integration/memory_test.go:15`, `test/integration/state_machine_test.go:24`.
- CLI regression tests cover run-loop concurrency/resume/Codex-path behavior: `internal/cli/run_test.go:442`, `internal/cli/run_test.go:470`, `internal/cli/run_test.go:497`, `internal/cli/run_test.go:729`, `internal/cli/run_test.go:774`, `internal/cli/run_test.go:889`, `internal/cli/run_test.go:911`, `internal/cli/run_test.go:928`.
- Verification gateway tests cover required files, event-log integrity, replay, evidence, traceability, build/test binary-check wrappers, and advisory aggregation: `internal/verify/gateway_test.go:74`, `internal/verify/gateway_test.go:120`, `internal/verify/gateway_test.go:200`, `internal/verify/gateway_test.go:275`, `internal/verify/gateway_test.go:366`, `internal/verify/gateway_test.go:399`, `internal/verify/gateway_test.go:519`, `internal/verify/gateway_test.go:683`.

## Evidence-backed QA gaps / risks

1. **E2E happy path is partly synthetic, not a real CLI operator flow.**
   - Evidence: `test/integration/e2e_test.go:19-20` describes init/interview/plan/run/verify, but the run phase is explicitly simulated at `test/integration/e2e_test.go:109-127` by mutating task status in memory rather than invoking `autoforge run` as an external CLI.
   - Impact: unit/integration tests are green, but this does not fully prove an operator-level end-to-end flow.

2. **MCP stdio client tests can silently skip if no built `autoforge` binary or PATH binary exists.**
   - Evidence: `internal/mcp/client_test.go:13-17`, `internal/mcp/client_test.go:35-39`, `internal/mcp/client_test.go:65-69`, and `internal/mcp/client_test.go:109-113` all call `resolveTestBinary()` and `t.Skipf` on failure; `resolveTestBinary` only checks `./autoforge` and PATH at `internal/mcp/client_test.go:136-148`.
   - Impact: `go test ./...` can pass while the stdio client subprocess path is not exercised in a clean checkout without a prebuilt binary.

3. **Codex execution tests use fakes/hooks rather than a live Codex subprocess.**
   - Evidence: fake `codex` shell script and injected `evidenceGenerator` are used in `internal/cli/run_test.go:729-770`; selected-root regression also uses a fake `codex` and injected hook at `internal/cli/run_test.go:774-825`; missing-CLI behavior is covered at `internal/cli/run_test.go:889-938`.
   - Impact: regression coverage is strong for orchestration contracts, but live Codex subprocess behavior remains outside deterministic CI tests.

4. **Coverage command exposes low package coverage in public/runtime-sensitive areas.**
   - Evidence: `.omx/audit/evidence/logs/go-test-cover.log:2-14` reports `cmd/autoforge` 0.0%, `internal/mcp` 38.3%, `internal/memory` 50.7%, and `pkg/types` 36.1% statement coverage.
   - Impact: low coverage alone is not a defect, but it identifies review priority for CLI entrypoint, MCP transport, memory persistence, and public type contracts.

5. **Some verification gateway “binary check” tests assert skip/pass semantics inside test binaries rather than executing build/test failure checks.**
   - Evidence: `internal/verify/gateway_test.go:399-421` expects `CheckBuildFailure` to pass/skip even with syntactically broken Go; `internal/verify/gateway_test.go:519-524` expects `CheckTestFailure` to pass/skip in a test binary.
   - Impact: these tests verify safe test-environment behavior, not real build/test-failure detection on an external project.

6. **`status --latest-report` and `verify` report paths have happy-path coverage but limited malformed artifact coverage.**
   - Evidence: `internal/cli/status_test.go:167-194` covers latest report selection among two files; `internal/cli/verify_test.go:122-188` covers JSON/report envelope creation and report flag writes.
   - Gap: this lane did not find tests for invalid JSON latest reports, schema-mismatched reports, empty report dirs, or report-write I/O failures on those exact command paths.

## Lane verdict

**PARTIAL / QA-GREEN-WITH-GAPS.** Deterministic Go verification is green (`go test`, race, vet, build, gofmt), but release-quality QA is not complete because operator-level E2E, MCP subprocess skip behavior, live Codex execution, low-coverage packages, and malformed report-path regressions remain evidenced gaps.
