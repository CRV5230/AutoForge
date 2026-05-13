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
