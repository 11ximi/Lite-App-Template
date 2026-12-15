# AGENTS.md

## Architecture Boundaries (Anti-Sprawl Rules)

This repository is the canonical `Lite-*` desktop app template: an opinionated
pure-Go starter built on `github.com/egoist/mygo` (Native UI, `CGO_ENABLED=0`)
with its own **Claude Desktop-inspired design system**. It uses
`github.com/11ximi/Lite-Kit` only as the UI-free `appkit` foundation (OS paths,
typed config, rotating logs, single-instance lock, auto-updater); Lite-Kit is a
foundation library, not a template or design spec.

### Building a new app from this template

- **Put new features ONLY in `internal/features/<feature-name>/`**, implementing
  `framework.Feature` (plus optional `CommandProvider`, `SettingsProvider`,
  `BadgeFeature`, `SectionedFeature`), and register them in ONE line inside
  `internal/app/app.go`.
- **Do not rewrite `internal/framework/`** (window shell, tray, command palette,
  updater, core settings, design tokens) when implementing a business feature.
- **Reuse this template's design system**: `internal/framework/design.go`
  (theme + accents + `StyleCard`, `StylePageTitle`, `StyleMuted`, `Card`,
  `SettingsSection`, `SettingRow`, `SettingSwitch`), `internal/framework/icons.go`
  and the `Host.T` catalog in `internal/framework/i18n.go`. Do not import
  `Lite-Kit/uikit` or copy a different shell/design into the template.
- **Localize every user-facing string**: add both English and Chinese entries to
  `messages` in `internal/framework/i18n.go` and read them via `h.T(key, args...)`
  so language switching stays complete. Keep setting rows aligned by using
  `SettingRow`/`SettingSwitch`; keep controls at `ControlHeight`.
- **Keep the command palette's Tern proportions and structure**: 620×572 centered
  panel, search header with `esc` chip, category tabs, result rows, keyboard hint
  footer. Use `internal/framework/palette.go` rather than `ui/command.Palette`.
- **Official MyGo first**: follow the global `mygo-native-ui` skill and verify
  exact signatures via `go doc` before writing UI code.
- **Git discipline**: always work on a dedicated `feat/*` or `fix/*` branch,
  never accumulate uncommitted edits on `main`. Commit each verified slice; if a
  UI change loops twice without converging, reset to the last clean commit
  instead of stacking patches.
- **Releases**: follow `RELEASING.md` and `docs/WORKFLOW.md` (strict 3-way
  version match across `mygo.config.ts`, `CHANGELOG.md`, and Git tag `vX.Y.Z`).

### Upgrading an existing project

- Existing apps are **not required** to adopt this template, its project layout,
  or its Claude Desktop-inspired design.
- Upgrade existing apps through the **Lite-Kit foundation** instead: bump the
  pinned MyGo version (read `<mygo-dir>/docs/ui/migration.md` for 0.9→1.0),
  optionally adopt `Lite-Kit/appkit` and any `uikit` primitives that fit, and
  **keep the app's own shell/design** unless the product explicitly chooses a
  redesign.
- Project conventions, scaffolding, and the shared workflow SOP live in this
  template repo, not in Lite-Kit.

## Verification

```bash
make check
```
