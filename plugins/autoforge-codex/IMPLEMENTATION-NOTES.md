# Implementation notes

## Manifest assumptions captured for v0.6.0
Because no local `.codex-plugin/plugin.json` examples were present in this checkout, this package uses the currently documented minimal manifest shape required by the v0.6.0 plan:

- required top-level fields used here: `name`, `version`, `description`, `skills`, `hooks`, `interface`
- `interface` fields used here: `displayName`, `shortDescription`, `longDescription`, `developerName`, `category`, `capabilities`, `defaultPrompt`, `brandColor`
- all plugin-relative paths start with `./`
- hooks are pointed at a repo-local `hooks.json` manifest and template files under `hooks/`

## Safety assumptions
- hook templates are examples for manual install, not active runtime state; advisory gate checks use `--no-log`
- no template may imply automatic writes into `~/.codex`
- release-review surfaces must repeat that green tests are not release approval and require explicit human decision plus `autoforge release status`
