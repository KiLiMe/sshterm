# AGENTS.md — sshterm 约定与路径

根目录这份只放**约定**与**路径**。为什么这么做、代码在哪、怎么验、接下来做什么，都在 `docs/`（见下表）。

## 约定

1. **始终以干净、模块化的方式写代码**：架构合理、职责分离。不要因为「是用户提的需求」就硬塞功能；找不到自然的方式实现、而你认为该重构才能让整体更干净时，**提前停下来说明**，等确认再动手。
2. 界面文案英文写在代码里，中文进 `internal/i18n/i18n.go` 的 `zh` map；查不到就保持英文（漏翻能看见）。新增文案必须同时进 map。
3. 注释解释 why，不复述代码；每个包的头注释写职责边界。
4. 换行 LF（`.gitattributes` 是 `* text=auto eol=lf`；本机 git 配 `core.autocrlf=false`、`core.eol=lf`）。
5. 修改、覆盖、删除、批量移动前，先给路径与变更摘要，等确认；读取/搜索与 `tmp_<用途>/` 内的临时脚本不用问。
6. 提交信息风格：`sshterm: <小写描述短语>`，空行后分段讲行为变化与修掉的 bug。

## 路径

| 路径 | 什么时候读 |
| --- | --- |
| `docs/commands.md` | 跑、测、自检、发行：命令全表 |
| `docs/architecture.md` | 改任何结构前：依赖方向、核心不变量、落盘与保管库 |
| `docs/code-map.md` | 找代码在哪（含行数） |
| `docs/api-tools.md` | 用/改控制接口：66 个工具的表由程序生成 |
| `docs/testing.md` | 写测试、验证 UI 改动（四层验证法） |
| `docs/protocols.md` | 动 telnet / 串口 / TCP / 本地 shell |
| `docs/mygo.md` | 用 mygo 的 API 之前（12 条踩过的坑） |
| `docs/roadmap.md` | 接下来做什么，改完勾进度 |
| `docs/todo.md` | 现在的痛点、技术债、已知问题的原因 |
| `docs/handover.md` | 2026-11-08 的交接快照（历史，可能过时）；动手前先读第 3 节（踩过的坑）与第 4 节（四层验证） |
| `README.md` | 用户视角的功能与「Not done yet」 |
