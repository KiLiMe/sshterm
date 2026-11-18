# 测试与验证

改 UI / 改结构之后照这一份跑。

## 测试现状

`go test ./...` 绿，**175 个测试、34 个测试文件**：

- `internal/ui/find_test.go`（1 个）：`TestTheFindFieldOutlivesThePass`——连续画三帧并每帧问 `SearchField.FocusWithin(c)`，守的是「`State` 里存 `Element` 会 panic、必须用 `Handle`」。
- **文件搜索窗**：文件视图标题右边的放大镜（或工具 `files.find`）打开一张卡（`internal/ui/searchPanel.go` 的 `searchPanelView`）：两行——查询、要走的目录、类型、✕；「区分大小写 / 包含隐藏 / 搜索」。`Act.RunSearch()`（`internal/app/search.go`）在窗口线程外走目录，把 `[]store.SearchHit{Path,Line,Text}` 交回来；`searchContents` 复用名字搜索的预算（4 层、3000 个文件）并只读 4 MB 以内的文件，`filterTypes` 认 `*`、`*.go`、`*.log`、`*/*.log`、`go`。
  上限 200 行；点一行用编辑器卡打开那个文件。工具：`files.grep {path,query,case,hidden,types}` 直接答结果，`files.find {open,text,path,types,run}` 摆好这张卡。
- **标签可以钉住**：标签页右键「固定标签页 / 取消固定」→ `Act.TogglePin(pi, ti)`（`internal/app/panes.go`）：钉住的排到窗格最前（同类之间保序，前台仍是原来那页），它不会因为别的标签被钉而移动；`CloseOthers`/`CloseRight` 跳过钉住的，`+`/▾ 与拖动的顺序都跟着模型走；钉住的那页标题左边多一个 6×6 accent 小方块。工具 `sessions.pin {id, on}`；钉在内存里，不落盘。
- **标签可以自己起名**：标签页右键「重命名…」→ `Act.OpenRename(key)` → `internal/ui/rename.go` 的 `renameDialog`（360 宽的 Modal，`TextInput` 带 AutoFocus，Enter 保存）→ `Act.SaveRename` 调 `Session.SetName`。
  优先级是 **用户起的名字 → 程序的 OSC 标题（`usefulTitle` 先把「程序自己的路径」丢掉——pwsh 与 cmd 会拿 `C:\\…\\pwsh.exe` 当标题——再 `shortTitle` 截 40 字）→ 主机名**，`TabLabel()` 与 `internal/ui/chrome.go` 的 `TitleText()` 同一条链（清空即回到程序与主机）；工具 `sessions.rename {id, name}`。名字只在内存里，不落盘。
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
- `internal/app/ssh_test.go`（15 个）：`~/.ssh/config` 解析（含导入：`sshAliases` 跳过通配符、`sshImport` 只补缺的）。seam 是包变量 `sshFile`（`internal/app/sshconfig.go`），测试替身回答它，不需要真文件。
- `internal/app/transfer_test.go`（3 个）：传输队列的账本——满了删最老一条已结束的、在飞的永不删（20 条在飞再加一条得 21）、`stopOn` 在 `stop()` 之后的下一次读返回 `context.Canceled`（`io.Copy` 同样停下）。
- `internal/app/forward_test.go`（4 个）：SOCKS5 代理——`socksTarget` 从 `net.Pipe` 的请求里读出 IPv4/域名/IPv6 三种地址的 `host:port`、BIND（命令 2）回 `{5,7}` 并列拒、SOCKS4 的 hello 被拒，以及 `TestSocksForwardGoesWhereTheClientAsks`：真 listener + 假 `pipeDial`（记录被要求的地址、给出管道一端）连上后握手、双向 `ping`/`pong` 都通。
- `internal/app/bell_test.go`（1 个）：`TestTheBellCanBeTurnedOff`——`App{State: &ui.State{}}` 的 `bellEnabled` 只看 `Settings.Bell != "none"`（**`App` 内嵌 `*ui.State`，直接 `&App{}` 会空指针**）。
- `internal/app/log_test.go`（2 个）：`TestLogFileName`（`me@box:22` → `me-box-22-…log`，非法字符换 `-`，全是符号时退回 `session`）、`TestLogConnKeepsWhatItReads`（`logConn.Read` 把读到的写进文件，关掉后文件内容是全部读到的字节）。
- `internal/session/session_test.go`（23 个）：Pane/Set 模型——加/切/关/拆/合、焦点、同一入口的多个 tab、`AddTo`/`SplitOf`/`ClosePane`、快照与恢复、shell host 自成一格。
- `internal/store/store_test.go`（20 个）：路径、hosts 读写、settings、启动模式、密码、workspace 往返与自修、转发字段往返、shell host 往返、串口帧格式往返（`TestSerialFramingSurvivesTheFile`：7E2 往返、缺省读出 8/None/1、乱值回落）、终端外观往返（`TestTerminalLookSurvivesTheFile`：字体/字号/行高/配色往返，空文件补成 13 与 1）、保管库往返（同密码两次封装必须不同字节）与错密码拒绝。
- `internal/layout/layout_test.go`（10 个）：折分树——阅读序、分割失败分支、关闭塌缩、比率夹紧、归一化、JSON 往返、克隆。
- `internal/ui/ui_test.go`（11 个）：面板的过滤/排序/分组（纯函数），含按标签筛选、`GroupPath`、嵌套的 `groupTree`、`GroupChoices`、`UngroupHosts`。
- `internal/ui/menu_test.go`（6 个）：`myui.NewTester` 画菜单条 + 弹出菜单，覆盖「视图 → 面板」子菜单（六个视图复选框、重置活动布局）与普通条目——**写 UI 单测的模板**（`idle` 嵌 `ui.Actions` 接口只实现用到的方法，`State` 必须带 `Tabs: session.New()` 与 `MenuOpen/MenuSub: -1`；`idle.Do(fn)` 直接 `fn()`，否则走 `st.Act.Do` 的按钮会空指针）。
  `TestTheSessionMenuHoldsThePreferences` 直接看 `menuItems(0)`（`Preferences ▸ Settings` + `Quit`，跑一下设置项看 `act.settings`）；`TestPanelMenuTurnsTheRailOnAndOff` 验非视图的三个复选框（取消勾选后 `RailOff[railNewConnection]` 真、勾回来又假，关设置不动面板）。
