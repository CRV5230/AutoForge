# Lane 4 — Security Evidence (worker-4)

Timestamp: 2026-05-14T05:42+08:00  
Scope: read-only audit; source/docs not modified.

## Positive evidence

- HTTP MCP supports optional bearer-token authentication: `SetAuthToken` stores a token (`internal/mcp/server.go:86-90`) and HTTP requests are rejected when `Authorization` does not match `Bearer <token>` (`internal/mcp/server.go:142-145`).
- CLI token source prefers env when flag is empty and warns that CLI flags can be visible in process listings (`internal/cli/mcp.go:48-56`, `internal/cli/mcp.go:99`; captured in `.omx/audit/logs/worker-4-rg-risk-patterns.log`).
- Stdio MCP remains unauthenticated by design per current limitations (`docs/alpha-limitations.md:19`; `.omx/audit/logs/worker-4-rg-risk-patterns.log`).

## Evidence-backed findings

### SEC-1 — Security gate false positive / false negative risk
- False-positive side: no findings still returns high severity (`internal/verify/gateway.go:237-240`) and appears as high in smoke output (`.omx/audit/logs/worker-4-cli-smoke.log`).
- False-negative side: regex-shaped patterns are checked with literal substring matching (`internal/verify/gateway.go:210-224`; `internal/verify/advisory_checks.go:142-157`).

Impact: the security advisory gate is not reliable enough for release/security signoff without checker correction or explicit limitation.

### SEC-2 — External/remote MCP hardening remains intentionally out of scope
- README states external MCP auth/TLS hardening remains deferred (`README.md:122`).
- `docs/alpha-limitations.md:19` states TLS/certificate lifecycle and production remote exposure controls remain deferred.

Impact: acceptable only for local-loopback/stdio alpha usage; not ready for production remote MCP exposure.
