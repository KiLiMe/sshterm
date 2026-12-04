# 交接与踩坑（2026-11-08）

写给下一个接手的 AI，也写给三天后的自己。这里只写**这一轮做了什么、坑在哪、怎么验**；架构与不变量在 `docs/architecture.md`，别重复读。

---

## 0. 三十秒上手

```pwsh
go test ./...                                   # 172 个测试，全绿是底线
go vet ./...
go run ./cmd/sshterm -mcp 127.0.0.1:7337        # 开发：带 console，看 log
go build -ldflags "-H windowsgui" -o sshterm.exe ./cmd/sshterm   # 发行：不弹黑窗
```

不要用 `%AppData%` 的真目录做实验，先 `$env:APPDATA = "D:\Sou\sshterm\tmp_shot\appdata"`。

---

## 1. 这一轮做完了什么

起点是「能连 SSH、一个终端、一个面板」。现在是：

| 能力 | 入口 | 关键文件 |
| --- | --- | --- |
| 五种会话：SSH / Telnet / TCP / 串口 / 本地 shell | 新建连接对话框五个页 | `internal/app/{ssh,telnet,tcp,serial,conn}.go` |
| 可保存的本地 shell（程序/参数/目录/标签） | 本地终端页 + 浏览按钮 | `internal/app/conn.go` 的 `shellCommandOf`/`splitArgs`、`ui/dialogs.go:431` 的 `shellPage`、`internal/app/actions.go:86` 的 `PickPath` |
| 最多四窗格，树状排布，比例随工作区保存 | 标签页右键 → 分屏 | `internal/layout`、`session.Split/PrunePanes` |
| 分屏会**复制**前台会话来开新窗格 | 同上 | `App.Split/SplitOf/cloneInto`（`internal/app/panes.go`） |
| 面板六个视图，每个停靠位一份（左侧顶部/左侧底部/右侧顶部/右侧底部） | 左轨与右轨的按钮 / 视图 → 面板（复选框：取消勾选连轨道按钮一起消失，九个全关时整条轨道也消失；另有三项非视图按钮：新建连接/本地终端/设置；最后一条重置活动布局） | `internal/ui/panels.go` 的 `Panels`/`putPanel`、`view.go` 的 `panelsSide`、`panel.go` 的 `panel(c, view, dock, height)`、`rail.go` 的 `railSideOf`/`railView` |
| 每颗轨道按钮自己选停靠位，按钮与面板永远同处；左、右可同时显示，同一侧还能上下各一个 | 轨道右键「移动至 ▸」/ `panel.icons {view, side}` | `internal/ui/rail.go` 的 `railSides`/`setRailSide`/`PutRail`、`ui.DockName` |
| 标签条：方角分段、✕ 常驻淡出、中键关页、拖动换位、固定、重命名、Ctrl+Tab | 标签条与标签页右键菜单 | `internal/ui/view.go` 的 `tabStrip`/`tab`/`tabMenu`、`internal/app/panes.go` 的 `MoveTab`/`TogglePin`/`Rename` |
| 文件视图：按内容搜索（两行搜索卡 + 结果行）、内置编辑器 | 文件标题右侧放大镜 / 文件行「编辑…」 | `internal/ui/searchPanel.go`、`internal/app/search.go` 的 `searchContents`/`filterTypes`、`internal/app/editor.go` |
| 设置与会话设置是标签条里的卡（面板不被挤掉） | 会话 → 首选项 / `settings.open`、`session.settings` | `internal/ui/view.go` 的 `work`、`settings.go` 的 `settingsTab`、`session.go` 的 `sessionTab` |
| 从 `~/.ssh/config` 导入主机（面板空白右键；`hosts.import`） | 面板下方的空白 | `internal/app/ssh.go` 的 `sshAliases`/`sshImport` |
| 本地与 SFTP 文件浏览、搜索、上传下载、拖入上传 | 面板「文件」 | `internal/app/files.go`、`transfer.go` |
| 终端里查找（`Ctrl+F`，高亮 + 上/下一个 + 计数） | 终端上方查找条 | `internal/ui/view.go` 的 `findBar`、`sessions.find` |
| 端口转发（本地 `-L` 与动态 `-D` 的 SOCKS5），随会话开、随会话关、重连后重开 | 主机表单（`+ Add tunnel` / `+ Add SOCKS proxy`）/ `forwards.*` | `internal/app/forward.go`（`serve` 分 `direct`/`socks`，`socksTarget` 无认证、只 CONNECT） |
| 断线重连（2s/5s/10s，三次） | 设置里可关 | `internal/app/redial.go` |
| 广播输入、片段、触发器、输入历史 | 标签页右键 / 视图 → 面板 / 面板 | `relay.go`、`snippets.go`、`triggers.go`、`history.go` |
| 主密码保管库（scrypt + AES-GCM，启动即问） | 设置 → 安全认证 | `store/vault.go`、`app/vault.go` |
| 会话 → 首选项 → 会话设置：默认本地终端的路径/参数/工作目录/标签（`settings.json` 的 `session`；无 shell 下拉） | 菜单 或 `settings.set {session}` | `internal/ui/session.go`、`internal/app/conn.go` 的 `localOptions`、`seedShellHosts`（`internal/app/startup.go`） |
| 视图 → 主题 / 终端主题（九个家族 × 深/浅/跟随系统，`Default` 也跟系统；标题栏右侧有快速切换；终端可另挑一套，默认跟窗口） | 菜单或 设置 → 主题 | `internal/ui/themes.go` 的 `families`/`TerminalTheme`、`view()` 第一句的 `c.SetTheme`、`Act.Palette` |
| 界面配置（面板位置与开关、视图、轨道关掉的按钮）落 `settings.json` 的 `ui` | — | `App.RememberUI`、`ui.ViewName`/`ParseView`/`RailSlotName` |
| 标签条是方角分段（序号+图标+标题，当前页顶部 2px accent 线，✕ 只在当前/悬停页，右端 + 与 ▾ 列表） | — | `internal/ui/view.go` 的 `tabStrip`/`tab` |
| SSH 算法按主机选（KEX/MAC/Cipher/HostKey，逗号分隔、提交前对 `ssh.SupportedAlgorithms()` 校验，错了把对话框切到 SSH 页） | 新建会话 → SSH 页 或 `hosts.add {kex…}` | `internal/app/ssh.go` 的 `algorithmList`/`checkAlgorithms`/`dialClient`、`internal/ui/dialogs.go` 的 `algorithmFields` |
| 响铃开关（`settings.json` 的 `bell`，`ringBell` 走 `user32!MessageBeep`） | 设置 → 常规 → 终端 → 响铃 | `internal/app/bell.go`、`buildTerm` 的 `OnBell` |
| 会话日志（每会话一个文件，`%AppData%\sshterm\logs`，本地 shell 不记） | 设置 → 常规 → 日志 | `internal/app/log.go`、`buildTerm` 里的 `logConn` |
| 让面板什么都不显示、只看终端 | 视图 → 面板 → 再点一次勾着的视图（或左轨按钮） | `ui/menu.go` 的 `panelMenu`/`menuBeside` |

