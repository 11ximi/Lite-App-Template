# AGENTS.md

## Architecture Boundaries (Anti-Sprawl Rules)

This desktop app uses a **modular Feature architecture** powered by
`github.com/egoist/mygo` (pure-Go Native UI, `CGO_ENABLED=0`) and
`github.com/11ximi/lite-kit`.

- **Put new features ONLY in `internal/features/<feature-name>/`**, implementing
  `framework.Feature` (plus optional `CommandProvider`, `SettingsProvider`,
  `BadgeFeature`, `SectionedFeature`), and register them in ONE line inside
  `internal/app/app.go`.
- **Do not rewrite `internal/framework/`** (window shell, tray, command palette,
  updater, core settings) when implementing a business feature.
- **Git discipline**: always work on a dedicated `feat/*` or `fix/*` branch,
  never accumulate uncommitted edits on `main`. Commit each verified slice; if a
  UI change loops twice without converging, reset to the last clean commit
  instead of stacking patches.
- **Official MyGo + `lite-kit` first**: follow the global `mygo-native-ui` skill
  and verify exact signatures via `go doc` before writing UI code.
- **Releases**: follow `RELEASING.md` (strict 3-way version match across
  `mygo.config.ts`, `CHANGELOG.md`, and Git tag `vX.Y.Z`).

## Verification

```bash
make check
```
