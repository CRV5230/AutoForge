# Alpha Limitations

AutoForge V2 0.1.0-alpha has the following known limitations:

## Simulated Task Execution

All task execution in Alpha is simulated with synthetic success evidence. Codex is not
invoked to perform real work. The state machine drives task dispatch and completion
using a demo DAG or a plan loaded from `.autoforge/plan.json`.

## No Real Codex Integration

The Codex integration harness (MCP server's `codex_invoke` tool) exists as a wireframe
only. Task dispatch does not invoke Codex. Real Codex integration is planned for Beta.

## Limited Failure Recovery

The failure classification and recovery engine is fully implemented but has only been
tested with synthetic evidence patterns. Production failure patterns may not be
correctly classified.

## No Persistent State Between Sessions

The event log and state replay mechanism works within a single session, but the
`.autoforge/state/` snapshot directory is not yet populated automatically. Full
session continuity with automatic state snapshots is planned for Beta.

## Single-User Only

No multi-user or concurrent access controls exist. The event log has no locking
beyond in-process mutexes.

## No Network Security

The MCP server listens on all interfaces by default with no authentication or TLS.
Do not expose to untrusted networks.

## Platform Support

Tested on Linux (WSL2). macOS and Windows support is planned but not yet verified.

## Known Issues

- The `stop` command has a compile error (undefined: fmt) that will be resolved
  before the Beta release.
- Evidence directory is created but checkpoint restore from evidence files is
  not yet implemented.
