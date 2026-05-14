# AutoForge Codex hook templates

These files are templates for manual operator installation.

## Properties
- Advisory by default.
- Repo-local only.
- No automatic writes to `~/.codex`.
- No release approval logic.
- Advisory gate commands use `autoforge gate --no-log` so hook checks do not append gate-result events.

## Template intent
- `session-start.template.json`: show current AutoForge status when a session begins.
- `user-prompt-submit.template.json`: remind the operator when a prompt sounds like a gate/release workflow.
- `pre-tool-use.template.json`: advisory warning before risky tool actions when gate posture looks unsafe.
- `post-tool-use.template.json`: remind the operator to refresh evidence after tool actions.
- `stop.template.json`: surface pending gate/release checks before the session ends.

Replace command placeholders only during explicit manual installation.
