# Lane 2 — Code Quality Auditor Evidence (worker-2)

## Commands / evidence logs

- `gofmt -l cmd internal pkg test`: empty output in `.omx/audit/logs/worker-2-lint-quality.log`.
- `go vet ./...`: pass in `.omx/audit/logs/worker-2-go-vet.log`.
- Size scan: `.omx/audit/logs/worker-2-lint-quality.log`.

## Evidence-backed findings

1. **Formatting and vet baseline are clean.**
   - `gofmt -l cmd internal pkg test` printed nothing.
   - `go vet ./...` exited cleanly.

2. **Large files create maintainability hotspots.**
   - Line-count scan shows `internal/cli/run.go` at 849 LOC, `internal/spec/interview.go` at 674 LOC, `internal/plan/dag.go` at 626 LOC, `internal/verify/binary_checks.go` at 497 LOC, and `internal/core/machine.go` at 448 LOC (`.omx/audit/logs/worker-2-lint-quality.log`).
   - These are not direct defects, but they concentrate state transitions, run-loop behavior, verification checks, and planning logic in large files.

3. **Security advisory checker appears to use regex-looking patterns with `strings.Contains`, which can false-negative intended matches.**
   - Patterns include `TODO.*security` and `FIXME.*auth` (`internal/verify/advisory_checks.go:142-145`).
   - Matching uses literal substring search (`internal/verify/advisory_checks.go:154-158`), not regex evaluation.
   - Evidence risk: a real comment such as `TODO: security` would not match literal `TODO.*security`.

4. **`verify.run` accepts `check_names` but does not apply the filter.**
   - Schema defines optional `check_names` (`internal/mcp/tools.go:49-62`).
   - Handler parses into `p.CheckNames` (`internal/mcp/handlers.go:166-176`) but always runs `RunChecks(h.Handoff, h.DAG)` and never uses `p.CheckNames` (`internal/mcp/handlers.go:179-184`).
   - This is an API/quality contract gap: callers may believe targeted checks are honored when they are not.
