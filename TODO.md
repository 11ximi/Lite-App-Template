# TODO

Remaining and follow-up work for the template. Checked items are done.

## Verification

- [ ] Run a real-window smoke test on Windows and Linux/GTK (current automation
      uses headless `ui.Tester`; the build environment lacks `libgtk-4`).
- [ ] Confirm tray menu labels refresh when switching English / 中文.
- [ ] Confirm Settings, Home and `Ctrl+K` palette at the minimum window size
      (720×500) after manual resizing.

## Update flow

- [ ] Add automated tests for `auto_notify` (background download → restart
      reminder) and `auto_restart` (automatic relaunch after ready), and verify
      `manual` policy skips background periodic checks.
- [ ] Smoke-test the real signed update path with `appkit.MyGoUpdateBackend`.
- [ ] Consider moving the four update policies (`auto_restart`, `auto_notify`,
      `check_only`, `manual`) into Lite-Kit `appkit.UpdateManager` so other Lite
      apps can reuse them; the template currently owns
      `internal/framework/updates.go`.

## Theme & UI polish

- [ ] Optional: custom accent color input (hex field or `ui.ColorPicker`) beyond
      the six built-in presets.
- [ ] Optional: revisit Home content once the template's default product story
      settles (current suggestions are starter tiles only).
- [ ] Optional: add a curated screenshot baseline (Home / Settings / palette,
      light & dark, English & 中文) to CI or docs.

## Cross-repo follow-ups

- [ ] Re-migrate Lite WSL to MyGo 1.0 through the Lite-Kit foundation (`appkit`
      + MyGo version bump) while preserving its original visual design instead
      of adopting this template's shell.
- [ ] Keep Lite-App-Template as the owner of project conventions and
      `docs/WORKFLOW.md`; Lite-Kit remains the foundation library only.
