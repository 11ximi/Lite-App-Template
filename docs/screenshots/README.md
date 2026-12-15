# UI baseline

These 1100×720 client-area images use MyGo's headless `ui.Tester` on Linux.
They show a fresh profile with the default accent and no update key.
Open each image at full resolution to compare spacing, labels and contrast.

| Language and theme | Home | Settings | Ctrl+K |
| --- | --- | --- | --- |
| English, light | [Home](en-light-home.png) | [Settings](en-light-settings.png) | [Palette](en-light-palette.png) |
| English, dark | [Home](en-dark-home.png) | [Settings](en-dark-settings.png) | [Palette](en-dark-palette.png) |
| 中文，浅色 | [主页](zh-light-home.png) | [设置](zh-light-settings.png) | [命令面板](zh-light-palette.png) |
| 中文，深色 | [主页](zh-dark-home.png) | [设置](zh-dark-settings.png) | [命令面板](zh-dark-palette.png) |

For the minimum size, run `go test ./internal/framework -run 'TestMinimumWindow|TestSidebarSurface'`.
In a native window, resize to 720×500 and check that the command panel fits,
including its footer. Switch language in Settings, reopen the tray menu, and
check that the sidebar stays legible when another window takes focus.