提交号从 `6698826` 到 `2784c38`，`git log --oneline` 一眼能看完，每条都写了行为变化。

---

## 2. 代码地图（行数，2026-11-08 实测）

```
internal/session/session.go   864   Pane/Tab/Set 模型（窗格、树、快照、pin/name）
internal/ui/dialogs.go        820   连接/管理/密码/解锁卡片 + 四个协议页（左树只有「会话/终端/SSH」）
internal/ui/ui.go             772   State/Actions/Form/面板过滤排序与分组树
internal/app/actions.go       702   ui.Actions 的实现
internal/app/ssh.go           529   ~/.ssh/config、拨号、host key、ProxyJump、算法校验
internal/ui/settings.go       340   设置页（左栏分区、六张卡、取消/应用/确定）
internal/ui/view.go           585   一帧的布局（railAndBody/panelsSide、nodeView、tabStrip + tab + tabMenu、findBar）
internal/ui/menu.go           439   菜单栏、弹出菜单、子菜单（menuBeside）、panelMenu
internal/app/api_windowtools.go 445 settings/menu/dialog/form/session 的工具
internal/app/conn.go          448   start/buildTerm + 五种协议的 connect 分支
internal/ui/panel.go          408   会话树（递归画组）、文件/片段/触发器/历史视图外壳
internal/ui/themes.go         408   窗口与终端主题（families/palettes/recolor/themeMenu/terminalMenu）
internal/app/api.go           380   工具注册表（joinTools）、findTool/call/onUI、uiState/hostView
internal/app/files.go         337   目录清单、名字搜索、SFTP 客户端缓存
internal/ui/rail.go           303   左右轨（viewButton/railSlot/railMenu/railHas、四停靠位）
internal/app/transfer.go      277   上传下载、传输队列、CancelTransfer
internal/app/api_sessions.go  252   会话域的工具（含 sessions.find/pin/rename）
internal/layout/layout.go     232   折分树（JSON 即存盘格式）
internal/app/forward.go       217   -L 隧道与 -D 的 SOCKS5
internal/ui/files.go          211   文件视图（路径条、搜索框、行）
internal/app/startup.go       210   启动方式、上次的 tab、seedShellHosts、工作区
internal/app/triggers.go      210   输出模式 → 自动输入
internal/app/search.go        180   内容搜索（searchContents/filterTypes/200 条上限）
internal/ui/palette.go        174   命令面板（分组、8 行、跟随选中项）
internal/store/settings.go    171   settings.json（palette/termPalette/font/bell/log/session/ui）
internal/app/run.go            168   组装 State/App、开主窗口、-capture
internal/ui/panels.go         133   每个停靠位的面板：Panels/putPanel/dropPanel/togglePanel/Shown
internal/ui/session.go        120   会话设置（标签条里的一张卡 + 页面）
internal/ui/chrome.go          98   标题栏（主题按钮、TitleText）
internal/app/log.go            94   会话日志（logConn）
internal/ui/transfer.go        86   传输队列行（✕ 取消）
internal/ui/searchPanel.go     77   文件内容搜索卡与结果行
internal/store/dark_windows.go 61   系统明暗（advapi32，缓存 2 秒）
internal/store/config.go      256   hosts.json（含串口帧格式、算法、隧道、tags）
internal/store/file.go         50   dataPath/readJSON/writeJSON
internal/ui/editor.go          41   编辑器卡（路径条、未保存、保存/关闭、TextArea）
internal/ui/rename.go          34   重命名标签的小对话框
internal/app/bell.go           23   响铃（MessageBeep）
internal/app/termclick.go      20   右键动作名 → terminal.RightClickAction
internal/ui/rows.go            24   listRow（文件/片段/触发器/历史/设置分区）
```