- `internal/app/startup_test.go`（2 个）：`TestTheLocalTerminalsAreSeededOnce`（空 hosts 落出三个壳主机：`Local shell` 无程序、`cmd.exe`、`powershell.exe`，都在 `Shell` 组，协议 `shell`；再跑一次不再写——所以删掉的终端不会自己回来）与 `TestAHostsFileWithAShellIsLeftAlone`（已经有壳主机就一个字都不动）。
- `internal/ui/lists_test.go`（5 个）：面板其余四个视图的行菜单——`TestASnippetRowRunsOrDeletes`（片段行 `Run`/`-`/`Delete`）、`TestATriggerRowCanOnlyGo`（触发器行只有 `Delete`）、`TestAHistoryRowRunsAgain`（历史行 `Run`）、`TestAFileRowOpenDownloadsOrUploads`（文件行 `Open`/`Download…`/`Upload…`，本地文件时前两条灰着）；`TestNoListRowFallsBackToThePanelsMenu` 对四个视图各右键一行，断言菜单里**没有**面板自己的 `New session (N)`。
- `internal/ui/hosts_cache_test.go`（1 个）：`TestTheHostListIsKeptUntilTheHostsChange`——第二次问同一句时 `HostsIn` 给的是同一块内存；
  改 `Query` 立刻生效；加一台主机不用打招呼（台数在键里）；改名不换台数，得 `InvalidateHosts()` 才看得见。
- `internal/i18n/i18n_test.go`（1 个）：`TestEveryLabelHasAChinese`——走一遍仓库里所有 `T("…")` 字面量，没进 `zh` 表的就报出来；
  白名单三个（`Disconnected`/`SOCKS5`/`host`，故意英文）。`T(变量)` 看不见，所以表里可以留没有字面量指向的键。
- `internal/ui/panel_test.go`（11 个）：`TestEveryRowBringsTheSameMenu` 是这一条规矩的守卫——同一份 `want`（`Open`/`New tab`/`Edit…`/`Move to`/`-`/`Delete`，mygo 的 `Menu()` 把子菜单写成名字加一条 `-`）对 `Local shell`、`cmd` 两台壳主机、组里的 host、会话视图的标签页四行各断言一次（壳主机与服务器走同一套 `hostRow`，`RightClick(name)` 后 `tt.Menu()`）；
  `TestANewTabOnAHostRowDialsItAgain` 在 host 行选 `New tab` 让 `ConnectNew` 被调（`idle` 的 `connected` 记下 id）；`TestTheShellsGroupBringsTheGroupsMenu` 右键 `Shell` 组得 `New connection here`/`-`/`Ungroup`（它以前是窗口自己画的一组、没有菜单，右键落到面板的 `New session` 上）；`TestHostRowsAreNotDoubled` 用 `Tester.Texts()` 数每个字符串出现次数（夹具里的 host 名别跟组名撞）；
  `TestRailOpensThePanelBesideIt` 在 46 宽的 `Tester` 里 `ClickAt(23, 8+26+4+13)` 点第二个轨道按钮，断言 `PanelDock` 被锚到 `"left"`、`left-bottom` 不被搬走；`TestRailDropsAViewThatIsOff` 把 `RailOff[ViewSessions]` 置真，点第二个槽位落到的却是 Files；
  `TestRailDropsAPlainButtonThatIsOff` 把 `RailOff[railNewConnection]` 置真，第四个槽位（`8+3*(26+4)+13`）归了本地 shell（替身 `type opening struct { idle; opened string }` 记下 `OpenLocal/OpenForm/OpenSettings` 哪一个跑了）；`TestRailGoesWhenEveryButtonIsOff` 把 `RailOff` 全置真，`rail(c)` 一个标签都不画。
