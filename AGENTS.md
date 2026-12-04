# AGENTS.md

根目录这份只放**约定**与**路径**。为什么这么做、代码在哪、怎么验、接下来做什么，都在 `docs/`（见下表）。

## 约定

**始终以干净、模块化的方式写代码**：架构合理、职责分离。不要因为「是用户提的需求」就硬塞功能；找不到自然的方式实现、而你认为该重构才能让整体更干净时，**提前停下来说明**，等确认再动手。
结构性的决定写进 `docs/decisions.md` 的 ADR（编号 + 状态 + 背景 + 决定 + 后果），一条决定一段，不改旧编号；改了行为就同时改 `docs/architecture.md` 与相关 ADR 的「后果」，别让文档各说各话。

**提交信息用 Conventional Commits**：`type(scope): 摘要`——`type` 只取 `feat` / `fix` / `docs` / `refactor` / `perf` / `chore`，`scope` 是改动的模块目录名（`ui`、`app`、`session`、`store`…）；摘要用中文、≤40 字，说清改了什么和为什么；正文只列可核查的事实（路径、行数、数字、报错原文），不写感想与套话；一个提交一件事，纯格式化的改动单独提交。

## 路径

| 路径 | 什么时候读 |
| --- | --- |
| `docs/commands.md` | 跑、测、自检、发行：命令全表 |
| `docs/decisions.md` | 改结构、换依赖、动打包之前：为什么是现在这样（ADR） |
| `docs/architecture.md` | 改任何结构前：依赖方向、核心不变量、落盘与保管库 |
| `docs/code-map.md` | 找代码在哪（含行数） |
| `docs/api-tools.md` | 用/改控制接口：工具表由程序生成（个数写在表头，不在这里重复） |
| `docs/ui-shell.md` | 动窗口外壳（rail / 坞 / 面板 / 尺寸）之前：结构、尺寸表与 NyaTerm 的出处 |
| `docs/testing.md` | 写测试、验证 UI 改动（四层验证法） |
| `docs/protocols.md` | 动 telnet / 串口 / TCP / 本地 shell |
| `docs/mygo.md` | 用 mygo 的 API 之前（17 条踩过的坑） |
| `docs/roadmap.md` | 接下来做什么，改完勾进度 |
| `docs/todo.md` | 现在的痛点、技术债、已知问题的原因 |
| `docs/handover.md` | 2026-11-23 的交接快照；动手前先读第 3 节（踩过的坑）与第 4 节（四层验证） |
| `docs/handover-2026-11-08.md` | 上一轮（2026-11-08）的快照：坞/面板模型与部分工具链已变，坑仍有效 |
| `docs/usage.md` | 用户视角的用法：协议、密码与保管库、文件、隧道、片段/触发器/历史、控制接口 |