全仓 Go 代码 **19350 行、109 个文件**（含测试，不含 `tmp_*`）；控制工具 **66 个**，分布在 11 个 `internal/app/api_*.go` 里。

---

## 3. 踩过的坑

### 3.1 mygo 的 API（v0.8.3，读源码比猜快）

1. **`Element.Menu` 不是右键菜单**，是"菜单按钮"（`ui/menu.go:68` 置 `flagMenuButton`，左键按下在下方弹）。右键要 `Element.ContextMenu`（`ui/menu.go:45`）。这一轮之前所有面板行、标签页行都写错了，表现为"右键没反应、左键反而弹菜单"。**7 处已改**。悬停要自绘子菜单时仍用 `Menu`（面板右上「排序」「…」就是按钮）。
2. **别把弹出菜单塞进另一个 overlay**：嵌套 overlay 只在自己矩形里收按下事件，子菜单的行走不到，点了没反应。子菜单要画成**兄弟节点**，位置用 `Absolute().Left/Top` + 上一帧 `beside.Bounds()`。
3. `AttachTo` 在 Tester 里会把子面板摆歪（实测条目 y=209、子菜单 y=111）；`Bounds()` 手算更稳。首帧 `Bounds()` 是 0，要摆到屏幕外（-400,-400）避免闪一个错位框。
4. **`Element` 是 pass 作用域句柄**，跨帧保存会 panic；也要跨帧就存 `ui.Handle`。
5. `Element.Focused()` 含 windowFocus，窗口没焦点时永远是 false；查焦点用 `FocusWithin()`，且只在 `view()` 末尾查（同 pass 内滞后一帧）。
6. `Scroll` 必须有界高度（`Grow(1).FillHeight()`），否则内容把卡片撑出窗口。
7. **半高停靠要写死高度**：`(WindowH-40)/2`，用 `Fill()`/`Grow(1)` 会被树撑满整窗、终端挤成 0 高（踩过，`dock1.png` 是故障现场）。
8. **面板跟着左轨走**：左轨的视图按钮调 `st.railOpens(view)`（`internal/ui/rail.go`），它把 `PanelDock` 锚到 `"left"`（已是 `left*` 半高就不动）；`ui.DockName` 对空串/乱值也答 `"left"`。别让按钮只改 `PanelView`：面板会留在右边，跟按钮分家（用户报的正是这个）。九个按钮全关时，`rail()` 开头 `railEmpty()` 直接返回，整条 46 宽的轨道也不画（用户：「全部取消后左边的侧栏应该消失」）。
8. 拖动窗口只认命中的 target 自己带 `flagDragWindow`，不往父级找。
9. `ui.Icon` 只吃 `.svg`；jsdelivr 上 `System/flashlight-line`、`Media/bolt-line` 等会 404，缺图标先试 `Business/links-line`、`Document/booklet-line` 这类确实存在的。
10. 下载 SVG 必须 `Invoke-WebRequest -UseBasicParsing`：`Invoke-RestMethod` 会把它解析成 XML（内容变成 `#document`），`loadIcon` 启动即 panic `ui: svg: no svg element`。

