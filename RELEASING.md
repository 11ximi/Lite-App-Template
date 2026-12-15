# Release SOP

Follows the shared Lite Desktop Engineering Workflow (`github.com/11ximi/lite-kit/docs/WORKFLOW.md`).

## 1. Three-Way Version Consistency
Before tagging, these three MUST match identically:
1. `mygo.config.ts` → `version` (e.g. `"0.1.0"`)
2. `CHANGELOG.md` → top heading `## [0.1.0] - YYYY-MM-DD`
3. Git tag → `v0.1.0`

## 2. Pre-Tag Gate
- [ ] All feature PRs merged to `main` and CI green.
- [ ] `make check` passes locally (tests, Linux build, Windows cross-build, `go tool mygo vet .`).
- [ ] Release Prep PR updating `mygo.config.ts` and `CHANGELOG.md` merged to `main`.

## 3. Cut Draft Release
```bash
git checkout main && git pull --ff-only origin main
git tag v0.1.0 && git push origin v0.1.0
gh run watch
```
*(Or trigger manually via `gh workflow run release.yml` to auto-tag from `mygo.config.ts`.)*

## 4. Draft-to-Public Gate
- [ ] Download installer from Draft Release and smoke-test on Tier 1 OS (install → launch → core feature → tray → quit/relaunch).
- [ ] Promote Draft Release:
  ```bash
  # Stable
  gh release edit v0.1.0 --draft=false --latest

  # Pre-release
  gh release edit v0.1.0-rc.1 --draft=false --prerelease
  ```
*(Never delete or force-push a published public tag; cut a patch `v0.1.1` instead.)*
