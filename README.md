# Lite-App-Template

Turnkey pure-Go desktop application template (GitHub Template) built on
[MyGo](https://github.com/egoist/mygo) (Native UI, `CGO_ENABLED=0`) with a
**Claude Desktop-inspired design** and [Lite-Kit](https://github.com/11ximi/Lite-Kit)
as the UI-free `appkit` foundation.

Click **"Use this template"** (or run `gh repo create`) and start writing
business features in minutes—warm sidebar shell, system tray, `Ctrl+K` command
palette, persistent settings, rotating logs, single-instance lock, signed
auto-updates, Git workflow, and multi-platform GitHub Releases are already wired.

> **Existing projects:** you do **not** have to adopt this template or copy its
> shell/design. Upgrade through the Lite-Kit foundation (MyGo version bump,
> optional `appkit`/`uikit` primitives) and keep your own product design. This
> template owns the starter layout, design, scaffolding, and `docs/WORKFLOW.md`.

## Quickstart (3 Steps)

### 1. Create a new app from this template
```bash
gh repo create 11ximi/Lite-Notes --template 11ximi/Lite-App-Template --public --clone
cd Lite-Notes
```

### 2. Personalize identity & verify build
```bash
make init NAME="Lite Notes" MODULE="github.com/11ximi/Lite-Notes"
```
This automatically updates `go.mod`, import paths, `internal/app/app.go`,
`mygo.config.ts`, `CHANGELOG.md`, and docs, then runs `go mod tidy` and `make check`.

### 3. Enable signed auto-updates (optional, 1 minute)
```bash
go tool mygo keygen
```
- Paste `mygo-update.pub` into the `publicKey` constant in `mygo.config.ts`
- Save `mygo-update.key` into GitHub Repo Settings → Secrets → Actions as `MYGO_UPDATER_PRIVATE_KEY` (already gitignored)

Leave `publicKey` empty for local builds without signed auto-updates.

## Design (Claude Desktop-inspired)

The template ships its own design system in `internal/framework/design.go`:
warm ivory canvas, beige sidebar, terracotta accent, rounded cards, quiet borders,
plus matching light/dark `ui.Theme` overrides. The Home page uses a centered
greeting, composer-style command card, and equal-sized suggestion tiles. Features
reuse the exported presets and helpers (`StyleCard`, `StylePageTitle`,
`StyleMuted`, `Card`, `SettingsSection`, `SettingRow`, `SettingSwitch`, `Icons`)
instead of importing Lite-Kit `uikit`.

[View the English and Chinese screenshots in both themes](docs/screenshots/README.md)

Template basics included:

- **Chinese / English switching** (`internal/framework/i18n.go`) — updates the
  shell, features, settings, tray and command palette immediately.
- **Theme & accent settings** — System / Light / Dark mode and six color
  swatches. Select **+** to enter a custom `#RRGGBB` color for both themes.
- **Updates** — manual Check for Updates button and four policies: auto update
  and restart, auto download with restart reminder, check only (no download), and
  manual only.
- **Tern-proportioned `Ctrl+K` command palette** — centered 620×572 panel with a
  search header, category tabs, grouped result rows and keyboard hint footer.
- **About** — app name, version and repository link in one row.

## How to Develop Features (Modular Plug-In Architecture)

```text
internal/
├── framework/          # Desktop host + Claude Desktop-inspired design system — touch rarely
├── features/           # 👈 Write your business features here (1 isolated package per feature)
│   ├── home/
│   └── demo/           # Reference example (SearchField + List + CommandProvider + SettingsProvider)
└── app/
    └── app.go          # Register features in RegisterFeatures() — 1 line per feature
```

Implement `framework.Feature` (and optionally `CommandProvider`, `SettingsProvider`,
`BadgeFeature`, `SectionedFeature`), then add one line in `internal/app/app.go`:

```go
func RegisterFeatures() []framework.Feature {
    return []framework.Feature{
        home.New(),
        myfeature.New(), // automatically gets sidebar item, Ctrl+K entry, and settings slot
    }
}
```

## Common Commands

```bash
make dev     # Run with live reload (`go tool mygo dev`)
make test    # Run pure-Go headless tests (`CGO_ENABLED=0 go test`)
make check   # Full pre-commit gate (tests + Linux build + Windows cross-build + mygo vet)
make build   # Build native desktop bundle (`go tool mygo build`)
```

## Release Flow

See [RELEASING.md](RELEASING.md). Pushing a matching tag (`git tag v0.1.0 && git push origin v0.1.0`)
triggers `.github/workflows/release.yml` (backed by `11ximi/Lite-Kit`), creating
a Draft Release with `CHANGELOG.md` notes, installers, and signed auto-update manifests.
