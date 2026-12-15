# Changelog

All notable changes to **Lite App** will be documented in this file.

## [0.1.0] - 2026-12-15

### Added
- Initial pure-Go desktop application built from `11ximi/Lite-App-Template` and `11ximi/Lite-Kit`.
- Claude Desktop-inspired visual design: warm ivory canvas, beige sidebar, terracotta accent, rounded cards, centered Home hero/composer, and matching light/dark themes.
- Chinese / English language switching across the shell, features, settings, tray and command palette.
- Settings with General, Appearance (System/Light/Dark theme modes and six accent presets), Updates, feature cards and About with a Lite ecosystem introduction.
- Four update policies (auto update and restart, auto download with restart reminder, check only, manual only) plus a manual Check for Updates button.
- Tern-proportioned `Ctrl+K` command palette (620×572) with search header, category tabs, result rows and keyboard hint footer.
- Modular feature shell with sidebar navigation, system tray, persistent settings, rotating logs, single-instance lock, and signed auto-updates.
- Template owns app conventions, scaffolding, and `docs/WORKFLOW.md`; Lite-Kit is used as the UI-free foundation layer (`appkit`), and existing apps can upgrade via Lite-Kit without adopting this template's design.

### Notes
- Tier 1 (verified): pending first real-device smoke test.
- Tier 2 (CI experimental): platforms enabled in `.github/workflows/release.yml`.
