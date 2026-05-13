# Lane 1 — Requirements Alignment Evidence (worker-4)

Timestamp: 2026-05-14T05:42+08:00  
Scope: read-only audit; source/docs not modified.

## Evidence-backed findings

### RQ-1 — Version/status documentation is internally inconsistent
- README still declares current status as `v0.3.0 closeout` and points to `docs/v0.3.0-closeout-evidence.md` (`README.md:111-124`; captured in `.omx/audit/logs/worker-4-key-files-numbered.log`).
- Current implementation default version is `0.4.0` (`cmd/autoforge/main.go:20-21`; `.omx/audit/logs/worker-4-version-rg.log`).
- v0.4.0 closeout evidence exists and says PASS (`docs/v0.4.0-closeout-evidence.md:1-7`; `.omx/audit/logs/worker-4-version-rg.log`).
- Smoke command `./autoforge version` returned `autoforge version 0.4.0` (`.omx/audit/logs/worker-4-cli-smoke.log`).

Impact: operator-facing status can cause audits/release decisions to judge against stale v0.3 scope instead of current v0.4 truth.

### RQ-2 — MCP `spec.submit` contract says ready for plan generation, but handler does not persist or wire the submitted spec
- README lists `autoforge.spec.submit` as a public MCP tool (`README.md:91-98`; `.omx/audit/logs/worker-4-key-files-numbered.log`).
- Handler builds a local `SpecHandoffPacket` (`internal/mcp/handlers.go:253-259`) but does not assign it to `h.Handoff` or invoke `SpecEngine` / `PlanEngine`; those engines are explicitly left as future work (`internal/mcp/handlers.go:261-262`).
- The response says the spec is ready for plan generation (`internal/mcp/handlers.go:264-270`).

Impact: public API semantics overstate actual state mutation; downstream `verify.run` reads `h.Handoff` (`internal/mcp/handlers.go:179-183`) and therefore cannot observe the submitted spec unless injected by another path.
