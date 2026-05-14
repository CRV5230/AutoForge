# AutoForge V2

AutoForge V2 is a Codex enhancement harness — state-machine-driven execution, memory-backed continuity, human-gated decisions, Codex-powered implementation.

As of the v0.6.0 Codex Usage Hardening milestone, AutoForge also ships a **repo-local Codex operator package**: a canonical plugin template set plus explicit scaffold/doctor workflows. This surface is intentionally conservative: it does **not** auto-write `~/.codex`, does **not** create `--codex-home`, does **not** turn AutoForge into a product multi-agent scheduler, does **not** depend on `gh` / GitHub APIs, and does **not** automate release approval or publishing.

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
| `codex scaffold` | Scaffold the repo-local Codex operator package into an explicit `--out` directory |
| `codex doctor` | Run read-only Codex/operator diagnostics without mutating global config |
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

## Codex Operator Workflow

AutoForge v0.6.0 adds a deliberate Codex operator workflow for users who want a canonical plugin package, hook templates, and role presets **without** hidden machine mutation.

- `autoforge codex scaffold --out <dir>` materializes the packaged plugin/hook/agent templates into an operator-chosen directory.
- `autoforge codex doctor --plugin-dir <dir> --json` performs passive read-only checks for the scaffolded package, Codex CLI PATH availability, and related operator-facing artifacts. Active Codex execution probes require `--active-probe`.
- Manual installation stays manual: AutoForge does **not** auto-install into `~/.codex`, refuses direct `$HOME/.codex/**` scaffold output unless explicitly allowed, does **not** create a missing `--codex-home`, and does **not** repair global config on the user's behalf.
- Hook templates remain advisory/default-safe. Tests green is **not** release approval; release decisions still require explicit human review and `autoforge release status` evidence.

See `docs/codex-operator-workflow.md` for the step-by-step workflow, rollback guidance, and boundary rules.

## Design Documents

- `docs/00-product-philosophy.md` — 12 principles
- `docs/01-project-panorama.md` — Full landscape
- `docs/codex-operator-workflow.md` — Codex plugin/template scaffold, doctor, install, rollback
- `docs/02-core-workflow.md` — 13-node workflow
- `docs/03-module-map.md` — Module architecture
- `docs/04-state-and-memory.md` — State machine & event log
- `docs/05-gate-review.md` — Verification gates
- `docs/06-mvp-scope.md` — MVP boundaries
- `docs/07-risk-register.md` — Risks & mitigations

## Current Status

**v0.3.0 closeout** (completed for the conservative single-agent MVP scope)

- [x] Core runtime path contract: `--dir` selects the project root and all state is written under `<project>/.autoforge`.
- [x] Event log replay and state machine restoration are bound to the parsed project root.
- [x] `verify` and `gate` load real spec/plan/evidence context and report honest exit codes.
- [x] MCP decision responses are replay-safe and `initialize` reports the runtime version.
- [x] Run-loop v0.3 semantics are deterministic at the state-mutation boundary while evidence generation remains parallel.
- [x] Integration tests and disposable-project smoke coverage exist for the v0.3 closeout path.

Still intentionally deferred to v0.4+: true crash recovery after process death, worker-pool tuning, per-task MCP subprocesses, external MCP auth/TLS hardening, release packaging/installers, and UI surfaces.

See `docs/v0.3.0-closeout-evidence.md` for the closeout proof record.
