# Current Limitations — v0.3.0

AutoForge V2 v0.3.0 is a conservative, single-agent Codex enhancement harness. The core state machine, append-only event log, project-root runtime contract, verification gateway, MCP surface, and deterministic run-loop semantics are implemented and covered by tests. The following limitations remain current and intentional.

## Codex Execution Boundary

`autoforge run --codex` performs a local Codex CLI health check with `codex --version`. The default run path still uses local evidence generation for deterministic MVP operation; full Codex-powered implementation orchestration remains a bounded integration surface rather than an autonomous multi-agent scheduler.

## Checkpoint vs True Crash Recovery

`.autoforge/loop.json` is loop bookkeeping for bounded continuation. It is not a true crash-recovery protocol for process death between dispatch and completion. True recovery with task-in-progress markers is deferred to v0.4.

## Single-Agent MVP

The MVP remains single-agent and conservative: no worker pool, no multi-agent coordination inside the product, no SQLite query layer, no web UI, and no embedding search.

## MCP Security

The local MCP server is intended for trusted local development. External authentication, TLS hardening, and production network exposure controls are deferred.

## Platform and Packaging

The project is developed and verified in the current Linux environment. Cross-platform packaging, installers, and release automation are not part of v0.3.0.

## Evidence and Gate Scope

`verify` and `gate` now load real spec/plan/evidence context and emit honest results. A `FAILED`, `NOT_VERIFIED`, or `REQUIRES_HUMAN` result is a valid product outcome and should not be treated as a test failure unless a release smoke expects `VERIFIED` or `ADVISORY`.
