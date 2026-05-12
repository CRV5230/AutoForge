# AGENTS.md — AutoForge V2

## Project Identity

AutoForge V2 is a **Go-based Codex enhancement harness**. It is NOT a Codex replacement.
Core identity: "State-machine-driven execution, memory-backed continuity, human-gated decisions, Codex-powered implementation."

## Core Principles

1. **State Machine First** — The 11-state machine is the product core. Every component serves it.
2. **Append-Only Over Mutable** — The event log (JSONL + SHA-256 hash chain) is the source of truth.
3. **Evidence Gates, Not Confidence Gates** — Verify with hard evidence, advise qualitatively, let humans decide.
4. **Autonomy Inside Approved Boundaries** — 12 human-gated events, 10 autonomous actions.
5. **Conservative First** — MVP is single-agent, no SQLite, no web UI, no embedding search.

## Tech Stack

- **Go 1.22+** — primary language
- **Cobra** — CLI framework
- **YAML (gopkg.in/yaml.v3)** — configuration
- **JSONL** — event log format
- **SHA-256** — event log integrity
- **MCP** — Codex integration protocol

## Key Conventions

- Spoke packages (spec, plan, verify, confirm, memory) may import `internal/core` for INTERFACE types only
- Core package MUST NOT import any spoke package
- `pkg/types` imports nothing internal — it's the foundation
- All state transitions are event-logged
- All gate results are evidence-backed
- Human decisions are required at 12 defined points, not everywhere

## Package Structure

See `docs/03-module-map.md` for the complete module architecture.
