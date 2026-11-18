# 架构与不变量

## 这是什么

Go + [mygo](https://github.com/egoist/mygo) v0.8.3 的原生窗口 SSH 客户端；终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt）；无 webview、无 cgo。模块名 `sshterm`，Go 1.27.3。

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

- **每个窗格都有 1px 的框**（`internal/ui/view.go` 的 `paneView`）：边框是 `t.Border`，多于一个窗格时聚焦的那格用 `t.Accent`，否则两格并排看着像一格宽的终端。

- 窗格矩形由 `SplitPercent(&node.Ratio, …)` 画（`internal/ui/view.go` 的 `nodeView`），**比率指针就是存盘值**：拖动分隔线等于改工作区。

- `Set.Split` 分割**聚焦**的窗格（`SplitOf` 指定一个），新窗格拿到焦点；`App.Split/SplitOf` 随后用 `cloneInto` 在里头**再开一个前台会话的 tab**（同一个 host 重新拨号 / 同一个本地 shell），所以分割出来的窗格不会是空的——照着 NyaTerm 的"上下分屏（复制当前会话）"。`ClosePane/Unsplit` 把它的 tab 交给占位的窗格，最后一格不关。

- **没有 tab 的窗格会自动消失**：`App.afterClose`（每个关闭路径都走它）调 `Set.PrunePanes`，把空窗格从 `Layout` 里摘掉、让位给有内容的窗格；`Pane.fresh`（`Split` 置位、第一个 tab 清掉）是唯一的例外，否则刚分割出来的窗格会立刻被删。恢复工作区（`RestoreWorkspace`）末尾也 prune 一次：entry 全没了的窗格不值得恢复。

- 工作区（`%AppData%\sshterm\workspace.json`，`internal/store/workspace.go`）只存形状与每个窗格的入口 id，**不存会话本身**；恢复时 `Session.Pane` 指明 tab 回哪个窗格（`App.openInto` → `startLocal`/`startShell`/`ConnectInto`）。

### 标签页

- 一个面板入口可以有多个 tab：`Session.ID()` 是入口（写 settings、面板高亮），`Session.Key()` 是 tab 自己（`id`、`id#2`…）。`Set.Find/ShowKey/CloseKey` 认 key，`FindProfile/Show/CloseID` 认入口；**单击只选中**（`State.Selected`，不动 tab；指针离开该行后灰底即清），**双击才开**（`OpenNew`/`ConnectNew`）。tab 条超出宽度时用 `ScrollHorizontal` 滚：`TrackScroll` 记位置，滚轮横向滚，当前 tab 变化时 `ScrollIntoView` 露出来（`internal/ui/tabs.go` 的 `tabStrip`）。

- **标签可以拖着换位**：`tab()` 上挂 `tab.Drag(tabDrag{pi, ti})`，落在别的标签上时 `myui.Drop[tabDrag]` 触发 `Act.MoveTab(pi, from, to)`，拖动中在目标标签左侧画一条 2px 的 accent（`DrawOver` + `Painter.Fill`）；`internal/app/panes.go` 的 `MoveTab` 换完位再把 `Current` 指回原来那页——拖标签不等于切到它。
**标签条是方角的分段**（`internal/ui/tabs.go` 的 `tabStrip` 34 高 + `tab`）：每段「（多开的入口才有）序号 + 颜色点 + 图标 + 标题」，段之间 1px `t.Border` 竖线；当前页用 `t.Background` 抬起来、顶上压 2px `t.Accent` 线（`BorderWidth(2,0,0,0)`）；标签最大 260 宽（`MaxWidth`，长标题截断）；**每页都留出 ✕ 的位置，非当前页非悬停时 `Opacity(0)` 淡出**（不是不画——画了就消失会让悬停时整条标签变宽，DGopher 也这么做）；
  **中键关页**（`tab.HandleInput`，`Kind == InputPointerDown && Button == 2`，按下即 `CloseTab`）；`Ctrl+Tab` / `Ctrl+Shift+Tab` 走 `tabBy(±1)`（`internal/ui/tabs.go`，在该窗格内循环）；标签页菜单里还有「关闭其他标签页」（`Act.CloseOthers(pi, keep)`）与「关闭右侧标签页」（`Act.CloseRight(pi, from)`，`internal/app/panes.go`）；
  条右端是 `+`（新建连接）与 `▾`（`list.Menu`，列出该窗格全部 tab，选中即 `st.Tabs.Focus = i; p.Current = j`）。

- **重连看得见**：三次退避（2s/5s/10s）期间 `Session.SetRetrying(n)` 让标签页多一颗 ` ↻`、标题栏写「重连中（n） — 名字」（`internal/ui/chrome.go` 的 `TitleText` 先看 `Retrying()`，再走 `nameOf`），连上时 `revive` 清 0，放弃时 `dialDone` 也清。

- **右键一个会话标签页**（`tab.ContextMenu`，不是 `Menu`）弹出那份菜单：重连 / 清屏 / 复制地址 / 标签页颜色（`tabColors` 子菜单，写回 hosts.json，`Act.TabColor`）/ 分屏（左右、上下）/ 取消分屏 / 广播输入（`State.Broadcast` 的复选框）/ 关闭标签页 / 关闭所有标签页。
  **右边的动作栏已删除**（`internal/ui/rail.go` 的 `actions` 只剩一行注释）：它只知道"前台那个"，而菜单知道自己点在哪个 tab 上——菜单回调先 `focusTab()` 把 `Tabs.Focus` 与 `pane.Current` 设过去，再调只认前台会话的 `Act.Reconnect/ClearScreen/Split`。
  **「视图」菜单是三条**：`{label: T("Panel"), sub: st.panelMenu()}`、`{label: T("Theme"), sub: st.themeMenu()}` 与 `{label: T("Terminal theme"), sub: st.terminalMenu()}`（`internal/ui/menu.go`）——窗口与终端各挑各的，互不牵连。
  子菜单由 `panelMenu()`（`internal/ui/menu.go`）生成，只有三段：`panelViews`（`internal/ui/menu.go`，七项 `ViewHosts…ViewTransfers` 的**复选框**，`checked: !RailOff[view]`——**勾表示这个视图在左轨上有按钮**，默认全勾；取消勾选 = `RailOff[view] = true`，那条坞里若有它就一并拿掉，**指向它的轨道按钮随之消失**；重新勾上 = `RailOff[view] = false` + `railOpens(view)`，顺带 `Act.OpenPath`/`Act.RefreshHistory`）；
    **三个不是视图的轨道按钮**（同样的复选框：`新建连接…`/`本地终端`/`设置…`，`RailOff[railNewConnection]`/`railLocalShell`/`railSettings`，勾/取消只增减轨道按钮）；与最后一条 `Reset active layout`（清空 `RailOff` 与 `RailSide` 再 `putPanel("left", ViewHosts)`）。
  **四个边不再列在这里**（用户原话：那不是面板的位置），它们仍在轨道右键的「移动至」、面板 `…` 菜单与 `panel.dock` 工具里。**菜单栏第一个是「会话」**（原「文件」）：`Preferences ▸ Settings` 打开设置页，再一条 `Quit`（`menuItems` 的 `case 0`；`MenuName()` 也答 `"Session"`，`menu.open` 的 `name` 认 `session` 与旧名 `file`）。
  **子菜单的画法**（`internal/ui/menu.go` 的 `menuBeside`）：它是**主面板的兄弟**，用 `Absolute().Left/Top` 按 `beside.Bounds()`（上一帧的窗口 DIP 坐标）摆到条目右侧。**不能**把它放进主面板的 `Children`，也不能用 `AttachTo`：嵌套的 overlay 只在自己那个矩形里收按下事件，子菜单的行走不到，点了没反应（踩过）。
  代价是按下时它"在面板外"，所以 `PressedOutside()` 的判断要带上 `&& !st.MenuSubHover`（上一帧指针在子菜单里就不算外面）；`st.MenuSub` 是子菜单属于哪个条目、`st.MenuSubHover` 是上一帧指针在不在里面，**别在子菜单行里复用 `MenuSub` 存高亮**（会互相覆盖，踩过）。

### 轨道与面板

- **每颗轨道按钮自己选一个停靠位**：`State.RailSide [railButtonCount]string`（空 = `left`，另一个是 `right`），`railSideOf(slot)` 读、`setRailSide(slot, side)` 写、`PutRail(view, side)` 给工具用；`internal/ui/view.go` 的 `railAndBody` 左右各画一条竖轨，`dockColumn(c, side)` 画这条坞（NyaTerm 的口径：活动栏 40 + 两侧坞，见 `docs/ui-shell.md`）。
  **一条坞是一叠视图**：`State.DockLeft`/`DockRight []int`（栈，先入的在上），`internal/ui/panels.go` 的 `putPanel/takePanel/dropPanel` 是唯一写入口，视图只能出现在一条坞里（`putPanel` 先 `takePanel`）。`PanelOpen`/`PanelView`/`PanelDock` 只是摘要（有没有开、最后开的那个视图、它在哪一侧），每帧开头 `view()` 调 `SyncPanels()` 把老的 `PanelOpen/PanelView` 折成栈。坞宽是 `State.DockLWidth`/`DockRWidth`（`dockWidth(side)` 读、`ui.ClampDockWidth` 夹，左 160–720、右 200–720，默认 240/320），`dockHandle` 是 5px 拖柄（拖时 `Act.ResizeDock`，松手 `RememberUI`，双击 `Act.ResetDock`）。
  工具 `panel.show {view, side, open}`、`panel.dock {view, side}` 的 `side` 只认 `left`/`right`（`ui.DockName` 把 `left-top` 这类老名字折到它所在的那侧）；`ui.docks` 里的两条列表随 `ui.dockLeft`/`ui.dockRight` 与两个宽度落盘。

- **轨道按钮的右键**：`internal/ui/rail.go` 的 `railButtonOf` → `railMenu(m, slot, view, name)`：视图按钮有「移动至 ▸」（`left`/`right`，见 `internal/ui/panels.go` 的 `dockSides`，那是这两个名字的单一来源）与「隐藏 \"名称\"」（置 `RailOff[slot]`，若那条坞里正显示它就连它一起收），所有按钮最后一条是「显示工具名称」（勾上 `State.RailLabels`：按钮下方写名字、竖条 40 → 92 宽；落在 `settings.json` 的 `ui.labels`）。工具 `panel.labels {on}`。

- **面板的位置是它那条坞**：`State.DockLeft`/`DockRight` 是两条栈，`PanelDock` 只是最后开的那个视图所在的一侧，`RailSide` 决定按钮在哪一侧。老 settings 的 `ui.panels`（四角）不再读，`ui.panelDock` 由 `ui.DockName` 折成左右；`panel.dock` 把**那颗按钮和它的坞**一起搬（`PutRail`），轨道右键的「移动至」与面板 `…` 菜单改同一件事。

mygo 的 `ContextMenu` 是**原生弹出菜单**，`ui.capture` 截不到（要 `SetProcessDPIAware` 后全屏抓图，或用 `myui.NewTester(...).RightClick(...)` + `Menu()` 验标签）。**左轨只剩视图按钮 + 新建 + 本地 shell + 齿轮**：分屏与广播都从轨道上删掉了（分屏与广播都在标签页右键菜单，`sessions.broadcast` 也还在），因为它们作用于"前台那个"而不是面板。
  视图按钮是 `st.railView`（`internal/ui/rail.go`，包一层 `st.viewButton`）：`State.RailOff[view]` 为真的视图**不画按钮**；非视图的三个按钮走 `st.railSlot(c, railNewConnection|railLocalShell|railSettings, …)`（`internal/ui/rail.go`，槽位常量在 `internal/ui/rail.go`，`railButtonCount = panelViewCount + 3`），同样受 `RailOff` 管。
  「视图 → 面板」里取消勾选就是置这一位（视图同时关掉面板），勾回来则恢复按钮并把面板开在该视图，`Reset active layout` 清空整个数组、面板回到 hosts/左侧。`RailOff` 随 `settings.json` 的 `ui.rail` 落盘（`Act.RememberUI()`，关窗与每次控制工具调用后补写）。

### 面板里的列表

- **会话树是嵌套的**：`Host.Group` 用 `>` 分层（`prod>web`）。`ui.GroupPath` 切开、`ui.groupTree` 建树、`internal/ui/panel.go` 的 `groupRows` 递归画；组行的 key 是完整路径（`group:prod>web`），`State.Collapsed` 也按这个 key 记，组右侧的数字是子树里的 host 总数（`groupNode.Count`）。深度只影响缩进（组行 `PaddingStart(8+14*depth)`、host 行再 +4）。

- **面板的主机列表每帧都要，但不是每帧都算**：`internal/ui/ui_hosts.go` 的 `HostsIn` 把过滤+排序的结果留在
  `State.hostsCache`，键是 `Query` + `SortBy` + 主机台数 + `hostsSeq`；主机个数变了它自己会发现（`+`/删除/导入），
  改名、移组、换颜色这种个数不变的要 `State.InvalidateHosts()`（`internal/app/actions.go` 的 `MoveHost`/`TabColor`/`Ungroup`
  与 `internal/app/actions_form.go` 的 `saveHost` 都调了）。返回的那一份是缓存本身，**调用方不许改**。

- **未分组的 host 只能画一次**：`internal/ui/panel.go` 的 `hostTree` 先 `tree.Hosts = nil` 再 `groupRows(tree)`，因为 `groupRows` 末尾会把根节点的 host 也画一遍，而 `hostTree` 自己还要在 `Ungrouped` 标题下画它们（先前就是重复两行）。`internal/ui/panel_test.go` 的 `TestHostRowsAreNotDoubled` 管着这条。

- **每一行都自带右键菜单，形状完全一样**（`internal/ui/panel.go`）：所有「能打开东西的行」——保存的 host `hostRow`（**本地终端也是它**：三台壳主机由 `seedShellHosts` 写进 `hosts.json`）与会话视图的标签页 `sessionList`——都走同一个 `rowMenu(m, rowActions{…})`，固定五项 **打开 / 新建标签页 / 编辑… / 移动至 ▸ / 删除**；行办不到的那条用 `Disabled(true)` 灰着而不是消失（会话行的删除 = 关闭标签页），所以菜单不会换个行就换形状（用户连问两次「为什么右键会不一样」，第一次是内置组没有菜单、右键落到面板的 `New session` 上）。
  **组行**（`groupRow`，包括「未分组」`key == ""`）是另一类，固定两项 **新建连接在这个组里 / 解散分组**，「未分组」的「解散分组」灰着。窗口**不再自己画一组壳**（老的 `shellGroup`/`localRow`/`shellRow` 已删）：用户问「上面的为什么不能删除」，所以三台壳主机会落盘成普通 host、躺在 `Shell` 组里，改名/移动/删除与服务器一致（`seedShellHosts`，第一次运行时写一次；`hosts.json` 里已有任一 `protocol: "shell"` 就不再写，删掉的终端不会自己回来）。
  面板下方的空白右键只有两条：`New session` 与 `Import from ~/.ssh/config`（`internal/app/sshconfig.go` 的 `sshAliases`/`sshImport`：别名当名字、HostName/User/Port/IdentityFile 照 ssh 的取值，通配符模式不算主机，已有按 `Host.ID()` 去重；工具 `hosts.import` 同样只补缺的）。
  文件 / 片段 / 触发器 / 历史四个视图的行也各有菜单（`internal/ui/files.go` 的 `fileRows`、`internal/ui/snippets.go`、`internal/ui/triggers.go`、`internal/ui/history.go`）：文件行 `Open`/`Download…`/`Upload…`（本地文件时前两条灰着），片段行 `Run`/`-`/`Delete`，触发器行 `Delete`，历史行 `Run`；没有一个视图的行会落到面板的容器菜单上。

### 设置与会话设置卡

- **设置与会话设置都是窗格区里的卡，面板留在旁边**：`State.SettingsOpen` 或 `SessionOpen` 时 `internal/ui/view.go` 的 `body()` 照常摆面板，只把 `st.panesView(c)` 换成 `st.work(c)`——它画**同一条会话标签条**（`tabStrip(c, st.Tabs.Focus, func(){ st.settingsTab(c) }, func(){ st.sessionTab(c) })`，`tabStrip` 的 `extra ...func()` 在末位补卡）再加 `settingsPage`/`sessionPage`。
  **早先的写法是整窗替换**，一开设置面板就被挤掉、回来时是「已保存的连接」，用户报过。
  两张卡各自有 `internal/ui/settings.go` 的 `settingsTab` 与 `internal/ui/session.go` 的 `sessionTab`（序号 = 该窗格标签数 + 1（+2）、图标、✕；前台的卡是底色 + 顶部 2px accent，✕ 只在前台或悬停时画），点另一张卡的标签就切过去（`settingsTab` 点一下 `SessionOpen=false; SettingsOpen=true`，`sessionTab` 反之）；`tab()` 的 `sel` 带 `!st.SettingsOpen`，所以两张卡在前时会话卡都不亮，点任一会话卡就 `SettingsOpen = false` 并 `focusTab()`。
  工具：`settings.open`（可带 `section`）/`settings.close`/`session.settings`（`open:false` 关）。页面左栏是 `settingsSections`（General/Panel/Security/About），右边是卡片 + 底部「取消/应用/确定」。页面边用边写 `State.Settings`，所以打开时把副本存进 `State.SettingsBefore`，**取消 = 把副本放回去**（语言变了还要 `SetLang` 回退）；标签的 ✕ 与页头「关闭」都是保留（`CloseSettings(true)`），`dialog.close` 走还原路径。管理/关于仍是主窗口里的 Modal 卡片。
  **常规页有六张卡**：启动、语言、**主题**（`settingsPalette`，`myui.Select` 宽 220，选项是 `Default` + 全部主题名，按标签反查 key）、重连、**终端**（`internal/ui/settings.go` 的 `settingsGeneral`：`Font` 走 `TextInput`，`FontSize`/`LineHeight` 走 `myui.NumberInput(c, *float64, lo, hi, step)`（9–28 与 0.8–2，步长 1 与 0.05），**终端配色**是 `settingsTermPalette(c)`（`myui.Select` 宽 220：`T("Follow window theme")` + 全部 palette，与 `terminalMenu()` 同一份 labels/keys，回来按标签反查），最后一行的**响铃**是 `Sound`/`Off` 两档，写 `Settings.Bell`（空与 `"sound"` 同义，`"none"` 静音）——`buildTerm` 把 `terminal.Options.OnBell` 接到 `a.Do(...)` 里读 `bellEnabled()`，响时调 `internal/app/bell.go` 的 `ringBell()`（`user32.dll` 的 `MessageBeep`，无 cgo）。
  设置存 `settings.json` 的 `font`/`fontSize`/`lineHeight`/`termTheme`/`bell`，缺省由 `store.LoadSettings` 的 `withDefaults()` 补成 13 与 1（`DefaultFontSize`/`DefaultLineHeight`），所以 UI 永远拿到真值、不用哨兵值。
  `internal/app/conn.go` 的 `termLook()` 把它们变成 `terminal.Font`/`Theme`（`a.Dark` 跟着窗口，`termTheme` 覆盖）；`App.applyLook()` 在每次 `SaveSettings` 之后对**已开**的终端调 `SetFont`/`SetTheme`——`session.Terminal` 接口没有这两个方法，所以按 `lookSetter` 接口类型断言（`internal/app/actions.go`），否则要给每个假 Terminal 补两个方法。

### 主题

- **窗口主题**（`internal/ui/themes.go`）：`视图 → 主题 ▸` 与「设置 → 主题」卡的同一条列表——`families()` 九个家族（Dracula/Nord/Solarized/Gruvbox/Tokyo Night/One Dark/Rosé Pine/Catppuccin/GitHub），每家在菜单里是**三行**（`<名字> 深色` / `<名字> 浅色` / `<名字> 跟随系统`，key 如 `dracula-dark`/`-light`/`-auto`，前两行把明暗写进名字，第三行跟着系统明暗走），外加首行 `Default`（空串 = mygo 自己那套，也跟着系统）。
  **「跟随系统」读的是 Windows 自己的设置**：`store.SystemDarkMode()`（`internal/store/dark_windows.go`，advapi32 的 `RegGetValueW` 读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` 的 `AppsUseLightTheme`，0 = 深色，答案缓存 2 秒），`windowTheme(dark bool)` 按它选 `-dark`/`-light`；UI 里是包变量 `systemDark = store.SystemDarkMode`（测试可替换），`ui.SystemDark()` 给终端用。
  标题栏右侧还有一颗 `themeButton`（`internal/ui/chrome.go`，一颗 accent 圆点 + 当前主题名），点开就是同一份 `themeMenu()`（`fillMenu` 转成原生菜单），换主题不用进菜单条。
  `recolor(base, ink)` 拷一份 `myui.DarkTheme()/LightTheme()` 再盖 `Background/Surface/Border/Text/TextMuted/Accent/AccentText`，其余由 `Color.Mix`/`Color.Alpha` 派生（`SurfaceHover`=surface 混 7% text、`Selection`=accent 26%）；`view()` 开头 `if th := st.windowTheme(); th != nil { c.SetTheme(th) }`——**必须第一句**，下面的控件都从 `c.Theme()` 取色。
  选它走 `Act.Palette(name)`（`internal/app/actions.go`，写 `Settings.Palette` + `SaveSettings`），存 `settings.json` 的 `palette`；`settings.get/set` 认 `palette`，`settings.get` 还答 `palette_label` 与 `palettes`（`ui.PaletteNames()`，首项是空串）。
  **终端默认跟着窗口主题，但可以另外选**：`ui.TerminalThemeFor(key, dark)` 把同一套 `ink` 变成 `terminal.Theme`（背景/前景取自 `ink`，光标用 accent，选择用 muted，16 色来自同文件里的 `ansi` 表——每个家族深/浅各一组）。
  `termLook()` 的优先级是 **`Settings.TermPalette`（`视图 → 终端主题 ▸`，首项「跟随窗口主题」= 空串）→ `Settings.TermTheme` 的三档（`dark`/`light`，老的显式覆盖）→ 窗口的 `Palette`**，都没有才用 mygo 自带；`Act.Palette()` 与 `Act.TerminalPalette()` 末尾都调 `applyLook()`，已开的终端立刻换色（所以不会再出现「窗口深色、终端白底」）。
  两条菜单共用 `palettes()`：`themeMenu()` 管窗口、`terminalMenu()` 管终端，互不牵连；`settings.json` 里分别存 `palette` 与 `termPalette`，`settings.get/set` 也都认（get 还答 `palette_label`/`term_palette_label`/`palettes`）。

### 界面配置落盘

- **界面配置会落盘**（`internal/store/settings.go` 的 `UI`，`settings.json` 的 `ui`）：`Dock`（`ui.DockName` 认的名字）、`PanelOpen *bool`（nil = 开着）、`PanelView`（`ui.ViewName`：hosts/sessions/files/snippets/triggers/history）、`Rail`（关掉的轨道槽位名，`ui.RailSlotName`：new-connection/local-shell/settings）。
  写入点：`App.RememberUI()`（在 `onUI` 每次工具调用之后、`onClosed` 里各一次，`sameChrome` 比过相同就跳过），UI 侧的轨道/菜单/设置改动在改完之后调 `st.rememberChrome()`（`internal/ui/rail.go`，内部就是 `st.Act.RememberUI()`）；启动时 `newApp` 回灌（`ui.DockName`/`ui.ParseView`/`ui.RailSlotFromName`），`up()` 末尾若恢复的是文件视图且还没有会话，就等 `startup()` 开出会话后再 `OpenPath("")` 列 home。

### 查找与命令面板

- **终端内查找**（`internal/ui/view.go` 的 `findBar`/`closeFind`）：`Ctrl+F` 打开（只对聚焦窗格里那个 `*terminal.Terminal`），`Esc` 或 ✕ 收起；`State.FindOpen/FindQuery/FindText` 三字段，**`FindQuery != FindText` 时才调 `term.Search(FindQuery)`**（终端按帧推进、选中项滚到中间、`Theme.Search`/`SearchSelected` 是它的高亮），条上显示 `Selected / Total`（没选中时只显示总数）、`Searching` 时数字带省略号、无命中显示 `No match`；字段用 `box.Bind(&st.SearchField)`（`myui.Handle`），并且 `HasSearchField = true` 让 `takeKeys()` 把键盘让给它。
  工具 `sessions.find {id, text, step: next|previous|end}` 也能驱动，且会把 `FindOpen` 打开（`step: end` 关）。

- **命令面板**（`internal/ui/palette.go`）：Ctrl+Shift+P 或「帮助 → 命令面板…」打开，`State.PaletteOpen/PaletteQuery/PaletteAt` 三字段；`commands()` 是唯一的命令表（新建连接、本地终端、设置、六个视图、左右/上下分屏、取消分屏、广播、重连、清屏、关闭标签页/全部），每条带 `group`（Session/Application/View/Window），列表里每组第一行上面画一条小号灰字组名；`paletteHits()` 按 `strings.ToLower` 子串过滤，面板用 `myui.Modal` + `listRow` 画 `paletteRows = 8` 行，**选中的项永远在窗口内**（`start = PaletteAt - paletteRows + 1` 起画），箭头走 `c.OnShortcut(0, KeyUp/KeyDown)` 且能走满整张表、回车走输入框的 `OnSubmit`、运行前先关面板。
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

- **重连只在 `conn.wait()` 报错时发生**（`internal/app/redial.go` 的 `dropped`）：`sess.Wait()` 对用户 `exit` 回答 nil，对断线回答 error；`OnExit` 的退出码分不出来，别在那里下判断。重连**复用同一个 tab**（`buildTerm` 而非 `start`，`Session.Revive()` 清 dead 并把 `redials` 加一），三次后放弃；`App.redialing` 保证同一个会话同时只有一条拨号循环（nil map 直接写会 panic，先懒初始化）。

- **SSH 算法按主机给**：`Host.Kex`/`Mac`/`Cipher`/`HostKey` 是逗号分隔的算法名（`hosts.json` 的 `kex`/`mac`/`cipher`/`hostKey`），`internal/app/ssh.go` 的 `algorithmList` 切开、`dialClient` 里填进 `ssh.ClientConfig` 的 `Config.KeyExchanges`/`Ciphers`/`MACs` 与 `HostKeyAlgorithms`；**提交时用 `checkAlgorithms` 对 `ssh.SupportedAlgorithms()` 校验**，因为库对不认识的算法是静默丢弃、握手只报「没有共同算法」。
  校验失败走 `failForm`，它会把对话框切到字段所在的页（`sectionOf`），否则错误写在没人看的页上（踩过）。`hosts.add`/`form.fill`/`settings` 工具与 `hostView` 都认 `kex`/`mac`/`cipher`/`host_key`。

### 端口转发（ADR-15）

- **配置在 host 上，事实在 forwarder 上**：`store.Forward{Listen, To, SOCKS, Remote}` 是 `hosts.json` 里那份请求；`internal/app/forward.go` 的 `forwarder` 是这一次会话里的事实（`ln`、`since`、`code`/`err`、`failed` 计数）。`a.forwards` 按 `*session.Session` 分组，会话关时 `stopForwards` 一并关。
- **三个方向**：`Remote` 为假时本机 `net.Listen`，每条连接 `client.Dial` 过去（`spec.SOCKS` 时改成每条连接读 SOCKS5 的 CONNECT，`socksTarget`/`socksAddr`，无认证、不做 UDP）；`Remote` 为真时反过来：`client.Listen` 让服务器监听，每条回来的连接由 `toLocal` 从本机拨 `spec.To`。SOCKS 与 `Remote` 互斥（代理只在本机监听）。
- **开不了不丢**：`startForward` 把失败的 forwarder 也留在表里，带 `code`（`E_PORT_IN_USE`/`E_LISTEN_DENIED`/`E_FORWARD_DENIED`）与原文，`forwards.list` 因此能回答「为什么没开」；连接目标失败记 `E_TARGET_UNREACHABLE` 并累加 `failed`，端口不会因此被收回。
- **配置与运行时分开的代价**：`forwards.delete` 关掉的是配置（下次拨号不再开），`forwards.stop` 只关这一次的运行时、配置保留，`forwards.start` 再在现有会话上开一个。`resyncForwards` 把新配置推给该 host 已连的会话并重开，所以改完立即生效。

### 广播、触发器、历史

- **广播**（`internal/app/relay.go`）：`buildTerm` 把连接包成 `relayConn`（`raw` 是原连接），`Write` 先写 raw、再 `recordInput` 记历史、再在 `State.Broadcast` 时 `relay` 给每个窗格**当前**的会话（隐藏 tab 收不到）；`Read` 先 `feedTriggers` 再返回，触发器的模式只在这里看得见。

- **触发器**（`internal/app/triggers.go`）：按 \n 切行的 `lineBuf` 缓存、`ansiRe` 去色、`strings.Contains` 匹配、同一 pattern 每会话 800ms 冷却（否则命令回显与输出各触发一次）。`App.trigMu` 保护 Triggers（读在终端 goroutine），`lineMu` 保护 lineBuf/fired/lastFire；视图只读 `State.Triggers`，由 `syncTriggerView` 复制。

- **历史**（`internal/app/history.go`）：`relayConn.Write` 调 `recordInput`，按 \r/\n 切行、处理退格（0x7f/0x08）、丢掉控制字符、相邻重复不记，每会话留 `historyMax = 500` 行，存 `%AppData%\sshterm\history.json`（按 `Session.ID()` 分组）。面板 `ViewHistory` 显示最新在前，双击 `SendHistory` → `Term.Send(line + "\r")`。

### 文件与传输

- **文件能在窗口里编辑**：文件行的菜单最后一项 `Edit…` → `Act.OpenEditor(path)` → `internal/app/editor.go` 的 `readFile`（`a.Files.Remote && a.Files.Key == s.Key()` 时走 SFTP 客户端，否则 `os.ReadFile`）读进 `State.EditorText`（`EditorSaved` 记读过时的原文），`work()` 里画 `internal/ui/editor.go` 的 `editorCard`：路径条 + 未保存时 `t.Warning` 的「未保存」+ 保存 + ✕，下面是 `myui.TextArea`；`Ctrl+S` 存（`Act.SaveEditor` → `writeFile`），读失败也开卡并红字说原因。
  工具 `files.read`/`files.write`/`files.edit` 是它的自动入口。

- 面板的文件视图跟随聚焦会话：`State.Files.Key` 是会话 key，`view()` 发现它与当前 tab 不同就重新列 home（`internal/ui/view.go`）；列表在 `internal/app/files.go` 的 goroutine 里读（本地 `os.ReadDir`，远端 SFTP），**远端的 SFTP 自己拨一条连接**（ADR-14：`sftpClient` 用 `sshConn.cfg` 再 `dialClient`，连接与 jump 跳存进 `fileConn`/`fileJump`，与终端那条互不牵连）。`files.open` 用的是 `openPath` + `handOffFiles` 两步，无会话、协议不是 ssh 这两条路也照样交视图，不会再白等十秒。面板的 `ViewFiles` 走 `filesView`（自带 `Scroll`）。

- **传输是队列**（`internal/app/transfer.go`）：`State.Transfers` 最老在前、最多 `maxTransfers = 20` 条；`addTransfer` 满了只删 `Ended` 的，在飞的永不丢（取消得找得到）。每条在拷第一个字节前就入队并登记 `App.trStops[id]`（`trMu` 保护），面板的 ✕ 与 `files.cancel` 都调 `App.CancelTransfer(id)` → `context.CancelFunc` → `stopOn` 的下一次读返回 `context.Canceled` → `endTransfer` 标 `Cancelled`、把 `Ended` 置真。`ui.state` 的 `transfer` 仍是最后一条（旧脚本兼容），`transfers` 是全队列。

### 对话框

- 模态对话框是**独立窗口**（`internal/app/app.go` 的 `openDialog`）：`Parent` + `Modal` + `TitleBarHidden` + `HideWindowButtons: true`，所以只有一个 ✕，且用自绘标题栏拖动；`StateKey: "connection-dialog"` 记住位置（能记到屏幕外）。

- **新建会话窗口只给能用的页**（`internal/ui/dialogs.go` 的 `pages`）：左树只有「会话」「终端」「SSH」三项，`dialogPage` 按 `NewSection` 分派（`session` → 协议页，`terminal` → `terminalFields`，`ssh` → `algorithmFields`）；终端页只有 TERM 一个字段（`ptyTerm` 把它交给 `RequestPty`，空则 `xterm-256color`），`System`/`Charset` 还在 `hosts.json` 里但**不再显示**——没有任何代码读它们；终端页只对 SSH 显示（`hasTerminal`），SSH 算法页只对 SSH 显示，切到 shell/telnet/串口时 `ChooseTab` 把人送回会话页。
  五个协议页本身都在 `internal/ui/dialogs_pages.go`：`shellPage`（程序/参数/目录）、`sshPage`（名称/主机/端口/颜色/分组/标签/描述/SFTP/隧道/凭据，telnet 复用但只留名称/主机/端口/颜色/分组/标签/描述 + 明文提示）、`serialPage`、`tcpPage`。

### 指针与滚轮

- **指针与滚轮**（`settings.json` 的 `copyOnSelect`/`rightClick`/`scrollback`，设置→常规→终端的四行与三行）：`copyOnSelect` 让选中即复制（`Options.CopyOnSelect = CopyOnSelectClipboard`）；`rightClick` 是 `menu`（缺省）、`paste`、`copy`、`copyOrPaste`，由 `internal/app/termclick.go` 的 `rightClickOf` 翻成 `terminal.RightClick*`；`scrollback` 是保留多少 MB 输出（0 用库自己的 10 MB，`opts.Scrollback = mb << 20`）。
  三者都在 `buildTerm` 里落到新终端，**已经开着的不会换**（`applyLook` 只换字体与配色）。工具 `settings.get/set` 的 `copy_on_select`/`right_click`/`scrollback`（右键名与 0–100 MB 都校验）。

### 会话日志

- **会话日志**：`Settings.Log`/`LogDir`（`settings.json` 的 `log`/`logDir`，目录空则 `%AppData%\sshterm\logs`）开着时，`buildTerm` 把 `opts.Conn` 再包一层 `internal/app/log.go` 的 `logConn`（在 relay 外面，广播写出去的不再记进来），`Read` 把读到的东西原样追加进文件，`Close` 关文件；文件名是 `logFileName(session.Key())`——非字母数字换成 `-`、后面接 `yyyymmdd-hhmmss.log`，同一主机的第二个会话不会覆盖第一个。
  **本地 shell 不记**：它的程序没有可读的管道（`Options.Command`），只有 `Conn` 才有字节可看。设置页的「日志」卡与 `settings.get/set` 的 `log`/`log_dir` 是入口。

## 落盘与保管库

- 落盘：`%AppData%\sshterm\hosts.json`（`internal/store/config.go`）、`settings.json`（`internal/store/settings.go`）、`workspace.json`（`internal/store/workspace.go`）、`snippets.json`、`triggers.json`、`history.json`、`window-state.json`（mygo 的窗口位置/大小）；密码走 DPAPI（`internal/store/secret_windows.go`），文件 0600。路径与 JSON 读写全走 `internal/store/file.go` 的 `dataPath`/`readJSON`/`writeJSON`（缺文件不算错，写时 0700/0600 + 缩进）。

- **保管库**（`internal/app/vault.go` + `internal/store/vault.go`）：`settings.Vault` 开着时密码用 scrypt(1<<15,8,1) + AES-GCM 封装成 `vault1:<base64 salt|nonce|ct>`，主密码只在内存（`App.vault`，`vaultMu` 保护）且从不落盘；读密码一律走 `a.secretOf(h)`（锁定时返回空 → 连接会问密码），写密码走 `a.sealSecret`/`KeepPassword`。**换主密码必须先把所有密码用旧密码读进内存再换**（`SetVault` 里的 `plain []string`），否则新密码解不开旧封装、静默保留旧 seal。
