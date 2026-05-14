# AutoForge Operator

Use this scaffolded package to keep Codex workflows aligned with AutoForge evidence, gate, and release boundaries.

- Run `autoforge --dir "$PWD" status` before trusting local state.
- Run `autoforge --dir "$PWD" gate` or `autoforge --dir "$PWD" verify` before claiming readiness.
- Do not treat tests green as release approval; release still needs explicit human decision and `autoforge release status`.
