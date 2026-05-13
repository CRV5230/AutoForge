# Current Limitations — v0.4.0

AutoForge V2 v0.4.0 remains a conservative, single-agent Codex enhancement harness. The core state machine, append-only event log, project-root runtime contract, verification gateway, MCP surface, run/attempt projections, bounded execution, crash-recovery detection, and local MCP hardening are implemented and covered by tests.

## Codex Execution Boundary

`autoforge run --codex` performs a local Codex CLI health check with `codex --version` and uses task-scoped MCP/Codex execution lifecycle. The default run path still uses local evidence generation for deterministic MVP operation. This is not a product multi-agent scheduler.

## Crash Recovery Boundary

v0.4.0 adds run ids, task attempt projections, `TaskInProgress` replay from attempt events, stale attempt detection, `status --run-id`, and explicit retry via `--stale-policy=retry`. By default, stale in-flight attempts block automatic progress. AutoForge does not try to prove arbitrary task side-effect idempotency.

## Single-Agent MVP

The MVP remains single-agent and conservative. `--max-concurrency` is a bounded internal executor for task attempts, not product-level multi-agent coordination. There is still no SQLite query layer, no web UI, and no embedding search.

## MCP Security

HTTP MCP binds to loopback by default. Optional bearer-token authentication is available for HTTP. Prefer `AUTOFORGE_MCP_TOKEN` for operator use because command-line flags can be visible in shell history and process listings; `--token` remains a local/testing convenience. Stdio MCP remains unauthenticated by design for trusted local subprocess use. Full TLS/certificate lifecycle and production remote exposure controls remain deferred.

## Platform and Packaging

The project is developed and verified in the current Linux environment. Cross-platform packaging, installers, and release automation are not part of v0.4.0.

## Evidence and Gate Scope

`verify` and `gate` load real spec/plan/evidence context and emit honest results. A `FAILED`, `NOT_VERIFIED`, or `REQUIRES_HUMAN` result is a valid product outcome and should not be treated as a test failure unless a release smoke expects `VERIFIED` or `ADVISORY`.

## v0.5.0 verification-depth boundary

v0.5.0 deepens verification/report evidence rather than product scope. JSON gate reports, report-linked `gate_result` events, and operator report inspection are release evidence surfaces; they do not replace the append-only event log as source of truth. Tests-green, implementation-ready, release-ready, and merge-ready remain separate decisions. A `FAILED`, `NOT_VERIFIED`, or `REQUIRES_HUMAN` gate result blocks release promotion until explicitly resolved or approved by a human reviewer.
