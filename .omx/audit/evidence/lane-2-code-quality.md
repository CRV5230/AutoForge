# Lane 2 — Code Quality / Logic Risk Probe

Scope: read-only inspection of code quality, dead-code/complexity, and logic-risk hotspots.

## Evidence-backed findings

- **Large orchestration hotspot**
  - `internal/cli/run.go` is 849 lines (`wc -l internal/cli/run.go`).
  - It concentrates runtime binding, DAG loading, evidence generation, attempt lifecycle, and completion logic in one file (`internal/cli/run.go:122-266`, `internal/cli/run.go:274-399`, `internal/cli/run.go:429-849`), which raises regression risk and makes local reasoning harder.

- **Replay state ignores transition provenance**
  - `internal/core/machine.go:173-188` reconstructs transitions by matching only the `To` field and increments `transitionCount`.
  - It does not validate `From` or `Trigger`, so a malformed but destination-valid transition event can still be replayed as legitimate.

- **MCP client silently drops oversized/unparsable responses**
  - `internal/mcp/client.go:208-235` uses `bufio.Scanner` and ignores `scanner.Err()`.
  - That means oversized JSON-RPC responses or scan failures can disappear without a surfaced error, which is brittle for release automation.

## Commands used

- `wc -l internal/cli/run.go internal/mcp/server.go internal/mcp/handlers.go internal/core/machine.go internal/mcp/client.go`
- `nl -ba internal/cli/run.go | sed -n '122,266p'`
- `nl -ba internal/cli/run.go | sed -n '274,399p'`
- `nl -ba internal/cli/run.go | sed -n '429,849p'`
- `nl -ba internal/core/machine.go | sed -n '173,188p'`
- `nl -ba internal/mcp/client.go | sed -n '203,235p'`

## worker-2 addendum (2026-05-13T21:44Z)

- **Formatting/vet quality baseline is clean**
  - `gofmt -l cmd internal pkg test` printed no files (`.omx/audit/logs/worker-2-lint-quality.log`).
  - `go vet ./...` passed (`.omx/audit/logs/worker-2-go-vet.log`).

- **Security advisory scanner likely false-negatives intended regex-like markers**
  - The pattern list includes `TODO.*security` and `FIXME.*auth` (`internal/verify/advisory_checks.go:142-145`).
  - The implementation checks those patterns with `strings.Contains(content, pat)` (`internal/verify/advisory_checks.go:154-158`), so the `.*` is treated literally rather than as a wildcard.
  - This can miss ordinary comments such as `TODO: security hardening`.

- **MCP `verify.run` contract parses but ignores `check_names`**
  - Tool schema advertises optional `check_names` (`internal/mcp/tools.go:49-62`).
  - Handler parses `CheckNames` (`internal/mcp/handlers.go:165-176`) but always runs the full gateway (`internal/mcp/handlers.go:179-184`).
  - This is a logic/API quality gap because callers can request scoped checks that are silently not scoped.

- **Large-file hotspot inventory**
  - `find cmd internal pkg test -name '*.go' -type f | xargs wc -l | sort -nr | head -20` is recorded in `.omx/audit/logs/worker-2-lint-quality.log`.
  - Largest production files include `internal/cli/run.go` (849), `internal/spec/interview.go` (674), `internal/plan/dag.go` (626), `internal/verify/binary_checks.go` (497), and `internal/core/machine.go` (448).
