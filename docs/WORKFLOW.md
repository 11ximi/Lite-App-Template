# Lite Desktop Engineering Framework & Workflow

This document codifies the end-to-end engineering workflow for `Lite-*`
pure-Go MyGo desktop apps (`Lite-Music`, `Lite-wsl`, and future tools). It is
owned by `Lite-App-Template` (the canonical template & conventions repo);
`Lite-Kit` is only the shared foundation library underneath.

---

## 1. Git Workflow & Anti-AI-Sprawl Discipline

1. **Never work directly on `main`.**
   Every change starts from a clean `main` on a focused, short-lived branch:
   - `feat/<short-name>` — one cohesive user-visible capability
   - `fix/<short-name>` — one defect or regression fix
   - `chore/<short-name>` — dependency bump, CI, docs, or release prep
2. **One goal per branch, small verified commits.**
   Commit as soon as a discrete slice builds and passes tests. Never mix
   unrelated backend changes and wide UI refactors into one uncommitted tree.
3. **Hard stop on AI patch loops.**
   If an AI session breaks layout/behavior twice in a row or starts creating
   ad-hoc patch tests (`roundtwo_test.go`, `polish_frames_test.go`), stop
   immediately, run `git checkout -- .` back to the last clean commit, tighten
   the prompt/scope, and retry cleanly.
4. **Conventional Commits** (`feat:`, `fix:`, `refactor:`, `chore:`, `docs:`)
   so release history stays auditable.
5. **Release Prep PR before tagging.**
   Before cutting a release, merge a dedicated PR that updates **only**
   `mygo.config.ts` (`version`) and `CHANGELOG.md`, then tag from `main`.

---

## 2. Three-Way Version Consistency & SemVer

Every public release MUST keep these three values identical:
1. `mygo.config.ts` → `version` (e.g. `"0.2.0"`)
2. `CHANGELOG.md` → top section heading `## [0.2.0] - YYYY-MM-DD`
3. Git tag → `v0.2.0`

Rules:
- **Never skip version numbers** arbitrarily.
- **Never delete or rewrite a published public tag**; ship a patch (`v0.2.1`)
  instead. (Only an unpublished Draft Release with a failed build may have its
  draft and tag deleted before re-tagging.)
- **Pre-releases**: use `-alpha.N`, `-beta.N`, or `-rc.N`; the reusable release
  workflow automatically marks them `--prerelease` on GitHub.

---

## 3. Two-Stage Go / No-Go Release Gate

### Stage A — Pre-Tag Gate (Before `git tag vX.Y.Z`)
- [ ] `main` is clean and CI is green.
- [ ] Local verification passes:
  ```bash
  CGO_ENABLED=0 go test -count=1 ./...
  go tool mygo vet .
  GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
  ```
- [ ] New/changed UI tests pass `-count=5` without flakes.
- [ ] `mygo.config.ts` and `CHANGELOG.md` match the target version, with honest
  platform tier notes (Tier 1 real-device verified vs Tier 2 CI experimental).

### Stage B — Draft-to-Public Gate (Before Promoting Draft Release)
- [ ] All enabled platform build jobs succeeded and attached installers to the
  Draft Release.
- [ ] Downloaded and smoke-tested the Tier 1 installer on a real machine:
  install → launch → core flow → settings → quit/relaunch.
- [ ] Promote Draft Release:
  ```bash
  # Stable release
  gh release edit v0.2.0 --draft=false --latest

  # Pre-release
  gh release edit v0.2.0-rc.1 --draft=false --prerelease
  ```

---

## 4. Packaging & Signed Auto-Update Flow

1. **Generate signing keys once per app** (keep private key out of git!):
   ```bash
   go tool mygo keygen
   ```
   - Paste `mygo-update.pub` into `mygo.config.ts` under `updates.publicKey`.
   - Set `updates.github: "11ximi/<RepoName>"` in `mygo.config.ts`.
   - Store `mygo-update.key` in GitHub Repo Settings → Secrets → Actions as
     `MYGO_UPDATER_PRIVATE_KEY`.
2. **How runtime auto-updates work (`appkit.UpdateManager` + template Settings Updates section)**:
   - Checks 15 seconds after startup, then every 6 hours (`Prereleases: false`).
   - Downloads, verifies cryptographic signature, and installs in place for the
     next launch without interrupting the user or force-restarting.
   - Background failures stay silent (logged only); user-initiated manual checks
     surface status/error notices and allow retry.
   - Dev builds and package-manager installs automatically hide the Update card.
3. **How CI packages & uploads (`mygo-release.yml`)**:
   - Validates tag == `mygo.config.ts` version (or auto-tags on manual
     `workflow_dispatch`).
   - Extracts matching section from `CHANGELOG.md` into the Draft Release body.
   - Runs `go tool mygo build -platform ... -upload` when
     `MYGO_UPDATER_PRIVATE_KEY` is configured (publishing signed update archives,
     deltas, and manifests), and ensures all installers (`*-setup-*.exe`,
     `*.dmg`, `*.zip`, `*.tar.gz`, `*.deb`, `*.rpm`) are attached.

---

## 5. Starting a New `Lite-*` Desktop App in 1 Minute

This template is the starting point for new apps:

```bash
gh repo create 11ximi/Lite-Notes --template 11ximi/Lite-App-Template --public --clone
cd Lite-Notes
make init NAME="Lite Notes" MODULE="github.com/11ximi/Lite-Notes"
```

Then follow this repository's `README.md` for local development and release
steps. This document is owned by `Lite-App-Template`; `Lite-Kit` only provides
the underlying foundation library and reusable workflows.
