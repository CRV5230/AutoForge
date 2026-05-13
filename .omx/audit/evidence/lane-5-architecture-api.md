# Lane 5 — Architecture/API Audit Evidence

**Worker:** worker-5  
**Task:** task-5  
**Target repo:** `/home/crv/project/project/Hermes/projects/AutoForge_V2`  
**Scope:** module boundaries, interface contracts, public CLI/API/MCP surfaces, breaking-change risks.  
**Source-code rule:** no production/source/doc files were modified; only `.omx/audit/**` evidence was written.

## Verification commands

| Check | Result | Evidence |
|---|---:|---|
| Go test suite | PASS | `go test -count=1 ./...` completed with all packages `ok`, including `internal/cli`, `internal/core`, `internal/mcp`, `internal/memory`, `internal/verify`, `test/integration`. |
| Go vet | PASS | `go vet ./...` exited 0 with no output. |
| gofmt audit | PASS | `gofmt -l $(find cmd internal pkg test -name '*.go' \\| sort)` exited 0 with no output. |
| Focused race check | PASS | `go test -race -count=1 ./internal/core ./internal/mcp ./internal/memory ./test/integration` completed with all four packages `ok`. |
| Repo hygiene | WARN | `git status --short` showed pre-existing modified source files: `internal/cli/gate.go`, `internal/cli/gate_test.go`, `internal/cli/root_test.go`, `internal/cli/run.go`, `internal/cli/run_test.go`, `internal/mcp/handlers.go`, `internal/mcp/handlers_test.go`. Lane-5 did not edit these files. |

## Architecture/API map evidence

- README defines the product as a single Go binary with embedded MCP server and lists core components: State Machine, Event Log, Spec Engine, Plan Engine, Verification Gateway, Confirmation Surface, MCP Server (`README.md:5-15`).
- The documented package map assigns `cmd/autoforge/main.go` as entry/DI, `internal/core` as state-machine core, `internal/mcp` as JSON-RPC/MCP surface, `internal/memory` as append-only event log/projections, and `pkg/types` as shared data structures (`docs/03-module-map.md:8-60`).
- The intended dependency rules are explicit: `pkg/types` imports no project packages, `internal/core/interfaces.go` defines core interfaces, spoke packages should consume interfaces, `internal/core` should not import spoke packages, and `cmd/autoforge/main.go` should be the only all-package dependency-injection point (`docs/03-module-map.md:200-207`).
- Current import scan supports the main layering direction for production code: `internal/core` imports only `pkg/types`; `pkg/types` imports no internal packages; `cmd/autoforge/main.go` imports `internal/cli`, `internal/confirm`, `internal/core`, `internal/mcp`, `internal/plan`, `internal/spec`, `internal/verify`; `internal/mcp/handlers.go` imports concrete `internal/confirm`, `internal/core`, `internal/verify`, and `pkg/types`.
- Core interface surface is compact and centralized in `internal/core/interfaces.go`: `EventLogger`, `SpecEngine`, `PlanEngine`, `VerificationGateway`, and `ConfirmationSurface` (`internal/core/interfaces.go:5-56`).
- Event-source data model is centralized in `pkg/types/event.go`: state/task/gate/run/attempt/decision event constants and `EventLogEntry` with `Checksum`/`PrevHash` (`pkg/types/event.go:11-51`).
- Event log implementation uses `os.O_APPEND|os.O_CREATE|os.O_WRONLY`, a mutex, checksum chaining, newline-delimited JSON, and fsync per append (`internal/memory/event_log.go:24-48`, `internal/memory/event_log.go:112-147`). Replay validates the hash chain before returning entries (`internal/memory/event_log.go:149-204`).
- MCP transport boundary is separated from business handlers by `ToolDispatcher` with `ListTools` and `Dispatch` (`internal/mcp/server.go:14-19`), and request processing supports `initialize`, `tools/list`, and `tools/call` (`internal/mcp/server.go:164-251`).
- CLI MCP command wires runtime state into the MCP handler by binding project runtime, constructing the handler with runtime dependencies, and loading `.autoforge/plan.json` / `.autoforge/spec.json` into handler context (`internal/cli/mcp.go:32-44`, `internal/cli/mcp.go:103-120`).

## Findings

### L5-API-001 — MCP `task.dispatch` contract does not validate the DAG/frontier before declaring dispatch success

**Severity:** high  
**Evidence:**

- Tool schema promises dispatch from the active frontier: `autoforge.task.dispatch` description says it dispatches a task from the current plan DAG and uses a `task_id` from the active frontier (`internal/mcp/tools.go:9-20`).
- Handler implementation only validates non-empty `task_id` and `Machine.CurrentState()==RUNNING`; it does not check `h.DAG`, task existence, task status, dependency readiness, or active frontier membership before logging `EventTaskDispatched` and returning `status: dispatched` (`internal/mcp/handlers.go:81-112`).
- Integration coverage currently accepts this loose behavior: `TestMCP_HandlerDispatchesAllTools` builds a handler with only `Machine: machine` and no DAG/EventLog, then calls `autoforge.task.dispatch` with `T1` and expects success (`test/integration/mcp_test.go:21-39`, `test/integration/mcp_test.go:62-80`).

**Risk:** Codex-facing API can report a task as dispatched even if the task is absent, blocked by dependencies, already completed, or no plan DAG is loaded. That weakens the documented State-Machine-First and dependency-first DAG boundary.

**Recommended next check/fix:** add handler-level DAG/frontier validation and regression tests for missing DAG, unknown task ID, non-frontier task, completed task, and blocked dependency.