### 3.2 线程与状态（最贵的一类 bug）

1. **`App.Do` 是异步的**（`app.go:33` 只是 `Window.Update` 排队）。要从窗口线程取快照，用 channel：`ch := make(chan ui.Files, 1); a.Do(func(){ ch <- a.State.Files }); return <- ch`。写成 `a.Do(func(){ st = a.State.Files })` 拿到的是零值。
2. **带类型的 nil**：拨号失败时 `Conn` 若是 `(*sshConn)(nil)`，`Conn.(*sshConn)` 断言成功但指针 nil，`c.mu.Lock()` 直接崩。规矩：失败**不设 `Conn`**，所有断言都写 `x, ok := …; ok && x != nil`。
3. **nil map 写入会 panic 整个进程**：`a.lineBuf`、`a.fired`、`a.lastFire`、`a.redialing` 都踩过。第一次用先 `if m == nil { m = map[..]{} }`。
4. `Read` 跑在终端 goroutine，`feedTriggers` 在里面；`Triggers`/`raw` 都要锁（`trigMu`/`rawMu`），视图只读 `State` 的快照（`syncTriggerView`）。
5. `recordInput` 里**手写 Unlock 不用 defer**，因为末尾要 `a.Do(...)`。
6. 换主密码必须先拿**旧密码**把所有 secret 读进内存再换（`SetVault` 的 `plain []string`），顺序反了就是静默保留旧封印。

### 3.3 UI 逻辑

1. **`IsLocal()` 必须排除 serial 与 shell**：`Host.Host == "" && Protocol != "serial" && Protocol != "shell"`。漏一个，tab 的 `ID()` 就退化成 `local`、标题变"本地终端"、`Show()` 找不到（症状：每次打开多一个"本地终端" tab）。
2. **`Show()`/`FindProfile` 认入口，`Find/ShowKey` 认 tab key**；`Find` 被 key 占了，按入口查叫 `Opened`。
3. 保存的 shell host 的 id 也以 `shell:` 开头，所以 `startup.go` 三处都必须**先试 `HostIndex(id) >= 0`，再试 shell 前缀**，否则保存的 host 被当临时 shell 打开。
4. 分屏后新窗格是"空但新"（`Pane.fresh`），关 tab 后 `PrunePanes()` 收掉空窗格、`afterClose()` 统一刷新；不然会剩一个空白的半屏。
5. `State.Selected` 是 string，比较要拼同样的 key（`"history:"+i`）。
6. 设置页是**标签页**不是卡片：`body()` 里 `if st.SettingsOpen { settingsView; return }`，面板整块不画；`CloseSettings(true)` 存盘、`false` 还原 `SettingsBefore`。
7. `App` 内嵌 `*ui.State`，`a.Hosts` 就是 `a.State.Hosts`；但 `a.Reconnect` 是**方法**（不可寻址），字段要写 `a.State.Reconnect`。
8. **面板树的根节点 host 只能画一次**：`hostTree` 先 `tree.Hosts = nil` 再 `groupRows`，否则未分组的 host 在树里画一次、又在「Ungrouped」下画一次（一个 host 两行）。`internal/ui/panel_test.go` 的 `TestHostRowsAreNotDoubled` 守着。另外每一行都自带右键菜单，且**所有能打开的行都是同五项**（打开 / 新建标签页 / 编辑… / 移动至 ▸ / 删除，办不到的灰着），面板自己的「新建会话」只属于行下方的空白；三台壳主机由 `seedShellHosts` 落进 `hosts.json`，所以它们与服务器是同一行（`TestEveryRowBringsTheSameMenu`）。新建会话窗口的左树只列真页（`pages`：会话/终端），终端页只有一个 TERM（`ptyTerm` 交给 `RequestPty`），换页签时端口跟着走（`ChooseTab`/`TabPort`：telnet 23、TCP 空）。
9. **`myui.Select` 直接显示选项原串**（`ui/api_gen.go:1849` + `ui/widgets.go:662`），校验位/停止位这种给 `SerialParity`、`SerialStop` 存的英文（`Even`、`1.5`）不会进翻译表；翻反而会变成死键。

