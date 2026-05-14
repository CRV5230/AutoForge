# AutoForge Codex Plugin Package

This directory contains the canonical repo-local Codex operator package for AutoForge V2.

## Included surfaces
- `.codex-plugin/plugin.json`: plugin manifest metadata.
- `skills/autoforge-operator/SKILL.md`: operator workflow and safety boundaries.
- `hooks/*.template.json`: advisory hook templates for status/read-only-gate/release evidence prompts.
- `agents/*.md`: bounded subagent presets for planning, implementation, verification, and release review.
- `hooks.json`: aggregate hook manifest that points at template files only.

## Guardrails
- Templates are repo-local artifacts only; nothing here auto-installs into `~/.codex`.
- Hooks are advisory by default; they surface status/read-only-gate/release evidence but do not block or approve on their own.
- No product multi-agent scheduler is introduced here.
- No GitHub API, GitHub CLI dependency, or release publishing automation is embedded here.
- `tests green` is not release approval. Final release readiness still requires explicit human decision and `autoforge release status` evidence.

## Intended scaffold output
`autoforge codex scaffold --out <dir>` should copy this package into an operator-selected destination, after which the operator may inspect and manually install pieces they want.

## Manual review checklist
1. Inspect `.codex-plugin/plugin.json`.
2. Inspect hook templates before any local installation.
3. Confirm agent presets stay inside their declared boundaries.
4. Run `autoforge codex doctor` against the scaffolded directory.
5. Keep release approval with a human reviewer.
