# Lane 5 — Architecture/API Evidence (worker-4)

Timestamp: 2026-05-14T05:42+08:00  
Scope: read-only audit; source/docs not modified.

## Evidence-backed findings

### API-1 — MCP `spec.submit` is stateless despite API wording
- Handler dependencies include `SpecEngine`, `PlanEngine`, `DAG`, and `Handoff` fields (`internal/mcp/handlers.go:19-28`).
- `spec.submit` creates a local handoff packet only (`internal/mcp/handlers.go:253-259`) and explicitly does not delegate to engines (`internal/mcp/handlers.go:261-262`).
- `verify.run` only sees `h.Handoff` / `h.DAG` (`internal/mcp/handlers.go:179-183`).

Impact: API boundary is ambiguous: either `spec.submit` must mutate handler/runtime state, or the public tool docs should label it as validation-only/stateless.

### API-2 — MCP transport does not implement a global request-serialization mutex
- HTTP server protects dispatcher pointer access with `dispatcherMu` (`internal/mcp/server.go:184-186`) but then calls `dispatcher.Dispatch` without a global MCP request mutex (`internal/mcp/server.go:196-231`).
- Core machine and event log have their own mutexes (`internal/core/machine.go:14-18`, `internal/memory/event_log.go:16-21`), so state/event operations are partly protected.
- MVP scope still lists MCP-mode serialized state transitions and concurrent requests as unchecked items (`docs/06-mvp-scope.md:34`, `docs/06-mvp-scope.md:57-59`).

Impact: current architecture is partly safe at lower layers but does not meet a literal “serialize MCP requests” contract; leader should decide whether the contract is global serialization or only state/event mutation safety.