- **面板是每个停靠位一份**：`State.Panels`（边 → 视图）是唯一的真相，`PanelOpen`/`PanelView`/`PanelDock` 只是给旧代码与工具看的摘要。改面板一律走 `putPanel`/`togglePanel`/`dropPanel`（它们会顺手同步摘要），**不要直接写那三个字段**，否则同一视图会在两个停靠位同时出现。
- **`ui.Modal` 写的是传进去那个变量的副本**，而且 Escape 会自己把它置假：收尾必须 `if !open { st.SettingsOpen = false }`，编辑状态时用 `before := st.X; Modal(&before, …); st.X = before` 再判断。
- **`Tester.Find` 返回 `(Rect, bool)`**（`Rect{X,Y,W,H float32}`），点它要 `ClickAt(r.X+r.W/2, r.Y+r.H/2)`；`Texts()` 看不到 `TextInput` 的内容（只能数旁边的文字）；同一个 `Tester` 连开两个右键菜单会拿到上一个，边界用例要各开一个；`ChooseMenuItem` 返回 `error`。
- **跨帧不能存 `Element`**：存了下一帧就是 `element from pass N used in pass N+1` 的 panic，改成 `ui.Handle` + `Bind`（`State.SearchField` 就是这么修的，`find_test.go` 看着它）。
- **标签的 ✕ 要 `Opacity(0)`，不能 `return` 不画**：不画的话指针滑过时整条标签变宽、后面的被推开。

### 3.4 验证与工具链

