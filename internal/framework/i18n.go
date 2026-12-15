package framework

import "fmt"

// Locale catalogs for this template's UI. Each entry is [English, 中文].
var messages = map[string][2]string{
	// App metadata
	"app.summary": {"Pure-Go native desktop app built on MyGo, with a Claude Desktop-inspired UI.", "基于 MyGo 构建的纯 Go 原生桌面应用，采用 Claude Desktop 风格界面。"},

	// Sidebar / shell
	"nav.pages":          {"Pages", "页面"},
	"nav.commands":       {"Commands", "命令"},
	"nav.commandsLabel":  {"Commands (Ctrl+K)", "命令面板 (Ctrl+K)"},
	"nav.settings":       {"Settings", "设置"},
	"nav.ready":          {"Ready", "就绪"},
	"nav.notFound":       {"Page not found: %s", "页面不存在：%s"},
	"status.updateReady": {"Update %s ready — Restart", "更新 %s 已就绪，点击重启"},

	// Home
	"home.title":          {"Welcome to %s", "欢迎使用 %s"},
	"home.subtitle":       {"A clean, Claude Desktop-inspired starting point. Add isolated modules under internal/features/ and register them in internal/app/app.go.", "简洁的 Claude Desktop 风格起点。在 internal/features/ 下添加独立模块，并在 internal/app/app.go 中注册。"},
	"home.placeholder":    {"Search commands or jump to a page…", "搜索命令，或跳转到页面…"},
	"home.hint":           {"Press Ctrl+K to open the command palette", "按 Ctrl+K 打开命令面板"},
	"home.openPalette":    {"Open Palette", "打开命令面板"},
	"home.workspaceTitle": {"Workspace demo", "工作区示例"},
	"home.workspaceDesc":  {"Signals, lists, filtering", "信号、列表与筛选"},
	"home.settingsTitle":  {"Settings", "设置"},
	"home.settingsDesc":   {"Theme, tray, updates", "主题、托盘与更新"},
	"home.paletteTitle":   {"Command palette", "命令面板"},
	"home.paletteDesc":    {"Jump anywhere fast", "快速跳转任意位置"},

	// Features
	"nav.home":                  {"Home", "主页"},
	"nav.workspace":             {"Workspace", "工作区"},
	"demo.subtitle":             {"A reference feature showing signals, filtering, commands and settings.", "展示信号、筛选、命令与设置的参考功能。"},
	"demo.search":               {"Search items", "搜索条目"},
	"demo.placeholder":          {"Add a quick item…", "快速添加条目…"},
	"demo.add":                  {"Add", "添加"},
	"demo.remove":               {"Remove", "移除"},
	"demo.empty":                {"No matching items.", "没有匹配的条目。"},
	"demo.commandTitle":         {"Workspace: Add Sample Item", "工作区：添加示例条目"},
	"demo.commandDetail":        {"Workspace", "工作区"},
	"demo.toastAdded":           {"Added sample item", "已添加示例条目"},
	"demo.statusAdded":          {"Added: %s", "已添加：%s"},
	"demo.itemNew":              {"New item from Command Palette", "来自命令面板的新条目"},
	"demo.settingsTitle":        {"Workspace Demo", "工作区示例"},
	"demo.settingsDesc":         {"Example of a feature contributing its own settings card.", "功能模块贡献自定义设置卡片的示例。"},
	"demo.settingsShowDone":     {"Show completed items", "显示已完成条目"},
	"demo.settingsShowDoneDesc": {"Show completed items in the workspace list", "在工作区列表中显示已完成的条目"},
	"demo.itemInit1":            {"Run `make init` to personalize app identity", "运行 `make init` 定制应用身份"},
	"demo.itemInit2":            {"Add your first module under internal/features/", "在 internal/features/ 下添加第一个模块"},
	"demo.itemInit3":            {"Configure MYGO_UPDATER_PRIVATE_KEY in GitHub Secrets", "在 GitHub Secrets 中配置 MYGO_UPDATER_PRIVATE_KEY"},

	// Settings
	"settings.title":          {"Settings", "设置"},
	"settings.subtitle":       {"Preferences, updates and app details.", "偏好设置、更新与应用信息。"},
	"settings.general":        {"General", "通用"},
	"settings.generalDesc":    {"Language and window behavior.", "语言与窗口行为。"},
	"settings.language":       {"Language", "语言"},
	"settings.languageDesc":   {"Switch the interface language immediately.", "立即切换界面语言。"},
	"settings.closeButton":    {"Close button", "关闭按钮"},
	"settings.closeTrayDesc":  {"Minimize to system tray instead of quitting", "最小化到系统托盘而不是退出"},
	"settings.appearance":     {"Appearance", "外观"},
	"settings.appearanceDesc": {"Theme mode and accent color.", "主题模式与强调色。"},
	"settings.theme":          {"Theme", "主题"},
	"settings.themeDesc":      {"Follow the system or choose light or dark.", "跟随系统，或选择浅色/深色。"},
	"settings.themeSystem":    {"System", "跟随系统"},
	"settings.themeLight":     {"Light", "浅色"},
	"settings.themeDark":      {"Dark", "深色"},
	"settings.accent":         {"Accent color", "强调色"},
	"settings.accentDesc":     {"Used for primary buttons, links, focus rings and selections.", "用于主按钮、链接、焦点环与选中状态。"},
	"accent.terracotta":       {"Terracotta", "陶土"},
	"accent.amber":            {"Amber", "琥珀"},
	"accent.sage":             {"Sage", "鼠尾草"},
	"accent.ocean":            {"Ocean", "海蓝"},
	"accent.plum":             {"Plum", "梅紫"},
	"accent.rose":             {"Rose", "玫瑰"},

	// Updates
	"settings.updates":              {"Updates", "更新"},
	"settings.updatesDesc":          {"Check for updates and choose how they install.", "检查更新，并选择安装方式。"},
	"updates.policy":                {"Update settings", "更新设置"},
	"updates.policyDesc":            {"Choose when updates are checked and installed.", "选择检查与安装更新的方式。"},
	"updates.policyAutoRestart":     {"Auto update and restart", "自动更新并重启"},
	"updates.policyAutoRestartDesc": {"Check and install in the background, then restart automatically when ready.", "后台检查并安装更新，就绪后自动重启。"},
	"updates.policyAutoNotify":      {"Auto download, notify to restart", "自动下载更新并提醒重启"},
	"updates.policyAutoNotifyDesc":  {"Check and download in the background, then prompt you to restart.", "后台检查并下载更新，准备好后提醒你重启。"},
	"updates.policyCheckOnly":       {"Check only (no download)", "仅检测不下载"},
	"updates.policyCheckOnlyDesc":   {"Detect updates in the background and only download when you ask.", "后台检测更新，仅在你确认后下载。"},
	"updates.policyManual":          {"Manual only", "仅手动检测"},
	"updates.policyManualDesc":      {"Never check automatically; use Check for Updates when you want.", "不自动检查，仅在点击“检查更新”时检测。"},
	"updates.statusChecking":        {"Checking for updates…", "正在检查更新…"},
	"updates.statusDownloading":     {"Downloading version %s (%d%%)…", "正在下载版本 %s（%d%%）…"},
	"updates.statusAvailable":       {"Version %s is available.", "版本 %s 可用。"},
	"updates.statusReady":           {"Version %s is installed. Restart %s to apply.", "版本 %s 已安装，重启 %s 后生效。"},
	"updates.statusRolledBack":      {"Version %s failed to start; rolled back to %s.", "版本 %s 启动失败，已回退到 %s。"},
	"updates.statusUnsupported":     {"Development builds do not check for updates.", "开发构建不检查更新。"},
	"updates.check":                 {"Check for Updates", "检查更新"},
	"updates.checkingButton":        {"Checking…", "检查中…"},
	"updates.downloadingButton":     {"Downloading…", "下载中…"},
	"updates.retry":                 {"Retry Check", "重试检查"},
	"updates.downloadInstall":       {"Download & Install", "下载并安装"},
	"updates.restart":               {"Restart to Update", "重启以更新"},
	"updates.noticeUpToDate":        {"%s %s is up to date.", "%s %s 已是最新版本。"},
	"updates.noticeInstalled":       {"%s %s is installed. Restart to apply.", "%s %s 已安装，重启后生效。"},
	"updates.noticeAvailable":       {"Version %s is available. Choose Download & Install to update.", "版本 %s 可用，点击“下载并安装”进行更新。"},
	"updates.errorCheck":            {"Couldn't check for updates.", "检查更新失败。"},
	"updates.errorInstall":          {"Couldn't install the update.", "安装更新失败。"},

	// About & Lite ecosystem
	"about.title":         {"About", "关于"},
	"about.desc":          {"App information and the Lite ecosystem.", "应用信息与 Lite 生态。"},
	"about.ecosystem":     {"Lite ecosystem", "Lite 生态"},
	"about.ecosystemDesc": {"Lite apps share a pure-Go foundation and reusable release pipelines.", "Lite 系列应用共享纯 Go 基座与可复用的发布流水线。"},
	"about.kitDesc":       {"Foundation library: desktop runtime, auto-updater, reusable CI/release workflows and MyGo catalog sync.", "基础库：桌面运行时、自动更新、可复用 CI/发布流水线与 MyGo 目录同步。"},
	"about.templateDesc":  {"Opinionated starter template with this Claude Desktop-inspired design, conventions and workflow.", "带有 Claude Desktop 风格设计、规范与工作流的应用模板。"},
	"about.github":        {"GitHub", "GitHub"},

	// Command palette
	"palette.label":          {"Command palette", "命令面板"},
	"palette.placeholder":    {"Type a command or jump to a page…", "输入命令，或跳转到页面…"},
	"palette.searchLabel":    {"Search commands", "搜索命令"},
	"palette.empty":          {"No matching commands.", "没有匹配的命令。"},
	"palette.tabAll":         {"All", "全部"},
	"palette.tabPages":       {"Pages", "页面"},
	"palette.tabCommands":    {"Commands", "命令"},
	"palette.tabSystem":      {"System", "系统"},
	"palette.hintNavigate":   {"Navigate", "导航"},
	"palette.hintRun":        {"Run", "运行"},
	"palette.hintClose":      {"Close", "关闭"},
	"palette.categoryNav":    {"Navigation", "导航"},
	"palette.categoryPages":  {"Pages", "页面"},
	"palette.categorySystem": {"System", "系统"},
	"palette.goTo":           {"Go to %s", "转到 %s"},
	"palette.openSettings":   {"Open Settings", "打开设置"},
	"palette.checkUpdates":   {"Check for Updates", "检查更新"},

	// Tray
	"tray.show":          {"Show %s", "显示 %s"},
	"tray.settings":      {"Settings…", "设置…"},
	"tray.checkUpdates":  {"Check for Updates…", "检查更新…"},
	"tray.restartUpdate": {"Restart to Update (%s)", "重启以更新（%s）"},
	"tray.quit":          {"Quit %s", "退出 %s"},
}

func (h *Host) langIndex() int {
	if h.lang.Peek() == "zh" {
		return 1
	}
	return 0
}

// T returns a localized template string. args are applied with fmt.Sprintf when
// provided.
func (h *Host) T(key string, args ...any) string {
	pair, ok := messages[key]
	if !ok {
		return key
	}
	text := pair[h.langIndex()]
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}