- `internal/ui/transfer_test.go`（2 个）：`Tester` 里画 `transferBar`——在飞的那行有且只有一个 ✕、点了调 `Act.CancelTransfer(id)`（测试替身 `type cancelling struct { idle; stopped []int }`）；六条里只画最新四条 + `T("%d more")`。`Tester.Find` 返回 `(Rect, bool)`（`Rect` 是 `struct{ X, Y, W, H float32 }`，`mygo/ui/element.go:530`），点它用 `tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)`——`Rect` 没有 `Click`/`CenterX` 方法。
- `internal/ui/settings_ui_test.go`（2 个）：`TestSettingsPagePicksASection` 在 860×560 的 `Tester` 里画 `settingsPage`，点 `Security` 那一行使 `SettingsSection` 从 0 变 2；`idle` 因此多实现一个 `VaultLocked() bool`（安全页会问它，否则空指针）。
- `internal/ui/dialogs_ui_test.go`（5 个）：`TestSSHPageShowsAProxyAsAProxy` 把 `st.Form.Forwards` 设成一条隧道加一条 SOCKS 代理，画 `sshPage`，断言有 `SOCKS5` 且 `→` 只出现一次（代理行没有目标地址可写）；`TestTheDialogTreeListsOnlyPagesThatWork` 断言树里只有「会话/终端」、没有 Bell/Keyboard/Proxy，且 shell 会话不列终端页；`TestTheTerminalPageIsTheServersTerm` 断言终端页写着 TERM 的说明、不出现 Charset/System；`TestTelnetTakesItsOwnPort` 断言 `ChooseTab` 把 22 换成 23、用户写过的端口不动。
  `Tester.Texts()` 看不到 `TextInput` 的内容，只能数旁边的文本。
- `internal/ui/palette_test.go`（7 个）：`Tester` 画 `palette(c)`——输入 `sett` 只剩设置一条、带 `PaletteQuery: "local"` 的 `runPalette()` 调 `Act.OpenLocal` 并关面板、点画出来的「Split right」行调 `Act.Split`、查无此命令时画 `T("No command by that name.")`、Escape 把 `PaletteOpen` 关掉（Modal 写自己的副本，`palette` 末尾要把它搬回去）、`PaletteQuery: "close"` 时组名 `T("Window")` 出现而 `T("View")` 不出现、`PaletteAt: 12` 时窗口滚到第 12 条（首条「新建连接…」已不在画出来的行里）。
- `internal/ui/session_test.go`（2 个）：`会话设置` 对话框——四个字段（终端路径/终端参数/工作目录/标签）与 `确定` 交给 `Act.SaveSession`；`addTag` 去空白与大小写重复。
- `internal/ui/themes_test.go`（6 个）：`TestEveryFamilyHasBothLooks`（每个家族两套、key 不重、`theme.Dark` 与 `-dark` 后缀一致）、`TestTheWindowThemeFollowsTheKey`（`nord-dark`/`nord-light` 各取对的那套；空名与未知名都返回 nil，让 mygo 自己的主题跟着系统走）、`TestTheThemeMenuTicksTheOneInUse`（`gruvbox-dark` 时恰好一行勾着、是 radio、跑一下把 `Act.Palette` 收到 `gruvbox-dark`，`Default` 行收到空串）、`TestTheTerminalHasAPaletteOfItsOwn`（终端与窗口各勾各的，`nord-dark` 与 `github-dark` 互不影响，首项把 `Act.TerminalPalette` 收到空串）。
- `internal/ui/tab_test.go`（2 个）：`TestOnlyTheTabInFrontCarriesTheCloseButton`（两个 shell tab 的 `Tester` 里 `T("Close")` 恰好一次，`one`/`two`/`T("All tabs")` 都在）、`TestTheTabListGoesToTheTabPicked`（点 `▾` 后 `tt.Menu()` 的标签里有 `one`、`two`；`Tester.Menu()` 返回 `[]string`）。
- `internal/app/docs_test.go`（1 个）：`TestTheToolTableIsTheOneTheWindowAnswers`——把 `docs/api-tools.md` 两条标记之间的内容与 `app.ToolsMarkdown()` 逐字比，不相等就失败并让你跑 `go run ./cmd/toolsmd -write docs/api-tools.md`（生成的东西必须真是生成的）。
- `internal/i18n/i18n_test.go`（1 个）：`TestEveryLabelHasAChinese`——全树扫 `T("…")` 字面量，漏翻就按名字失败；白名单 `Disconnected`/`SOCKS5`/`host`。
- `internal/ui/hosts_cache_test.go`（1 个）：`TestTheHostListIsKeptUntilTheHostsChange`——同一问题给同一块内存、改查询立刻生效、加主机不用招呼、改名要 `InvalidateHosts()`。
- `internal/ui/palette_key_test.go`（1 个）：`TestCtrlShiftPOpensThePalette` 用 900×600 的 `Tester` 画整个 `st.view(c)`，`tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)` 之后 `PaletteOpen` 为真——全局快捷键登记在 `view()` 末尾。

