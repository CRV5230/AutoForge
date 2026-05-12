# AutoForge V2

AutoForge V2 is a Codex enhancement harness — state-machine-driven execution, memory-backed continuity, human-gated decisions, Codex-powered implementation.

## Architecture

AutoForge V2 is a single Go binary with an embedded MCP server. The core components are:

- **State Machine** — 11-state model (IDLE through ABORTED) with strict transition tables. All transitions are event-logged and replayable.
- **Event Log** — Append-only JSONL file with SHA-256 hash chain for tamper detection. The source of truth for all state.
- **Spec Engine** — Convergence-budgeted deep interview that produces dual-format specs (JSON schema + human summary).
- **Plan Engine** — Dependency-first DAG construction from specs, with 8 validity rules and topological ordering.
- **Verification Gateway** — 10 hard-block checks and 10 advisory flags that gate phase transitions.
- **Confirmation Surface** — 5-line decision cards (Gate, Changed, Needs Review, Risk, Decision) with green/yellow/red rendering.
- **MCP Server** — JSON-RPC server exposing 6 tools for Codex integration (task.dispatch, task.complete, status, verify.run, spec.submit, decision.respond).

## Quick Start

```bash
# Build
make build

# Initialize a new project
./autoforge init

# Run the spec interview
./autoforge interview

# Generate a task plan
./autoforge plan

# Run the state machine
./autoforge run

# Check project status
./autoforge status
```

## CLI Commands

| Command | Description |
|---------|-------------|
| `version` | Print AutoForge version |
| `init` | Initialize .autoforge/ directory |
| `interview` | Run the spec interview engine |
| `plan` | Generate a task DAG from the spec |
| `run` | Start the state machine |
| `stop` | Stop the state machine |
| `status` | Show current project state |
| `gate` | Evaluate and display gate summary |
| `verify` | Run gate verification checks |
| `memory check` | Verify event log integrity |
| `log` | Display recent event log entries |
| `mcp` | Start the MCP server |

## Package Structure

```
autoforge/
├── cmd/autoforge/          # Binary entry point
├── internal/
│   ├── cli/                # CLI command tree (cobra)
│   ├── config/             # YAML configuration
│   ├── confirm/            # Decision card rendering
│   ├── core/               # State machine and core interfaces
│   ├── mcp/                # MCP server, tools, and handlers
│   ├── memory/             # Event log and state files
│   ├── plan/               # DAG construction and task validation
│   ├── spec/               # Interview engine and spec generation
│   └── verify/             # Verification gateway and checks
├── pkg/types/              # Shared types (no internal imports)
├── docs/                   # Design documentation
├── Makefile
├── go.mod
└── README.md
```

## Makefile Targets

| Target | Description |
|--------|-------------|
| `build` | Build the `autoforge` binary |
| `test` | Run all tests |
| `test-cover` | Run tests with coverage |
| `lint` | Run golangci-lint |
| `vet` | Run go vet |
| `clean` | Remove build artifacts |

## MCP Tools

| Tool | Description |
|------|-------------|
| `autoforge.task.dispatch` | Dispatch a task from the DAG to Codex |
| `autoforge.task.complete` | Mark a task as completed with evidence |
| `autoforge.status` | Get current state machine status |
| `autoforge.verify.run` | Run gate verification checks |
| `autoforge.spec.submit` | Submit a spec for processing |
| `autoforge.decision.respond` | Respond to a pending decision card |

## Design Documents

- `docs/00-product-philosophy.md` — 12 principles
- `docs/01-project-panorama.md` — Full landscape
- `docs/02-core-workflow.md` — 13-node workflow
- `docs/03-module-map.md` — Module architecture
- `docs/04-state-and-memory.md` — State machine & event log
- `docs/05-gate-review.md` — Verification gates
- `docs/06-mvp-scope.md` — MVP boundaries
- `docs/07-risk-register.md` — Risks & mitigations

## Current Status

**Phase 0 — Repository Skeleton** (in progress)

- [x] go.mod with dependencies
- [x] Directory structure and shared types
- [x] Core interfaces (EventLogger, SpecEngine, PlanEngine, VerificationGateway, ConfirmationSurface)
- [x] State machine (11 states, valid transitions, event logging)
- [x] Event log (JSONL append-only, SHA-256 hash chain)
- [x] CLI command tree (all 12 subcommands extracted into internal/cli/)
- [x] MCP server with 6 tool definitions and handlers
- [ ] Integration tests
- [ ] Full end-to-end pipeline

See `.omc/plans/auto-forge-v2-implementation.md` for the detailed implementation plan.
