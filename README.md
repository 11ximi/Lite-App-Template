# Lite-App-Template（已归档 / Archived）

本模板已停止维护并归档。新应用请直接使用官方脚手架或
[awesememygo.dev](https://awesememygo.dev) 收录的模板：

- 官方脚手架：`bunx mygo-cli init my-app`
- 官方文档：https://github.com/egoist/mygo/tree/main/docs
- 生态目录（模板 / UI 组件 / 插件 / 状态管理 / AI 工具）：https://awesememygo.dev

## 为什么归档

模板此前围绕 `Lite-Kit` 维护了一套自有的宿主壳层、更新控制器、设计系统与
发布工作流；这些能力现在由 MyGo 官方（`mygo/ui`、`mygo/plugins/updater`、
`mygo.App.Path`、`mygo.App.RequestSingleInstanceLock`、`mygo/i18n`）与
awesememygo 生态覆盖，单独维护一个模板只会与官方及社区模板分叉。

已有的 Lite 系列应用（如 Lite-WSL）保留各自的界面设计与功能模块，直接使用
MyGo 官方 API 与插件，无需本模板或任何 Lite 专属基础库。

历史内容保留在 git 历史与已发布 tag 中，仅供查阅，不再更新。
