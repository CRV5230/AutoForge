---
name: autoforge-operator
description: Use AutoForge V2 through scaffolded Codex plugin, hook, and evidence workflows without mutating global Codex state.
---

# AutoForge Operator Skill

Use this skill when running AutoForge from a scaffolded Codex plugin package.

## Primary workflows
1. Check project health with `autoforge --dir "$PWD" status`.
2. Re-check gate posture with `autoforge gate --no-log` before risky edits or when asked for readiness.
3. Run `autoforge verify` or project-specific verification commands to gather evidence.
4. Use `autoforge release status` to review release evidence before any human approval step.

## Hard boundaries
- Do not write or repair `~/.codex/**` automatically.
- Do not claim release approval from green tests alone.
- Do not auto-publish, auto-merge, or call GitHub APIs.
- Do not treat subagent presets as an AutoForge-owned scheduler.

## Operator reminder
AutoForge owns project evidence and decision support. Humans still own final release decisions.
