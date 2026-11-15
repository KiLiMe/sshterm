# 代码地图

行数为 2026-11-09 实测（`(Get-Content <path>).Count`；`Measure-Object -Line` 不计空行，别用它）。表里「干什么」一栏有时用短文件名（`rail.go`、`menu.go`…），指的是同一包内的那个文件。

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 28 | flag 解析，调 `app.Run` |
| `cmd/toolsmd/main.go` | 48 | 把 `app.ToolsMarkdown()` 写进 `docs/api-tools.md` 的两条标记之间；工具表只由它生成 |
| `resources/icon.png` + `LICENSE` | 二进制 / 21 | 图标（由 `tools/genicon` 画出）与 MIT 许可证；`mygo.json` 的 `resources` 让它们被拷到 exe 旁边 |
| `tools/genicon/main.go` | 133 | 画 `resources/icon.png`：超采样 4× 的圆角方块 + `>` + 光标块；改图标就改它再重跑 |
| `.github/workflows/ci.yml` | 66 | CI：gofmt/vet/`test -race`（ubuntu）+ vet/test（windows）；单个 job 文件，打包不在里面 |
| `internal/app/docs.go` | 41 | `ToolsMarkdown()` 与两条标记：66 个工具的表（名字/线程/做什么）由注册表直接拼出来 |
| `scripts/smoke.ps1` | 80 | 一键自检：临时 `APPDATA`、`go build`、起窗口、等 `/health`、打 `ui.state`、`ui.capture`、关掉 |
| `scripts/build.ps1` | 110 | 唯一的打包入口：`-Test`/`-Clean`/`-Package`/`-Version`；断言两处版本一致，打包后读回 exe 的 `FileVersion` |
| `internal/app/run.go` | 168 | 组装 State/App，开主窗口，`-capture` 截图 |
| `internal/app/app.go` | 187 | App：UI 线程调度、标题同步、模态对话框窗口、各功能的锁 |
| `internal/app/actions.go` | 265 | `ui.Actions` 的实现（打开/关闭/分割/重连/挑路径…）；表单在 `actions_form.go`、主题与设置在 `actions_config.go` |
| `internal/app/actions_form.go` | 235 | 表单那一半：`CloseForm`/`clearFormErr`/`failForm`（失败时切到字段所在的页）、`Submit`/`hostFromForm`/`formBasics`/`formKind`/`formAddress`、`keepSecret`/`saveHost` |
| `internal/app/actions_config.go` | 224 | 主题与配置：`Palette`/`TerminalPalette`/`RememberUI`（`sameChrome` 比过相同就跳过）/`SaveSettings`/`applyLook`/`SetLang`/`wantsPassword` |
| `internal/app/api.go` | 380 | 控制工具的注册表与调度：`var tools = joinTools(…)`、`findTool`/`call`/`onUI`、`uiState`/`hostView`、`obj`/`argStr` 等辅助 |
| `internal/app/api_*.go` | 55/163/252/174/223/113/85/66/40/48/445 | 66 个工具按域分文件（上列数字依次是 ui/hosts/sessions/layout/files/tunnel/snippets/triggers/history/vault/windowtools）：layout 里含 workspace 与 panel，windowtools 里含 settings、menu、dialog、form |
| `internal/app/mcp.go` | 235 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/version.go` | 6 | 版本号的唯一来源：`Version`（`mygo.json` 是打包副本，测试盯着两者一致） |
| `internal/app/ssh.go` | 237 | `config`/`sshConn` 与拨号（`dial`/`dialClient`/`ptyTerm`/`algorithmList`/`checkAlgorithms`/`addr`）；`~/.ssh/config` 在 `sshconfig.go`、认证与 host key 在 `sshauth.go` |
| `internal/app/sshconfig.go` | 165 | `~/.ssh/config`：`sshAliases`/`sshImport`（别名当名字、`sshFile` 可替换）、`sshConfig`/`sshValue`/`jumpHost`/`expandTokens` |
| `internal/app/sshauth.go` | 147 | 认证与 host key：`authMethods`/`keyFile`/`expandHome`、`hostKeyCallback`/`unknownHostKey`（`Trust`） |
| `internal/app/conn.go` | 448 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab），telnet/serial/tcp/shell 四个分支，`shellCommandOf`/`splitArgs` |
| `internal/app/telnet.go` | 142 | 纯 telnet：`telnetConn` 拒绝选项、转义 0xFF、`connectTelnet` |
| `internal/app/tcp.go` | 31 | 裸 TCP：`connectTCP`（`net.DialTimeout`，20s），连不上就 `errorConn(err)` |
| `internal/app/serial.go` | 68 | 串口：`dialSerial`（`go.bug.st/serial`，8N1）、`connectSerial` |
| `internal/app/redial.go` | 120 | 断线重连：`redial`/`revive`/`dropped`，三次退避 2s/5s/10s |
| `internal/app/relay.go` | 77 | 广播与触发器与历史的接缝：`relayConn` 的 `Read`/`Write`、`relay` |
| `internal/app/bell.go` `bell_windows.go` `bell_other.go` | 5/21/7 | 响铃：`bellEnabled`（`Settings.Bell != "none"`）与 `ringBell`（Windows 走 `user32!MessageBeep`，别处空实现） |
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
| `internal/app/startup.go` | 210 | 启动方式、上次的 tab、工作区的存与恢复 |
| `internal/app/store.go` | 46 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 232 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 536 | State（每帧重置的字段也在这里）/Actions/Form/Ask、会话的便捷访问器、`takeKeys`、`View`；面板数据在 `ui_hosts.go`、落盘名字在 `ui_names.go` |
| `internal/ui/ui_hosts.go` | 198 | 面板的数据：`HostsIn`（每帧要，按 query/排序/主机数/`InvalidateHosts` 缓存）、`hasTag`、`GroupPath`、`GroupChoices`/`UngroupHosts`、`groupNode`/`groupTree` |
| `internal/ui/ui_names.go` | 69 | 落盘名字：`DockName`/`ViewName`/`ParseView`/`RailSlotName`/`RailSlotFromName` |
| `internal/ui/view.go` | 393 | 一帧的全部布局（`railAndBody`→`dockColumn`/`dockStack` 两条坞按 `SplitVerticalPercent` 叠视图、`nodeView` 递归画折分树、`paneView` 的 1px 框、`findBar`/`closeFind` 是终端的查找条）；标签条在 `tabs.go` |
| `internal/ui/tabs.go` | 276 | 标签条：`tabBy`/`tabStrip`/`tabMenu`/`tab`（方角分段、中键关页、拖换位）、`tabDrag` |
| `internal/ui/palette.go` | 174 | 命令面板：`commands()` 一张带 `group` 的表、`paletteHits()` 按小写子串过滤、`palette()` 用 `Modal` 画 8 行 `listRow`（跟随选中项滚动、每组一条组名），`openPalette`/`runPalette` |
| `internal/app/search.go` | 180 | 内容搜索的走目录与 `filterTypes` |
| `internal/ui/searchPanel.go` | 77 | 搜索卡与结果行 |
| `internal/store/search.go` | 8 | `SearchHit` |
| `internal/ui/session.go` | 120 | 会话设置卡：`sessionTab` 是标签条里的那张、`sessionPage` 是终端路径/参数/工作目录/标签与 `SessionForm` 的副本 |
| `internal/ui/themes.go` | 408 | 窗口主题：`families()` 九个家族各两套 `ink`、`palettes()`（`sync.Once`）、`recolor`、`windowTheme`、`themeMenu`、`settingsPalette`、`PaletteNames`/`PaletteLabel`；终端版 `TerminalThemeFor(key, dark)`/`TerminalTheme(key)`、`ansi` 十六色表、`systemDark`/`SystemDark`、`terminalMenu`、`settingsTermPalette` |
| `internal/ui/editor.go` | 41 | 文件编辑器卡：路径条、未保存、保存/关闭、`TextArea` |
| `internal/ui/rename.go` | 34 | 重命名标签页的小对话框（`renameDialog`） |
| `internal/ui/panels.go` | 211 | 两条坞：`DockLeft/DockRight`、`putPanel/dropPanel/togglePanel`、`Shown`、`Docks`、坞宽常量与夹取 |
| `internal/ui/rows.go` | 24 | `listRow`：文件/片段/触发器/历史/设置分区共用的可选行（选中、悬停、指针） |
| `internal/ui/files.go` | 211 | 文件视图：路径条、搜索框、条目行、上传按钮 |
| `internal/ui/transfer.go` | 240 | 传输：`transferView`（坞里的传输视图：进度条 + 速度 + ETA + ⏸/▶/✕）、`transferBar`（文件视图上方的最近四行）、`transferMeta`/`transferETA`/`transferSpeed` |
| `internal/ui/history.go` `snippets.go` `triggers.go` | 60/59/41 | 面板的三个列表视图 |
| `internal/ui/dialogs.go` | 334 | 对话框的窗口骨架与左树：`DialogView`/`dialogBody`/`dialogBar`/`dialogTabs`/`dialogTree`/`dialogFooter`、`manageDialog`、`fieldErr`；协议页在 `dialogs_pages.go`，问一句的卡在 `dialogs_ask.go` |
| `internal/ui/dialogs_pages.go` | 397 | 五个协议页与它们的共用字段：`sshPage`/`shellPage`/`serialPage`/`tcpPage`、`nameField`/`nameHostPort`/`colorGroup`/`descriptionField`/`tagsField`/`algorithmFields`、`dialogPage`/`ChooseTab`/`TabPort` |
| `internal/ui/dialogs_ask.go` | 79 | 问一句的三张卡：`vaultDialog`/`submitVault`/`passwordNote`、`aboutDialog` |
| `internal/ui/settings.go` | 340 | 设置页：左栏分区、六张卡（启动/语言/主题/重连/终端/日志）与取消/应用/确定 |
| `internal/ui/panel.go` `rail.go` `menu.go` `chrome.go` | 487/327/240/98 | 右面板（`groupRows` 递归画会话树）、左右轨（`viewButton`/`railSlot`/`railEmpty`）、菜单栏（视图菜单三条：`Panel`/`Theme`/`Terminal theme`）、标题栏；菜单的 canvas 在 `menu_draw.go` |
| `internal/ui/icons.go` | 94 | 内嵌的 Remix Icon 集（`icons/svg/*.svg` 走 `//go:embed`）、`loadIcon`、`iconButton` |
| `internal/ui/menu_draw.go` | 200 | 菜单的画法：`menuPopup`/`drawMenu`/`menuPressKeys`/`menuRow`/`menuBeside`/`besideRow`（子菜单是主面板的兄弟，不能放 Children） |
| `internal/session/session.go` | 329 | `Terminal` 接口与 `Session`（一个 tab：标题、重连、钉住、尺寸） |
| `internal/session/pane.go` | 42 | `MaxPanes = 4` 与 `Pane` 的 `At`/`Add`/`Show` |
| `internal/session/set.go` | 495 | `Set` 的全量：增/切/关/拆/合、`PrunePanes`、`Snapshot`/`Restore` |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` | 256/171/55/66 | hosts.json（含 shell host 与 tags）、settings.json（含 `palette`/`font`/`termTheme` 与界面配置 `ui`）、workspace.json、DPAPI |
| `internal/app/deps_test.go` | 91 | 依赖方向与纯包的规则：`rules` 表（`TestDeps`）、`pure` 切片（`TestPure` 禁 `os`/`filepath`/注册表），用 `go list` 读真实 import |
| `internal/store/dark_windows.go` `dark_other.go` | 61/8 | `SystemDarkMode()`：读系统明暗（advapi32，缓存 2 秒），「跟随系统」的主题靠它；别处恒 false |
| `internal/store/file.go` | 50 | `dataPath`/`readJSON`/`writeJSON`：路径、缺文件不算错、缩进与 0600 |
| `internal/store/snippets.go` `triggers.go` `history.go` | 37/44/37 | snippets.json、triggers.json、history.json |
| `internal/store/vault.go` | 95 | scrypt + AES-GCM：`SealVault`/`OpenVault`/`IsVaultSecret` |
| `internal/i18n/i18n.go` + `lang_*.go` | 300/16/19 | 英文字面量 → 中文 map，系统语言探测 |