**UI 布局没有单测**，只能靠 `-mcp` + `ui.capture` 截图 + `ui.state` 结构。改动布局必须截图核一遍；**但可点的控件（菜单、子菜单、行）能测**，`myui.NewTester(...).Click/Move/HasText/Find` 不需要桌面。设置页也有一个：`internal/ui/settings_ui_test.go` 的 `TestSettingsPagePicksASection`（`idle` 需要 `VaultLocked()`，安全页会问它）在 860×560 的 `Tester` 里点 `Security` 那一行，验 `SettingsSection` 跟着变。

## 怎么验（四层，缺一层就会漏 bug）

| 层 | 工具 | 适合什么 |
| --- | --- | --- |
| 单测 | `go test ./...`（192 个） | 纯数据：layout 树、session 模型、store 往返、面板过滤/分组树、传输账本、SOCKS5、`ssh_config` 解析；`internal/sshfixture` 让「真 SSH」的路径也能单测（pty、SFTP、`direct-tcpip`、`tcpip-forward`） |
| UI 单测 | `myui.NewTester(func(c){…}, w, h)` + `Click/Move/HasText/Find/Texts/Menu` | 菜单、子菜单、可点的行（`internal/ui/menu_test.go` 是模板） |
| 结构 + 像素 | `-mcp 127.0.0.1:7337`：`ui.state` 看结构、`ui.capture` 看像素 | 布局、停靠、空态、翻译漏翻 |
| 真窗口 | `SetProcessDPIAware` + `SetCursorPos`/`mouse_event` + 全屏抓图 | 原生弹出菜单（`ContextMenu`）、原生文件对话框 |
| 端到端 | `scripts/verify.ps1`：fixture 起 SSH，`sshterm -capture` 截图 | 「连上了、pty 开了、字能显示」——上面四层都不经过真实网络栈 |


## 改 UI 后的标准验证流程（无桌面也能跑）

一键：`pwsh -File scripts/smoke.ps1` —— 它把 `APPDATA` 指到 `tmp_smoke/appdata`（不碰真实的 hosts/settings）、`go build` 到 `tmp_smoke/`、起窗口、等 `/health`、打 `ui.state`（打印 panes/tabs/panel）、`ui.capture` 到 `tmp_smoke/smoke.png`，最后停掉进程并删掉临时 APPDATA；成功是 `smoke: ok` 与退出码 0，失败走退出码 1。`-Port 7444` 换端口，`-Keep` 留着临时目录看落盘文件。

动了终端、文件视图或转发再跑一遍 `pwsh -File scripts/verify.ps1`：它起 `internal/sshfixture`（一次性 SSH 服务器，shell 只回显、文件根是仓库、转发两个方向都支持），让打好的 `sshterm.exe` 真连上去、`-capture` 截一张 `tmp_verify\sshterm.png`，图小于 10 KB 算窗口是空的。它验的是 `smoke.ps1` 验不到的那一段：握手、pty、字体渲染、SFTP 连接（`Conns()` 认两条）。

手做（脚本坏了，或要看别的工具）：
1. 把 `$env:APPDATA` 指到临时目录，别动真实的 hosts/settings。
2. 后台起 `go run ./cmd/sshterm -mcp 127.0.0.1:7337`。
3. `Invoke-RestMethod http://127.0.0.1:7337/call -Method Post -ContentType application/json -Body '{"name":"ui.state","arguments":{}}'`
4. `{"name":"ui.capture","arguments":{"path":"x.png","window":"main"}}` 看像素，`ui.state` 看结构。
5. 收工 kill 掉。

也可以只跑 `-capture`：内部 sleep 1500ms 再 `CapturePage()`（`internal/app/run.go` 的 `captureTo`），截早了是空背景。
