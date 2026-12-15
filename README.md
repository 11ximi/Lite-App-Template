# lite-app-template

Turnkey pure-Go desktop application framework (GitHub Template) built on
[MyGo](https://github.com/egoist/mygo) (Native UI, `CGO_ENABLED=0`) and
[lite-kit](https://github.com/11ximi/lite-kit).

Click **"Use this template"** (or run `gh repo create`) and start writing
business features in minutes—window shell, system tray, `Ctrl+K` command
palette, persistent settings, rotating logs, single-instance lock, signed
auto-updates, Git workflow, and multi-platform GitHub Releases are already wired.

## Quickstart (3 Steps)

### 1. Create a new app from this template
```bash
gh repo create 11ximi/Lite-Notes --template 11ximi/lite-app-template --public --clone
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
- Paste `mygo-update.pub` into `mygo.config.ts` (`updates.publicKey`)
- Save `mygo-update.key` into GitHub Repo Settings → Secrets → Actions as `MYGO_UPDATER_PRIVATE_KEY` (already gitignored)

## How to Develop Features (Modular Plug-In Architecture)

```text
internal/
├── framework/          # Generic desktop host (window, tray, Ctrl+K, updater, settings) — touch rarely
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
triggers `.github/workflows/release.yml` (backed by `11ximi/lite-kit`), creating
a Draft Release with `CHANGELOG.md` notes, installers, and signed auto-update manifests.
