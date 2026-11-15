# AGENTS.md — sshterm 约定与路径

根目录这份只放**约定**与**路径**。为什么这么做、代码在哪、怎么验、接下来做什么，都在 `docs/`（见下表）。

## 约定

1. **始终以干净、模块化的方式写代码**：架构合理、职责分离。不要因为「是用户提的需求」就硬塞功能；找不到自然的方式实现、而你认为该重构才能让整体更干净时，**提前停下来说明**，等确认再动手。
2. 界面文案英文写在代码里，中文进 `internal/i18n/i18n.go` 的 `zh` map；查不到就保持英文（漏翻能看见）。新增文案必须同时进 map。
3. 注释解释 why，不复述代码；每个包的头注释写职责边界。
4. 脚本一律放 `scripts/`（没有就建这个目录），不散在仓库根目录或包目录里；`tmp_<用途>/` 只放一次性的临时产物（已被 `.gitignore` 的 `tmp_*/` 覆盖）。
5. 换行 LF（`.gitattributes` 是 `* text=auto eol=lf`；本机 git 配 `core.autocrlf=false`、`core.eol=lf`）。
6. 修改、覆盖、删除、批量移动前，先给路径与变更摘要，等确认；读取/搜索与 `tmp_<用途>/` 内的临时脚本不用问。
7. 提交信息风格：`sshterm: <小写描述短语>`，空行后分段讲行为变化与修掉的 bug。
8. 版本用**语义化版本**，不用日历版本：`X.Y.Z`——不兼容改动升 X、兼容新增升 Y、修 bug 升 Z，高位升时低位归零；预发布加 `-alpha`/`-beta`/`-rc`，构建信息用 `+` 且不参与比较；`0.y.z` 是初始开发期。版本号的唯一来源是 `internal/app/version.go` 的 `Version`，`mygo.json` 的 `version` 是给打包器的副本（`internal/app/version_test.go` 盯着两者一致）；发布打 `vX.Y.Z` 标签。

9. 结构性的决定写进 `docs/decisions.md` 的 ADR（编号 + 状态 + 背景 + 决定 + 后果），一条决定一段，不改旧编号；改了行为就同时改 `docs/architecture.md` 与相关 ADR 的「后果」，别让文档各说各话。

## 路径

| 路径 | 什么时候读 |
| --- | --- |
| `docs/commands.md` | 跑、测、自检、发行：命令全表 |
| `docs/decisions.md` | 改结构、换依赖、动打包之前：为什么是现在这样（ADR） |
| `docs/architecture.md` | 改任何结构前：依赖方向、核心不变量、落盘与保管库 |
| `docs/code-map.md` | 找代码在哪（含行数） |
| `docs/api-tools.md` | 用/改控制接口：67 个工具的表由程序生成 |
| `docs/ui-shell.md` | 动窗口外壳（rail / 坞 / 面板 / 尺寸）之前：结构、尺寸表与 NyaTerm 的出处 |
| `docs/testing.md` | 写测试、验证 UI 改动（四层验证法） |
| `docs/protocols.md` | 动 telnet / 串口 / TCP / 本地 shell |
| `docs/mygo.md` | 用 mygo 的 API 之前（12 条踩过的坑） |
| `docs/roadmap.md` | 接下来做什么，改完勾进度 |
| `docs/todo.md` | 现在的痛点、技术债、已知问题的原因 |
| `docs/handover.md` | 2026-11-08 的交接快照（历史，可能过时）；动手前先读第 3 节（踩过的坑）与第 4 节（四层验证） |
| `docs/usage.md` | 用户视角的用法：协议、密码与保管库、文件、隧道、片段/触发器/历史、控制接口 |
