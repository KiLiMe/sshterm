# 架构与不变量

## 这是什么

Go + [mygo](https://github.com/egoist/mygo) 的原生窗口 SSH 客户端（依赖是 `github.com/KiLiMe/mygo` 的 fork，`go.mod` 里一条 `replace`，见 ADR-32）；终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt）；无 webview、无 cgo。模块名 `sshterm`，Go 1.27.3。

改结构之前读这一份。每条都是「动了就会炸」的东西；注释里写的是 why。
- **本仓的引用只写文件与符号，不写行号**：代码一搬行号就漂，而扫文档的人验证不了错的行号。

## 依赖方向（硬规则，违反即循环导入）

```
cmd/sshterm, cmd/toolsmd -> internal/app -> {internal/ui, internal/session, internal/store, internal/i18n}
internal/ui      -> {session, store, i18n, mygo/ui}   # 不 import app
internal/session -> {store, i18n}                     # 只认 Terminal 接口 (`internal/session/session.go`)
internal/store, internal/i18n -> 无内部依赖
```

`internal/ui` 要关窗口、重连、弹对话框，一律调 `ui.State.Act`（`ui.Actions` 接口，`internal/ui/ui.go`），实现在 `internal/app/actions*.go`。这是项目唯一的分层缝，别绕过。

这张图不是靠人记：`internal/app/deps_test.go` 的 `TestDeps` 用 `go list` 读真实 import 图比对，`TestPure` 另外规定 `layout`/`session`/`ui` 不得碰 `os`/`os/exec`/`path/filepath`/注册表（`i18n` 不算纯包：非 Windows 上要从环境变量读语言）。为什么这么定见 `docs/decisions.md` 的 ADR-3。

`internal/layout` 谁都能 import，它不 import 任何内部包：折分树是纯数据（`Node` 的 JSON 就是存盘格式）。`internal/store` 因此可以存工作区形状，`internal/session` 可以把它当成窗格的排布。

## 文件级的模块边界（ADR-60）

Go 一次编一个包，没有运行时动态加载，所以**包是编译/链接的边界，文件只是上下文单元**。这里的约定是让胡编的路径变短：一个文件一个职责，改一件事只读一个文件。

- **头注释**：每个非测试文件在 `package` 之后、第一个声明之前有一段注释，写四件事——文件名、里面有什么（关键函数名）、谁调它、为什么单独一个文件。新加文件照这个格式写；拆文件时头注释跟着搬。
- **一个断面一个文件**：命令（`actions.go`）、提问（`asks.go`）、框架（`panel.go`）、内容（`hosttree.go`/`sessionlist.go`）、尺寸算术（`dockview.go`/`dockwidth.go`）、数据（`zh.go`、`themes.go` 的家族表）分开；一个文件里同时出现「算」与「画」就说明还能拆。
- **测试跟着模块走**：`*_test.go` 测它同名文件的东西；拆文件时测试可留在原处（同包），但别让它跨两个模块。
- **超过约 400 行**就该问一句「这里有第二件事吗」。数据表（`internal/app/api_windowtools.go` 461 行、`internal/i18n/zh.go` 475 行）不算：拆一张表只会把行搬到别处，工具表还牵着 `docs/api-tools.md` 的生成顺序（ADR-59 的文档由 `cmd/toolsmd` 出）。
- **循环依赖在包这一层就断了**，文件之间不会形成循环：同包任意两个文件都可互调，所以「文件边界」是阅读约定而非强制；真正强制的只有 `docs/architecture.md` 上面那张依赖图，由 `internal/app/deps_test.go` 的 `TestDeps` 守着。

下面这几组是拆过的，找东西先看这里：

| 想改什么 | 去哪 |
| --- | --- |
| 一帧怎么摆（菜单行/坞/状态栏）、快捷键 | `internal/ui/view.go` |
| 坞有多宽、拖柄、叠高度 | `internal/ui/dockview.go`、`internal/ui/dockwidth.go` |
| 视图放在哪个坞哪一格 | `internal/ui/panels.go`（模型）、`internal/ui/dockcmds.go`（命令） |
| 面板里的列表 | `internal/ui/panel.go`（框架）、`hosttree.go`（连接）、`sessionlist.go`（会话） |
| 窗口能向 app 提什么要求 | `internal/ui/actions.go` |
| 设置页 | `internal/ui/settings.go`（骨架）、`settingspages.go`（六张卡）、`settingsmachine.go`（探测与目录） |
| 主题/终端色 | `internal/ui/themes.go`（家族表）、`themesystem.go`（选谁）、`terminaltheme.go`（十六色） |
| 会话的增删与落盘 | `internal/session/set.go`、`split.go`、`close.go`、`snapshot.go` |
| 拨号与终端 | `internal/app/conn.go`、`ssh.go`、`sshauth.go`、`term.go` |
| 本地/远程 shell | `internal/app/local.go`、`shellsess.go` |
| 隧道 | `internal/app/tunnels.go`、`tunnelform.go`、`tunnelstart.go`、`tunnelrun.go` |

## 核心不变量

### 帧、状态与模型

- `ui.State`（`internal/ui/ui.go`）是整窗状态，单实例；`ui.View(c, st)`（`internal/ui/ui.go`）只负责画它。

- **每帧重置**的字段：`HasTermFocus`（`internal/ui/view.go`）、`HasSearchField`。只在 view() 里赋值，其它地方只读。

- 焦点归还顺序不能改：先算 `SearchFocused`（`internal/ui/view.go`），再把键盘还给终端（`internal/ui/view.go`）。

- 一个 `*terminal.Terminal` 只能挂到**一个** `terminal.View` 上（`internal/ui/view.go`）；切 pane/tab 时别复用同一个 Terminal 实例。

- `internal/session` 是纯模型（`Set`/`Pane`，`internal/session/set.go` 的 `Set`），通过 `Terminal` 接口与窗口解耦，测试用假 Terminal。

### 一个窗口（ADR-13）

- `internal/app/run.go` 的 `Run` 先取 `mygo.App.RequestSingleInstanceLock()`，拿不到就返回：配置、保管库、`known_hosts` 都只有一个文件，两个进程同时写会互相覆盖，而 `known_hosts` 被写坏之后每次连接都会问「主机密钥变了」。
- 拿到锁之后 `OnSecondInstance` 把已有的窗口叫到前面（`App.raise` = `Restore` + `Focus`，`Win` 为 nil 时什么也不做）。回调在 UI 线程上跑，可以碰窗口。

### 窗格与折分

- **窗格最多 4 个**（`session.MaxPanes`），排布是 `layout.Node` 树：叶子是窗格 id（`p1`、`p2`…），折分带方向（`Row` 左右 / `Col` 上下）与第一侧的百分比（`layout.MinRatio 10`–`MaxRatio 90`，默认 50）。`Set.Panes` 的顺序就是树的叶子顺序，`Set.Layout` 是唯一排布来源；分割、关闭窗格都同时改两者。

- **分屏才画 1px 外框，无标签时隐藏标签栏**（`internal/ui/view.go` 的 `paneView`）：单窗格时无多余外框，无会话时隐藏空 `tabStrip` 并展示 Launchpad 启动台（两张快捷动作卡 + 命令面板的键，不列主机：主机只在面板里）；多于一个窗格时各窗格画 1px 边框，聚焦的那格用 `t.Accent`，否则两格并排看着像一格宽的终端。

- 窗格矩形由 `SplitPercent(&node.Ratio, …)` 画（`internal/ui/view.go` 的 `nodeView`），**比率指针就是存盘值**：拖动分隔线等于改工作区。

- `Set.Split` 分割**聚焦**的窗格（`SplitOf` 指定一个），新窗格拿到焦点；`App.Split/SplitOf` 随后用 `cloneInto` 在里头**再开一个前台会话的 tab**（同一个 host 重新拨号 / 同一个本地 shell），所以分割出来的窗格不会是空的——照着 NyaTerm 的"上下分屏（复制当前会话）"。`ClosePane/Unsplit` 把它的 tab 交给占位的窗格，最后一格不关。

- **没有 tab 的窗格会自动消失**：`App.afterClose`（每个关闭路径都走它）调 `Set.PrunePanes`，把空窗格从 `Layout` 里摘掉、让位给有内容的窗格；`Pane.fresh`（`Split` 置位、第一个 tab 清掉）是唯一的例外，否则刚分割出来的窗格会立刻被删。恢复工作区（`RestoreWorkspace`）末尾也 prune 一次：entry 全没了的窗格不值得恢复。

- 工作区（`%AppData%\sshterm\workspace.json`，`internal/store/workspace.go`）只存形状与每个窗格的入口 id，**不存会话本身**；恢复时 `Session.Pane` 指明 tab 回哪个窗格（`App.openInto` → `startLocal`/`startShell`/`ConnectInto`）。

- 空窗格由 `internal/ui/launchpad.go` 渲染。新建连接与本地终端卡片在窄处换行，内容超高时可滚动。快捷连接最多显示六条可见的非 Shell 连接，一台也没有时写一句「连接会出现在这里」——**不在这里放导入**：导入只有工具菜单一条路（ADR-74）。

### 标签页

- 默认本地终端的 `local` 是工作区和控制接口使用的会话标识。`startLocal` 单独记录启动程序的名称，标签和窗口标题优先显示手动改名，其次是程序提供的有效标题，最后用启动程序名回退（ADR-42）。

- 一个面板入口可以有多个 tab：`Session.ID()` 是入口（写 settings、面板高亮），`Session.Key()` 是 tab 自己（`id`、`id#2`…）。`Set.Find/ShowKey/CloseKey` 认 key，`FindProfile/Show/CloseID` 认入口；**单击只选中**（`State.Selected`，不动 tab；指针离开该行后灰底即清），**双击才开**（`OpenNew`/`ConnectNew`）。tab 条超出宽度时用 `ScrollHorizontal` 滚：`TrackScroll` 记位置，滚轮横向滚，当前 tab 变化时 `ScrollIntoView` 露出来（`internal/ui/tabs.go` 的 `tabStrip`）。

- **标签可以拖着换位**：`tab()` 上挂 `tab.Drag(tabDrag{pi, ti})`，落在别的标签上时 `myui.Drop[tabDrag]` 触发 `Act.MoveTab(pi, from, to)`，拖动中在目标标签左侧画一条 2px 的 accent（`DrawOver` + `Painter.Fill`）；`internal/app/panes.go` 的 `MoveTab` 换完位再把 `Current` 指回原来那页——拖标签不等于切到它。
**标签条是顶部圆角分段**（`internal/ui/tabs.go` 的 `tabStrip` 32 高 + `tab` 30 高，参考 `wt-go`）：每段「（多开的入口才有）序号 + 颜色点 + 图标 + 标题」，非活动标签之间画 `1×16` `t.Border` 细竖线（活动标签两侧不画）；当前页顶部圆角 `Radius(6, 6, 0, 0)` 用 `t.Background` 抬起来与工作区融为一体、文字加粗；标签最大 240 宽（`MaxWidth`，长标题截断）；**每页都留出 ✕ 的位置，非当前页非悬停时 `Opacity(0)` 淡出**（不是不画——画了就消失会让悬停时整条标签变宽，DGopher 也这么做）；
  **中键关页**（`tab.HandleInput`，`Kind == InputPointerDown && Button == 2`，按下即 `CloseTab`）；`Ctrl+Tab` / `Ctrl+Shift+Tab` 走 `tabBy(±1)`（`internal/ui/tabs.go`，在该窗格内循环）；标签页菜单里还有「关闭其他标签页」（`Act.CloseOthers(pi, keep)`）与「关闭右侧标签页」（`Act.CloseRight(pi, from)`，`internal/app/panes.go`）；
  条右端是 `+`（新建连接）与 `▾`（`list.Menu`，列出该窗格全部 tab，选中即 `st.Tabs.Focus = i; p.Current = j`）。

- **重连看得见**：三次退避（2s/5s/10s）期间 `Session.SetRetrying(n)` 让标签页多一颗 ` ↻`、窗口标题写「重连中（n） — 名字」（`internal/ui/chrome.go` 的 `TitleText` 先看 `Retrying()`，再走 `nameOf`，由 `App.SyncTitle` 写进系统的标题栏，`internal/app/caption.go` 再把主题的 `Surface`/`Text`/`Border` 交给 DWM 柒它（Win11 真的变色，Win10 只能力争暗色，见 ADR-17 的「后果」）），连上时 `revive` 清 0，放弃时 `dialDone` 也清。

- **右键一个会话标签页**（`tab.ContextMenu`，不是 `Menu`）弹出那份菜单：重连 / 清屏 / 复制地址 / 标签页颜色（`tabColors` 子菜单，写回 hosts.json，`Act.TabColor`）/ 分屏（左右、上下）/ 取消分屏 / 关闭标签页 / 关闭整个窗口的会话（显示数量）。取消分屏以右键所在窗格为准，合并后保留会话。
  **右边的动作栏已删除**（`internal/ui/rail.go` 也随 ADR-20 一起删了）：它只知道"前台那个"，而菜单知道自己点在哪个 tab 上——菜单回调先 `focusTab()` 把 `Tabs.Focus` 与 `pane.Current` 设过去，再调只认前台会话的 `Act.Reconnect/ClearScreen/Split`。
  **「视图」菜单是三条**：`{label: T("Panel"), sub: st.panelMenu()}`、`{label: T("Theme"), sub: st.themeMenu()}` 与 `{label: T("Terminal theme"), sub: st.terminalMenu()}`（`internal/ui/menu.go`）——窗口与终端各挑各的，互不牵连。
  子菜单由 `panelMenu()`（`internal/ui/menu.go`）生成，只有两段：`panelLabels`（`internal/ui/panel.go` 的七项名字，按 `ViewHosts…ViewTransfers` 的序，全是**复选框**，`checked: st.Shown(view)`——**勾表示这个视图在某条坞里**；勾上 = `opensView(view)`（放进 `DockOf(view)` 那条坞的末尾并显示，顺带 `Act.OpenPath`/`Act.RefreshHistory`），取消 = `closesView(view)`，把它从坞里拿掉）；与最后一条 `Reset active layout`（清空两条坞与 `DockWeights` 再 `putPanel("left", ViewHosts)`）。
  **菜单条有七条**（ADR-45），顺序就是 `internal/ui/menu.go` 的 `menus` 表：`Session` `Search` `Go` `View` `Tools` `Window` `Help`。每条都挂真能跑的条目——`Session` 是新建连接 / 本地终端 / 重新连接（没有会话时 `off`）/ 断开会话（关线留标签，ADR-71）/ 关闭标签页 / 关闭所有标签页 / 保存会话（把当前会话的协议、地址、程序预填进新建连接窗，ADR-71）/ 「将选择另存为…」（永久 `off`，`ADR-70`）/ `Logging` 子菜单（开始记录 / 停止记录（按当前会话有没有在记灰着）/ 打开日志文件夹，ADR-71）/ `Preferences` 子菜单 / 退出；条目右侧的键是 `menuItem.hint`，**只写真绑上的**（`Ctrl+Shift+W`、`Ctrl+Shift+Q`），`Alt+字母` 不写也不绑——那是终端的键（ADR-70）；`Search` 是「在文件里搜索」与「历史」（后者把 `ViewHistory` 放进坞再 `Act.RefreshHistory()`）；`Go` 是上个/下个标签页（`st.tabBy(±1)`）与把连接、文件两块面板叫出来；`Tools` 是命令面板、新建隧道、重新探测本机终端、上传；`Window` 是三条坞的 `Radio` 勾选（与标题栏「窗格」下拉同源 `dockToggles`）加 `Split`/`Unsplit`；`Help` 是 `About sshterm` 与项目主页。`MenuName()` 直接答 `menus[MenuOpen].name`，`menu.open` 的 `name` 认 `session`（旧名 `file`）/`search`/`go`/`view`/`tools`/`window`/`help`，序号与切片下标一致，加一条菜单只需往表里加一行名字与条目函数（ADR-48）。
  **面板的侧边不再列在这里**（用户原话：那不是面板的位置），它们在面板头的齿轮菜单「移动至」与 `panel.show` 工具里。
  **子菜单的画法**（`internal/ui/menu.go` 的 `menuBeside`）：它是**主面板的兄弟**，用 `Absolute().Left/Top` 按 `beside.Bounds()`（上一帧的窗口 DIP 坐标）摆到条目右侧。**不能**把它放进主面板的 `Children`，也不能用 `AttachTo`：嵌套的 overlay 只在自己那个矩形里收按下事件，子菜单的行走不到，点了没反应（踩过）。
  代价是按下时它"在面板外"，所以 `PressedOutside()` 的判断要带上 `&& !st.MenuSubHover`（上一帧指针在子菜单里就不算外面）；`st.MenuSub` 是子菜单属于哪个条目、`st.MenuSubHover` 是上一帧指针在不在里面，**别在子菜单行里复用 `MenuSub` 存高亮**（会互相覆盖，踩过）。

### 面板与坞

- **窗口的三行**：`internal/ui/view.go:56-65` 的 `Column{ menuBar, docksAndBody, statusBar }`（专注模式下换成 `Column{ focusStrip, work }`，ADR-47） —— 30 高的菜单行、中间的坞与工作区、24 高的状态栏（`internal/ui/statusbar.go`，ADR-44）。状态栏只读：左半是前台会话的状态/协议/地址，右半是终端格数与会话数，它不动任何模型，`Session.Closed()`/`Dead()` 就是给它问状态用的。
- **窗口只有两条坞（+页面下方的第三条）**：`internal/ui/view.go` 的 `docksAndBody` 是 `Row{ dockColumn("left"), work, dockColumn("right") }`，没有图标栏（ADR-20）。坞宽是 `State.DockLWidth`/`DockRWidth`（`dockWidth(side)` 读、`ui.ClampDockWidth` 夹，左 160–720、右 200–720，默认 240/320），`dockHandle` 是 5px 拖柄（拖时 `Act.ResizeDock`，松手 `RememberUI`，双击 `Act.ResetDock`）。
  **一条坞是一叠视图**：`State.DockLeft`/`DockRight []int`（栈，先入的在上），`internal/ui/panels.go` 的 `putPanel/takePanel/dropPanel` 是唯一写入口，视图只能出现在一条坞里（`putPanel` 先 `takePanel`）。`PanelOpen`/`PanelView`/`PanelDock` 只是摘要（有没有开、最后开的那个视图、它在哪一侧），每帧开头 `view()` 调 `SyncPanels()` 把老的 `PanelOpen/PanelView` 折成栈。坞里的高度按权重分：`State.DockWeights`（视图名 → 权重，缺省取已知权重的平均值）落 `settings.json` 的 `ui.dockWeights`，`dockHeights` 每帧由权重算像素（房间 = `st.WindowH - MenuRowHeight`），坞自己排每格显式高度并在中间画 5px 拖柄（`dockSplitter`），拖动把像素折回权重（`resizeDockStack`）、双击回等分（`resetDockStack`），不用 mygo 的 `SplitVertical*`（ADR-19）。
- **视图的开关只有三处入口**：菜单栏「视图 → 面板」（每视图一个复选框，`checked: st.Shown(view)`）、面板头齿轮的「切换面板 ▸」与 ✕；要在同一列里**多并存一块**面板，用齿轮的「拆分这一格」开一个空格子，再从空格子的「添加面板 ▸」把视图放进去（ADR-28）。`internal/ui/panels.go` 的 `opensView(view)` = `putPanel(DockOf(view), view)` + `rememberChrome()`，`closesView(view)` = `dropPanel` + `rememberChrome()`，`DockOf(view)` 对不在坞里的视图答 `"left"`。视图自己的动作（`Act.OpenPath`、`Act.RefreshHistory`）由 `internal/ui/panel.go` 的 `openedExtra(view)` 补，菜单、命令面板、面板头齿轮菜单三处都调它。
- **面板头**（`internal/ui/panel.go` 的 `paneHeader`）：一格一个头，头里是**标签条**——这格的每个视图一个名字（大写、11px 粗体；在前的那个底色是工作区色，hover 有底色，可拖动换位，ADR-28）+ 这个视图自己的按钮（`ViewHosts` 的 `+` 新建连接、`ViewFiles` 的搜索）+ 齿轮（`iconSettings`：拆分这一格（空格子没有）/ 分隔线 / 切换面板 ▸（八块全在，当前那块打勾，选了就换掉活动标签的视图，ADR-27）/ 移动至 ▸ 左或右）+ ✕（关掉活动标签，提示沿用 `Hide "名称"`；空格子的 ✕ 是关掉这一格，ADR-22/ADR-28）。标签旁**不写条目数**——数量在底部那行 `panelStat`。**坞级的"多开一块面板"不在头部另放一颗 `+`**：两个 `+` 并排时读不出哪个是"加东西"哪个是"加面板"（2026-11-22 踩过），它只留在菜单栏的「视图 ▸ 面板」（勾选式开关；齿轮里只切换、不新增，ADR-27）。
- 工具：`panel.show {view, side}`（`side` 只认 `left`/`right`，空则 `DockOf(view)`），搬完之后调 `Act.RememberUI()`；`panel.dock`、`panel.labels` 已随图标栏删掉（ADR-20）。
- **落盘**：`ui.dockLeft`/`ui.dockRight`（两条坞，每条是「格 → 标签」的两层数组，`store.DockOrder` 也认旧的扁平 `[]string`）、`ui.dockLeftWidth`/`ui.dockRightWidth`、`ui.dockWeights`（键是格的槽位 `left:0`/`right:1`；按视图名存的旧权重由 `panels.go` 的 `adoptWeights()` 迁过来，ADR-28）。旧的 `ui.rail`、`ui.labels`、`ui.railSides`、`ui.panelDock` 不再写；读到旧的四象限值由 `ui.ParseSide` 折成 `left`/`right`，`internal/app/startup.go` 用它恢复 `PanelDock`。

mygo 的 `ContextMenu` 是**原生弹出菜单**，`ui.capture` 截不到（要 `SetProcessDPIAware` 后全屏抓图，或用 `myui.NewTester(...).RightClick(...)` + `Menu()` 验标签）。它的颜色不归我们：原生菜单吃的是 mygo 进程级的外观，`internal/app/caption.go` 的 `syncMenus` 每帧把它对到窗口主题（ADR-24），所以深色页旁边不会有白菜单；切成浅色家族时菜单会跟着变浅（同一处）。

- 侧坞的实际宽度由 `sideDockWidths` 根据窗口宽度计算，为工作区预留 240 DIP，底坞按同一宽度计算可用空间。缩放窗口只改变绘制宽度，拖动和重置仍更新已保存的尺寸（ADR-72）。

### 面板里的列表

- **会话树是嵌套的**：`Host.Group` 用 `>` 分层（`prod>web`）。`ui.GroupPath` 切开、`ui.groupTree` 建树、`internal/ui/panel.go` 的 `groupRows` 递归画；组行的 key 是完整路径（`group:prod>web`），`State.Collapsed` 也按这个 key 记，组右侧的数字是子树里的 host 总数（`groupNode.Count`）。深度只影响缩进（组行 `PaddingStart(8+14*depth)`、host 行再 +4）。

- **面板的主机列表每帧都要，但不是每帧都算**：`internal/ui/ui_hosts.go` 的 `HostsIn` 把过滤+排序的结果留在
  `State.hostsCache`，键是 `Query` + `SortBy` + 主机台数 + `hostsSeq`；主机个数变了它自己会发现（`+`/删除/导入），
  改名、移组、换颜色这种个数不变的要 `State.InvalidateHosts()`（`internal/app/actions.go` 的 `MoveHost`/`TabColor`/`Ungroup`
  与 `internal/app/actions_form.go` 的 `saveHost` 都调了）。返回的那一份是缓存本身，**调用方不许改**。

- **未分组的 host 只能画一次**：`internal/ui/panel.go` 的 `hostTree` 先 `tree.Hosts = nil` 再 `groupRows(tree)`，因为 `groupRows` 末尾会把根节点的 host 也画一遍，而 `hostTree` 自己还要在 `Ungrouped` 标题下画它们（先前就是重复两行）。`internal/ui/panel_test.go` 的 `TestHostRowsAreNotDoubled` 管着这条。

- **每一行都自带右键菜单，形状完全一样**（`internal/ui/panel.go`）：所有「能打开东西的行」——保存的 host `hostRow`（**本地终端也是它**：三台壳主机由 `seedShellHosts` 写进 `hosts.json`）与会话视图的标签页 `sessionList`——都走同一个 `rowMenu(m, rowActions{…})`，固定五项 **打开 / 新建标签页 / 编辑… / 移动至 ▸ / 删除**；行办不到的那条用 `Disabled(true)` 灰着而不是消失（会话行的删除 = 关闭标签页），所以菜单不会换个行就换形状（用户连问两次「为什么右键会不一样」，第一次是内置组没有菜单、右键落到面板的 `New session` 上）。
  **组行**（`groupRow`，包括「未分组」`key == ""`）是另一类，固定两项 **新建连接在这个组里 / 解散分组**，「未分组」的「解散分组」灰着。窗口**不再自己画一组壳**（老的 `shellGroup`/`localRow`/`shellRow` 已删）：用户问「上面的为什么不能删除」，所以三台壳主机会落盘成普通 host、躺在 `Shell` 组里，改名/移动/删除与服务器一致（`seedShellHosts`，第一次运行时写一次；`hosts.json` 里已有任一 `protocol: "shell"` 就不再写，删掉的终端不会自己回来）。
  面板下方的空白右键只剩一条 `New session`：`Import from ~/.ssh/config` 在那条菜单里被删掉了，导入只走工具菜单（ADR-74）。
- **导入 `~/.ssh/config` 只有一条路，且会开窗说导入了什么**（ADR-74）：入口是菜单条「工具 → 导入 SSH 配置…」（`internal/ui/menu.go` 的 `menuTools`，调 `Actions.ImportSSH`）；`internal/app/sshconfig.go` 的 `sshAliases`（别名当名字，跳过通配符模式，读不到文件/解析失败当 `error` 返回）与 `sshImport`（HostName/User/Port/IdentityFile 照 ssh 的取值，已有按 `Host.ID()` 去重，只补缺的）是唯一实现，控制工具 `hosts.import` 共用它但**不开窗**（结果当返回值给脚本）。`App.ImportSSH` 把结果填进 `ui.State.Import`（`*ImportReport`：读的哪个文件、补进来哪几台、没有新的或读不到时的原因）并开 `SurfaceImport` 那扇窗，窗里每行写名字与地址——就是面板上会写成的那两样。
  文件 / 片段 / 触发器 / 历史四个视图的行也各有菜单（`internal/ui/files.go` 的 `fileRows`、`internal/ui/snippets.go`、`internal/ui/triggers.go`、`internal/ui/history.go`；隧道行的 `internal/ui/tunnels.go` 的 `tunnelPickRow` 在隧道窗口的左列表里）：文件行 `Open`/`Download…`/`Upload…`（本地文件时前两条灰着），片段行 `Run`/`-`/`Delete`，触发器行 `Delete`，历史行 `Run`，隧道行只有 `Copy address`（起停是行尾的 `▶`/`■`，删除是列表下的 `−`，ADR-52/54）；没有一个视图的行会落到面板的容器菜单上。

### 设置与会话设置

- **设置是一扇自己的窗**（ADR-67）：`internal/app/forms.go` 的 `formSettings`（900×680、最小 780×560、`StateKey: "form-settings"`、内容 `ui.SettingsView`）。`internal/ui/settings.go` 的 `SettingsView` = `st.paint(c)` + `settingsPage`（标题条是系统的，ADR-73）（左 `settingsNav` 210 宽的四段 + 右侧卡片 + 底部 `Cancel`/`Apply`/`OK`）；窗口不是模态，面板与终端都还点得到。关闭只有一条门：`State.CloseSettings(keep)` 先把设置写盘或还原（语言变了 `SetLang` 回退），再 `Act.Do(CloseSurface(SurfaceSettings))` 让 app 关窗，`formSpec.closed` 调 `State.RestoreSettings()`（= `settleSettings(false)`）并抹掉 `SettingsOpen`：桌面标题条的 ✕ 不经过页面，所以它是 Cancel（ADR-73）；`Esc`、`dialog.close`、开新标签页前的 `leavePage()` 仍都走 `CloseSettings`。`SettingsOpen` 从 2026-12-01 起只是「窗开着」的镜像，不再决定 `body()` 画什么。
  **会话设置也是一扇自己的窗**（ADR-68）：`internal/app/forms.go` 的 `formSession`（620×440、最小 520×380、`StateKey: "form-session"`、内容 `ui.SessionView`、`closed` 抹 `SessionOpen`）。`internal/ui/session.go` 的 `SessionView` = `st.paint(c)` + `sessionPage`（终端路径/参数/工作目录/标签 + 底部 Cancel/OK），标题条是系统的（ADR-73），`Esc` 与桌面上的 ✕ 都只关窗。它**不再是标签条里的一张**：`sessionTab` 删了，`tabStrip` 的 `extra` 参数与 `tabs.go` 里三处 `!st.SessionOpen` 分支一起删掉，标签条只按 `Tabs.Focus`/`PaneAt().Current` 判选中，所以开会话设置不再让最后一个会话失掉 accent。`Cancel`（以及 ✕/`Esc`/`session.settings open:false`）只关窗不写盘，`OK` 先 `Act.SaveSession(s)` 再关；`internal/app/panes.go` 的 `leavePage()` 关它（不写盘，和 ✕ 一样），`Show()` 之后照旧走这一条。
  工具：`settings.open`（可带 `section`）/`settings.close`/`session.settings`（`open:false` 关）。页面左栏是 `settingsSections`（General/Panel/Security/Advanced，没有关于那一段，ADR-31），右边是卡片 + 底部「取消/应用/确定」。页面边用边写 `State.Settings`，所以打开时把副本存进 `State.SettingsBefore`，**取消（或标题条的 ✕，或 `Esc`）= 把副本放回去**（语言变了还要 `SetLang` 回退），`OK`/`Apply` 走 `SaveSettings`。管理/关于仍是主窗口里的 Modal 卡片。
  **常规页有六张卡**：启动、语言、**主题**（`settingsPalette`，`myui.Select` 宽 220，选项是 `Default` + 全部主题名，按标签反查 key）、重连、**终端**（`internal/ui/settings.go` 的 `settingsGeneral`：`Font` 走 `TextInput`，`FontSize`/`LineHeight` 走 `myui.NumberInput(c, *float64, lo, hi, step)`（9–28 与 0.8–2，步长 1 与 0.05），**终端配色**是 `settingsTermPalette(c)`（`myui.Select` 宽 220：`T("Follow window theme")` + 全部 palette，与 `terminalMenu()` 同一份 labels/keys，回来按标签反查），最后一行的**响铃**是 `Sound`/`Off` 两档，写 `Settings.Bell`（空与 `"sound"` 同义，`"none"` 静音）——`buildTerm` 把 `terminal.Options.OnBell` 接到 `a.Do(...)` 里读 `bellEnabled()`，响时调 `internal/app/bell.go` 的 `ringBell()`（`user32.dll` 的 `MessageBeep`，无 cgo）。
  设置存 `settings.json` 的 `font`/`fontSize`/`lineHeight`/`termTheme`/`bell`，缺省由 `store.LoadSettings` 的 `withDefaults()` 补成 13 与 1（`DefaultFontSize`/`DefaultLineHeight`），所以 UI 永远拿到真值、不用哨兵值。
  **高级页是三行只读事实加一颗危险按钮**（`internal/ui/settings.go` 的 `settingsAdvanced`）：`settingsFolder` 画「标题 + 路径 + 一句说明 + 打开」，路径来自 `ui.State.SettingsDir`/`ProgramDir`——界面自己读不到，由 `internal/app/run.go` 的 `newApp` 用 `store.DataDir()` 与 `os.Executable()` 取好塞进去（便携版自然指到 exe 旁的 `data\`，ADR-33）；`打开` 走 `internal/app/paths.go` 的 `mygo.Shell.OpenPath`，**打开的是目录不是文件**（`settings.json` 要靠桌面关联的编辑器）。`重置` 那张卡的「删除并重启」是**两步**：第一下只把 `State.ResetAsk` 置真，卡片换成红字一句「确定删除 settings.json 并重新开始？…」并多出一颗「取消」；第二下才真的删。`CloseSettings` 与切分区（`settingsNav` 的点击）都会把这个问句清掉，免得拿着答案跳到别处。真的删是 `internal/app/paths.go` 的 `ResetSettings`：先删 `settings.json` 再 `mygo.App.Relaunch()`：删之前把 `App.resetting` 置真，`onClosed` 便不写标签/界面/工作区（`internal/app/startup.go`），否则退出那一瞬会把刚删掉的设置原样写回去；`Relaunch` 在 `onQuit`（放掉单实例锁）之后才起新进程，所以不会被自己挡住。红字用 `TextColor(Theme().Danger)` 而不是红底——主题没有 danger 按钮样式，红底会连带失去 hover 反馈。
  `internal/app/conn.go` 的 `termLook()` 把它们变成 `terminal.Font`/`Theme`（`a.Dark` 跟着窗口，`termTheme` 覆盖）；`App.applyLook()` 在每次 `SaveSettings` 之后对**已开**的终端调 `SetFont`/`SetTheme`——`session.Terminal` 接口没有这两个方法，所以按 `lookSetter` 接口类型断言（`internal/app/actions.go`），否则要给每个假 Terminal 补两个方法。

### 主题

- **窗口主题**（`internal/ui/themes.go`）：`视图 → 主题 ▸` 与「设置 → 主题」卡的同一条列表——`families()` 十个家族（Dracula/Nord/Solarized/Gruvbox/Tokyo Night/One Dark/Rosé Pine/Catppuccin/GitHub/Fluent 2，最后一个只有颜色是 Fluent 的，ADR-76），每家在菜单里是**三行**（`<名字> 深色` / `<名字> 浅色` / `<名字> 跟随系统`，key 如 `dracula-dark`/`-light`/`-auto`，前两行把明暗写进名字，第三行跟着系统明暗走），外加首行 `Default`（空串 = 内置的 WindTerm 那一套的**两面**：`defaultInk` 深、`defaultLightInk` 浅，`defaultLook(dark)` 按系统给一半，**跟着系统明暗走**，见 ADR-75）。
  **「跟随系统」读的是 Windows 自己的设置**：`store.SystemDarkMode()`（`internal/store/dark_windows.go`，advapi32 的 `RegGetValueW` 读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` 的 `AppsUseLightTheme`，0 = 深色，答案缓存 2 秒），`windowTheme(dark bool)` 按它选 `-dark`/`-light`；UI 里是包变量 `systemDark = store.SystemDarkMode`（测试可替换），`ui.SystemDark()` 给终端用。
  标题栏右侧那颗 `themeButton` 已经去掉（它弹的是系统菜单，mygo 的 `Radio(on)` 会把组里每一行都标成选中，一排圆点），换主题走 `视图 → 主题 ▸` 或「设置 → 主题」卡，两处与 `themeMenu()` 是同一份列表。
  `recolor(base, ink)` 拷一份 `myui.DarkTheme()/LightTheme()` 再盖 `Background/Surface/Border/Text/TextMuted/Accent/AccentText`，其余由 `Color.Mix`/`Color.Alpha` 派生（`SurfaceHover`=surface 混 7% text、`Selection`=accent 26%）；主题按**窗口**上：`internal/ui/view.go` 的 `State.paint(c)` = `c.SetTheme(st.WindowTheme())`，主窗的 `view()` 与六扇窗（`internal/ui/dialogs.go` 的 `ConnectView`、`about.go`/`settings.go`/`tunnelsdialog.go`/`session.go`/`importwindow.go` 各自的 `…View`）都把它当第一句——mygo 给每扇新窗一个自己的 context，默认是跟系统的浅色，不先上主题就在深色窗里画出白卡片（对话框就错过，ADR-23）。`WindowTheme()` 不返回 nil（空名与未知名都落 `defaultLook(SystemDark())`），`internal/app/caption.go` 的 `syncChrome` 因而没有 nil 分支：它把 `Surface`/`Text`/`Border` 交给标题栏，同时用 `syncMenus(th)` 把 `Dark` 交给 mygo 的 `Theme.SetSource`——桌面画的弹窗菜单（`ContextMenu`）跟着它走，深色页旁边不再挂白菜单（ADR-24）。
  选它走 `Act.Palette(name)`（`internal/app/actions.go`，写 `Settings.Palette` + `SaveSettings`），存 `settings.json` 的 `palette`；`settings.get/set` 认 `palette`，`settings.get` 还答 `palette_label` 与 `palettes`（`ui.PaletteNames()`，首项是空串）。
  **终端默认跟着窗口主题，但可以另外选**：`ui.TerminalThemeFor(key, dark)` 把同一套 `ink` 变成 `terminal.Theme`（背景/前景取自 `ink`，光标用 accent，选择用 muted，16 色来自同文件里的 `ansi` 表——每个家族深/浅各一组）；空名不给主题，`ui.DefaultTerminalTheme(dark)`（同一套 `terminalFor`，深色那半 `defaultInk` + `defaultANSI`，浅色那半 `defaultLightInk` + `defaultLightANSI`）给默认那一套。
  `termLook()` 的优先级是 **`Settings.TermPalette`（`视图 → 终端主题 ▸`，首项「跟随窗口主题」= 空串）→ `Settings.TermTheme` 的三档（`dark`/`light`，老的显式覆盖）→ 窗口的 `Palette`**，都没有才用 `ui.DefaultTerminalTheme(ui.SystemDark())`（默认那套的深/浅两半，与窗口同一半）；`Act.Palette()` 与 `Act.TerminalPalette()` 末尾都调 `applyLook()`，已开的终端立刻换色（所以不会再出现「窗口深色、终端白底」）。
  两条菜单共用 `palettes()`：`themeMenu()` 管窗口、`terminalMenu()` 管终端，互不牵连；`settings.json` 里分别存 `palette` 与 `termPalette`，`settings.get/set` 也都认（get 还答 `palette_label`/`term_palette_label`/`palettes`）。

### 语言

- **我们写的字走 `internal/i18n`，mygo 自己的字走它的 locale**：`i18n.T(s)` 只查一张英文→中文的表（表里没有就留英文，miss 看得见），`i18n.Set`/`Lang` 由 `Run` 按 `settings.json` 的 `lang` 设（默认 `i18n.SystemLang()`），设置页改语言走 `Act.SetLang`。终端右键菜单、编辑器菜单、「剪贴板中没有文本」这些**不是我们的字**，是 mygo 的（`plugins/terminal/view.go` 的 `tx := l10n.In(v.lang)`，`v.lang = c.Locale()`），语言由 app 的 locale 定：`internal/app/locale.go` 的 `speakMygo()` 把 `i18n.Lang()` 换成 mygo 的标（`en` / `zh-Hans`），经 `setLocale`（可换，测试用）= `mygo.App.SetLanguages("en", "zh-Hans")` + `mygo.App.SetLocale(tag)` 下发；`Run` 在 `i18n.Set` 之后调一次，`Act.SetLang` 改语言时再调一次。mygo 的简中译文由空白 import `github.com/egoist/mygo/locales/zh-Hans` 链接进来（mygo 自己的文档就要求没有 catalog 的 app 这么导）。见 ADR-25。

### 界面配置落盘

- **数据目录只有一处判断**（`internal/store/file.go` 的 `DataDir()`，ADR-33）：exe 旁有 `data` 目录就整份数据落在那儿（便携版，`store.Portable()` 报给关于卡片），否则 `os.UserConfigDir()/sshterm`。`settings.json`、`hosts.json`、`snippets.json`、`triggers.json`、`history.json`、`vault`、`logs`（`internal/app/log.go` 的 `logFolder()` = 设置文件所在目录下的 `logs`）全在它下面，别处没有第二份路径。`scripts/build.ps1` 本地构建后会在 exe 旁建一个空的 `data\`，发布 zip 不加。每个文件都由 `writeJSON` **原子替换**（写 `X.tmp` → fsync → 旧的改名成 `X.bak` → `X.tmp` 改名成 `X`，ADR-78），读不懂的文件原样留着、只报错：`internal/app/startup.go` 的 `loadHosts()` 因此不会把「读失败」当「首次运行」再补种覆盖。
- **界面配置会落盘**（`internal/store/settings.go` 的 `UI`，`settings.json` 的 `ui`）：`Dock`（`ui.DockName` 认的名字）、`PanelOpen *bool`（nil = 开着）、`PanelView`（`ui.ViewName`：hosts/sessions/files/snippets/triggers/history/transfers）、`Rail`（关掉的轨道槽位名，`ui.RailSlotName`：settings）。
  写入点：`App.RememberUI()`（在 `onUI` 每次工具调用之后、`onClosed` 里各一次，`sameChrome` 比坞里的两条列表、两个宽度、权重、`PanelView`/`PanelOpen`，全部相同才跳过），UI 侧的面板/菜单/设置改动在改完之后调 `st.rememberChrome()`（`internal/ui/panels.go`，内部就是 `st.Act.RememberUI()`）；启动时 `newApp` 回灌（`ui.ParseView`、`ui.ParseSide`），`up()` 末尾若恢复的是文件视图且还没有会话，就等 `startup()` 开出会话后再 `OpenPath("")` 列 home。

### 查找与命令面板

- **终端内查找**（`internal/ui/view.go` 的 `findBar`/`closeFind`）：`Ctrl+F` 打开（只对聚焦窗格里那个 `*terminal.Terminal`），`Esc` 或 ✕ 收起；`State.FindOpen/FindQuery/FindText` 三字段，**`FindQuery != FindText` 时才调 `term.Search(FindQuery)`**（终端按帧推进、选中项滚到中间、`Theme.Search`/`SearchSelected` 是它的高亮），条上显示 `Selected / Total`（没选中时只显示总数）、`Searching` 时数字带省略号、无命中显示 `No match`；字段用 `box.Bind(&st.SearchField)`（`myui.Handle`），并且 `HasSearchField = true` 让 `takeKeys()` 把键盘让给它。
  工具 `sessions.find {id, text, step: next|previous|end}` 也能驱动，且会把 `FindOpen` 打开（`step: end` 关）。

- **命令面板**（`internal/ui/palette.go`）：Ctrl+Shift+P 或「帮助 → 命令面板…」打开，`State.PaletteOpen/PaletteQuery/PaletteAt` 三字段；`commands()` 是唯一的命令表（新建连接、本地终端、设置、八个视图、左右/上下分屏、取消分屏、重连、清屏、关闭标签页/全部），每条带 `group`（Session/Application/View/Window），列表里每组第一行上面画一条小号灰字组名；`paletteHits()` 按 `strings.ToLower` 子串过滤，面板用 `myui.Modal` + `listRow` 画 `paletteRows = 8` 行，**选中的项永远在窗口内**（`start = PaletteAt - paletteRows + 1` 起画），箭头走 `c.OnShortcut(0, KeyUp/KeyDown)` 且能走满整张表、回车走输入框的 `OnSubmit`、运行前先关面板。
  **`takeKeys()` 把面板也算作抢键盘的一方**（`internal/ui/ui.go`），焦点视图的终端在 `internal/ui/view.go` 里只在 `takeKeys()` 为真时才 `AutoFocus()`，否则 Ctrl+Shift+P 之后打字会落进终端。`ui.state` 的 `palette` 字段是自动化的观测点。

### 连接与协议

- **终端接的是 `Conn`，不是进程**：mygo 的 terminal 插件取一个 `Conn io.ReadWriteCloser`，窗口改尺寸时对它调 `Resize(cols, rows int) error`；`internal/app/ssh.go` 把 `*ssh.Session` 适配成这个接口，两条管道各走一头：

  ```go
  func (c *sshConn) Read(p []byte) (int, error)  { return c.in.Read(p) }
  func (c *sshConn) Write(p []byte) (int, error) { return c.out.Write(p) }
  func (c *sshConn) Resize(cols, rows int) error { return c.sess.WindowChange(rows, cols) }
  ```

- **拨号失败的 tab 必须让 `Session.Conn` 保持 nil**（`internal/app/conn.go` 的 `connect`）：否则 `Conn.(*sshConn)` 成功而指针是 nil，文件视图空指针崩（修过一次）。失败的那一刻 `buildTerm` 看到的是 `*failConn`（`internal/app/conn.go`，把错误文本喂给终端后一直阻塞，所以 tab 不会关），顺手 `s.SetDead()`：tab 标 `✕`、状态读「已断开」，别让它假装已连接。

- 会话的协议由 `store.Host.Protocol` 决定（`"telnet"` 或空/ssh）：telnet 走 `internal/app/telnet.go`（`dialTelnet` 返回 `*telnetConn`，拒绝所有选项、转义 0xFF），没有 SFTP（`files.open` 给 "A telnet session has no files."），也**不进重连**（`dropped` 提前返回）。`Host.DialPort()` 对 telnet 缺省 23；新建会话窗口也把端口一起带过去（`ui.State.ChooseTab`/`ui.TabPort`，`internal/ui/dialogs_pages.go`：telnet 23、TCP 空（占位 4444）、其余 22，用户自己写过的端口不动）。

- **重连只在 `conn.wait()` 报错时发生**（`internal/app/redial.go` 的 `dropped`）：`sess.Wait()` 对用户 `exit` 回答 nil，对断线回答 error，所以那个 error 是原因，`OnExit` 的退出码分不出来。原因写进会话（`Session.EndWith`，最多 8 条），提示条 `connBar`（`internal/ui/connbar.go`，30 高，在标签条与终端之间）说最后一条，「重新连接」与自动重连**共用同一个拨号** `a.dialOnce(s)`（`internal/app/reconnect.go`：本地 shell/`shell` 主机、telnet、serial、tcp、ssh 五个分支），成功后 `revive` **复用同一个 tab**（`buildTerm` 而非 `start`，`Session.Revive()` 清 dead、收起提示条、把 `redials` 加一），三次后放弃；`App.redialing`（`holdRedial`/`releaseRedial`）保证同一个会话同时只有一次拨号（nil map 直接写会 panic，先懒初始化）。手动重连先 `Session.Forgive()` 把计数清零（ADR-29）。`revive` 先关掉旧终端，旧终端随后报的 `OnExit` **不算数**：`buildTerm` 用 `atomic.Pointer` 记下自己做的那台终端，`OnExit` 先问 `staleExit(s, self)`（`internal/app/reconnect.go`），`s.Term` 已经换成新的就丢掉——否则重连一个还活着的会话会把刚起来的那个又标成「已断开」。
- **断开会话只关线，不关标签**（`internal/app/disconnect.go`，34 行，ADR-71）：`App.Disconnect` 先 `s.SetDetached(true)`、`s.EndWith(T("Disconnected"))`，再 `s.Conn.Close()`；终端与回滚都留着，顶上那条 `connBar` 说「已断开」，「重新连接」还在。`Session` 的 `detached` 标记是给 `watchSSH` 看的：编译结束那一支先问 `s.Detached()`，是就清掉标记、只 `SyncTitle`/`Invalidate` 走人——**人关的线不写第二条 ending、不自动重拨**。`Revive` 也清它，所以重连之后又断一次算真断。本地 shell 没有可关的连接（`Conn` 为 nil），已结束的会话再点一次也不动。

- **SSH 算法按主机给**：`Host.Kex`/`Mac`/`Cipher`/`HostKey` 是逗号分隔的算法名（`hosts.json` 的 `kex`/`mac`/`cipher`/`hostKey`），`internal/app/ssh.go` 的 `algorithmList` 切开、`dialClient` 里填进 `ssh.ClientConfig` 的 `Config.KeyExchanges`/`Ciphers`/`MACs` 与 `HostKeyAlgorithms`；**提交时用 `checkAlgorithms` 对 `ssh.SupportedAlgorithms()` 校验**，因为库对不认识的算法是静默丢弃、握手只报「没有共同算法」。
  校验失败走 `failForm`，它会把对话框切到字段所在的页（`sectionOf`），否则错误写在没人看的页上（踩过）。`hosts.add`/`form.fill`/`settings` 工具与 `hostView` 都认 `kex`/`mac`/`cipher`/`host_key`。

- **本地终端由平台文件回答，不写死**（ADR-37）：`discoverShells()`（`internal/app/shells.go`）只有一份签名，POSIX 在 `shells_other.go`（`//go:build !windows`，读 `$SHELL` 与 `/etc/shells`、滤掉 `git-shell`/`rbash` 这类、`/bin/sh` 兜底），Windows 在 `shells_windows.go`（`//go:build windows`，候选表 `pwsh.exe` → `powershell.exe` → `cmd.exe` 逐个 `exec.LookPath`，查不到的不写行，行名去掉 `.exe`、`Command` 存绝对路径，ADR-63）。`seedShellHosts` 只把探测到的壳写进 `hosts.json`（ADR-42：不再播 `Local shell` 那一行，本地终端 tab 由 `Act.OpenLocal` 自己开、程序取会话设置），`shellCommand(name)` 也不再认得某个系统的文件名，先 `exec.LookPath` 再原样交给终端插件。同一层还有 `textcolor_{linux,other}.go` 的 `fixTextColor()`（ADR-38，Linux 上关掉 fontconfig 的亚像素）。写进去以后不再回头看机器，所以后装的壳靠设置页「高级 → 重新探测」（ADR-39）：`App.RediscoverShells()` 调 `adoptShells`，补缺的行、改发现来的行的路径、把壳没了的行藏起来（ADR-40：`store.Host` 的 `discovered`/`hidden`，`Host.Gone()`）；用户自己建的行一个字节都不动，藏起来的行由同一张卡片的「删掉这些行」删（`App.ForgetGoneShells()`）。
- `panel.query` 的 `shown` 复用连接面板的 `HostsIn()`，匹配标签并排除隐藏项。

### 端口转发（ADR-15）

- **配置在 host 上，事实在 forwarder 上**：`store.Forward{Listen, To, SOCKS, Remote}` 是 `hosts.json` 里那份请求；`internal/app/forward.go` 的 `forwarder` 是这一次运行里的事实（`ln`、`since`、`code`/`err`、`failed` 计数）。**事实挂在隧道这边，连接只是借来的**（ADR-34、ADR-49）：`internal/app/link.go` 的 `link` 只当连接——`host`/`client`/`jump`/`dialing`/`why`/`code`（失败按码区分，ADR-66）与 `waiting`（等这条连接的人，说清拨号结果后即清空），外加一次性的 `secret`（卡上刚输的 password，拨完就清），不知道有隧道；`internal/app/tunnelrun.go` 的 `running` 才是「这台主机现在跑着什么」：`forwards`（占了端口的 forwarder）与 `wanted`（链接还在拨时先记下的请求），`a.runs` 以 host id 为键。隧道要连接时 `startTunnelOn` 用 `borrowLinkWith` 借一条：链接已经起来就直接 `openOn`，否则先把请求记进 `wanted`，拨号回来后同一份 `wanted` 逐个开起来。`dialLink` 用 `dialClient(dialConfig(cfg))`（不像 `dial` 会再开一个 shell 会话）拨一条**不占标签**的连接；`dialConfig` 与标签拨号同一套默认值（~/.ssh/config 的别名与端口/用户、端口 22、当前用户），少走这一步就会拨到 `:0`。最后一条隧道停掉时 `stopTunnelOn` 把 `a.runs` 的条目删掉并 `closeLink` 归还连接。所以没标签也能开隧道、关标签也不断。
- **三个方向**：`Remote` 为假时本机 `net.Listen`，每条连接 `client.Dial` 过去（`spec.SOCKS` 时改成每条连接读 SOCKS5 的 CONNECT，`socksTarget`/`socksAddr`，无认证、不做 UDP）；`Remote` 为真时反过来：`client.Listen` 让服务器监听，每条回来的连接由 `toLocal` 从本机拨 `spec.To`。SOCKS 与 `Remote` 互斥（代理只在本机监听）。
- **开不了不丢**：`startTunnelOn`/`openOn` 把失败的 forwarder 也留在表里，带 `code`（`E_PORT_IN_USE`/`E_LISTEN_DENIED`/`E_FORWARD_DENIED`）与原文，`forwards.list` 因此能回答「为什么没开」；连接目标失败记 `E_TARGET_UNREACHABLE` 并累加 `failed`，端口不会因此被收回。- **配置与运行时分开的代价**：`forwards.delete` 关掉的是配置（下次启动不再开），`forwards.stop` 只关这一次的运行时、配置保留，`forwards.start` 再开一个（链接按需拨，不必先有标签）。`forwards.start` 在链接还没连上时回 `{"state": "dialing"}`：拨号在后台，结果下一帧才在 `forwards.list` 里看见。链接拨不上时隧道带 `E_NO_LINK` 与原文；其中「这台主机没有凭据」另成 `E_NO_CREDS`，那是唯一靠问一句就能修好的失败：用户按 `Start` 时（不是启动时自动开的那些）app 把 `ui.Ask` 立起来问 password，`Ask.TunnelListen` 说这条问题来自哪条隧道，答完 `StartTunnelWith` 用这个 password 拨这一次的链接，界面照旧只借连接、不开标签（ADR-66）。窗口关着时 `syncTunnels` 会先把链接的失败抹掉，所以红字不跨窗口留到下次打开。
- **入口是标题栏那颗按钮**（ADR-34）：「网络」面板与 `ViewNetwork` 删掉了。隧道只有一个窗口，四份文件：`internal/ui/tunnelsdialog.go` 的 `TunnelsView` 画这扇窗（标题条是系统的，ADR-73；左 `tunnelPicker` + 1px 竖分隔 + 右 `tunnelFields` + 底部左侧一颗 `Start all`/`Stop all` 与右侧一颗 `Close`；窗口由 `internal/app/forms.go` 的 `formTunnels` 开，尺寸与位置见 ADR-67）、`internal/ui/tunnelpicker.go` 是左半边（列表与四颗按钮）、`tunneldraft.go` 是「表单的字是什么意思」（`ForwardOf`/`tunnelPreview`/`portIn`/`fieldNote`/两种 `…Issue`）、`internal/ui/tunnels.go` 是行本身（ADR-61）。左边列表按主机分组（`tunnelPickList`/`tunnelPickRow`，40 高：图标 + 名称 + 状态、地址/缺项），**名字空着就按监听地址显示**（`Spec.Listen`，tooltip 仍是完整 `Title()`），没填完的第二行写它缺什么（`Tunnel.Missing`，来自 app 的 `missingForward`），失败的写原因；行尾 `▶`/`■` 是 12pt 带 `Padding(6,8)` 的命中区，按一下行就把那条填进右边；列表下面 `+`（菜单：新建隧道 / 复制所选；没有一台 SSH 主机可承载时灰着、带 tooltip，ADR-58）、`−`（**按两次**：第一次写成 `Forget?`，第二次才删，换行与关窗都清掉 `TunnelDel`）、`↑`/`↓`（同主机那段里换位，顺序即自动打开的次序，ADR-55）。右边是表单（状态行、名称与主机一行、类型三张卡、监听端口 / 目标端口 / 目标地址一行、监听于两张卡、「随 sshterm 启动时打开」、预览）；**状态行**（`tunnelStatus`）写 `● 已停止/在听 + 地址/错误` 与一颗 `Start`/`Stop`，失败了再在下面一行写原因本身（截到 72 字，全文在 tooltip 里，ADR-66），画在 `Disabled(locked)` 之外，所以在听的那条也停得掉；不完整的隧道 `Start` 灰着并说缺什么。**写盘只有一颗按钮**（ADR-84）：`Close`（`CloseTunnelForm`）把表单写下来再关窗，写不进去就留着窗说原因；`Esc` 与桌面标题条的 ✕ 是同一条门——`Esc` 走 `formWindow` 的 close（`CloseTunnelForm`），✕ 走 `formSpec.closed`，那里也先 `saveTunnelIfChanged()`（失败只记日志，窗已经没了）（模态与遮罩随 ADR-67 一起消失，`tunnelFieldsRoom(c)` 取的是这扇窗自己的高度）。`CloseTunnelForm` 调 `saveTunnelIfChanged() error`，写不进去就留着窗口说原因。**切行先写盘**：`EditTunnel`/`NewTunnel`/`DuplicateTunnel`/`DeleteTunnel` 都先 `saveTunnelIfChanged()`，写不进去就把原因写进 `TunnelErr` 并留下窗（ADR-84）。**写盘失败会回滚**：`saveTunnel` 先 `forwardsOfAll()` 存快照，`saveHosts` 失败 `restoreForwards(saved)`，成功后把 `TunnelFrom` 更新成刚写下的 `Host`+`Listen`，所以重试是「改」而不是「再追加一条」。`pickedTunnel()` 说表单对着的那条在不在听，在听就 `ReadOnly`/`Disabled` 并写「先停止，再改」（ADR-54）。标题栏右侧的 `iconRoute` 按钮用 `TunnelsRunning` 亮起来表示有隧道在听；`Ctrl+T`（`internal/ui/view.go` 的 `scTunnels`）是同一个动作的键盘入口。窗口打开时表单要么对着列表里选中的那条，要么什么都没有（`OpenTunnels`/`OpenTunnelForm` 把表单清空、`TunnelFrom` 置 nil，已开着时 `OpenTunnelForm` 不动它，ADR-53）；没选中时右半边不是一块灰表单，而是一句话加一颗 `New tunnel` 主按钮（没有承载主机时灰着，原因写在同一句里），选中的行带一条 accent 边（`internal/ui/rows.go` 的 `listRow`）。新建不再是一个「空白草稿」：`+ → 新建隧道` 当场在主机上写一条并选中它（`NewTunnel` → `keepTunnel`，只给地址 `freeListen(…, 8080)`，名字与去处空着，停着），`复制所选` 同样当场写（ADR-56/57）。**校验两处、说法一处**：app 的 `tunnelSpec` 与 `readyForward`（= `missingForward(f) == ""`）在保存与启动前把关（ADR-57），ui 的 `tunnelListenIssue`/`tunnelTargetIssue` 在框下先说同一批话（端口不是数字/越界、目标地址缺、同主机同地址被占），选 `0.0.0.0` 时另加一句「同网段的机器都能连到这个端口」。一条隧道总是保存成停着的，**保存只写配置、从不借链接**（ADR-82）：起停是行上的 `▶`/`■`、表单状态行的 `Start`/`Stop`，以及窗口底部那颗 `Start all`/`Stop all`（一次性开/关全部，不弹密码卡，ADR-83）；`Auto` 只决定下一次程序启动时开不开；`On`/`sameEnds`/`switchTunnel` 随 ADR-54 删掉，`draftTunnel` 随 ADR-56 删掉。
- **端口可以留给系统，框里能立刻开**（ADR-50）：`listen` 的端口写 0 就让系统挑一个，实际端口只有监听之后才知道——`forwarder.at()` 读 `ln.Addr()`，`ui.Tunnel.At` 每帧由 `syncTunnels` 填上，行上说「哪个端口到手了」，`forwards.list` 的 running 项也带 `at`。保存表单不会借链接：`saveTunnel` 只写 `hosts.json`，`forwards.add`/`forwards.auto` 同样只写，启停各走 `forwards.start`/`forwards.stop`（ADR-82）。
- **随程序自动开**：`openAutoTunnels()`（`internal/app/tunnelrun.go`）在 `up()` 里跑一次，把每台主机上 `Opens()` 的隧道都启动（各自借一条链接）；「随连接打开」现在指程序启动，不再指标签。

### 触发器、历史

- **订阅的连接**（`internal/app/relay.go`，44 行）：`buildTerm` 把连接包成 `relayConn`，只有两件事——`Read` 先 `feedTriggers` 再返回（触发器的模式只在这里看得见），`Write` 先写下去再 `recordInput` 记历史。触发器要打回去的那一行**不经过终端**，直接写 `s.Conn`（当成 `io.Writer`）：它不是人敲的，所以既不进历史也不进日志文件。原来的 `relay`（跨会话广播）随 ADR-69 一起删了，`raw`/`rawMu` 两个字段也没了。

- **触发器**（`internal/app/triggers.go`）：按 \n 切行的 `lineBuf` 缓存、`ansiRe` 去色、`strings.Contains` 匹配、同一 pattern 每会话 800ms 冷却（否则命令回显与输出各触发一次）。`App.trigMu` 保护 Triggers（读在终端 goroutine），`lineMu` 保护 lineBuf/fired/lastFire；视图只读 `State.Triggers`，由 `syncTriggerView` 复制。

- **历史**（`internal/app/history.go`）：`relayConn.Write` 调 `recordInput`，按 \r/\n 切行、处理退格（0x7f/0x08）、丢掉控制字符、相邻重复不记，每会话留 `historyMax = 500` 行，存 `%AppData%\sshterm\history.json`（按 `Session.ID()` 分组）。面板 `ViewHistory` 显示最新在前，双击 `SendHistory` → `Term.Send(line + "\r")`。

### 文件与传输

- **文件内容搜索**从「搜索」菜单打开，`Esc` 或关闭按钮返回工作区。搜索词和目录筛选分行排列，结果把位置和匹配内容分两行显示。提交时清空旧结果，搜索期间禁止重复提交。起始目录无法读取时显示错误，无法读取的子目录会跳过。点击结果在编辑器中定位到命中行。切换会话后，需要重新搜索才能打开结果。

- **文件能在窗口里编辑**：文件行的菜单最后一项 `Edit…` → `Act.OpenEditor(path)` → `internal/app/editor.go` 的 `readFile`（本地 shell 走本机文件系统，SSH 走该会话的 SFTP，其他协议报错）读进 `State.EditorText`（`EditorSaved` 记读过时的原文），`work()` 里画 `internal/ui/editor.go` 的 `editorCard`：路径条 + 未保存时 `t.Warning` 的「未保存」+ 保存 + ✕，下面是 `myui.TextArea`；`Ctrl+S` 存（`Act.SaveEditor` → `writeFile`，使用打开文件时的会话），读失败也开卡并红字说原因。
  工具 `files.read`/`files.write`/`files.edit` 是它的自动入口。

- 面板的文件视图跟随聚焦会话：`State.Files.Key` 是会话 key，`view()` 发现它与当前 tab 不同就重新列 home（`internal/ui/view.go`）；列表在 `internal/app/files.go` 的 goroutine 里读（本地 `os.ReadDir`，远端 SFTP），**远端的 SFTP 自己拨一条连接**（ADR-14：`sftpClient` 用 `sshConn.cfg` 再 `dialClient`，连接与 jump 跳存进 `fileConn`/`fileJump`，与终端那条互不牵连）。`files.open` 用的是 `openPath` + `handOffFiles` 两步，无会话、`telnet`/`tcp`/`serial` 这三条路也照样交视图，不会再白等十秒——**本地 shell（`protocol: "shell"`）不在这三条里**，它列的是本机磁盘（ADR-46），所以 `Remote` 为 false、上传/下载灰着。行的右侧依次是改动时间（`FileEntry.When`）与大小，底部 `panelStat` 写「N 项 · 大小 · 选中/总数」。面板的 `ViewFiles` 走 `filesView`（自带 `Scroll`）。

- **传输是队列**（`internal/app/transfer.go`）：`State.Transfers` 最老在前、最多 `maxTransfers = 20` 条；`addTransfer` 满了只删 `Ended` 的，在飞的永不丢（取消得找得到）。队列有记录后，状态栏和专注模式顶栏都提供「传输」入口（ADR-81）。每条在拷第一个字节前就入队并登记 `App.trStops[id]`（`trMu` 保护），面板的 ✕ 与 `files.cancel` 都调 `App.CancelTransfer(id)` → `context.CancelFunc` → `stopOn` 的下一次读返回 `context.Canceled` → `endTransfer` 标 `Cancelled`、把 `Ended` 置真。`ui.state` 的 `transfer` 仍是最后一条（旧脚本兼容），`transfers` 是全队列。

- 无聚焦会话时，文件视图显示「先打开一个会话」，隐藏当前目录搜索与计数。已打开目录为空时仍显示空目录提示。 切换目录立即清除旧行，目录与文件名搜索分别按请求序号丢弃迟到结果。刷新按名称恢复选择，清空搜索恢复缓存列表。搜索结果右键可定位到所在目录并选中目标。

### 对话框

- **「保存会话」借新建连接窗的预填**（`internal/app/forms.go` 的 `SaveSessionAs`，ADR-71）：拿当前会话预填新建连接窗，存的是一条新的连接。`importHost` 从 `s.Host` 拷一份（`Name` 加「 - 副本」），`direct` 字段带过去，本地 shell 的 `Command` 整行（`shellCommandOf`）预填进程序框；**凭据不拷**（密码/密钥留在保管库原条目上）。用户再按顺序选协议页、确定才算存。
- **程序自己开的六扇窗**（ADR-67、ADR-68、ADR-74）：新建连接、设置、隧道、关于、会话设置、导入结果。六扇都走 `internal/app/forms.go` 的 `form` 表与 `formSpec`（`closed` 写回各自的 flag）；导入那扇只由 `App.ImportSSH` 开——它没有「打开」按钮，先填 `State.Import`（`*ui.ImportReport`）再 `openForm(formImport)`，关窗时 `CloseSurface(SurfaceImport)` 顺手把报告抹掉（ADR-67：报告属于窗）。`internal/ui/dialogs.go` 的 `formWindow(c, close, body)` 是它们唯一的骨架——`st.paint` + `Column(Fill)` + `OnShortcut(KeyEscape, close)`，五个 `…View` 只剩内容和关窗动作（自绘的 `windowBar` 与 `DialogBarHeight` 已删，ADR-73）；`internal/app/forms.go` 是唯一的开窗处——`form`（`formConnect`/`formSettings`/`formTunnels`/`formAbout`/`formSession`）+ `formSpec`（`title` 是 `func(a *App) string`——新建连接按 `DialogTitle()` 换字，尺寸、最小尺寸、`StateKey` 记位置、内容、`closed` 抹掉对应 flag）；窗口一律 `Parent` 指向主窗口、标题条用系统的（`TitleBarDefault`，`openForm` 里开窗后 `tintCaption` 按主题上色，ADR-73），但**不设 `Modal`**：终端与面板还点得到，两扇窗能同时开（`ui.state` 的 `windows` 报出全部）。桌面的 ✕ 与页面的 `Esc` 都落到 `Actions.CloseSurface(ui.Surface)`，app 那边落到 `closeFormWindow`；`formSpec.closed` 因此成了「没人按按钮就关窗」唯一的兜底处（设置窗在它里面 `RestoreSettings`）。**窗口在 = 开着**：状态只是镜像，关窗事件（`OnClosed`）负责把 flag 抹掉，所以不存在「关了窗还留着卡」。真正模态的只剩问一句的卡（密码/主机键、保管库、重命名、结束进程、命令面板），它们仍画在主窗口上（`view.go` 的 `overlayDialog()` 决定谁拿键盘）。

- **新建会话窗口只给能用的页**（`internal/ui/dialogs.go` 的 `pages`）：左树只有「会话」「终端」「SSH」三项，`dialogPage` 按 `NewSection` 分派（`session` → 协议页，`terminal` → `terminalFields`，`ssh` → `algorithmFields`）；终端页只有 TERM 一个字段（`ptyTerm` 把它交给 `RequestPty`，空则 `xterm-256color`），`System`/`Charset` 还在 `hosts.json` 里但**不再显示**——没有任何代码读它们；终端页只对 SSH 显示（`hasTerminal`），SSH 算法页只对 SSH 显示，切到 shell/telnet/串口时 `ChooseTab` 把人送回会话页。
  五个协议页本身都在 `internal/ui/dialogs_pages.go`：`shellPage`（程序/参数/目录）、`sshPage`（名称/主机/端口/颜色/分组/标签/描述/SFTP/隧道/凭据，telnet 复用但只留名称/主机/端口/颜色/分组/标签/描述 + 明文提示）、`serialPage`、`tcpPage`。

- **主机框吃 ssh 的地址写法**：`internal/app/address.go` 的 `parseAddress` 认 `host`、`user@host`、`host:port`、`user@host:port`、`[::1]:22`（裸 IPv6 也行），`mergeAddress` 把它与旁边「用户名」「端口」两个框合并——**两边都写了不同的答案就报错**（`conflict`，落在 host 字段上），而不是静默挑一个；`host:abc` 这种端口不是数字的也在里拦下，否则要一路走到 getaddrinfo 才以「database lookup」失败（用户报过主机框里填 `user@frp.example:27839`）。非 SSH 页没有账号字段，带 `@` 直接报错。同一套解析给四处入口用：对话框的 `formAddress`、工具 `hosts.add` 的 `host`、启动参数 `-host`、`~/.ssh/config` 的 ProxyJump（`sshconfig.go` 的 `jumpHost`）。旧版本的 `hosts.json` 里可能就整条躺在 `host` 上（用户当时就是这么存的），所以 `newApp`（`internal/app/run.go`）读完文件先走一遍 `healed`：能当地址读的就拆开，文件里已有的哪个值优先——文件不是表单，没人可问，半对的也比打不开的行强。

- **表单只表达用户改的字段，其余在整条替换时继承**（ADR-79）：连接窗的保存是 `formOfHost` → 用户改 → `hostFromForm` → `saveHost`，而 `saveHost` 是整条替换（`a.Hosts[a.Edit] = h` 或按 id 落在旧行上），所以表单没有的字段必须是零值以外的东西：`internal/app/actions_form.go` 的 `keepRow(h, old)` 从 `a.Edit` 那一行继承 `Admin`/`Discovered`/`Hidden`/`Shell`（窗口自己的记录，加上 ADR-42 之前那种只写 shell 名的行），`internal/app/snippets.go` 的 `hostForwards` 只 trim `Listen`/`To`、整条原样留下（`Name`/`SOCKS`/`Remote`/`Auto`；SOCKS 的行没有目标地址，判空只要求监听那半）。`ui.Form` 不因此加字段——它从来不是主机的一份拷贝，是用户能改的那些。回归测试 `internal/app/form_test.go`。
- **保存与连接是两颗按钮**（ADR-85）：连接窗底部 `[取消] [仅保存] [保存并连接]`，`internal/ui/dialogs.go` 的 `dialogFooter` 按 `st.Edit >= 0` 换主按钮（新建时「保存并连接」是主按钮，编辑时「仅保存」是主按钮）；`internal/app/actions_form.go` 的 `SaveForm` 与 `Submit` 共用 `saveFormHost()`，前者只写 `hosts.json` 并关窗，后者再 `Connect`。`form.submit` 仍是「保存并连接」，新增的 `form.save` 是「仅保存」。

- **「关于」卡片是主窗口里的 Modal**（`internal/ui/about.go` 的 `aboutDialog`，ADR-30）：内容是 app 填好的 `ui.About`（`internal/app/about.go` 的 `about()`），`State.About` 是 `*About`，nil 就是关着；空字段不画成空行（不在 checkout 里构建就没有「提交」那一行，日志设置关着就没有「会话日志」），路径单独一行 `Wrap()`。提交号来自 `debug.ReadBuildInfo()` 的 `vcs.revision`——构建走 `go tool mygo build`，没有 ldflags 注入，`vcs.modified` 时补 `-dirty`。「打开项目主页」走 `Actions.OpenProjectPage`（`internal/app/about.go` 的 `openPage` 钉的是 `mygo.Shell.OpenExternal`——`OpenPath` 会把 URL 当路径转成 file URI，见 `docs/mygo.md` 第 17 条），打不开把原因写回 `About.Note` 用 `t.Danger` 画。终端那一行由 mygo 报事实（`internal/app/console_windows.go` 读 `terminal.ConPTY()` 的 `{Path, Reason}`）：随程序带了 conpty.dll 就写「随程序带的 ConPTY」并把 dll 路径单独列一行（`ui.About` 的 `Console` 非空才画），否则写「系统自带的 ConPTY」。发行包带的是前者：`resources/windows-amd64/conpty/` 里的 `conpty.dll`、`OpenConsole.exe` 与 `ConPTY-LICENSE.txt` 解到 exe 旁的 `conpty\`，`useBundledConPTY()` 在 `Run` 第一句把 `MYGO_CONPTY` 指过去（已有值不碰）；那个目录删掉就退回后者（ADR-32）。「关于」只有这一处，设置页没有关于段（ADR-31）。`运行方式` 那一行读 `store.Portable()`：exe 旁有 `data` 目录就是便携版（ADR-33）。

### 指针与滚轮

- **指针与滚轮**（`settings.json` 的 `copyOnSelect`/`rightClick`/`scrollback`，设置→常规→终端的四行与三行）：`copyOnSelect` 让选中即复制（`Options.CopyOnSelect = CopyOnSelectClipboard`）；`rightClick` 是 `menu`（缺省）、`paste`、`copy`、`copyOrPaste`，由 `internal/app/termclick.go` 的 `rightClickOf` 翻成 `terminal.RightClick*`；`scrollback` 是保留多少 MB 输出（0 用库自己的 10 MB，`opts.Scrollback = mb << 20`）。
  三者都在 `buildTerm` 里落到新终端，**已经开着的不会换**（`applyLook` 只换字体与配色）。工具 `settings.get/set` 的 `copy_on_select`/`right_click`/`scrollback`（右键名与 0–100 MB 都校验）。

### 会话日志

- **会话日志是会话的，不是设置的**（ADR-71）：`internal/session/log.go` 的 `Log`（`Keep(f, path)`/`Stop()`/`Writing()`/`Path()`/`Write()`，71 行）挂在 `Session.Log` 上，`internal/app/log.go` 的 `logConn` 只往它写，`Read` 读到多少写多少、没文件时 `Write` 丢字节也不报错；所以运行中的会话能开关日志，终端不用知道。`Close()` 与 `logConn.Close()` 都 `Stop()`。
- **什么时候开**：`Settings.Log`/`LogDir`（`settings.json` 的 `log`/`logDir`，目录空则 `DataDir()/logs`）开着时，`buildTerm` 把 `opts.Conn` 包一层 `logConn`（在 relay 外面：触发器写回去的那一行是打给服务器的，不进文件）并 `sessionLog(s, conn)` 建文件；菜单的「开始记录」走同一个 `startLog(s)`，所以两处说法一致。文件名是 `logFileName(session.Key())`——非字母数字换成 `-`、后面接 `yyyymmdd-hhmmss.log`，同一主机的第二个会话不会覆盖第一个。
  **本地 shell 不记**：它的程序没有可读的管道（`Options.Command`），只有 `Conn` 才有字节可看——`sessionLog(s, conn)` 在 `conn == nil` 时直接答 nil，别把空连接包成非 nil 的 `logConn`：mygo 会当真去读，`Reader` 当场空指针崩溃（2026-12-01 修）。设置页的「日志」卡、`settings.get/set` 的 `log`/`log_dir` 与菜单的三条（开始记录 / 停止记录 / 打开日志文件夹，后者 `logFolder` 建好后 `mygo.Shell.OpenPath`）是入口。

## 落盘与保管库

- 落盘：`%AppData%\sshterm\hosts.json`（`internal/store/config.go`）、`settings.json`（`internal/store/settings.go`）、`workspace.json`（`internal/store/workspace.go`）、`snippets.json`、`triggers.json`、`history.json`、`window-state.json`（mygo 的窗口位置/大小）；密码不开保管库时按平台封装：Windows 走 DPAPI（`internal/store/secret_windows.go`），其余走 AES-GCM + 数据目录里的 `secret.key`（`internal/store/secret_other.go`，ADR-65），文件都是 0600。路径与 JSON 读写全走 `internal/store/file.go` 的 `dataPath`/`readJSON`/`writeJSON`（缺文件不算错，写时 0700/0600 + 缩进）。
- **mygo 自己那两份也归数据目录**（ADR-41）：`locale`（`SetLocale` 记下的语言）与 `window-state.json` 默认落在 mygo 的 `PathUserData`，也就是 `UserConfigDir()/sshterm`；`internal/app/run.go` 的 `Run` 在拿单实例锁之前判 `store.Portable()`，是便携版就用 `setMygoPaths` 调 `mygo.App.SetPath(mygo.PathUserData, DataDir())` 与 `SetPath(mygo.PathLogs, DataDir()/logs)`，所以便携版连语言和窗口位置一起搬走。安装版什么都不动。

- **保管库**（`internal/app/vault.go` + `internal/store/vault.go`）：`settings.Vault` 开着时密码用 scrypt(1<<15,8,1) + AES-GCM 封装成 `vault1:<base64 salt|nonce|ct>`，主密码只在内存（`App.vault`，`vaultMu` 保护）且从不落盘；读密码一律走 `a.secretOf(h)`（锁定时返回空 → 连接会问密码），写密码走 `a.sealSecret`/`KeepPassword`。**换主密码必须先把所有密码用旧密码读进内存再换**（`SetVault` 里的 `plain []string`），否则新密码解不开旧封装、静默保留旧 seal。