1. **PowerShell 发中文 JSON 必须转字节**：`-Body ([Text.Encoding]::UTF8.GetBytes($json))` + `-ContentType "application/json; charset=utf-8"`，否则服务端收到乱码。
2. 脚本里的函数参数**不能叫 `$args`**（自动变量），会把 arguments 序列化成数组，报 `json: cannot unmarshal array into …`。
3. `rg -r` 是 `--replace`，不是 recursive；用它搜会输出"匹配行 + 替换文本"的幻觉结果。
4. **原生弹菜单截不到**：`ui.capture` 只画 CPU 位图。要截图验证菜单，先 `SetProcessDPIAware()`（PowerShell 默认 DPI-unaware，`SetCursorPos` 会被 1.5 倍虚拟化），再 `GetWindowRect` + `SetCursorPos`/`mouse_event`，窗口原点用真实坐标算（这一轮是 469,187）。
5. **悬停要先让窗口在前台**：mygo 的 `Hovered()` 只在 `rt.pointerIn` 时成立，窗口不在前台时 `SetCursorPos` 移动的光标不算"在里面"，子菜单永远不出来——`SetForegroundWindow(handle)` 之后再移动（记到 `ui.state` 里看 `MenuHi` 是否为该项下标）。同一机子上跑着两个 `sshterm.exe` 时 `Get-Process sshterm | Select-Object -First 1` 会拿到旧窗口，鼠标和截图分居两个进程（这一轮就是这么卡了几分钟），先 `Get-Process sshterm | Select Id,MainWindowTitle` 挑标题对的那个。
5. `Get-Process sshterm` 的 `MainWindowTitle` 不可靠（会显示别的进程的），要按 pid `EnumWindows` 找窗口。
6. `git commit -m` 里带中文引号会被 PowerShell 拆词，用 `$msg = "…`n`n…"` 变量传。
7. 截图早于重绘就是旧帧：`panel.show` 之后等一拍再 `ui.capture`。
8. **数行数别用 `Get-Content x.go | Measure-Object -Line`**：它跳过空行（`api.go` 量出 1351，实为 1376），要用 `(Get-Content x.go).Count` 或 `rg -c ''`。这一轮的代码地图差点被它误判成整张都旧。
9. `POST /call` 的回包是外壳 `{"ok":true,"result":…}`（`internal/app/mcp.go:133`）：`Invoke-RestMethod` 拿到的是外面这层，状态在 `.result` 里。按顶层读会把 `panel`/`panes` 看成全空，误以为界面没画。
10. **别按「命令行包含某串」杀进程**：`Get-CimInstance Win32_Process | Where-Object CommandLine -like '*127.0.0.1:7337*'` 会匹配到自己那条 pwsh（它正在执行这段字面量），`Stop-Process` 把自己的 shell 杀掉（退出码 4294967295）。排除 `$_.ProcessId -ne $PID`，或按监听端口找 pid。
11. **`net.Pipe` 是同步的**：写要等对方读。写 SOCKS5 测试时若在拒绝路径的请求里带上完整地址（`{5,2,0,1,…}`），服务端读完 4 字节就回 `{5,7}` 而不再读地址，客户端还卡在写地址上、也不去读回包 → 双向死锁（`go test` 卡到超时）。拒绝路径的请求只写 `ver/cmd/rsv/atyp` 四个字节。

---

- **每次 `powershell` 工具调用都是新 shell**：`$env:APPDATA` 不保留，重启实例后会写回真实的 `%AppData%\sshterm`——先 `Get-Content` 确认读的是哪个文件。
- **这台机器上合成鼠标不生效**（`mouse_event`、`PostMessage(WM_LBUTTONDOWN)` 在 0.7.4 与 0.8.3 上都不会触发点击；`Hovered()` 只在窗口 `pointerIn` 时成立，后台窗口的 `SetCursorPos` 没用）。可点的东西用 `myui.NewTester` 验，别依赖真窗口点击；截图核对用 `-mcp` 的 `ui.capture`。
- **往 Go 文件尾巴追加测试**时 `Add-Content` 会把 `package …` 再写一遍（`expected declaration, found 'package'`）；按行裁剪测试文件又会吃掉上一个函数的收尾 `}`——追加后先 `gofmt -l` + `go build` 再说。

## 4. 怎么验（四层，缺一层就会漏 bug）

| 层 | 工具 | 适合什么 |
| --- | --- | --- |
| 单测 | `go test ./...`（100 个） | 纯数据：layout 树、session 模型、store 往返、面板过滤/分组树、`Tester.Texts()` 数行、`Tester.ClickAt` 点轨道按钮、`Tester` 点传输条的 ✕、`Tester` 点设置左标、`net.Pipe` 演 SOCKS5 客户端 |
| UI 单测 | `myui.NewTester(func(c){…}, w, h)` + `Click/Move/HasText/Find` | 菜单、子菜单、可点的行（`internal/ui/menu_test.go` 是模板） |
| 结构 + 像素 | `-mcp 127.0.0.1:7337`：`ui.state` 看结构、`ui.capture` 看像素 | 布局、停靠、空态、翻译漏翻 |
| 真窗口 | `SetProcessDPIAware` + `SetCursorPos`/`mouse_event` + 全屏抓图 | 原生弹出菜单、原生文件对话框 |

UI 布局**没有**单测，改布局必须截图核一遍。

2026-11-08 08:24 按第 3 层跑过一次：`/health` 报 51、`/tools` 51 个名字、`ui.state` 的 `result` 有 18 个顶层字段（`broadcast dark dialog dialog_page dialog_tab files history lang layout menu panel panes snippets split title transfer transfers triggers vault`）、`ui.capture` 出 28 KB PNG（空态 + 左轨七图标 + 面板「Shell 会话」三条本地 shell）。APPDATA 指到 `tmp_smoke/appdata`，跑完删掉。

