# Lane 4 — Security Auditor Evidence (worker-2)

## Commands / evidence logs

- Secret/auth/risk grep: `.omx/audit/logs/worker-2-risk-grep.log`
- Dependency/env inventory: `.omx/audit/logs/worker-2-env-deps.log`
- Relevant source excerpts: `.omx/audit/logs/worker-2-keyfiles-excerpts.log`

## Evidence-backed findings

1. **HTTP MCP bearer-token auth exists, but production-grade remote exposure remains intentionally deferred.**
   - Docs state loopback default, optional bearer token, prefer `AUTOFORGE_MCP_TOKEN`, no TLS/cert lifecycle (`docs/alpha-limitations.md:19`).
   - CLI token flag help warns CLI flags may be visible in process listings (`internal/cli/mcp.go:99`).
   - This is acceptable only for local/trusted MVP operation; do not present as production remote MCP security.

2. **Failure-classification event logging can preserve unredacted secret material in the `message` field.**
   - Task evidence is redacted in `logTaskEvent` (`internal/core/machine.go:378-389`).
   - Failure classification logs `fi.Message` directly (`internal/core/machine.go:402-416`).
   - `fi.Message` is derived from the task error/evidence path (`internal/core/machine.go:297-305`).
   - Existing redaction tests cover `redactSecrets` and failure event presence, but not classification-message redaction (`internal/core/redact_test.go`; `internal/core/machine_test.go:769-799`).

3. **Task evidence artifacts are written raw to disk.**
   - `writeTaskEvidence` serializes caller-supplied `evidence` and optional `errorMessage` directly (`internal/cli/run.go:684-697`).
   - It writes both legacy and run-scoped evidence JSON without redaction (`internal/cli/run.go:702-717`).
   - If the project-level rule is “never store secrets,” this is a blocker. If only the append-only event log is covered, document that evidence artifacts can contain operator-provided sensitive material and need retention/access rules.

4. **Dependency/security tooling gap.**
   - `govulncheck` is not installed in this environment (`.omx/audit/logs/worker-2-env-deps.log`).
   - Dependencies are small (`cobra`, `pflag`, yaml-related libs), but no vulnerability scan proof was produced.

## Subagent-integrated security/build probe findings

5. **HTTP JSON-RPC request body is decoded without an explicit size limit.**
   - `internal/mcp/server.go:142-149` decodes `r.Body` directly via `json.NewDecoder(r.Body).Decode(&req)`.
   - No `http.MaxBytesReader` or equivalent request body cap is visible in that handler excerpt (`.omx/audit/logs/worker-2-subagent-integrated-excerpts.log`).
   - Local-loopback MVP limits exposure, but remote/production MCP exposure should add a body limit and method/content-type policy.

6. **MCP input validation is shallow at tool boundaries.**
   - `task.dispatch` / `task.complete` validate only non-empty `task_id` and `evidence` (`internal/mcp/handlers.go:82-132`).
   - `spec.submit` accepts nested project inputs after JSON unmarshal; deeper validation belongs in spec readiness, but tool-boundary limits are not visible (`internal/mcp/handlers.go:215-259`).
