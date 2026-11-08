# AGENTS.md — sshterm 交接

写给下一个接手这个仓库的 AI（人也可以看）。行号按当前树写，改代码时顺手更新。

## 一句话

Go + [mygo](https://github.com/egoist/mygo) v0.8.3 的原生窗口 SSH 客户端；终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt）；无 webview、无 cgo。模块名 `sshterm`，Go 1.27.3。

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

flag 全表在 `cmd/sshterm/main.go:16-26`：`-host -port -user -key -password -insecure-hostkey -capture -mcp -mcp-stdio`。

## 依赖方向（硬规则，违反即循环导入）

```
cmd/sshterm -> internal/app -> {internal/ui, internal/session, internal/store, internal/i18n}
internal/ui      -> {session, store, i18n, mygo/ui}   # 不 import app
internal/session -> {store, i18n}                     # 只认 Terminal 接口 (internal/session/session.go:19)
internal/store, internal/i18n -> 无内部依赖
```

`internal/ui` 要关窗口、重连、弹对话框，一律调 `ui.State.Act`（`ui.Actions` 接口，`internal/ui/ui.go:37`），实现在 `internal/app/actions.go`。这是项目唯一的分层缝，别绕过。

`internal/layout` 谁都能 import，它不 import 任何内部包：折分树是纯数据（`Node` 的 JSON 就是存盘格式）。`internal/store` 因此可以存工作区形状，`internal/session` 可以把它当成窗格的排布。

## 核心不变量

- `ui.State`（`internal/ui/ui.go:193`）是整窗状态，单实例；`ui.View(c, st)`（ui.go:589）只负责画它。
- **每帧重置**的字段：`HasTermFocus`（`internal/ui/view.go:20`）、`HasSearchField`。只在 view() 里赋值，其它地方只读。
- 焦点归还顺序不能改：先算 `SearchFocused`（view.go:53），再把键盘还给终端（view.go:54-56）。
- 一个 `*terminal.Terminal` 只能挂到**一个** `terminal.View` 上（`internal/ui/view.go:200`）；切 pane/tab 时别复用同一个 Terminal 实例。
- `internal/session` 是纯模型（`Set`/`Pane`，session.go 的 `Set` 段起于 `type Set struct`），通过 `Terminal` 接口与窗口解耦，测试用假 Terminal。
- **窗格最多 4 个**（`session.MaxPanes`），排布是 `layout.Node` 树：叶子是窗格 id（`p1`、`p2`…），折分带方向（`Row` 左右 / `Col` 上下）与第一侧的百分比（`layout.MinRatio 10`–`MaxRatio 90`，默认 50）。`Set.Panes` 的顺序就是树的叶子顺序，`Set.Layout` 是唯一排布来源；分割、关闭窗格都同时改两者。
- **每颗轨道按钮自己选一个停靠位**：`State.RailSide [railButtonCount]string`（空 = `left-top`，其余是 `left-bottom`/`right-top`/`right-bottom`），`railSideOf(slot)` 读、`setRailSide(slot, dock)` 写、`PutRail(view, dock)` 给工具用；停靠位是**一侧的上半或下半**（NyaTerm 的「左侧顶部/左侧底部/右侧顶部/右侧底部」），`view.go` 的 `railAndBody` 左右各画一条竖轨，`panelsSide(c, side)` 把这一侧的面板按上半、下半叠起来（独居时占满整侧，两个就各半高）。**面板是每个停靠位一份**：`State.Panels map[string]int`（停靠位 → 视图），左侧与右侧可以同时显示面板，同一侧还能上下各一个（`panel(c, view, dock, height)`：272 宽、给定高度）。`PanelOpen`/`PanelView`/`PanelDock` 只是摘要（有没有开、最后开的那个视图、它停在哪），启动时用 `SyncPanels()` 从表里读回。写入一律走 `putPanel/dropPanel/togglePanel`（`internal/ui/panels.go`），视图只能出现在一个停靠位。工具 `panel.show {view, side, open}`、`panel.icons {view, side}`、`panel.dock {dock}` 的 `side`/`dock` 认这四个名字（`ui.DockName` 把 `left`/`right` 与老的半高名折过来）；右上/右下与左下的按钮随 `settings.json` 的 `ui.railSides` 与 `ui.panels` 落盘，「重置活动布局」清空它。
- **轨道按钮的右键**：`internal/ui/rail.go` 的 `railButtonOf` → `railMenu(m, slot, view, name)`：视图按钮有「移动至 ▸」（四个停靠位：`left-top`/`left-bottom`/`right-top`/`right-bottom`，见 `panelDocks`）与「隐藏 \"名称\"」（置 `RailOff[slot]`，若面板正显示它就连面板一起收），所有按钮最后一条是「显示工具名称」（勾上 `State.RailLabels`：按钮下方写名字、竖条 46 → 92 宽；落在 `settings.json` 的 `ui.railLabels`）。工具 `panel.labels {on}`。
- **每个窗格都有 1px 的框**（`internal/ui/view.go` 的 `paneView`）：边框是 `t.Border`，多于一个窗格时聚焦的那格用 `t.Accent`，否则两格并排看着像一格宽的终端。
- 窗格矩形由 `SplitPercent(&node.Ratio, …)` 画（`internal/ui/view.go` 的 `nodeView`），**比率指针就是存盘值**：拖动分隔线等于改工作区。
- `Set.Split` 分割**聚焦**的窗格（`SplitOf` 指定一个），新窗格拿到焦点；`App.Split/SplitOf` 随后用 `cloneInto` 在里头**再开一个前台会话的 tab**（同一个 host 重新拨号 / 同一个本地 shell），所以分割出来的窗格不会是空的——照着 NyaTerm 的"上下分屏（复制当前会话）"。`ClosePane/Unsplit` 把它的 tab 交给占位的窗格，最后一格不关。
- **没有 tab 的窗格会自动消失**：`App.afterClose`（每个关闭路径都走它）调 `Set.PrunePanes`，把空窗格从 `Layout` 里摘掉、让位给有内容的窗格；`Pane.fresh`（`Split` 置位、第一个 tab 清掉）是唯一的例外，否则刚分割出来的窗格会立刻被删。恢复工作区（`RestoreWorkspace`）末尾也 prune 一次：entry 全没了的窗格不值得恢复。
- 工作区（`%AppData%\sshterm\workspace.json`，`internal/store/workspace.go`）只存形状与每个窗格的入口 id，**不存会话本身**；恢复时 `Session.Pane` 指明 tab 回哪个窗格（`App.openInto` → `startLocal`/`startShell`/`ConnectInto`）。
- 一个面板入口可以有多个 tab：`Session.ID()` 是入口（写 settings、面板高亮），`Session.Key()` 是 tab 自己（`id`、`id#2`…）。`Set.Find/ShowKey/CloseKey` 认 key，`FindProfile/Show/CloseID` 认入口；**单击只选中**（`State.Selected`，不动 tab；指针离开该行后灰底即清），**双击才开**（`OpenNew`/`ConnectNew`）。tab 条超出宽度时用 `ScrollHorizontal` 滚：`TrackScroll` 记位置，滚轮横向滚，当前 tab 变化时 `ScrollIntoView` 露出来（view.go 的 `tabStrip`）。
- **标签可以拖着换位**：`tab()` 上挂 `tab.Drag(tabDrag{pi, ti})`，落在别的标签上时 `myui.Drop[tabDrag]` 触发 `Act.MoveTab(pi, from, to)`，拖动中在目标标签左侧画一条 2px 的 accent（`DrawOver` + `Painter.Fill`）；`internal/app/panes.go` 的 `MoveTab` 换完位再把 `Current` 指回原来那页——拖标签不等于切到它。
**标签条是方角的分段**（`internal/ui/view.go` 的 `tabStrip` 34 高 + `tab`）：每段「（多开的入口才有）序号 + 颜色点 + 图标 + 标题」，段之间 1px `t.Border` 竖线；当前页用 `t.Background` 抬起来、顶上压 2px `t.Accent` 线（`BorderWidth(2,0,0,0)`）；标签最大 260 宽（`MaxWidth`，长标题截断）；**每页都留出 ✕ 的位置，非当前页非悬停时 `Opacity(0)` 淡出**（不是不画——画了就消失会让悬停时整条标签变宽，DGopher 也这么做）；**中键关页**（`tab.HandleInput`，`Kind == InputPointerDown && Button == 2`，按下即 `CloseTab`）；`Ctrl+Tab` / `Ctrl+Shift+Tab` 走 `tabBy(±1)`（`internal/ui/view.go`，在该窗格内循环）；标签页菜单里还有「关闭其他标签页」（`Act.CloseOthers(pi, keep)`）与「关闭右侧标签页」（`Act.CloseRight(pi, from)`，`internal/app/panes.go`）；条右端是 `+`（新建连接）与 `▾`（`list.Menu`，列出该窗格全部 tab，选中即 `st.Tabs.Focus = i; p.Current = j`）。
- **重连看得见**：三次退避（2s/5s/10s）期间 `Session.SetRetrying(n)` 让标签页多一颗 ` ↻`、标题栏写「重连中（n） — 名字」（`internal/ui/chrome.go` 的 `TitleText` 先看 `Retrying()`，再走 `nameOf`），连上时 `revive` 清 0，放弃时 `dialDone` 也清。
- **广播**（`internal/app/relay.go`）：`buildTerm` 把连接包成 `relayConn`（`raw` 是原连接），`Write` 先写 raw、再 `recordInput` 记历史、再在 `State.Broadcast` 时 `relay` 给每个窗格**当前**的会话（隐藏 tab 收不到）；`Read` 先 `feedTriggers` 再返回，触发器的模式只在这里看得见。
- **触发器**（`internal/app/triggers.go`）：按 \n 切行的 `lineBuf` 缓存、`ansiRe` 去色、`strings.Contains` 匹配、同一 pattern 每会话 800ms 冷却（否则命令回显与输出各触发一次）。`App.trigMu` 保护 Triggers（读在终端 goroutine），`lineMu` 保护 lineBuf/fired/lastFire；视图只读 `State.Triggers`，由 `syncTriggerView` 复制。
- **历史**（`internal/app/history.go`）：`relayConn.Write` 调 `recordInput`，按 \r/\n 切行、处理退格（0x7f/0x08）、丢掉控制字符、相邻重复不记，每会话留 `historyMax = 500` 行，存 `%AppData%\sshterm\history.json`（按 `Session.ID()` 分组）。面板 `ViewHistory` 显示最新在前，双击 `SendHistory` → `Term.Send(line + "\r")`。
- **文件能在窗口里编辑**：文件行的菜单最后一项 `Edit…` → `Act.OpenEditor(path)` → `internal/app/editor.go` 的 `readFile`（`a.Files.Remote && a.Files.Key == s.Key()` 时走 SFTP 客户端，否则 `os.ReadFile`）读进 `State.EditorText`（`EditorSaved` 记读过时的原文），`work()` 里画 `internal/ui/editor.go` 的 `editorCard`：路径条 + 未保存时 `t.Warning` 的「未保存」+ 保存 + ✕，下面是 `myui.TextArea`；`Ctrl+S` 存（`Act.SaveEditor` → `writeFile`），读失败也开卡并红字说原因。工具 `files.read`/`files.write`/`files.edit` 是它的自动入口。
- 面板的文件视图跟随聚焦会话：`State.Files.Key` 是会话 key，`view()` 发现它与当前 tab 不同就重新列 home（`internal/ui/view.go:25`）；列表在 `internal/app/files.go` 的 goroutine 里读（本地 `os.ReadDir`，远端 SFTP，客户端按 `sshConn` 缓存）。面板的 `ViewFiles` 走 `filesView`（自带 `Scroll`）。
- **未分组的 host 只能画一次**：`internal/ui/panel.go` 的 `hostTree` 先 `tree.Hosts = nil` 再 `groupRows(tree)`，因为 `groupRows` 末尾会把根节点的 host 也画一遍，而 `hostTree` 自己还要在 `Ungrouped` 标题下画它们（先前就是重复两行）。`panel_test.go` 的 `TestHostRowsAreNotDoubled` 管着这条。
- **传输是队列**（`internal/app/transfer.go`）：`State.Transfers` 最老在前、最多 `maxTransfers = 20` 条；`addTransfer` 满了只删 `Ended` 的，在飞的永不丢（取消得找得到）。每条在拷第一个字节前就入队并登记 `App.trStops[id]`（`trMu` 保护），面板的 ✕ 与 `files.cancel` 都调 `App.CancelTransfer(id)` → `context.CancelFunc` → `stopOn` 的下一次读返回 `context.Canceled` → `endTransfer` 标 `Cancelled`、把 `Ended` 置真。`ui.state` 的 `transfer` 仍是最后一条（旧脚本兼容），`transfers` 是全队列。
- **拨号失败的 tab 必须让 `Session.Conn` 保持 nil**（`internal/app/conn.go` 的 `connect`）：否则 `Conn.(*sshConn)` 成功而指针是 nil，文件视图空指针崩（修过一次）。失败的那一刻 `buildTerm` 看到的是 `*failConn`（`conn.go:324`，把错误文本喂给终端后一直阻塞，所以 tab 不会关），顺手 `s.SetDead()`：tab 标 `✕`、状态读「已断开」，别让它假装已连接。
- 会话的协议由 `store.Host.Protocol` 决定（`"telnet"` 或空/ssh）：telnet 走 `internal/app/telnet.go`（`dialTelnet` 返回 `*telnetConn`，拒绝所有选项、转义 0xFF），没有 SFTP（`files.open` 给 "A telnet session has no files."），也**不进重连**（`dropped` 提前返回）。`Host.DialPort()` 对 telnet 缺省 23；新建会话窗口也把端口一起带过去（`ui.State.ChooseTab`/`ui.TabPort`，`internal/ui/dialogs.go`：telnet 23、TCP 空（占位 4444）、其余 22，用户自己写过的端口不动）。
- **重连只在 `conn.wait()` 报错时发生**（`internal/app/redial.go` 的 `dropped`）：`sess.Wait()` 对用户 `exit` 回答 nil，对断线回答 error；`OnExit` 的退出码分不出来，别在那里下判断。重连**复用同一个 tab**（`buildTerm` 而非 `start`，`Session.Revive()` 清 dead 并把 `redials` 加一），三次后放弃；`App.redialing` 保证同一个会话同时只有一条拨号循环（nil map 直接写会 panic，先懒初始化）。
- **会话树是嵌套的**：`Host.Group` 用 `>` 分层（`prod>web`）。`ui.GroupPath` 切开、`ui.groupTree` 建树、`internal/ui/panel.go` 的 `groupRows` 递归画；组行的 key 是完整路径（`group:prod>web`），`State.Collapsed` 也按这个 key 记，组右侧的数字是子树里的 host 总数（`groupNode.Count`）。深度只影响缩进（组行 `PaddingStart(8+14*depth)`、host 行再 +4）。
- **右键一个会话标签页**（`tab.ContextMenu`，不是 `Menu`）弹出那份菜单：重连 / 清屏 / 复制地址 / 标签页颜色（`tabColors` 子菜单，写回 hosts.json，`Act.TabColor`）/ 分屏（左右、上下）/ 取消分屏 / 广播输入（`State.Broadcast` 的复选框）/ 关闭标签页 / 关闭所有标签页。**右边的动作栏已删除**（`internal/ui/rail.go` 的 `actions` 只剩一行注释）：它只知道"前台那个"，而菜单知道自己点在哪个 tab 上——菜单回调先 `focusTab()` 把 `Tabs.Focus` 与 `pane.Current` 设过去，再调只认前台会话的 `Act.Reconnect/ClearScreen/Split`。**「视图」菜单是三条**：`{label: T("Panel"), sub: st.panelMenu()}`、`{label: T("Theme"), sub: st.themeMenu()}` 与 `{label: T("Terminal theme"), sub: st.terminalMenu()}`（`internal/ui/menu.go:119-123`）——窗口与终端各挑各的，互不牵连。子菜单由 `panelMenu()`（menu.go:340）生成，只有三段：`panelViews`（menu.go:327-334，六项 `ViewHosts…ViewHistory` 的**复选框**，`checked: !RailOff[view]`——**勾表示这个视图在左轨上有按钮**，默认全勾；取消勾选 = `RailOff[view] = true`，面板若正显示它则一并关掉，**指向它的轨道按钮随之消失**；重新勾上 = `RailOff[view] = false` + `railOpens(view)`，顺带 `Act.OpenPath`/`Act.RefreshHistory`）；**三个不是视图的轨道按钮**（同样的复选框：`新建连接…`/`本地终端`/`设置…`，`RailOff[railNewConnection]`/`railLocalShell`/`railSettings`，勾/取消只增减轨道按钮）；与最后一条 `Reset active layout`（清空 `RailOff` 与 `RailSide`、`Panels = nil` 再 `putPanel("left", ViewHosts)`）。**四个边不再列在这里**（用户原话：那不是面板的位置），它们仍在轨道右键的「移动至」、面板 `…` 菜单与 `panel.dock` 工具里。**菜单栏第一个是「会话」**（原「文件」）：`Preferences ▸ Settings` 打开设置页，再一条 `Quit`（`menuItems` 的 `case 0`；`MenuName()` 也答 `"Session"`，`menu.open` 的 `name` 认 `session` 与旧名 `file`）。**子菜单的画法**（`internal/ui/menu.go` 的 `menuBeside`）：它是**主面板的兄弟**，用 `Absolute().Left/Top` 按 `beside.Bounds()`（上一帧的窗口 DIP 坐标）摆到条目右侧。**不能**把它放进主面板的 `Children`，也不能用 `AttachTo`：嵌套的 overlay 只在自己那个矩形里收按下事件，子菜单的行走不到，点了没反应（踩过）。代价是按下时它"在面板外"，所以 `PressedOutside()` 的判断要带上 `&& !st.MenuSubHover`（上一帧指针在子菜单里就不算外面）；`st.MenuSub` 是子菜单属于哪个条目、`st.MenuSubHover` 是上一帧指针在不在里面，**别在子菜单行里复用 `MenuSub` 存高亮**（会互相覆盖，踩过）。
- **窗口主题**（`internal/ui/themes.go`）：`视图 → 主题 ▸` 与「设置 → 主题」卡的同一条列表——`families()` 九个家族（Dracula/Nord/Solarized/Gruvbox/Tokyo Night/One Dark/Rosé Pine/Catppuccin/GitHub），每家在菜单里是**三行**（`<名字> 深色` / `<名字> 浅色` / `<名字> 跟随系统`，key 如 `dracula-dark`/`-light`/`-auto`，前两行把明暗写进名字，第三行跟着系统明暗走），外加首行 `Default`（空串 = mygo 自己那套，也跟着系统）。**「跟随系统」读的是 Windows 自己的设置**：`store.SystemDarkMode()`（`internal/store/dark_windows.go`，advapi32 的 `RegGetValueW` 读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` 的 `AppsUseLightTheme`，0 = 深色，答案缓存 2 秒），`windowTheme(dark bool)` 按它选 `-dark`/`-light`；UI 里是包变量 `systemDark = store.SystemDarkMode`（测试可替换），`ui.SystemDark()` 给终端用。标题栏右侧还有一颗 `themeButton`（`internal/ui/chrome.go`，一颗 accent 圆点 + 当前主题名），点开就是同一份 `themeMenu()`（`fillMenu` 转成原生菜单），换主题不用进菜单条。`recolor(base, ink)` 拷一份 `myui.DarkTheme()/LightTheme()` 再盖 `Background/Surface/Border/Text/TextMuted/Accent/AccentText`，其余由 `Color.Mix`/`Color.Alpha` 派生（`SurfaceHover`=surface 混 7% text、`Selection`=accent 26%）；`view()` 开头 `if th := st.windowTheme(); th != nil { c.SetTheme(th) }`——**必须第一句**，下面的控件都从 `c.Theme()` 取色。选它走 `Act.Palette(name)`（`internal/app/actions.go`，写 `Settings.Palette` + `SaveSettings`），存 `settings.json` 的 `palette`；`settings.get/set` 认 `palette`，`settings.get` 还答 `palette_label` 与 `palettes`（`ui.PaletteNames()`，首项是空串）。**终端默认跟着窗口主题，但可以另外选**：`ui.TerminalTheme(key)` 把同一套 `ink` 变成 `terminal.Theme`（背景/前景取自 `ink`，光标用 accent，选择用 muted，16 色来自同文件里的 `ansi` 表——每个家族深/浅各一组）。`termLook()` 的优先级是 **`Settings.TermPalette`（`视图 → 终端主题 ▸`，首项「跟随窗口主题」= 空串）→ `Settings.TermTheme` 的三档（`dark`/`light`，老的显式覆盖）→ 窗口的 `Palette`**，都没有才用 mygo 自带；`Act.Palette()` 与 `Act.TerminalPalette()` 末尾都调 `applyLook()`，已开的终端立刻换色（所以不会再出现「窗口深色、终端白底」）。两条菜单共用 `palettes()`：`themeMenu()` 管窗口、`terminalMenu()` 管终端，互不牵连；`settings.json` 里分别存 `palette` 与 `termPalette`，`settings.get/set` 也都认（get 还答 `palette_label`/`term_palette_label`/`palettes`）。
- **界面配置会落盘**（`internal/store/settings.go` 的 `UI`，`settings.json` 的 `ui`）：`Dock`（`ui.DockName` 认的名字）、`PanelOpen *bool`（nil = 开着）、`PanelView`（`ui.ViewName`：hosts/sessions/files/snippets/triggers/history）、`Rail`（关掉的轨道槽位名，`ui.RailSlotName`：new-connection/local-shell/settings）。写入点：`App.RememberUI()`（在 `onUI` 每次工具调用之后、`onClosed` 里各一次，`sameChrome` 比过相同就跳过），UI 侧的轨道/菜单/设置改动在改完之后调 `st.rememberChrome()`（`internal/ui/rail.go`，内部就是 `st.Act.RememberUI()`）；启动时 `newApp` 回灌（`ui.DockName`/`ui.ParseView`/`ui.RailSlotFromName`），`up()` 末尾若恢复的是文件视图且还没有会话，就等 `startup()` 开出会话后再 `OpenPath("")` 列 home。
- **终端内查找**（`internal/ui/view.go` 的 `findBar`/`closeFind`）：`Ctrl+F` 打开（只对聚焦窗格里那个 `*terminal.Terminal`），`Esc` 或 ✕ 收起；`State.FindOpen/FindQuery/FindText` 三字段，**`FindQuery != FindText` 时才调 `term.Search(FindQuery)`**（终端按帧推进、选中项滚到中间、`Theme.Search`/`SearchSelected` 是它的高亮），条上显示 `Selected / Total`（没选中时只显示总数）、`Searching` 时数字带省略号、无命中显示 `No match`；字段用 `box.Bind(&st.SearchField)`（`myui.Handle`），并且 `HasSearchField = true` 让 `takeKeys()` 把键盘让给它。工具 `sessions.find {id, text, step: next|previous|end}` 也能驱动，且会把 `FindOpen` 打开（`step: end` 关）。
- **命令面板**（`internal/ui/palette.go`）：Ctrl+Shift+P 或「帮助 → 命令面板…」打开，`State.PaletteOpen/PaletteQuery/PaletteAt` 三字段；`commands()` 是唯一的命令表（新建连接、本地终端、设置、六个视图、左右/上下分屏、取消分屏、广播、重连、清屏、关闭标签页/全部），每条带 `group`（Session/Application/View/Window），列表里每组第一行上面画一条小号灰字组名；`paletteHits()` 按 `strings.ToLower` 子串过滤，面板用 `myui.Modal` + `listRow` 画 `paletteRows = 8` 行，**选中的项永远在窗口内**（`start = PaletteAt - paletteRows + 1` 起画），箭头走 `c.OnShortcut(0, KeyUp/KeyDown)` 且能走满整张表、回车走输入框的 `OnSubmit`、运行前先关面板。**`takeKeys()` 把面板也算作抢键盘的一方**（`internal/ui/ui.go`），焦点视图的终端在 `view.go` 里只在 `takeKeys()` 为真时才 `AutoFocus()`，否则 Ctrl+Shift+P 之后打字会落进终端。`ui.state` 的 `palette` 字段是自动化的观测点。

mygo 的 `ContextMenu` 是**原生弹出菜单**，`ui.capture` 截不到（要 `SetProcessDPIAware` 后全屏抓图，或用 `myui.NewTester(...).RightClick(...)` + `Menu()` 验标签）。**左轨只剩视图按钮 + 新建 + 本地 shell + 齿轮**：分屏与广播都从轨道上删掉了（分屏与广播都在标签页右键菜单，`sessions.broadcast` 也还在），因为它们作用于"前台那个"而不是面板。视图按钮是 `st.railView`（`internal/ui/rail.go:117`，包一层 `st.viewButton`）：`State.RailOff[view]` 为真的视图**不画按钮**；非视图的三个按钮走 `st.railSlot(c, railNewConnection|railLocalShell|railSettings, …)`（rail.go:60，槽位常量在 rail.go:14，`railButtonCount = panelViewCount + 3`），同样受 `RailOff` 管。「视图 → 面板」里取消勾选就是置这一位（视图同时关掉面板），勾回来则恢复按钮并把面板开在该视图，`Reset active layout` 清空整个数组、面板回到 hosts/左侧。`RailOff` 随 `settings.json` 的 `ui.rail` 落盘（`Act.RememberUI()`，关窗与每次控制工具调用后补写）。
- **面板的位置是它的停靠位**（见上面「每颗轨道按钮自己选一个停靠位」）：`State.Panels` 是停靠位 → 视图，`PanelDock` 只是最后开的那个的停靠位，`RailSide` 决定按钮在哪一侧的哪半。老 workspace 的 `dock` 读进来由 `ui.DockName` 折成四个之一；`panel.dock` 改**当前面板那个**（`PutRail`），轨道右键的「移动至」改那颗按钮的。
- **设置与会话设置都是窗格区里的卡，面板留在旁边**：`State.SettingsOpen` 或 `SessionOpen` 时 `view.go` 的 `body()` 照常摆面板，只把 `st.panesView(c)` 换成 `st.work(c)`——它画**同一条会话标签条**（`tabStrip(c, st.Tabs.Focus, func(){ st.settingsTab(c) }, func(){ st.sessionTab(c) })`，`tabStrip` 的 `extra ...func()` 在末位补卡）再加 `settingsPage`/`sessionPage`。**早先的写法是整窗替换**，一开设置面板就被挤掉、回来时是「已保存的连接」，用户报过。两张卡各自有 `internal/ui/settings.go` 的 `settingsTab` 与 `internal/ui/session.go` 的 `sessionTab`（序号 = 该窗格标签数 + 1（+2）、图标、✕；前台的卡是底色 + 顶部 2px accent，✕ 只在前台或悬停时画），点另一张卡的标签就切过去（`settingsTab` 点一下 `SessionOpen=false; SettingsOpen=true`，`sessionTab` 反之）；`tab()` 的 `sel` 带 `!st.SettingsOpen`，所以两张卡在前时会话卡都不亮，点任一会话卡就 `SettingsOpen = false` 并 `focusTab()`。工具：`settings.open`（可带 `section`）/`settings.close`/`session.settings`（`open:false` 关）。页面左栏是 `settingsSections`（General/Panel/Security/About），右边是卡片 + 底部「取消/应用/确定」。页面边用边写 `State.Settings`，所以打开时把副本存进 `State.SettingsBefore`，**取消 = 把副本放回去**（语言变了还要 `SetLang` 回退）；标签的 ✕ 与页头「关闭」都是保留（`CloseSettings(true)`），`dialog.close` 走还原路径。管理/关于仍是主窗口里的 Modal 卡片。**常规页有六张卡**：启动、语言、**主题**（`settingsPalette`，`myui.Select` 宽 220，选项是 `Default` + 全部主题名，按标签反查 key）、重连、**终端**（`dialogs.go` 的 `settingsGeneral`：`Font` 走 `TextInput`，`FontSize`/`LineHeight` 走 `myui.NumberInput(c, *float64, lo, hi, step)`（9–28 与 0.8–2，步长 1 与 0.05），**终端配色**是 `settingsTermPalette(c)`（`myui.Select` 宽 220：`T("Follow window theme")` + 全部 palette，与 `terminalMenu()` 同一份 labels/keys，回来按标签反查），最后一行的**响铃**是 `Sound`/`Off` 两档，写 `Settings.Bell`（空与 `"sound"` 同义，`"none"` 静音）——`buildTerm` 把 `terminal.Options.OnBell` 接到 `a.Do(...)` 里读 `bellEnabled()`，响时调 `internal/app/bell.go` 的 `ringBell()`（`user32.dll` 的 `MessageBeep`，无 cgo）。设置存 `settings.json` 的 `font`/`fontSize`/`lineHeight`/`termTheme`/`bell`，缺省由 `store.LoadSettings` 的 `withDefaults()` 补成 13 与 1（`DefaultFontSize`/`DefaultLineHeight`），所以 UI 永远拿到真值、不用哨兵值。`internal/app/conn.go` 的 `termLook()` 把它们变成 `terminal.Font`/`Theme`（`a.Dark` 跟着窗口，`termTheme` 覆盖）；`App.applyLook()` 在每次 `SaveSettings` 之后对**已开**的终端调 `SetFont`/`SetTheme`——`session.Terminal` 接口没有这两个方法，所以按 `lookSetter` 接口类型断言（`actions.go`），否则要给每个假 Terminal 补两个方法。
- **每一行都自带右键菜单，形状完全一样**（`internal/ui/panel.go`）：所有「能打开东西的行」——保存的 host `hostRow`（**本地终端也是它**：三台壳主机由 `seedShellHosts` 写进 `hosts.json`）与会话视图的标签页 `sessionList`——都走同一个 `rowMenu(m, rowActions{…})`，固定五项 **打开 / 新建标签页 / 编辑… / 移动至 ▸ / 删除**；行办不到的那条用 `Disabled(true)` 灰着而不是消失（会话行的删除 = 关闭标签页），所以菜单不会换个行就换形状（用户连问两次「为什么右键会不一样」，第一次是内置组没有菜单、右键落到面板的 `New session` 上）。**组行**（`groupRow`，包括「未分组」`key == ""`）是另一类，固定两项 **新建连接在这个组里 / 解散分组**，「未分组」的「解散分组」灰着。窗口**不再自己画一组壳**（老的 `shellGroup`/`localRow`/`shellRow` 已删）：用户问「上面的为什么不能删除」，所以三台壳主机会落盘成普通 host、躺在 `Shell` 组里，改名/移动/删除与服务器一致（`seedShellHosts`，第一次运行时写一次；`hosts.json` 里已有任一 `protocol: "shell"` 就不再写，删掉的终端不会自己回来）。面板下方的空白右键只有两条：`New session` 与 `Import from ~/.ssh/config`（`internal/app/ssh.go` 的 `sshAliases`/`sshImport`：别名当名字、HostName/User/Port/IdentityFile 照 ssh 的取值，通配符模式不算主机，已有按 `Host.ID()` 去重；工具 `hosts.import` 同样只补缺的）。文件 / 片段 / 触发器 / 历史四个视图的行也各有菜单（`internal/ui/files.go` 的 `fileRows`、`snippets.go`、`triggers.go`、`history.go`）：文件行 `Open`/`Download…`/`Upload…`（本地文件时前两条灰着），片段行 `Run`/`-`/`Delete`，触发器行 `Delete`，历史行 `Run`；没有一个视图的行会落到面板的容器菜单上。
- 模态对话框是**独立窗口**（`internal/app/app.go:131-170` 的 `openDialog`）：`Parent` + `Modal` + `TitleBarHidden` + `HideWindowButtons: true`，所以只有一个 ✕，且用自绘标题栏拖动；`StateKey: "connection-dialog"` 记住位置（能记到屏幕外）。
- **新建会话窗口只给能用的页**（`internal/ui/dialogs.go` 的 `pages`）：左树只有「会话」「终端」「SSH」三项，`dialogPage` 按 `NewSection` 分派（`session` → 协议页，`terminal` → `terminalFields`，`ssh` → `algorithmFields`）；终端页只有 TERM 一个字段（`ptyTerm` 把它交给 `RequestPty`，空则 `xterm-256color`），`System`/`Charset` 还在 `hosts.json` 里但**不再显示**——没有任何代码读它们；终端页只对 SSH 显示（`hasTerminal`），SSH 算法页只对 SSH 显示，切到 shell/telnet/串口时 `ChooseTab` 把人送回会话页。五个协议页本身：`shellPage`（程序/参数/目录）、`sshPage`（名称/主机/端口/颜色/分组/标签/描述/SFTP/隧道/凭据，telnet 复用但只留名称/主机/端口/颜色/分组/标签/描述 + 明文提示）、`serialPage`、`tcpPage`。
- **SSH 算法按主机给**：`Host.Kex`/`Mac`/`Cipher`/`HostKey` 是逗号分隔的算法名（`hosts.json` 的 `kex`/`mac`/`cipher`/`hostKey`），`internal/app/ssh.go` 的 `algorithmList` 切开、`dialClient` 里填进 `ssh.ClientConfig` 的 `Config.KeyExchanges`/`Ciphers`/`MACs` 与 `HostKeyAlgorithms`；**提交时用 `checkAlgorithms` 对 `ssh.SupportedAlgorithms()` 校验**，因为库对不认识的算法是静默丢弃、握手只报「没有共同算法」。校验失败走 `failForm`，它会把对话框切到字段所在的页（`sectionOf`），否则错误写在没人看的页上（踩过）。`hosts.add`/`form.fill`/`settings` 工具与 `hostView` 都认 `kex`/`mac`/`cipher`/`host_key`。
- **指针与滚轮**（`settings.json` 的 `copyOnSelect`/`rightClick`/`scrollback`，设置→常规→终端的四行与三行）：`copyOnSelect` 让选中即复制（`Options.CopyOnSelect = CopyOnSelectClipboard`）；`rightClick` 是 `menu`（缺省）、`paste`、`copy`、`copyOrPaste`，由 `internal/app/termclick.go` 的 `rightClickOf` 翻成 `terminal.RightClick*`；`scrollback` 是保留多少 MB 输出（0 用库自己的 10 MB，`opts.Scrollback = mb << 20`）。三者都在 `buildTerm` 里落到新终端，**已经开着的不会换**（`applyLook` 只换字体与配色）。工具 `settings.get/set` 的 `copy_on_select`/`right_click`/`scrollback`（右键名与 0–100 MB 都校验）。
- **会话日志**：`Settings.Log`/`LogDir`（`settings.json` 的 `log`/`logDir`，目录空则 `%AppData%\sshterm\logs`）开着时，`buildTerm` 把 `opts.Conn` 再包一层 `internal/app/log.go` 的 `logConn`（在 relay 外面，广播写出去的不再记进来），`Read` 把读到的东西原样追加进文件，`Close` 关文件；文件名是 `logFileName(session.Key())`——非字母数字换成 `-`、后面接 `yyyymmdd-hhmmss.log`，同一主机的第二个会话不会覆盖第一个。**本地 shell 不记**：它的程序没有可读的管道（`Options.Command`），只有 `Conn` 才有字节可看。设置页的「日志」卡与 `settings.get/set` 的 `log`/`log_dir` 是入口。

## 控制接口（自检主力）

`-mcp 127.0.0.1:7337` 起 HTTP：`GET /health`、`GET /tools`、`POST /call`、`POST /mcp`（JSON-RPC 2.0，protocolVersion `2025-06-18`）；`-mcp-stdio` 是行分隔 JSON-RPC。

- 工具表：`internal/app/api.go:35` 的 `var tools []tool`；每个 tool 有 `name/desc/schema/offThread/fn`（api.go:24-32 的 `type tool`）。
- `offThread: true` 的（如 `ui.capture`）在窗口线程外跑，因为它要等窗口线程。
- 其余经 `a.onUI`（api.go:82）在 UI 线程执行并**等界面追上**才返回，所以 `ui.state` 一定看得见上一次调用的效果；5 秒不答报 `the window did not answer in five seconds`。
- 57 个工具：`ui.state` `ui.capture`(window: main|dialog) `hosts.list/add/delete/move/import` `sessions.list/open/close/focus/input/read/clear/broadcast/colour/find` `layout.split/unsplit`(可带 `pane`) `workspace.save/restore` `panel.show/query/sort/dock` `files.open/search/download/cancel/upload` `forwards.list/add/delete` `snippets.list/add/run/delete` `triggers.list/add/delete` `history.list/send/clear` `vault.status/set/unlock/lock` `menu.open` `settings.get/set/open/close` `session.settings` `dialog.open/close` `form.fill/form.submit`。`panel.show` 的 `view` 认 `hosts|sessions|files|snippets|triggers|history`；`dialog.open` **必须带 `name`**（`"connection"`，schema 里 `obj(..., "name")`），可带 `tab`（`shell|ssh|telnet|serial|tcp`），`form.fill` 认 `serial/baud/data_bits/parity/stop_bits`；`files.*`、`sessions.broadcast`、`ui.capture` 都是 `offThread: true`（要 `a.Do` 把请求交给窗口线程再等，或要 `sessionOnUI` 才不会在窗口线程外读 Set）。
- `ui.state` 顶层还有 `layout`、`files`、`transfers`（队列，最老在前，最多 20 条）、`transfer`（最后一条，旧脚本仍能用）、`broadcast`、`snippets`、`triggers`、`history`、`dialog_tab`。
- `ui.state` 的 `panes[]` 带 `id`（`p1`…），顶层 `layout` 是整棵树；`layout.split` 的 `pane` 认 id 或下标，缺省是聚焦窗格；多于两个窗格时 `split` 答 `custom`。
- `sessions.list` 的 `id` 是 tab 的 key，`profile` 是面板入口；`sessions.open` 带 `"new": true` 再开一个；`close/focus/input/read/clear` 认 key，也认入口（落到它的第一个 tab）。
- 无鉴权，只听 loopback；flag 一开，本机任何程序都能驱动窗口。

改 UI 后的标准验证流程（无桌面也能跑）：

1. 把 `$env:APPDATA` 指到临时目录，别动真实的 hosts/settings。
2. 后台起 `go run ./cmd/sshterm -mcp 127.0.0.1:7337`。
3. `Invoke-RestMethod http://127.0.0.1:7337/call -Method Post -ContentType application/json -Body '{"name":"ui.state","arguments":{}}'`
4. `{"name":"ui.capture","arguments":{"path":"x.png","window":"main"}}` 看像素，`ui.state` 看结构。
5. 收工 kill 掉。

也可以只跑 `-capture`：内部 sleep 1500ms 再 `CapturePage()`（`internal/app/run.go:112` 的 `captureTo`），截早了是空背景。

## mygo 踩过的坑（都是真踩的；行号按 v0.8.3，v0.7.4 上位置不同）

1. **Element 是 pass 作用域句柄**。跨帧保存会 panic：`ui: element from pass %d used in pass %d; keep a ui.Handle instead`（`mygo/ui/frame.go:106`）。要跨 pass，用 `ui.Handle`：`State.SearchField` 原先存 `myui.Element`，查找框一聚焦、下一帧 `view()` 末尾问 `FocusWithin()` 就整窗崩溃（`internal/ui/view.go`），改成 `myui.Handle` + `box.Bind(&st.SearchField)` + `FocusWithin(c)`；`internal/ui/find_test.go` 连续画三帧盯着这件事。
2. `Element.Focused()`（`mygo/ui/api_gen.go:5185`）**含 windowFocus**，窗口没焦点时永远 false；`Element.FocusWithin()`（`mygo/ui/api_gen.go:5162`）沿父链、不含 windowFocus。字段焦点在 `afterInput` 里设置，**同一 pass 内查会滞后一帧**，所以只在 `view()` 末尾查（view.go:44）。
3. **拖动窗口只认命中的 target 自己**带 `flagDragWindow`，不往父级找：`mygo/ui/input.go:481` 判 `target.flags&flagDragWindow != 0 && target.flags&(interactive&^flagDragWindow) == 0`。想让整条标题栏能拖，就让栏自己可拖，并别让子元素先吃掉按下事件。
4. `Scroll` **必须有界高度**（`Grow(1).FillHeight()`，见 `internal/ui/dialogs.go:163`），否则内容会把卡片撑出窗口——修过一次的回归点。
5. 模态卡片**不能用 `c.Size()` 量自己**（那是 modal 自身尺寸），用 `State.WindowW/H`（view.go:19 存）。
6. `Window.Update(fn)` 在窗口线程执行并重绘；goroutine 里改状态必须走 `App.Do`（app.go:85）或 `App.Invalidate`（app.go:119），直接改只会等下一次意外重绘。
7. `App.Do` 顺手 invalidate 了 `a.dialog`（app.go:85-96），对话框里的点击不需要额外刷新。
8. `ui.Icon(c, s *myui.SVG)` 只吃 `.svg`；图标在 `internal/ui/icons.go`。`myui.RGBA(r, g, b uint8, alpha float32)`。
9. 第一次 `NewWindow` 在返回**之前**就构了第一帧——`SyncTitle` 里 `a.Win == nil` 的分支就是为这个（app.go:106-109）。
10. **`ContextMenu` 才是右键菜单，`Menu` 是"菜单按钮"**：`Element.Menu(fn)`（`mygo/ui/api_gen.go:6239`，`flagMenuButton` 在 `ui/menu.go:77`）把元素变成菜单按钮，**左键按下**就在元素下面弹出菜单；右键对它毫无作用（`buildMenu` 里 `mr.asked == e.id && mr.button == button`，右键的 `mr.button` 是 false）。要右键弹菜单必须用 `Element.ContextMenu(fn)`（`mygo/ui/api_gen.go:4395`，`flagContextMenu`）。面板行、标签页行、文件/片段/触发器/历史行全踩过这一条：写成 `Menu` 时右键没反应、左键反而弹菜单。面板右上角的 `+`/`排序`/`…` 是菜单按钮，那里该用 `Menu`。
11. **`Clicked` 和 `DoubleClicked` 不在同一帧**。双击计数在按下时加（`target.doubleClicks++`，`ui/input.go:504`），`Clicked` 在松开时加，所以双击的第二下按下先触发 `DoubleClicked`（开新 tab），随后松开又触发一次 `Clicked`。面板的单击只选中、不做事，所以不再需要 noteDouble/tookDouble 去“吃掉”松开；但别把打开动作写回 `Clicked`，否则双击会多开一个 tab。

12. **升级到 v0.8.3 是零改动**：只改 `go.mod` 的 `require github.com/egoist/mygo v0.8.3`，`go mod tidy` 后 102 个测试与 `go vet` 全绿，源码一处没动；坑位行号见上（`ContextMenu`/`Menu` 搬去了 `ui/api_gen.go`）。顺带评估过 onevra（`D:\Sou\mygo参考\onevra`）：**不整体引入**——它 100 627 行、要求 mygo v0.8.3，只取 `components/command` 也会拉进 `components`（62 文件 11 175 行）+ `icons/lucide`（17 053 行）+ `internal/l10n`；它的 `Group`/虚拟列表/跳过 disabled 已在 `palette.go` 里自写。

## 代码地图

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 28 | flag 解析，调 `app.Run` |
| `internal/app/run.go` | 168 | 组装 State/App，开主窗口，`-capture` 截图 |
| `internal/app/app.go` | 187 | App：UI 线程调度、标题同步、模态对话框窗口、各功能的锁 |
| `internal/app/actions.go` | 701 | `ui.Actions` 的实现（打开/关闭/分割/重连/挑路径…）；`Submit` 拆成 `hostFromForm`/`keepSecret`/`saveHost` |
| `internal/app/api.go` | 380 | 控制工具的注册表与调度：`var tools = joinTools(…)`、`findTool`/`call`/`onUI`、`uiState`/`hostView`、`obj`/`argStr` 等辅助 |
| `internal/app/api_*.go` | 55/163/252/177/223/113/85/66/40/48/461 | 66 个工具按域分文件：ui / hosts / sessions / layout（含 workspace 与 panel）/ files / tunnel / snippets / triggers / history / vault / windowtools（settings、menu、dialog、form） |
| `internal/app/mcp.go` | 235 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/ssh.go` | 529 | `~/.ssh/config`（`sshAliases`/`sshImport` 供导入用）、拨号、host key、ProxyJump |
| `internal/app/conn.go` | 440 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab），telnet/serial/tcp/shell 四个分支，`shellCommandOf`/`splitArgs` |
| `internal/app/telnet.go` | 142 | 纯 telnet：`telnetConn` 拒绝选项、转义 0xFF、`connectTelnet` |
| `internal/app/tcp.go` | 31 | 裸 TCP：`connectTCP`（`net.DialTimeout`，20s），连不上就 `errorConn(err)` |
| `internal/app/serial.go` | 40 | 串口：`dialSerial`（`go.bug.st/serial`，8N1）、`connectSerial` |
| `internal/app/redial.go` | 120 | 断线重连：`redial`/`revive`/`dropped`，三次退避 2s/5s/10s |
| `internal/app/relay.go` | 77 | 广播与触发器与历史的接缝：`relayConn` 的 `Read`/`Write`、`relay` |
| `internal/app/bell.go` | 23 | 响铃：`bellEnabled`（`Settings.Bell != "none"`）与 `ringBell`（`user32!MessageBeep`，无 cgo） |
| `internal/app/log.go` | 94 | 会话日志：`logConn`（在 relay 外面读什么写什么）、`logFileName`、`logFolder`、`sessionLog` |
| `internal/app/triggers.go` | 210 | 输出模式 → 自动输入：切行、去色、800ms 冷却、`trigMu`/`lineMu` |
| `internal/app/vault.go` | 172 | 主密码：`secretOf`/`sealSecret`/`SetVault`（读旧密码再换新）/`UnlockVault` |
| `internal/app/history.go` | 177 | 每会话的输入行：`recordInput`、`HistoryView`、`SendLine`、`historyState` |
| `internal/app/snippets.go` | 100 | 片段：增删、`RunSnippet`、`hostForwards` |
| `internal/app/forward.go` | 217 | 端口转发：`forwarder` 的 listener、`serve` 分流 `direct`（到固定地址）与 `socks`（每连接读 SOCKS5 请求：`socksTarget`/`socksAddr`，无认证、只 CONNECT）、`carry` 双向拷贝、`pruneForwards` |
| `internal/app/files.go` | 337 | 文件视图的数据：列目录、SFTP 客户端缓存、目录内搜索 |
| `internal/app/editor.go` | 88 | 编辑器的读写两半：`readFile`/`writeFile`（本地与 SFTP）、`OpenEditor`/`SaveEditor`/`CloseEditor` |
| `internal/app/transfer.go` | 277 | 上传下载：原生对话框、`copyFile`、队列（`addTransfer` 留 20 条、在飞的永不丢）、`stopOn` 让取消停在下一次读 |
| `internal/app/panes.go` | 314 | 本地 shell / 面板数据的桥；`CloseOthers`/`CloseRight`/`MoveTab`/`OpenRename`/`SaveRename` |
| `internal/app/startup.go` | 188 | 启动方式、上次的 tab、工作区的存与恢复 |
| `internal/app/store.go` | 46 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 232 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 726 | State/Actions/Form/Ask、面板的过滤排序（筛选也匹配 `Host.Tags`）、`GroupPath`/`groupTree` |
| `internal/ui/view.go` | 571 | 一帧的全部布局（`nodeView` 递归画折分树）；`tabStrip(c, i, extra...)`/`tab` 画方角分段标签（设置的卡是 `extra`），`tab` 与 `tabMenu` 分开；`findBar`/`closeFind` 是终端的查找条 |
| `internal/ui/palette.go` | 174 | 命令面板：`commands()` 一张带 `group` 的表、`paletteHits()` 按小写子串过滤、`palette()` 用 `Modal` 画 8 行 `listRow`（跟随选中项滚动、每组一条组名），`openPalette`/`runPalette` |
| `internal/app/search.go` | 180 | 内容搜索的走目录与 `filterTypes` |
| `internal/ui/searchPanel.go` | 77 | 搜索卡与结果行 |
| `internal/store/search.go` | 8 | `SearchHit` |
| `internal/ui/session.go` | 147 | 会话设置卡：`sessionTab` 是标签条里的那张、`sessionPage` 是终端路径/参数/工作目录/标签与 `SessionForm` 的副本 |
| `internal/ui/themes.go` | 408 | 窗口主题：`families()` 九个家族各两套 `ink`、`palettes()`（`sync.Once`）、`recolor`、`windowTheme`、`themeMenu`、`settingsPalette`、`PaletteNames`/`PaletteLabel`；终端版 `TerminalThemeFor(key, dark)`/`TerminalTheme(key)`、`ansi` 十六色表、`systemDark`/`SystemDark`、`terminalMenu`、`settingsTermPalette` |
| `internal/ui/editor.go` | 41 |
| `internal/ui/rename.go` | 34 | 重命名标签页的小对话框（`renameDialog`） | 文件编辑器卡：路径条、未保存、保存/关闭、`TextArea` |
| `internal/ui/panels.go` | 124 | 每条边的面板：`Panels`、`putPanel/dropPanel/togglePanel`、`Shown`、`Edges` |
| `internal/ui/rows.go` | 24 | `listRow`：文件/片段/触发器/历史/设置分区共用的可选行（选中、悬停、指针） |
| `internal/ui/files.go` | 211 | 文件视图：路径条、搜索框、条目行、上传按钮 |
| `internal/ui/transfer.go` | 86 | 传输队列：最近四行进度、在飞的每行一个 ✕、多出来的报「还有 N 个」 |
| `internal/ui/history.go` `snippets.go` `triggers.go` | 66/63/46 | 面板的三个列表视图 |
| `internal/ui/dialogs.go` | 820 | 连接/管理/关于/密码/主机密钥对话框、五个协议页（`sshPage`/`shellPage`/`serialPage`/`tcpPage`）、标签 chips |
| `internal/ui/settings.go` | 340 | 设置页：左栏分区、六张卡（启动/语言/主题/重连/终端/日志）与取消/应用/确定 |
| `internal/ui/panel.go` `rail.go` `menu.go` `chrome.go` | 412/313/439/98 | 右面板（`groupRows` 递归画会话树）、左右轨（`viewButton`/`railSlot`/`railEmpty`）、菜单栏（视图菜单三条：`Panel`/`Theme`/`Terminal theme`）、标题栏 |
| `internal/session/session.go` | 864 | Pane/Tab/Set 模型（窗格 ≤ 4、树排布、快照）与 Terminal 接口 |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` | 256/155/55/66 | hosts.json（含 shell host 与 tags）、settings.json（含 `palette`/`font`/`termTheme` 与界面配置 `ui`）、workspace.json、DPAPI |
| `internal/store/dark_windows.go` | 61 | `SystemDarkMode()`：读系统明暗（advapi32，缓存 2 秒），「跟随系统」的主题靠它 |
| `internal/store/file.go` | 50 | `dataPath`/`readJSON`/`writeJSON`：路径、缺文件不算错、缩进与 0600 |
| `internal/store/snippets.go` `triggers.go` `history.go` | 37/44/37 | snippets.json、triggers.json、history.json |
| `internal/store/vault.go` | 95 | scrypt + AES-GCM：`SealVault`/`OpenVault`/`IsVaultSecret` |
| `internal/i18n/i18n.go` + `lang_*.go` | 300/16/19 | 英文字面量 → 中文 map，系统语言探测 |

## 测试现状

`go test ./...` 绿，172 个测试。二十三个测试文件：

- `internal/ui/find_test.go`（1 个）：`TestTheFindFieldOutlivesThePass`——连续画三帧并每帧问 `SearchField.FocusWithin(c)`，守的是「`State` 里存 `Element` 会 panic、必须用 `Handle`」。
- **文件搜索窗**：文件视图标题右边的放大镜（或工具 `files.find`）打开一张卡（`internal/ui/searchPanel.go` 的 `searchPanelView`）：两行——查询、要走的目录、类型、✕；「区分大小写 / 包含隐藏 / 搜索」。`Act.RunSearch()`（`internal/app/search.go`）在窗口线程外走目录，把 `[]store.SearchHit{Path,Line,Text}` 交回来；`searchContents` 复用名字搜索的预算（4 层、3000 个文件）并只读 4 MB 以内的文件，`filterTypes` 认 `*`、`*.go`、`*.log`、`*/*.log`、`go`。上限 200 行；点一行用编辑器卡打开那个文件。工具：`files.grep {path,query,case,hidden,types}` 直接答结果，`files.find {open,text,path,types,run}` 摆好这张卡。
- **标签可以钉住**：标签页右键「固定标签页 / 取消固定」→ `Act.TogglePin(pi, ti)`（`internal/app/panes.go`）：钉住的排到窗格最前（同类之间保序，前台仍是原来那页），它不会因为别的标签被钉而移动；`CloseOthers`/`CloseRight` 跳过钉住的，`+`/▾ 与拖动的顺序都跟着模型走；钉住的那页标题左边多一个 6×6 accent 小方块。工具 `sessions.pin {id, on}`；钉在内存里，不落盘。
- **标签可以自己起名**：标签页右键「重命名…」→ `Act.OpenRename(key)` → `internal/ui/rename.go` 的 `renameDialog`（360 宽的 Modal，`TextInput` 带 AutoFocus，Enter 保存）→ `Act.SaveRename` 调 `Session.SetName`。优先级是 **用户起的名字 → 程序的 OSC 标题（`usefulTitle` 先把「程序自己的路径」丢掉——pwsh 与 cmd 会拿 `C:\\…\\pwsh.exe` 当标题——再 `shortTitle` 截 40 字）→ 主机名**，`TabLabel()` 与 `chrome.go` 的 `TitleText()` 同一条链（清空即回到程序与主机）；工具 `sessions.rename {id, name}`。名字只在内存里，不落盘。
- **标签名与窗口名都跟着程序走**：程序用 OSC 0/2 起的标题（vim、tmux、ssh、报目录的 shell）经 `opts.OnTitle` 进 `Session.SetTitle`，`TabLabel()` 优先用它（`shortTitle` 截到 40 字，否则一条长标题会把标签条撑开），`Label()` 与 `internal/ui/chrome.go` 的 `TitleText()` 也用它——标签说一套、标题栏说另一套是最像卡死的状态。
- `internal/ui/editor_test.go`（1 个）：编辑器卡写出路径、刚读进来时不说「未保存」、改过才说。
- `internal/app/editor_test.go`（2 个）：`OpenEditor`/`SaveEditor`/`CloseEditor` 对本地临时文件往返；读不到的文件也开卡并带错误。
- `internal/ui/railmenu_test.go`（3 个）：轨道按钮的右键菜单有「移动至 / 隐藏 \"名称\" / 显示工具名称」；「隐藏」关掉按钮并收面板；「显示工具名称」翻转 `RailLabels` 并让 `Act.RememberUI` 被调用。
- `internal/app/termclick_test.go`（1 个）：`rightClickOf` 的四个名字与未知名字。
- `internal/app/search_test.go`（2 个）：`filterTypes` 的写法表；在临时目录里走一遍内容搜索（类型过滤、隐藏文件开关、行号与内容）。
- `internal/ui/search_test.go`（2 个）：搜索卡画出它的框、按钮触发 `Act.RunSearch`；结果行点一下让 `Act.OpenEditor` 收到那个路径。
- `internal/ui/tab_pin_test.go`（1 个）：标签页右键菜单里有「固定标签页」，点了会到 `Act.TogglePin`。
- `internal/ui/rename_test.go`（1 个）：重命名框点名要改的标签，点「Save」交给 `Act.SaveRename`。
- `internal/app/panes_test.go`（4 个）：`CloseOthers` 留下被点的那一页并在前台、`CloseRight` 只留左边的、`MoveTab` 换位后前台仍是原来那一页、`OpenRename`/`SaveRename` 只改那一页（空名回到原名）（都用 shell 会话，不需要真连接）。
- `internal/app/ssh_test.go`（15 个）：`~/.ssh/config` 解析（含导入：`sshAliases` 跳过通配符、`sshImport` 只补缺的）。seam 是包变量 `sshFile`（ssh.go:176），测试替身回答它，不需要真文件。
- `internal/app/transfer_test.go`（3 个）：传输队列的账本——满了删最老一条已结束的、在飞的永不删（20 条在飞再加一条得 21）、`stopOn` 在 `stop()` 之后的下一次读返回 `context.Canceled`（`io.Copy` 同样停下）。
- `internal/app/forward_test.go`（4 个）：SOCKS5 代理——`socksTarget` 从 `net.Pipe` 的请求里读出 IPv4/域名/IPv6 三种地址的 `host:port`、BIND（命令 2）回 `{5,7}` 并列拒、SOCKS4 的 hello 被拒，以及 `TestSocksForwardGoesWhereTheClientAsks`：真 listener + 假 `pipeDial`（记录被要求的地址、给出管道一端）连上后握手、双向 `ping`/`pong` 都通。
- `internal/app/bell_test.go`（1 个）：`TestTheBellCanBeTurnedOff`——`App{State: &ui.State{}}` 的 `bellEnabled` 只看 `Settings.Bell != "none"`（**`App` 内嵌 `*ui.State`，直接 `&App{}` 会空指针**）。
- `internal/app/log_test.go`（2 个）：`TestLogFileName`（`me@box:22` → `me-box-22-…log`，非法字符换 `-`，全是符号时退回 `session`）、`TestLogConnKeepsWhatItReads`（`logConn.Read` 把读到的写进文件，关掉后文件内容是全部读到的字节）。
- `internal/session/session_test.go`（23 个）：Pane/Set 模型——加/切/关/拆/合、焦点、同一入口的多个 tab、`AddTo`/`SplitOf`/`ClosePane`、快照与恢复、shell host 自成一格。
- `internal/store/store_test.go`（20 个）：路径、hosts 读写、settings、启动模式、密码、workspace 往返与自修、转发字段往返、shell host 往返、串口帧格式往返（`TestSerialFramingSurvivesTheFile`：7E2 往返、缺省读出 8/None/1、乱值回落）、终端外观往返（`TestTerminalLookSurvivesTheFile`：字体/字号/行高/配色往返，空文件补成 13 与 1）、保管库往返（同密码两次封装必须不同字节）与错密码拒绝。
- `internal/layout/layout_test.go`（10 个）：折分树——阅读序、分割失败分支、关闭塌缩、比率夹紧、归一化、JSON 往返、克隆。
- `internal/ui/ui_test.go`（11 个）：面板的过滤/排序/分组（纯函数），含按标签筛选、`GroupPath`、嵌套的 `groupTree`、`GroupChoices`、`UngroupHosts`。
- `internal/ui/menu_test.go`（6 个）：`myui.NewTester` 画菜单条 + 弹出菜单，覆盖「视图 → 面板」子菜单（六个视图复选框、重置活动布局）与普通条目——**写 UI 单测的模板**（`idle` 嵌 `ui.Actions` 接口只实现用到的方法，`State` 必须带 `Tabs: session.New()` 与 `MenuOpen/MenuSub: -1`；`idle.Do(fn)` 直接 `fn()`，否则走 `st.Act.Do` 的按钮会空指针）。`TestTheSessionMenuHoldsThePreferences` 直接看 `menuItems(0)`（`Preferences ▸ Settings` + `Quit`，跑一下设置项看 `act.settings`）；`TestPanelMenuTurnsTheRailOnAndOff` 验非视图的三个复选框（取消勾选后 `RailOff[railNewConnection]` 真、勾回来又假，关设置不动面板）。
- `internal/app/startup_test.go`（2 个）：`TestTheLocalTerminalsAreSeededOnce`（空 hosts 落出三个壳主机：`Local shell` 无程序、`cmd.exe`、`powershell.exe`，都在 `Shell` 组，协议 `shell`；再跑一次不再写——所以删掉的终端不会自己回来）与 `TestAHostsFileWithAShellIsLeftAlone`（已经有壳主机就一个字都不动）。
- `internal/ui/lists_test.go`（5 个）：面板其余四个视图的行菜单——`TestASnippetRowRunsOrDeletes`（片段行 `Run`/`-`/`Delete`）、`TestATriggerRowCanOnlyGo`（触发器行只有 `Delete`）、`TestAHistoryRowRunsAgain`（历史行 `Run`）、`TestAFileRowOpenDownloadsOrUploads`（文件行 `Open`/`Download…`/`Upload…`，本地文件时前两条灰着）；`TestNoListRowFallsBackToThePanelsMenu` 对四个视图各右键一行，断言菜单里**没有**面板自己的 `New session (N)`。
- `internal/ui/panel_test.go`（11 个）：`TestEveryRowBringsTheSameMenu` 是这一条规矩的守卫——同一份 `want`（`Open`/`New tab`/`Edit…`/`Move to`/`-`/`Delete`，mygo 的 `Menu()` 把子菜单写成名字加一条 `-`）对 `Local shell`、`cmd` 两台壳主机、组里的 host、会话视图的标签页四行各断言一次（壳主机与服务器走同一套 `hostRow`，`RightClick(name)` 后 `tt.Menu()`）；`TestANewTabOnAHostRowDialsItAgain` 在 host 行选 `New tab` 让 `ConnectNew` 被调（`idle` 的 `connected` 记下 id）；`TestTheShellsGroupBringsTheGroupsMenu` 右键 `Shell` 组得 `New connection here`/`-`/`Ungroup`（它以前是窗口自己画的一组、没有菜单，右键落到面板的 `New session` 上）；`TestHostRowsAreNotDoubled` 用 `Tester.Texts()` 数每个字符串出现次数（夹具里的 host 名别跟组名撞）；`TestRailOpensThePanelBesideIt` 在 46 宽的 `Tester` 里 `ClickAt(23, 8+26+4+13)` 点第二个轨道按钮，断言 `PanelDock` 被锚到 `"left"`、`left-bottom` 不被搬走；`TestRailDropsAViewThatIsOff` 把 `RailOff[ViewSessions]` 置真，点第二个槽位落到的却是 Files；`TestRailDropsAPlainButtonThatIsOff` 把 `RailOff[railNewConnection]` 置真，第四个槽位（`8+3*(26+4)+13`）归了本地 shell（替身 `type opening struct { idle; opened string }` 记下 `OpenLocal/OpenForm/OpenSettings` 哪一个跑了）；`TestRailGoesWhenEveryButtonIsOff` 把 `RailOff` 全置真，`rail(c)` 一个标签都不画。
- `internal/ui/transfer_test.go`（2 个）：`Tester` 里画 `transferBar`——在飞的那行有且只有一个 ✕、点了调 `Act.CancelTransfer(id)`（测试替身 `type cancelling struct { idle; stopped []int }`）；六条里只画最新四条 + `T("%d more")`。`Tester.Find` 返回 `(Rect, bool)`（`Rect` 是 `struct{ X, Y, W, H float32 }`，`element.go:530`），点它用 `tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)`——`Rect` 没有 `Click`/`CenterX` 方法。
- `internal/ui/settings_ui_test.go`（2 个）：`TestSettingsPagePicksASection` 在 860×560 的 `Tester` 里画 `settingsPage`，点 `Security` 那一行使 `SettingsSection` 从 0 变 2；`idle` 因此多实现一个 `VaultLocked() bool`（安全页会问它，否则空指针）。
- `internal/ui/dialogs_ui_test.go`（5 个）：`TestSSHPageShowsAProxyAsAProxy` 把 `st.Form.Forwards` 设成一条隧道加一条 SOCKS 代理，画 `sshPage`，断言有 `SOCKS5` 且 `→` 只出现一次（代理行没有目标地址可写）；`TestTheDialogTreeListsOnlyPagesThatWork` 断言树里只有「会话/终端」、没有 Bell/Keyboard/Proxy，且 shell 会话不列终端页；`TestTheTerminalPageIsTheServersTerm` 断言终端页写着 TERM 的说明、不出现 Charset/System；`TestTelnetTakesItsOwnPort` 断言 `ChooseTab` 把 22 换成 23、用户写过的端口不动。`Tester.Texts()` 看不到 `TextInput` 的内容，只能数旁边的文本。
- `internal/ui/palette_test.go`（7 个）：`Tester` 画 `palette(c)`——输入 `sett` 只剩设置一条、带 `PaletteQuery: "local"` 的 `runPalette()` 调 `Act.OpenLocal` 并关面板、点画出来的「Split right」行调 `Act.Split`、查无此命令时画 `T("No command by that name.")`、Escape 把 `PaletteOpen` 关掉（Modal 写自己的副本，`palette` 末尾要把它搬回去）、`PaletteQuery: "close"` 时组名 `T("Window")` 出现而 `T("View")` 不出现、`PaletteAt: 12` 时窗口滚到第 12 条（首条「新建连接…」已不在画出来的行里）。
- `internal/ui/session_test.go`（2 个）：`会话设置` 对话框——四个字段（终端路径/终端参数/工作目录/标签）与 `确定` 交给 `Act.SaveSession`；`addSessionTag` 去空白与大小写重复。
- `internal/ui/themes_test.go`（6 个）：`TestEveryFamilyHasBothLooks`（每个家族两套、key 不重、`theme.Dark` 与 `-dark` 后缀一致）、`TestTheWindowThemeFollowsTheKey`（`nord-dark`/`nord-light` 各取对的那套；空名与未知名都返回 nil，让 mygo 自己的主题跟着系统走）、`TestTheThemeMenuTicksTheOneInUse`（`gruvbox-dark` 时恰好一行勾着、是 radio、跑一下把 `Act.Palette` 收到 `gruvbox-dark`，`Default` 行收到空串）、`TestTheTerminalHasAPaletteOfItsOwn`（终端与窗口各勾各的，`nord-dark` 与 `github-dark` 互不影响，首项把 `Act.TerminalPalette` 收到空串）。
- `internal/ui/tab_test.go`（2 个）：`TestOnlyTheTabInFrontCarriesTheCloseButton`（两个 shell tab 的 `Tester` 里 `T("Close")` 恰好一次，`one`/`two`/`T("All tabs")` 都在）、`TestTheTabListGoesToTheTabPicked`（点 `▾` 后 `tt.Menu()` 的标签里有 `one`、`two`；`Tester.Menu()` 返回 `[]string`）。
- `internal/ui/palette_key_test.go`（1 个）：`TestCtrlShiftPOpensThePalette` 用 900×600 的 `Tester` 画整个 `st.view(c)`，`tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)` 之后 `PaletteOpen` 为真——全局快捷键登记在 `view()` 末尾。

**UI 布局没有单测**，只能靠 `-mcp` + `ui.capture` 截图 + `ui.state` 结构。改动布局必须截图核一遍；**但可点的控件（菜单、子菜单、行）能测**，`myui.NewTester(...).Click/Move/HasText/Find` 不需要桌面。设置页也有一个：`internal/ui/settings_ui_test.go` 的 `TestSettingsPagePicksASection`（`idle` 需要 `VaultLocked()`，安全页会问它）在 860×560 的 `Tester` 里点 `Security` 那一行，验 `SettingsSection` 跟着变。

## 文档

- `docs/roadmap.md`：五条主线的阶段计划、每项的验收标准、不做的东西。改完一项顺手勾掉。
- `docs/todo.md`：现在的痛点（含 Tab 补全那条的排查记录与已知事实）、已知问题的**原因**、技术债、基线数字。踩到新坑加一行，别只写在提交信息里。
- `docs/handover.md`：2026-11-08 这一轮的交接与踩坑（五种协议、窗格、面板六视图、文件/传输、隧道、保管库、菜单子菜单），**动手前先读它的第 3 节**：很多"点了没反应"“多出个 tab”都是已记录的坑；第 4 节是四层验证法（单测 / `myui.Tester` / `-mcp`+截图 / 真窗口 DPI 自动化）。

## 约定

- 界面文案英文写在代码里，中文进 `internal/i18n/i18n.go` 的 `zh` map；**查不到就保持英文**（故意的，漏翻能看见）。新增文案必须同时进 map。
- 注释解释 why，不复述代码；每个包的头注释写职责边界。
- 换行 LF：`.gitattributes` 是 `* text=auto eol=lf`。
- 提交信息风格：`sshterm: <小写描述短语>`，空行后分段讲行为变化与修掉的 bug（`git log` 前几条就是模板）。
- 落盘：`%AppData%\sshterm\hosts.json`（config.go:213）、`settings.json`（settings.go:63）、`workspace.json`（workspace.go）、`snippets.json`、`triggers.json`、`history.json`、`window-state.json`（mygo 的窗口位置/大小）；路径与 JSON 读写全走 `internal/store/file.go` 的 `dataPath`/`readJSON`/`writeJSON`（缺文件不算错，写时 0700/0600 + 缩进）；密码走 DPAPI（secret_windows.go），文件 0600。
- **保管库**（`internal/app/vault.go` + `internal/store/vault.go`）：`settings.Vault` 开着时密码用 scrypt(1<<15,8,1) + AES-GCM 封装成 `vault1:<base64 salt|nonce|ct>`，主密码只在内存（`App.vault`，`vaultMu` 保护）且从不落盘；读密码一律走 `a.secretOf(h)`（锁定时返回空 → 连接会问密码），写密码走 `a.sealSecret`/`KeepPassword`。**换主密码必须先把所有密码用旧密码读进内存再换**（`SetVault` 里的 `plain []string`），否则新密码解不开旧封装、静默保留旧 seal。

## 第三种协议：串口

`Host.Protocol == "serial"` 的会话没有地址：`Host.Serial` 是设备（`COM3`、`/dev/ttyUSB0`），`Host.Baud` 是速率（缺省 115200，见 `store.Host.BaudRate()`），`Host.SerialBits`/`SerialParity`/`SerialStop` 是帧格式（字符串，读的时候走 `SerialDataBits()`/`SerialParityName()`/`SerialStopName()`，缺省 8/None/1），`Host.Host`/`Port`/`User` 都空。**`go.bug.st/serial` 的 `Mode` 没有流控字段**（v1.8.0），所以只做数据位 5–8、校验 None/Even/Odd/Mark/Space、停止位 1/1.5/2。因此：

- `store.Host.ID()` 对串口返回 `"serial:" + Serial`，`Label()` 返回 `Serial`；
- **`session.Session.IsLocal()` 必须是 `Host.Host == "" && Host.Protocol != "serial" && Host.Protocol != "shell"`** —— 否则串口/shell tab 的 key、标题、面板行都会退化成"本地终端"（两个都踩过）；
- `internal/ui/chrome.go` 的 `TitleText` 同样要看 `Protocol`；
- 串口不重连（`redial.go` 的 `dropped`）、没有文件（`files.go` 的 `OpenPath` 报 "This session has no files."）、没有隧道（`startForwards` 断言 `*sshConn` 自然失败）；
- 表单的 Serial 页在 `internal/ui/dialogs.go` 的 `serialPage`：名称/设备/速率（`myui.Select`，115200 起）/数据位/校验/停止位（后三个也是 `myui.Select`；选项是英文原串，因为 `myui.Select` 直接显示 list，翻译表里加了也是死键）/标签/分组/描述，`Form.Serial`/`Form.Baud`/`Form.DataBits`/`Form.Parity`/`Form.StopBits` 都是字符串，`Submit` 里 `strconv.Atoi` 速率、`unless(v, def)` 把缺省值存成空串；`openForm` 默认 `Baud: "115200"`、`DataBits: "8"`、`Parity: "None"`、`StopBits: "1"`。
- `internal/app/serial.go` 两件事：`dialSerial(h host)`（`go.bug.st/serial`，`parityOf`/`stopBitsOf` 把名字换成库常量）和 `connectSerial`（失败时 `errorConn(err)`，屏幕上就是 "Serial port not found"）。

- **会话设置**（`会话 → 首选项 → 会话设置`，`internal/ui/session.go`）：窗口默认的本地终端只由四样东西定义——`终端路径`（`Settings.Session.Program`，空 = 系统自带的 shell）、`终端参数`（`Args`，`splitArgs` 拆）、`工作目录`（`Dir`，空 = 主目录）、`标签`（`Tags`）。**故意没有 bash/pwsh/cmd 的下拉**：路径就说明了是哪一个（用户原话：默认终端是什么 bash 还是 pwsh cmd 等等不在那里选，只要 终端路径/终端参数/工作路径/标签）。它是窗格区里的一卡（`State.SessionOpen` + `internal/ui/session.go` 的 `sessionTab`/`sessionPage`，见上面「设置与会话设置都是窗格区里的卡」；`SessionForm`/`SessionTagDraft` 是编辑副本，`Cancel` 丢弃），`确定` 走 `Act.SaveSession(s)`（全空 = 没有设置，存 `settings.json` 的 `session` 对象）。它管三处：`+`/`Act.OpenLocal` 与 `启动 → 默认终端` 都经 `a.localOptions()`（`internal/app/conn.go`，有 `Program` 就用它 + `splitArgs(Args)` + `Dir`，否则 `defaultShell()`）、面板里那个**名为 `Local shell` 的壳主机**（`seedShellHosts` 落的，没有 `Command` 时 `startShellHost` 也走 `localOptions()`）、工具 `settings.get/set` 的 `session`、`ui.state` 的 `session`/`session_open`。
## 本地终端也是一种 host

`Host.Protocol == "shell"` 的会话是可保存的本地终端，和"临时开一个 shell"（`internal/app/panes.go` 的 `OpenShell*`，host 只有 `Shell` 字段、不落盘）是两件事：

- 字段：`Command`（程序，空则用 `Host.Shell` 或 `defaultShell()`）、`Args`（参数字符串，`splitArgs` 认单/双引号与反斜杠转义）、`Dir`（工作目录，交给 `terminal.Options.Dir`）、`Tags`（`[]string`，全部协议都可用，面板筛选也匹配它）；
- `ID()` 是 `"shell:" + Name`，**和临时 shell 的 `"shell:" + 程序名` 撞前缀**，所以 `startup.go` 的三处 `Open`/`OpenNew`/`openInto` 都必须先试 `a.HostIndex(id) >= 0`、再试 shell 前缀（顺序反了会把保存的 host 当成临时 shell 开出来）；
- `session.Addr()` 对 shell 返回 `Dir` → `Command` → `Label()`（窗口标题的第二段，否则会显示 `shell:名字`）；
- 表单：`internal/ui/dialogs.go` 的 `shellPage` 与 `tagsField`（chips + `Form.TagDraft` + `addTag`，回车才加，`EqualFold` 去重）；浏览按钮走 `ui.Actions.PickPath(field)`，实现在 `internal/app/actions.go`，弹的是 mygo 原生对话框（`Directory: true` 选目录）。`Field` 的标签从 "Label" 改名为 "Tab colour"，别再撞上 tags 的"标签"。

## 已知问题 / TODO

README 的 "Not done yet"（都是真的没做）：

- passphrase 保护的密钥、ssh-agent（因此 `ProxyJump` 需要无口令密钥，或跳板机密码）
- Zmodem
- 命令补全：历史视图能搜到并重放，终端里没有内联补全（`docs/todo.md` 第一节有那次排查的事实：`sessions.input` 到不了 `relayConn.Write`，键盘走 `terminal.Options.OnKey`）
- 端口转发只有本地 `-L` 与动态 `-D`（SOCKS5，无认证、只 CONNECT）：没有 `-R`、没有跳板机上的转发
- 标签（`Host.Tags`）只参与筛选：没有按标签分组、没有标签栏、没有自动补全
- 字体与主题不可配（窗口大小与位置不必做：mygo 的 `StateKey: "main"` 自己记进 `%AppData%\sshterm\window-state.json`；split 比例随工作区保存）。**已改**：窗口主题见「主题」那条（`internal/ui/themes.go`），终端配色可独立选（`Settings.TermPalette`），面板位置与轨道开关落 `settings.json` 的 `ui`。
- 面板里的本地终端现在是**三台保存的壳主机**（`seedShellHosts`，`internal/app/startup.go`，`hosts.json` 里 `protocol: "shell"`、`group: "Shell"`），所以改名/移动/删除跟服务器一样；只有左轨 `</>` 仍是「临时开一个」（不入 `hosts.json`，id 是 `local`）
