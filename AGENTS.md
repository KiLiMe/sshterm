> 始终以干净、模块化的方式写代码，架构合理、职责分离。不要因为是我提的需求就硬塞功能。如果找不到自然的方式实现，且你认为该重构才能让整体更干净，那就提前停下来说明。

# AGENTS.md — sshterm 交接

写给下一个接手这个仓库的 AI（人也可以看）。**这份只放「必须立刻知道」的东西**，细节按主题在 `docs/` 下，最后一节是索引。

## 一句话

Go + [mygo](https://github.com/egoist/mygo) v0.8.3 的原生窗口 SSH 客户端；终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt）；无 webview、无 cgo。模块名 `sshterm`，Go 1.27.3。

## 命令

- `go run ./cmd/sshterm`（按 settings 的启动方式）；`-host h -user u -key ~/.ssh/id_ed25519` 直连；`-capture x.png` 截一张就退；`-mcp 127.0.0.1:7337` 起控制接口（`-mcp-stdio` 走 stdio，flag 全表在 `cmd/sshterm/main.go`）。
- `go test ./...`、`go vet ./...`。
- `pwsh -File scripts/smoke.ps1`：临时 APPDATA 起窗口、打 `ui.state`、截 `tmp_smoke/smoke.png`、收工 kill；改 UI 后的第一件事。
- `go run ./cmd/toolsmd -write docs/api-tools.md`：动了控制工具就重生成那张表（`internal/app/docs_test.go` 会盯着）。

`go tool mygo build` 产出 `build/`（自带 `-H windowsgui`，`mygo.json` 里有 name/identifier/version）；本地发行用 `go build -ldflags "-H=windowsgui" -o sshterm.exe ./cmd/sshterm`。`go run` 必然带 console，它是开发时看日志用的。

## 依赖方向（硬规则，违反即循环导入）

```
cmd/sshterm, cmd/toolsmd -> internal/app -> {internal/ui, internal/session, internal/store, internal/i18n}
internal/ui      -> {session, store, i18n, mygo/ui}   # 不 import app
internal/session -> {store, i18n}                     # 只认 Terminal 接口 (`internal/session/session.go`)
internal/store, internal/i18n -> 无内部依赖
```

`internal/ui` 要关窗口、重连、弹对话框，一律调 `ui.State.Act`（`ui.Actions` 接口，`internal/ui/ui.go`），实现在 `internal/app/actions*.go`。这是项目唯一的分层缝，别绕过。

`internal/layout` 谁都能 import，它不 import 任何内部包：折分树是纯数据（`Node` 的 JSON 就是存盘格式）。`internal/store` 因此可以存工作区形状，`internal/session` 可以把它当成窗格的排布。

## 核心不变量（每条一行；行前的括注是 `docs/architecture.md` 里的节名）

- `ui.State` 单实例，`ui.View(c, st)` 只负责画它；`HasTermFocus`/`HasSearchField` 每帧重置，只在 `view()` 里赋值。（帧、状态与模型）
- 焦点归还顺序不能改：先算 `SearchFocused`，再把键盘还给终端。（帧、状态与模型）
- 一个 `*terminal.Terminal` 只能挂到**一个** `terminal.View` 上：切 pane/tab 不复用实例。（帧、状态与模型）
- `internal/session` 是纯模型，只认 `Terminal` 接口，测试用假 Terminal。（帧、状态与模型）
- 窗格最多 4 个（`session.MaxPanes`）；`Set.Layout` 是唯一排布来源，`Set.Panes` 顺序 = 叶子顺序，比率指针就是存盘值。（窗格与折分）
- 每窗格 1px 边框，多于一个窗格时聚焦那格用 accent。（窗格与折分）
- 分割 = 复制当前会话进新窗格；没有 tab 的窗格自动 `PrunePanes`；工作区只存形状与入口 id。（窗格与折分）
- 一个面板入口可以开多个 tab：`Session.ID()` 是入口，`Session.Key()` 是 tab；单击只选中，双击才开。（标签页）
- `Clicked` 与 `DoubleClicked` 不在同一帧；标签右键是 `ContextMenu` 不是 `Menu`。（标签页）
- 面板是停靠位 → 视图（`State.Panels`），按钮位置在 `RailSide`；写入只走 `putPanel/dropPanel/togglePanel`。（轨道与面板）
- 每一行（host/会话/文件/片段/触发器/历史）都带同形状的右键菜单，办不到的条目灰着。（面板里的列表）
- 设置与会话设置是窗格区里的卡，面板留在旁边；取消 = 把 `SettingsBefore` 放回去。（设置与会话设置卡）
- `view()` 第一句 `c.SetTheme(…)`；「跟随系统」读 Windows 注册表；终端配色可另选。（主题）
- 界面配置落 `settings.json` 的 `ui`，写入点是 `RememberUI()` 与 `st.rememberChrome()`。（界面配置落盘）
- `FindQuery != FindText` 才调 `term.Search`；`takeKeys()` 决定谁拿键盘（含命令面板）。（查找与命令面板）
- 拨号失败的 tab 必须让 `Session.Conn` 保持 nil 并 `SetDead()`。（连接与协议）
- 重连只在 `conn.wait()` 报错时发生，复用同一个 tab，三次退避后放弃。（连接与协议）
- 广播、触发器、历史都挂在 `relayConn` 与 `recordInput` 上。（广播、触发器、历史）
- 传输是队列（`maxTransfers = 20`，在飞的永不丢，取消走 context）。（文件与传输）
- 模态对话框是独立窗口，`StateKey` 记位置。（对话框）
- 保管库：换主密码必须先用旧密码把密码全读进内存。（落盘与保管库）

## 验证

- `go vet ./...` + `go test ./...`（175 个测试）。
- 改 UI 先跑 `pwsh -File scripts/smoke.ps1`：它起临时窗口、打 `ui.state`、截一张 `tmp_smoke/smoke.png` 再关掉。四层验证法与手做步骤在 `docs/testing.md`。

## 文档索引

| 文件 | 什么时候读 |
| --- | --- |
| `docs/architecture.md` | 改任何结构前：依赖方向、核心不变量（每条一行见上）、落盘与保管库 |
| `docs/code-map.md` | 找代码在哪（含行数） |
| `docs/api-tools.md` | 用/改控制接口：66 个工具的表由程序生成 |
| `docs/testing.md` | 写测试、验证 UI 改动（四层验证法） |
| `docs/protocols.md` | 动 telnet / 串口 / TCP / 本地 shell |
| `docs/mygo.md` | 用 mygo 的 API 之前（12 条踩过的坑） |
| `docs/roadmap.md` | 接下来做什么，改完勾进度 |
| `docs/todo.md` | 现在的痛点、技术债、已知问题的原因 |
| `docs/handover.md` | 2026-11-08 的交接快照（历史，可能过时）；**动手前先读第 3 节**（踩过的坑）与第 4 节（四层验证） |
| `README.md` | 用户视角的功能与「Not done yet」 |

## 约定

- 界面文案英文写在代码里，中文进 `internal/i18n/i18n.go` 的 `zh` map；查不到就保持英文（漏翻能看见）。新增文案必须同时进 map。
- 注释解释 why，不复述代码；每个包的头注释写职责边界。
- 换行 LF（`.gitattributes` 是 `* text=auto eol=lf`）。
- 提交信息风格：`sshterm: <小写描述短语>`，空行后分段讲行为变化与修掉的 bug。
- 落盘路径与保管库（DPAPI / scrypt+AES-GCM）见 `docs/architecture.md` 的「落盘与保管库」。

## 还没做

- 缺什么（用户视角）：`README.md` 的 "Not done yet"。
- 为什么没做、排查到哪一步、技术债：`docs/todo.md`。
- 进度与验收标准：`docs/roadmap.md`。
