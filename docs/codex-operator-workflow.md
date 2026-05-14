# Codex Operator Workflow

This document describes the v0.6.0 **Codex Usage Hardening** operator workflow for AutoForge V2.

## 1. What this adds

AutoForge provides a **repo-local Codex operator package** plus explicit CLI entry points:

- `autoforge codex scaffold --out <dir>`
- `autoforge codex doctor --plugin-dir <dir> [--codex-home <dir>] [--json] [--active-probe]`

The package is meant to help an operator inspect, copy, and manually install AutoForge-aligned Codex assets.

## 2. Hard boundaries

These guardrails are part of the product contract:

- AutoForge is **not** an `.omx` product runtime.
- AutoForge does **not** silently write `~/.codex/**`.
- AutoForge does **not** create a missing `--codex-home` directory.
- AutoForge does **not** include a product multi-agent scheduler.
- AutoForge does **not** depend on `gh` or GitHub APIs.
- AutoForge does **not** auto-publish, auto-tag, auto-deploy, or auto-approve release.
- Green tests are **not** release approval; release readiness still requires explicit human review and `autoforge release status` evidence.

## 3. Canonical workflow

### Step 1 — Build AutoForge

```bash
make build
```

### Step 2 — Scaffold into an explicit destination

```bash
TMP=$(mktemp -d)
./autoforge codex scaffold --out "$TMP/plugin"
```

Expected behavior:

- `--out` is required.
- Existing output is not overwritten unless `--force` is explicitly provided.
- The scaffold is copied from canonical packaged templates rather than from hidden runtime state.
- No global Codex config is modified; `$HOME/.codex/**` output is rejected unless `--allow-codex-home-output` is explicitly provided.

### Step 3 — Inspect the scaffolded package

Expected package shape:

- `.codex-plugin/plugin.json`
- `skills/`
- `hooks/`
- `agents/` or equivalent role-preset content

The scaffolded package is intended for **manual inspection first**.

### Step 4 — Run read-only diagnostics

```bash
./autoforge codex doctor --plugin-dir "$TMP/plugin" --codex-home "$TMP/codex-home" --json
test ! -e "$TMP/codex-home"
```

Doctor responsibilities:

- verify the plugin directory exists and contains `.codex-plugin/plugin.json`
- verify packaged hook templates and role presets exist
- check whether the local `codex` CLI is discoverable on `PATH` without executing it by default
- when `--active-probe` is explicitly supplied, execute isolated compatibility probes such as `codex exec --help`
- remain observational only

Doctor must not create the `--codex-home` path when it does not exist.

### Step 5 — Manual install / copy

AutoForge prints next steps, but installation remains an operator action. Typical usage is:

1. scaffold into a temporary directory;
2. inspect the plugin manifest, hook templates, and role presets;
3. manually copy or link the desired assets into the operator's Codex environment;
4. re-run `autoforge codex doctor` or local smoke checks.

## 4. Hook and preset intent

### Hook templates

Hook templates are packaged as templates, not auto-installed hooks.

- `SessionStart`: surface status or stale-recovery warnings
- `UserPromptSubmit`: highlight workflow-boundary cues
- `PreToolUse`: advisory gate warnings only by default
- `PostToolUse`: surface evidence/drift reminders
- `Stop`: surface pending gate/release decisions

Default behavior is conservative and human-gated.

### Role presets

Role presets are Codex-side operator prompts, not AutoForge-owned orchestration.

- planner: spec → task DAG / acceptance plan
- implementer: one bounded implementation task with evidence
- verifier: read-only verification unless explicitly assigned a fix
- release reviewer: review release evidence, never auto-approve

## 5. Rollback / uninstall

Because scaffold/install is explicit, rollback is explicit too:

1. remove the manually copied plugin directory or symlink;
2. remove any manually installed hook files;
3. re-run doctor or local checks to confirm the environment is back to the intended baseline.

AutoForge does not attempt automatic uninstall or environment repair.

## 6. Evidence expectations

For release or closeout work, prefer evidence like:

- scaffold command output
- `plugin.json` validation output
- `autoforge codex doctor --json` results
- `autoforge release status` output when release readiness is under review

Do not treat “tests green” alone as release approval.
