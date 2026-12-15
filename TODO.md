# TODO

Checked items include the verification performed for the local 0.1.0 build.

## Verification

- [x] Open native windows on Windows x64 and Linux/GTK 4. The Windows installer
      registered a per-user uninstall entry and Start menu shortcut. The installed
      executable matched the build by SHA-256. GTK ran under WSLg using software
      rendering.
- [x] Verify the Windows tray menu after switching English → 中文 → English.
      Show, Settings and Quit changed immediately in both directions.
- [x] Resize the Windows client area to 720×500 and check Home, Settings and
      Ctrl+K. The panel fits at 620×452 including its footer. Regression tests
      cover both languages and the sidebar surface when focus leaves the window.

## Update flow

- [x] Cover background download and the restart reminder for `auto_notify`,
      relaunch after installation for `auto_restart`, and skipped periodic
      checks for `manual`. See `TestBackgroundUpdatePolicies` in
      [host_test.go](internal/framework/host_test.go).
- [x] Exercise `appkit.MyGoUpdateBackend` in an isolated Linux build with an
      ephemeral Ed25519 key and a local `mygo.Updater.SetSource` feed. A modified
      archive failed signature verification. The valid 0.1.0 → 0.1.1 update
      installed, matched the target executable hash and reported 0.1.1 on
      relaunch. The template leaves updates disabled until a public key is set.
- [x] Evaluate sharing the four policies with Lite-Kit. Keep them in
      [updates.go](internal/framework/updates.go) for now. Lite-Kit v0.3.0's
      `UpdateManager` supports gating checks but lacks the pending-download
      state needed for `check_only`. Revisit when the foundation exposes
      separate check and install operations.

## Theme & UI polish

- [x] Accept a custom `#RRGGBB` accent alongside the six presets and persist it
      across light and dark themes.
- [x] Refresh Home shortcuts for narrow windows and pass the search text into
      the command palette on Enter or button click.
- [x] Add [Home, Settings and palette screenshots](docs/screenshots/README.md)
      for both themes and languages.

## Cross-repo follow-ups

- [ ] Re-migrate Lite WSL to MyGo 1.0 through the Lite-Kit foundation (`appkit`
      + MyGo version bump) while preserving its original visual design instead
      of adopting this template's shell.
- [x] Keep Lite-App-Template as the owner of project conventions and
      [docs/WORKFLOW.md](docs/WORKFLOW.md). Lite-Kit supplies the foundation.
