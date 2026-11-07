# AGENTS.md — sshterm 交接

写给下一个接手这个仓库的 AI（人也可以看）。行号按当前树写，改代码时顺手更新。

## 一句话

Go + [mygo](https://github.com/egoist/mygo) v0.7.4 的原生窗口 SSH 客户端；终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt）；无 webview、无 cgo。模块名 `sshterm`，Go 1.27.3。

## 命令

```pwsh
go run ./cmd/sshterm                  # 按 settings 的启动方式启动
go run ./cmd/sshterm -host h -user u -key ~/.ssh/id_ed25519
go run ./cmd/sshterm -capture shot.png -mcp 127.0.0.1:7337
go test ./...
go tool mygo build                    # 产出 build/；mygo.json 里有 name/identifier/version/out/main
go build -ldflags "-H windowsgui" -o sshterm.exe ./cmd/sshterm   # 本地发行：GUI 子系统，不弹控制台
```

`go build` 默认是 console 子系统，双击会多一个黑窗；`mygo build` 已自带 `-H=windowsgui`（mygo `cmd/mygo/build.go:232`）。`go run` 必然带 console，它是开发时看日志用的。

flag 全表在 `cmd/sshterm/main.go:16-27`：`-host -port -user -key -password -insecure-hostkey -capture -mcp -mcp-stdio`。

## 依赖方向（硬规则，违反即循环导入）

```
cmd/sshterm -> internal/app -> {internal/ui, internal/session, internal/store, internal/i18n}
internal/ui      -> {session, store, i18n, mygo/ui}   # 不 import app
internal/session -> {store, i18n}                     # 只认 Terminal 接口 (internal/session/session.go:17)
internal/store, internal/i18n -> 无内部依赖
```

`internal/ui` 要关窗口、重连、弹对话框，一律调 `ui.State.Act`（`ui.Actions` 接口，`internal/ui/ui.go:37`），实现在 `internal/app/actions.go`。这是项目唯一的分层缝，别绕过。

`internal/layout` 谁都能 import，它不 import 任何内部包：折分树是纯数据（`Node` 的 JSON 就是存盘格式）。`internal/store` 因此可以存工作区形状，`internal/session` 可以把它当成窗格的排布。

## 核心不变量

- `ui.State`（`internal/ui/ui.go:127`）是整窗状态，单实例；`ui.View(c, st)`（ui.go:343）只负责画它。
- **每帧重置**的字段：`HasTermFocus`（`internal/ui/view.go:18`）、`HasSearchField`。只在 view() 里赋值，其它地方只读。
- 焦点归还顺序不能改：先算 `SearchFocused`，再把键盘还给终端（`internal/ui/view.go:46-47`）。
- 一个 `*terminal.Terminal` 只能挂到**一个** `terminal.View` 上（`internal/ui/view.go:87`）；切 pane/tab 时别复用同一个 Terminal 实例。
- `internal/session` 是纯模型（`Set`/`Pane`，session.go 的 `Set` 段起于 `type Set struct`），通过 `Terminal` 接口与窗口解耦，测试用假 Terminal。
- **窗格最多 4 个**（`session.MaxPanes`），排布是 `layout.Node` 树：叶子是窗格 id（`p1`、`p2`…），折分带方向（`Row` 左右 / `Col` 上下）与第一侧的百分比（`layout.MinRatio 10`–`MaxRatio 90`，默认 50）。`Set.Panes` 的顺序就是树的叶子顺序，`Set.Layout` 是唯一排布来源；分割、关闭窗格都同时改两者。
- 窗格矩形由 `SplitPercent(&node.Ratio, …)` 画（`internal/ui/view.go` 的 `nodeView`），**比率指针就是存盘值**：拖动分隔线等于改工作区。
- `Set.Split` 分割**聚焦**的窗格（`SplitOf` 指定一个），新窗格空着并拿到焦点；`ClosePane/Unsplit` 把它的 tab 交给占位的窗格，最后一格不关。
- 工作区（`%AppData%\sshterm\workspace.json`，`internal/store/workspace.go`）只存形状与每个窗格的入口 id，**不存会话本身**；恢复时 `Session.Pane` 指明 tab 回哪个窗格（`App.openInto` → `startLocal`/`startShell`/`ConnectInto`）。
- 一个面板入口可以有多个 tab：`Session.ID()` 是入口（写 settings、面板高亮），`Session.Key()` 是 tab 自己（`id`、`id#2`…）。`Set.Find/ShowKey/CloseKey` 认 key，`FindProfile/Show/CloseID` 认入口；**单击只选中**（`State.Selected`，不动 tab；指针离开该行后灰底即清），**双击才开**（`OpenNew`/`ConnectNew`）。tab 条超出宽度时用 `ScrollHorizontal` 滚：`TrackScroll` 记位置，滚轮横向滚，当前 tab 变化时 `ScrollIntoView` 露出来（view.go 的 `tabStrip`）。
- 面板的文件视图跟随聚焦会话：`State.Files.Key` 是会话 key，`view()` 发现它与当前 tab 不同就重新列 home（`internal/ui/view.go:22`）；列表在 `internal/app/files.go` 的 goroutine 里读（本地 `os.ReadDir`，远端 SFTP，客户端按 `sshConn` 缓存）。面板的 `ViewFiles` 走 `filesView`（自带 `Scroll`）。
- **拨号失败的 tab 必须让 `Session.Conn` 保持 nil**（`internal/app/conn.go` 的 `connect`）：否则 `Conn.(*sshConn)` 成功而指针是 nil，文件视图空指针崩（修过一次）。
- **重连只在 `conn.wait()` 报错时发生**（`internal/app/redial.go` 的 `dropped`）：`sess.Wait()` 对用户 `exit` 回答 nil，对断线回答 error；`OnExit` 的退出码分不出来，别在那里下判断。重连**复用同一个 tab**（`buildTerm` 而非 `start`，`Session.Revive()` 清 dead 并把 `redials` 加一），三次后放弃；`App.redialing` 保证同一个会话同时只有一条拨号循环。
- 模态对话框是**独立窗口**（`internal/app/app.go:79-117`）：`Parent` + `Modal` + `TitleBarHidden` + `HideWindowButtons: true`，所以只有一个 ✕，且用自绘标题栏拖动；`StateKey: "connection-dialog"` 记住位置（能记到屏幕外）。

## 控制接口（自检主力）

`-mcp 127.0.0.1:7337` 起 HTTP：`GET /health`、`GET /tools`、`POST /call`、`POST /mcp`（JSON-RPC 2.0，protocolVersion `2025-06-18`）；`-mcp-stdio` 是行分隔 JSON-RPC。

- 工具表：`internal/app/api.go:33` 的 `var tools []tool`；每个 tool 有 `name/desc/schema/offThread/fn`（api.go:22）。
- `offThread: true` 的（如 `ui.capture`）在窗口线程外跑，因为它要等窗口线程。
- 其余经 `a.onUI`（api.go:541）在 UI 线程执行并**等界面追上**才返回，所以 `ui.state` 一定看得见上一次调用的效果；5 秒不答报 `the window did not answer in five seconds`。
- 29 个工具：`ui.state` `ui.capture`(window: main|dialog) `hosts.list/add/delete` `sessions.list/open/close/focus/input/read/clear` `layout.split/unsplit`(可带 `pane`) `workspace.save/restore` `panel.show/query/sort` `files.open` `files.download/upload` `menu.open` `settings.get/set` `dialog.open/close` `form.fill/form.submit`。`panel.show` 的 `view` 认 `hosts|sessions|files`；`files.open`/`files.download`/`files.upload` 都是 `offThread: true`（前一个要 `a.Do` 把清单请求交给窗口线程再等清单，后两个要 `sessionOnUI` 才不会在窗口线程外读 Set）。
- `ui.state` 的 `panes[]` 带 `id`（`p1`…），顶层 `layout` 是整棵树；`layout.split` 的 `pane` 认 id 或下标，缺省是聚焦窗格；多于两个窗格时 `split` 答 `custom`。
- `sessions.list` 的 `id` 是 tab 的 key，`profile` 是面板入口；`sessions.open` 带 `"new": true` 再开一个；`close/focus/input/read/clear` 认 key，也认入口（落到它的第一个 tab）。
- 无鉴权，只听 loopback；flag 一开，本机任何程序都能驱动窗口。

改 UI 后的标准验证流程（无桌面也能跑）：

1. 把 `$env:APPDATA` 指到临时目录，别动真实的 hosts/settings。
2. 后台起 `go run ./cmd/sshterm -mcp 127.0.0.1:7337`。
3. `Invoke-RestMethod http://127.0.0.1:7337/call -Method Post -ContentType application/json -Body '{"name":"ui.state","arguments":{}}'`
4. `{"name":"ui.capture","arguments":{"path":"x.png","window":"main"}}` 看像素，`ui.state` 看结构。
5. 收工 kill 掉。

也可以只跑 `-capture`：内部 sleep 1500ms 再 `CapturePage()`（`internal/app/run.go:84-85`），截早了是空背景。

## mygo v0.7.4 踩过的坑（都是真踩的）

1. **Element 是 pass 作用域句柄**。跨帧保存会 panic：`ui: element from pass %d used in pass %d; keep a ui.Handle instead`（`mygo/ui/frame.go:106`）。要跨 pass，用 `ui.Handle`。
2. `Element.Focused()`（`mygo/ui/input.go:1283`）**含 windowFocus**，窗口没焦点时永远 false；`Element.FocusWithin()`（`mygo/ui/input.go:1296`）沿父链、不含 windowFocus。字段焦点在 `afterInput` 里设置，**同一 pass 内查会滞后一帧**，所以只在 `view()` 末尾查（view.go:44）。
3. **拖动窗口只认命中的 target 自己**带 `flagDragWindow`，不往父级找：`mygo/ui/input.go:371` 判 `target.flags&flagDragWindow != 0 && target.flags&(interactive&^flagDragWindow) == 0`。想让整条标题栏能拖，就让栏自己可拖，并别让子元素先吃掉按下事件。
4. `Scroll` **必须有界高度**（`Grow(1).FillHeight()`，见 `internal/ui/dialogs.go:161`），否则内容会把卡片撑出窗口——修过一次的回归点。
5. 模态卡片**不能用 `c.Size()` 量自己**（那是 modal 自身尺寸），用 `State.WindowW/H`（view.go:15 存）。
6. `Window.Update(fn)` 在窗口线程执行并重绘；goroutine 里改状态必须走 `App.Do`（app.go:33）或 `App.Invalidate`（app.go:67），直接改只会等下一次意外重绘。
7. `App.Do` 顺手 invalidate 了 `a.dialog`（app.go:33-45），对话框里的点击不需要额外刷新。
8. `ui.Icon(c, s *myui.SVG)` 只吃 `.svg`；图标在 `internal/ui/icons.go`。`myui.RGBA(r, g, b uint8, alpha float32)`。
9. 第一次 `NewWindow` 在返回**之前**就构了第一帧——`SyncTitle` 里 `a.Win == nil` 的分支就是为这个（app.go:47-58）。
10. **`Clicked` 和 `DoubleClicked` 不在同一帧**。双击计数在按下时加（`target.doubleClicks++`，input.go:393），`Clicked` 在松开时加（`s.clicks++`，input.go:483），所以双击的第二下按下先触发 `DoubleClicked`（开新 tab），随后松开又触发一次 `Clicked`。面板的单击只选中、不做事，所以不再需要 noteDouble/tookDouble 去“吃掉”松开；但别把打开动作写回 `Clicked`，否则双击会多开一个 tab。

## 代码地图

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 25 | flag 解析，调 `app.Run` |
| `internal/app/run.go` | 97 | 组装 State/App，开主窗口，`-capture` 截图 |
| `internal/app/app.go` | 116 | App：UI 线程调度、标题同步、模态对话框窗口 |
| `internal/app/actions.go` | 197 | `ui.Actions` 的实现（打开/关闭/分割/重连…） |
| `internal/app/api.go` | 862 | 29 个控制工具的 schema 与实现 |
| `internal/app/mcp.go` | 207 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/ssh.go` | 370 | `~/.ssh/config`、拨号、host key、ProxyJump |
| `internal/app/conn.go` | 240 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab） |
| `internal/app/redial.go` | 110 | 断线重连：`redial`/`revive`/`dropped`，三次退避 2s/5s/10s |
| `internal/app/transfer.go` | 190 | 上传下载：原生对话框、`copyFile`、`progress`、`sftpOf` |
| `internal/app/panes.go` | 108 | 本地 shell / 面板数据的桥 |
| `internal/app/startup.go` | 157 | 启动方式、上次的 tab、工作区的存与恢复 |
| `internal/app/store.go` | 28 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 215 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 317 | State/Actions/Form/Ask 与面板的过滤排序 |
| `internal/ui/view.go` | 221 | 一帧的全部布局（`nodeView` 递归画折分树） |
| `internal/ui/files.go` | 147 | 面板的文件视图：路径条、条目行、`parent`/`join`/`humanSize` |
| `internal/ui/dialogs.go` | 492 | 连接/管理/设置/关于/密码/主机密钥对话框 |
| `internal/ui/panel.go` `rail.go` `menu.go` `chrome.go` | 381/98/248/49 | 右面板、左右轨、菜单栏、标题栏 |
| `internal/session/session.go` | 656 | Pane/Tab/Set 模型（窗格 ≤ 4、树排布、快照）与 Terminal 接口 |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` | 140/77/65/59 | hosts.json、settings.json、workspace.json、DPAPI |
| `internal/i18n/i18n.go` + `lang_*.go` | 151/16/13 | 英文字面量 → 中文 map，系统语言探测 |

## 测试现状

`go test ./...` 绿。五个测试文件：

- `internal/app/ssh_test.go`（10 个）：`~/.ssh/config` 解析。seam 是包变量 `sshFile`（ssh.go:169），测试替身回答它，不需要真文件。
- `internal/session/session_test.go`（21 个）：Pane/Set 模型——加/切/关/拆/合、焦点、同一入口的多个 tab、`AddTo`/`SplitOf`/`ClosePane`、快照与恢复。
- `internal/store/store_test.go`（12 个）：路径、hosts 读写、settings、启动模式、密码、workspace 往返与自修。
- `internal/layout/layout_test.go`（10 个）：折分树——阅读序、分割失败分支、关闭塌缩、比率夹紧、归一化、JSON 往返、克隆。
- `internal/ui/ui_test.go`（6 个）：面板的过滤/排序/分组（纯函数）。

**UI 布局没有单测**，只能靠 `-mcp` + `ui.capture` 截图 + `ui.state` 结构。改动布局必须截图核一遍。

## 约定

- 界面文案英文写在代码里，中文进 `internal/i18n/i18n.go` 的 `zh` map；**查不到就保持英文**（故意的，漏翻能看见）。新增文案必须同时进 map。
- 注释解释 why，不复述代码；每个包的头注释写职责边界。
- 换行 LF：`.gitattributes` 是 `* text=auto eol=lf`。
- 提交信息风格：`sshterm: <小写描述短语>`，空行后分段讲行为变化与修掉的 bug（`git log` 前几条就是模板）。
- 落盘：`%AppData%\sshterm\hosts.json`（config.go:110）、`settings.json`（settings.go:44）、`workspace.json`（workspace.go）；密码走 DPAPI（secret_windows.go），文件 0600。

## 已知问题 / TODO

README 的 "Not done yet"：

- passphrase 保护的密钥、ssh-agent（因此 `ProxyJump` 需要无口令密钥，或跳板机密码）
- 端口转发、SFTP（表单里的 SFTP 开关目前只是个字段）
- 记住窗口大小、split 比例；打开的 tab 已经能记住（`startup` = none/last/shell）
- 新建会话对话框里只有 Shell 与 SSH 两页是真的；Telnet/TCP/Serial 是空壳（`internal/ui/ui.go:26-30` 的 Tab* 常量）
