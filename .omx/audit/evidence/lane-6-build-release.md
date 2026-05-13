# Lane 6 — Build / Release Readiness Probe

Scope: build scripts, CI/CD, release readiness, and packaging gaps.

## Evidence-backed findings

- **Build version drift**
  - `Makefile:5-6` hardcodes `-ldflags "-X main.Version=0.3.0"`.
  - `cmd/autoforge/main.go:20-21` defaults `Version` to `0.4.0`.
  - `make build` can therefore emit a binary whose embedded version lags the source default, which harms release traceability.

- **No repository CI workflow present**
  - Repository scan found no `.github/workflows` or equivalent CI files:
    - `find . -maxdepth 3 ... -path './.github/*' ...` returned no CI workflow paths.
  - The only enforcement visible in-tree is local Makefile targets (`Makefile:1-23`), so CI/CD coverage is not established in the repo.

- **Release evidence is documented, but not automated**
  - `docs/release-evidence-checklist.md:3-12` defines required test/build proof, and `docs/alpha-limitations.md:21-23` states cross-platform packaging and release automation are deferred.
  - That is a clear release-readiness gap relative to a hardened release pipeline.

## Commands used

- `find . -maxdepth 3 \\( -path './.git' -o -path './.omx' -o -path './.autoforge' \\) -prune -o \\( -path './.github/*' -o -name '.gitlab-ci.yml' -o -name 'azure-pipelines.yml' -o -name 'circle.yml' -o -name '.circleci' \\) -print`
- `nl -ba Makefile | sed -n '1,23p'`
- `nl -ba cmd/autoforge/main.go | sed -n '20,21p'`
- `nl -ba docs/release-evidence-checklist.md | sed -n '3,12p'`
- `nl -ba docs/alpha-limitations.md | sed -n '21,23p'`
