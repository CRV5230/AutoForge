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