### L5-API-002 — MCP `spec.submit` is acknowledgment-only; it does not persist or propagate spec handoff state

**Severity:** medium-high  
**Evidence:**

- README describes the Spec Engine as producing dual-format specs and the MCP server as exposing `spec.submit` for Codex integration (`README.md:11-15`, `README.md:89-98`).
- The CLI MCP command later loads durable spec context only from `.autoforge/spec.json` into `h.Handoff` (`internal/cli/mcp.go:103-120`).
- `handleSpecSubmit` converts params into a local `core.SpecHandoffPacket`, but then explicitly does not call the injected engines (`_ = h.SpecEngine`, `_ = h.PlanEngine`) and returns only counts/message; it does not set `h.Handoff`, write `.autoforge/spec.json`, append a `spec_changed` event, or trigger plan generation (`internal/mcp/handlers.go:232-271`).
- Existing coverage verifies only response shape/counts for `spec.submit`, not persistence, event logging, or subsequent `plan`/`verify.run` consumption (`test/integration/mcp_test.go:213-241`).

**Risk:** a Codex/MCP client can believe a spec was submitted and is ready for planning while subsequent CLI/MCP calls still rely on older or absent `.autoforge/spec.json` state. This is an API contract gap at the Spec Engine → Plan Engine boundary.

**Recommended next check/fix:** define whether `spec.submit` is pure validation or durable submission. If durable, persist handoff, append `EventSpecChanged`, and add a cross-call regression: submit spec via MCP, then verify `plan`/`verify.run` consumes the submitted handoff.

### L5-API-003 — Public MCP helper can report a stale default version outside the CLI runtime path

**Severity:** medium  
**Evidence:**

- Main binary version defaults to `0.4.0` (`cmd/autoforge/main.go:20-21`), and the CLI MCP path passes `rt.Version` into `mcp.NewMCPServerWithVersion` / `RunStdioWithVersion` (`internal/cli/mcp.go:46-56`).
- `internal/mcp.NewMCPServer` defaults to `0.3.0` (`internal/mcp/server.go:65-68`).
- The exported `main.NewMCPServer` helper uses `mcp.NewMCPServer`, not `NewMCPServerWithVersion`, so callers of that helper get an MCP `initialize` `serverInfo.version` default of `0.3.0` despite the binary default being `0.4.0` (`cmd/autoforge/main.go:55-62`, `internal/mcp/server.go:167-180`).

**Risk:** embedding/tests/tools using the public helper can observe a different API version than CLI users. For MCP clients, `initialize.serverInfo.version` is part of compatibility negotiation and operator evidence.

**Recommended next check/fix:** route the helper through `NewMCPServerWithVersion(..., Version)` or remove/privatize the helper if it is only test scaffolding.

### L5-DOC-API-004 — Module-map MCP tool list is stale against implemented public tool definitions

**Severity:** low-medium  
**Evidence:**

- README and implementation list six tools including `autoforge.spec.submit` and excluding `log.query` (`README.md:89-98`, `internal/mcp/tools.go:6-130`).
- `docs/03-module-map.md` says MCP defines six tools: `task.dispatch`, `task.complete`, `status`, `verify.run`, `log.query`, `decision.respond` (`docs/03-module-map.md:168-175`).
- `docs/01-project-panorama.md` also lists only `task.dispatch`, `task.complete`, `status`, and `verify.run` as tool definitions in the Codex interaction section (`docs/01-project-panorama.md:207-210`).
- Tests assert the implemented six-tool list with `autoforge.spec.submit` (`test/integration/mcp_test.go:156-185`).

**Risk:** operator/client documentation can lead MCP consumers to call a non-existent `log.query` tool or miss `spec.submit`, creating API compatibility and onboarding friction.

**Recommended next check/fix:** update module/API docs to a single authoritative MCP tool registry and add a docs-consistency test if the tool list is intended to be release evidence.

## Non-findings / positive evidence

- Core state machine uses a mutex around `CurrentState`, `Transition`, and `CompleteTaskAndAdvance` (`internal/core/machine.go:14-21`, `internal/core/machine.go:41-68`, `internal/core/machine.go:235-290`). Focused race tests for core/MCP/memory/integration passed.
- Event log append/replay contract is concrete and testable: append computes `PrevHash` and `Checksum`, fsyncs, and replay validates the chain (`internal/memory/event_log.go:112-204`).
- HTTP MCP defaults to loopback in CLI (`127.0.0.1:<port>`) and supports token auth from flag/env before starting (`internal/cli/mcp.go:51-56`, `internal/cli/mcp.go:97-99`); transport code rejects missing/wrong bearer token if configured (`internal/mcp/server.go:142-146`).

## Subagent delegation evidence

- Subagents spawned: 3.
  - `019e2345-aa56-7ed2-b065-ba0aecf3fcb1` — repository map / API surface probe.
  - `019e2345-aaca-75f2-8a0f-88f9140566c9` — interface contract / invariant probe.
  - `019e2345-ab5d-78b0-82d1-23b52158d5b6` — architecture/API test coverage probe.
- Subagent model requested: `gpt-5.4-mini`.
- Serial searches before spawn: 2 (`cat` worker skill/inbox; task claim/memory grep), staying within the required spawn-before-more-than-3-serial-searches rule.
- Findings integrated: child probes had not returned by the time this evidence file was closed; the audit therefore integrated parent-collected repository evidence only and records the child thread IDs for leader traceability.
