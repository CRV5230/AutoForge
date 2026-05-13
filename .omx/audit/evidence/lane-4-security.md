# Lane 4 — Security Risk Probe

Scope: secret handling, authn/authz, input validation, and dependency/build-adjacent security risks.

## Evidence-backed findings

- **Unbounded JSON-RPC request body handling**
  - `internal/mcp/server.go:142-149` authenticates, then immediately decodes `r.Body` via `json.NewDecoder(r.Body).Decode(&req)`.
  - There is no `http.MaxBytesReader`, content-type check, or explicit method gating before decode, so a large request body can consume resources before parse failure.

- **Token auth is HTTP-only and local by design**
  - `internal/cli/mcp.go:51-56` reads `AUTOFORGE_MCP_TOKEN` or `--token` and applies it to the HTTP server.
  - `docs/alpha-limitations.md:17-19` explicitly states stdio MCP remains unauthenticated and TLS/remote exposure controls are deferred, which is acceptable for the MVP but still a security boundary to preserve.

- **Tool parameter validation is shallow**
  - `internal/mcp/handlers.go:82-132` only checks `task_id` / `evidence` for non-empty strings.
  - `internal/mcp/handlers.go:232-259` accepts `goal`, `modules`, `acceptance_criteria`, `risks`, and `assumptions` with no structural validation beyond JSON unmarshalling and a non-empty goal.
  - `internal/mcp/handlers.go:165-212` parses `check_names` but never uses it, so the advertised selective verification contract is not enforced.

- **Secret redaction is narrow**
  - `internal/core/redact.go:5-14` only redacts a fixed set of JSON keys and a few headers.
  - `internal/core/machine.go:378-399` logs evidence through that filter, so secrets in other field names or plaintext evidence can still reach the append-only event log.

## Commands used

- `nl -ba internal/mcp/server.go | sed -n '133,160p'`
- `nl -ba internal/cli/mcp.go | sed -n '1,120p'`
- `nl -ba internal/mcp/handlers.go | sed -n '76,132p'`
- `nl -ba internal/mcp/handlers.go | sed -n '165,212p'`
- `nl -ba internal/mcp/handlers.go | sed -n '232,259p'`
- `nl -ba internal/core/redact.go | sed -n '1,40p'`
- `nl -ba internal/core/machine.go | sed -n '378,399p'`
- `nl -ba docs/alpha-limitations.md | sed -n '17,19p'`

## Worker-4 supplemental security audit (2026-05-14T05:44+08:00)

### SEC-W4-1 — Security advisory gate is simultaneously noisy and weak
- False-positive evidence: `checkSecurityConcern` returns `Severity: "high"` even when no findings exist and the description is `No obvious security concerns detected` (`internal/verify/gateway.go:237-240`; see `.omx/audit/logs/worker-4-impl-numbered-full.log`).
- Runtime evidence: disposable smoke rendered `Security Concern (high): No obvious security concerns detected` in gate output (`.omx/audit/logs/worker-4-cli-smoke.log`).
- False-negative evidence: patterns such as `TODO.*security` and `FIXME.*auth` are tested with `strings.Contains`, not regexp matching (`internal/verify/gateway.go:210-224`; duplicate pattern family in `internal/verify/advisory_checks.go:142-157`).
- OWASP relevance: weak/noisy automated security signaling can hide real security debt and create alert fatigue.

### SEC-W4-2 — Secret redaction only covers fixed JSON keys and selected headers before append-only logging
- Redaction patterns are limited to a fixed JSON-key allowlist and three header names (`internal/core/redact.go:5-14`).
- Task evidence is written into append-only event-log payloads through `redactSecrets(string(evidence))` (`internal/core/machine.go:378-399`).
- This is positive evidence that common keys are redacted, but also evidence that secrets in non-listed field names or free-form plaintext evidence may persist permanently in the event log.

### SEC-W4-3 — Dependency security scan is not currently reproducible from repo commands
- Dependency inventory from `go list -m all` is recorded in `.omx/audit/logs/worker-4-security-deps.log`.
- `govulncheck` is not installed in the worker environment; `govulncheck ./...` failed with `command not found` (`.omx/audit/logs/worker-4-security-deps.log`).
- No repo-local make target or pinned tool bootstrap was found for govulncheck in `Makefile:1-24`.

### SEC-W4-4 — MCP HTTP auth exists but remote-production security is explicitly deferred
- HTTP requests are rejected when configured auth token is missing/wrong (`internal/mcp/server.go:142-145`).
- CLI applies token from `--token` or `AUTOFORGE_MCP_TOKEN` (`internal/cli/mcp.go:48-56`) and warns that CLI flags can be visible in process listings (`internal/cli/mcp.go:99`).
- Current limitations explicitly defer TLS/certificate lifecycle and production remote exposure controls (`docs/alpha-limitations.md:19`).
- Verdict: acceptable for loopback/local alpha use; not evidence of production-ready remote MCP security.