09:32 又跑一次（`tmp_xfer/appdata`，52 工具、`ui.state` 多出 `transfers`）：本地 cmd 会话里 `files.download` 失败，面板文件视图顶上一行红字 `↓ readme.txt — this session has no server to cop…`，`ui.state` 里那条是 `{"cancelled":false,"done":0,"ended":true,"err":"this session has no server to copy from","id":1,"local":true,"name":"readme.txt","percent":0,"total":0}`。

---

## 5. 还没做（按 roadmap 的顺序）

- **阶段 1 输入与搜索**：Tab 补全（**试过一次、已完整回退**，见 `docs/todo.md` 第一节的排查事实：`sessions.input` 到不了 `relayConn.Write`，键盘走 `terminal.Options.OnKey`，签名 `func(mods ui.Modifiers, key ui.Key) bool`）；终端输出内搜索（已做：`Ctrl+F` → `internal/ui/view.go` 的 `findBar`，工具 `sessions.find`）；路径补全。
- **阶段 2 文件与传输**：Zmodem（在 `relayConn.Read` 嗅探 `**\x18B00`，先做 sz 接收）；远程→本地拖拽；双栏；传输队列已在 09:30 做完（`State.Transfers` 20 条、每行 ✕ 取消、`files.cancel`），剩下的是上传并发上限与把队列摆到面板底部。
- **阶段 3 会话组织**：标签颜色已做（`sessions.colour`）；布局预设、标签栏、按标签分组没做。
- **阶段 4 协议**：ssh-agent 与 passphrase 密钥（现在只有无口令密钥）；`-D` SOCKS5、跳板机密码。
- **阶段 5 打磨**：字体与主题、快捷键、多窗口（窗口大小与位置不用做：mygo 的 `StateKey: "main"` 已记进 `%AppData%\sshterm\window-state.json`）。

细节与验收标准在 `docs/roadmap.md`；现在的痛点、已知问题的**原因**、技术债（剩下的长函数：`serveMCP` 76 行、`menuPopup` 75 行、`searchTree` 75 行、`connect` 68 行、`hostRow` 67 行、UI 无布局单测、i18n 手工 map、App 与 State 双份状态）在 `docs/todo.md`。

---

## 6. 给下一个 AI 的十条

1. 先读 `docs/architecture.md` 的「核心不变量」，再读这份的第 3 节。**很多"怪现象"是已记录的坑**，别重新踩。
2. 改 UI 前先想清楚**是不是又一个 overlay 嵌 overlay**——这是这一轮最常见的翻车点。
3. 任何"点了没反应"，先怀疑事件被谁吃了（父元素的 clickable、嵌套 overlay 的矩形、`PressedOutside` 的判定），再怀疑逻辑。
4. 加功能先加**纯函数**（`layout`、`GroupPath`、`splitArgs`、`humanSize`、`UngroupHosts`），纯函数好测，测试是唯一的护栏。
5. 加控制工具顺手加 `ui.state` 的字段——**没有结构的截图等于没验**。
6. 每改一处界面就 `ui.capture` 一次；每加一条文案就进 `i18n.go` 的 `zh` map（查不到会显示英文，截图里一眼能看见，别放过）。
7. 写文件/删除/批量改动前先给路径与摘要，等确认——这条是给用户看的，别自己给自己放行。
8. 提交信息写**行为变化与修掉的 bug**，不写"update xxx"；一条提交一个主题。
9. 收工前：`go test ./...`、`go vet ./...`、`gofmt -l`、杀干净残留进程、删 `tmp_shot/`。
10. 用户的界面反馈默认是对的（"右键反了""设置应该是标签页"两次都是真的）——先去验证，别先辩解。

---

## 7. 当前基线

```
提交     见 git log（本轮最后一条是四停靠位那次）
测试     172（app 37 / ui 77 / session 27 / layout 10 / store 21）
工具     66（internal/app/api_*.go 十一个文件）
规格     go 1.27.3，mygo v0.8.3，无 cgo、无 webview
发行件   D:\Sou\sshterm\sshterm.exe（-H windowsgui）
```
