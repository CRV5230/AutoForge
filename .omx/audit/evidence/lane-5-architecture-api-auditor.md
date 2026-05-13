# Lane 5 — Architecture/API Auditor Evidence (worker-2)

## Commands / evidence logs

- Package/module inventory: `go list ./...` in `.omx/audit/logs/worker-2-keyfiles-excerpts.log`.
- CLI smoke/help: `.omx/audit/logs/worker-2-build-cli-smoke.log`.
- Source excerpts: `.omx/audit/logs/worker-2-keyfiles-excerpts.log`.

## Evidence-backed findings

1. **The intended module boundary is mostly clear.**
   - Packages: `cmd/autoforge`, `internal/cli`, `internal/config`, `internal/confirm`, `internal/core`, `internal/mcp`, `internal/memory`, `internal/plan`, `internal/spec`, `internal/verify`, `pkg/types`, `test/integration` (`go list ./...`).
   - README package structure matches this layout (`README.md:56-75`).

2. **State Machine First principle is implemented in core, but some replay semantics intentionally ignore event payloads.**
   - Machine transition path validates transitions and logs state events (`internal/core/machine.go:48-68`, `:71-99`).
   - Replay treats many event types as acknowledged/no state change (`internal/core/machine.go:135-169`).
   - This is consistent with projection/event-source design only if all state-affecting facts are represented by state transition / decision / recovery events. Audit recommendation: keep adding regression tests whenever new event types are introduced.

3. **MCP API contract mismatch: `check_names` is advertised but ignored.**
   - See Lane 2 finding. This is architecture/API-impacting because it affects external Codex/MCP callers.

4. **Gate report/event linkage architecture is present.**
   - `gate --report` writes a report envelope then appends a `gate_result` event with `report_id` and `report_path` when present (`internal/cli/gate.go:42-58`, `:91-125`).
   - The report envelope is explicitly artifact-style and clones source evidence/event refs (`internal/verify/report.go:24-56`).
   - This supports the v0.5 design that report files are durable artifacts, while event log remains source of truth.

## Subagent-integrated architecture/API probe findings

5. **Replay provenance check is weak: state-transition replay uses target state but not source/trigger validation.**
   - `applyStateTransition` parses `from` and `to`, but the replay path applies the target state rather than revalidating full `from -> to` plus trigger provenance (`internal/core/machine.go:173-188`; see source excerpt log).
   - Because the event log hash chain detects tampering but not semantic-invalid historical transitions by itself, replay tests should cover malformed `from`/`trigger` combinations.

6. **MCP client scanner error handling is a robustness gap.**
   - `internal/mcp/client.go:208-235` reads JSON-RPC responses via `bufio.Scanner`; the excerpt does not show `scanner.Err()` handling after the loop (`.omx/audit/logs/worker-2-subagent-integrated-excerpts.log`).
   - Oversized or malformed subprocess output can therefore be harder to diagnose.
