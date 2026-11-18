# 代码地图

行数为 2026-11-18 实测（`(Get-Content <path>).Count`；`Measure-Object -Line` 不计空行，别用它）。表里「干什么」一栏有时用短文件名（`rail.go`、`menu.go`…），指的是同一包内的那个文件。

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 28 | flag 解析，调 `app.Run` |
| `cmd/toolsmd/main.go` | 48 | 把 `app.ToolsMarkdown()` 写进 `docs/api-tools.md` 的两条标记之间；工具表只由它生成 |
| `cmd/sshfixture/main.go` | 54 | 起一个一次性的 SSH 服务器（`internal/sshfixture`）并打印地址与 host key，Ctrl+C 退出；手工试 sshterm 用 |
| `resources/icon.png` + `LICENSE` | 二进制 / 21 | 图标（由 `tools/genicon` 画出）与 MIT 许可证；`mygo.json` 的 `resources` 让它们被拷到 exe 旁边 |
| `tools/genicon/main.go` | 133 | 画 `resources/icon.png`：超采样 4× 的圆角方块 + `>` + 光标块；改图标就改它再重跑 |
| `.github/workflows/ci.yml` | 225 | CI 四个 job：check（gofmt/vet/`test -race`，ubuntu）、test（vet/test，windows）、build（linux/amd64 与 windows/amd64 各出一条便携 zip，断言内容与 exe 的 `FileVersion`，tag 与 `mygo.json` 对账）、release（只在 tag 上：`SHA256SUMS` + `gh release create`） |
| `internal/app/docs.go` | 41 | `ToolsMarkdown()` 与两条标记：69 个工具的表（名字/线程/做什么）由注册表直接拼出来 |
| `scripts/verify.ps1` | 99 | 端到端自检：`go build ./cmd/sshfixture` 起 fixture、`sshterm -host 127.0.0.1 -port … -capture` 连过去截图，图小于 10 KB 算失败（`-SkipBuild`/`-Shot`/`-Port`） |
| `scripts/smoke.ps1` | 80 | 一键自检：临时 `APPDATA`、`go build`、起窗口、等 `/health`、打 `ui.state`、`ui.capture`、关掉 |
| `scripts/build.ps1` | 110 | Windows 的打包入口：`-Test`/`-Clean`/`-Package`/`-Version`；断言两处版本一致，打包后读回 exe 的 `FileVersion` |
| `scripts/build.sh` | 180 | Linux/macOS 的同一入口：`--test`/`--clean`/`--package`/`--expect`；版本从 `mygo.json` 的 `version` 取，并与 `internal/app/version.go` 对账（`grep` 取，不用 `awk`/`[[ =~ ]]`——git-bash 会把含 `*:` 的程序当路径改写） |
| `internal/app/run.go` | 182 | 组装 State/App，取单实例锁（ADR-13，拿不到就退出；`OnSecondInstance` → `raise`），开主窗口，`-capture` 截图 |
| `internal/app/app.go` | 190 | App：UI 线程调度、标题同步、模态对话框窗口、各功能的锁 |
| `internal/app/actions.go` | 266 | `ui.Actions` 的实现（打开/关闭/分割/重连/挑路径…）；表单在 `actions_form.go`、主题与设置在 `actions_config.go` |
| `internal/app/actions_form.go` | 226 | 表单那一半：`CloseForm`/`clearFormErr`/`failForm`（失败时切到字段所在的页）、`Submit`/`hostFromForm`/`formBasics`/`formKind`/`formAddress`、`keepSecret`/`saveHost` |
| `internal/app/actions_config.go` | 259 | 主题与配置：`Palette`/`TerminalPalette`/`RememberUI`（`sameChrome` 比过相同就跳过）/`SaveSettings`/`applyLook`/`SetLang`/`wantsPassword` |
| `internal/app/api.go` | 399 | 控制工具的注册表与调度：`var tools = joinTools(…)`、`findTool`/`call`/`onUI`、`uiState`/`hostView`、`obj`/`argStr` 等辅助 |
| `internal/app/api_*.go` | 55/162/252/161/245/113/230/59/40/48/441 | 69 个工具按域分文件（上列数字依次是 ui/hosts/sessions/layout/files/tunnel/snippets/triggers/history/vault/windowtools）：layout 里含 workspace 与 panel，windowtools 里含 settings、menu、dialog、form |
| `internal/app/mcp.go` | 235 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/version.go` | 6 | 版本号的唯一来源：`Version`（`mygo.json` 是打包副本，测试盯着两者一致） |
| `internal/app/ssh.go` | 258 | `config`/`sshConn`（记住 `cfg` 与文件视图的 `fileConn`/`fileJump`）与拨号（`dial`/`dialClient`/`ptyTerm`/`algorithmList`/`checkAlgorithms`/`addr`）；`~/.ssh/config` 在 `sshconfig.go`、认证与 host key 在 `sshauth.go` |
| `internal/app/sshconfig.go` | 165 | `~/.ssh/config`：`sshAliases`/`sshImport`（别名当名字、`sshFile` 可替换）、`sshConfig`/`sshValue`/`jumpHost`/`expandTokens` |
| `internal/app/sshauth.go` | 147 | 认证与 host key：`authMethods`/`keyFile`/`expandHome`、`hostKeyCallback`/`unknownHostKey`（`Trust`） |
| `internal/app/conn.go` | 455 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab，`connectAsync` 是三个协议共用的拨号在 UI 线程外那一层），telnet/serial/tcp/shell 四个分支，`shellCommandOf`/`splitArgs` |
| `internal/app/telnet.go` | 130 | 纯 telnet：`telnetConn` 拒绝选项、转义 0xFF、`connectTelnet` |
| `internal/app/tcp.go` | 19 | 裸 TCP：`connectTCP`（`net.DialTimeout`，20s），连不上就 `errorConn(err)` |
| `internal/app/serial.go` | 57 | 串口：`dialSerial`（`go.bug.st/serial`，8N1）、`connectSerial` |
| `internal/app/redial.go` | 120 | 断线重连：`redial`/`revive`/`dropped`，三次退避 2s/5s/10s |
| `internal/app/relay.go` | 77 | 广播与触发器与历史的接缝：`relayConn` 的 `Read`/`Write`、`relay` |
| `internal/app/bell.go` `bell_windows.go` `bell_other.go` | 5/21/7 | 响铃：`bellEnabled`（`Settings.Bell != "none"`）与 `ringBell`（Windows 走 `user32!MessageBeep`，别处空实现） |
| `internal/app/log.go` | 94 | 会话日志：`logConn`（在 relay 外面读什么写什么）、`logFileName`、`logFolder`、`sessionLog` |
| `internal/app/triggers.go` | 200 | 输出模式 → 自动输入：切行、去色、800ms 冷却、`trigMu`/`lineMu` |
| `internal/app/vault.go` | 174 | 主密码：`secretOf`/`sealSecret`/`SetVault`（读旧密码再换新）/`UnlockVault` |
| `internal/app/history.go` | 177 | 每会话的输入行：`recordInput`、`HistoryView`、`SendLine`、`historyState` |
| `internal/app/snippets.go` | 100 | 片段：增删、`RunSnippet`、`hostForwards` |
| `internal/app/forward.go` | 317 | 端口转发：`forwarder`（配置 `store.Forward` + 事实 `ln`/`since`/`code`/`err`/`failed`）、`openForwards`/`startForward`/`stopForward`、`openForward` 按 `Remote` 选 `client.Listen` 还是 `net.Listen`、`listenCode` 归码（`E_PORT_IN_USE`/`E_FORWARD_DENIED`/`E_LISTEN_DENIED`）、`serve` 分流 `direct`/`socks`/`toLocal`、`carry` 双向拷贝、`pruneForwards` |
| `internal/app/files.go` | 353 | 文件视图的数据：列目录、目录内搜索、`sftpClient` 自己拨一条连接（ADR-14）、`OpenPath`/`openPath`/`handOffFiles` |
| `internal/app/editor.go` | 88 | 编辑器的读写两半：`readFile`/`writeFile`（本地与 SFTP）、`OpenEditor`/`SaveEditor`/`CloseEditor` |
| `internal/app/transfer.go` | 389 | 上传下载：原生对话框、`copyFile`、队列（`addTransfer` 留 20 条、在飞的永不丢）、`stopOn` 让取消停在下一次读 |
| `internal/app/panes.go` | 302 | 本地 shell / 面板数据的桥；`CloseOthers`/`CloseRight`/`MoveTab`/`OpenRename`/`SaveRename` |
| `internal/app/startup.go` | 229 | 启动方式、上次的 tab、工作区的存与恢复 |
| `internal/app/store.go` | 36 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 215 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 550 | State（每帧重置的字段也在这里）/Actions/Form/Ask、会话的便捷访问器、`takeKeys`、`View`；面板数据在 `ui_hosts.go`、落盘名字在 `ui_names.go` |
| `internal/ui/ui_hosts.go` | 192 | 面板的数据：`HostsIn`（每帧要，按 query/排序/主机数/`InvalidateHosts` 缓存）、`hasTag`、`GroupPath`、`GroupChoices`/`UngroupHosts`、`groupNode`/`groupTree` |
| `internal/ui/ui_names.go` | 57 | 落盘名字：`DockName`/`ViewName`/`ParseView`/`RailSlotName`/`RailSlotFromName` |
| `internal/ui/view.go` | 385 | 一帧的全部布局（`railAndBody`→`dockColumn`/`dockStack` 两条坞按 `SplitVerticalPercent` 叠视图、`nodeView` 递归画折分树、`paneView` 的 1px 框、`findBar`/`closeFind` 是终端的查找条）；标签条在 `tabs.go` |
| `internal/ui/tabs.go` | 279 | 标签条：`tabBy`/`tabStrip`/`tabMenu`/`tab`（方角分段、中键关页、拖换位）、`tabDrag` |
| `internal/ui/palette.go` | 166 | 命令面板：`commands()` 一张带 `group` 的表、`paletteHits()` 按小写子串过滤、`palette()` 用 `Modal` 画 8 行 `listRow`（跟随选中项滚动、每组一条组名），`openPalette`/`runPalette` |
| `internal/app/search.go` | 180 | 内容搜索的走目录与 `filterTypes` |
| `internal/ui/searchPanel.go` | 76 | 搜索卡与结果行 |
| `internal/store/search.go` | 8 | `SearchHit` |
| `internal/ui/session.go` | 56 | 会话设置卡：`sessionTab` 是标签条里的那张、`sessionPage` 是终端路径/参数/工作目录/标签与 `SessionForm` 的副本 |
| `internal/ui/themes.go` | 372 | 窗口主题：`families()` 九个家族各两套 `ink`、`palettes()`（`sync.Once`）、`recolor`、`windowTheme`、`paletteMenu`（`themeMenu`/`terminalMenu` 共用的一张）、`settingsPalette`、`PaletteNames`/`PaletteLabel`/`paletteChoices`；终端版 `TerminalThemeFor(key, dark)`、`ansi` 十六色表、`systemDark`/`SystemDark`、`settingsTermPalette` |
| `internal/ui/editor.go` | 32 | 文件编辑器卡：路径条、未保存、保存/关闭、`TextArea` |
| `internal/ui/rename.go` | 30 | 重命名标签页的小对话框（`renameDialog`） |
| `internal/ui/panels.go` | 205 | 两条坞：`DockLeft/DockRight`、`putPanel/takePanel/dropPanel`、`Shown`、`Docks`、坞宽常量与夹取 |
| `internal/ui/rows.go` | 42 | `listRow`：文件/片段/触发器/历史/设置分区共用的可选行（选中、悬停、指针）；`listPanel` 是片段与触发器那两个「只有一列行」的面板共用的一帧 |
| `internal/ui/files.go` | 202 | 文件视图：路径条、搜索框、条目行、上传按钮 |
| `internal/ui/transfer.go` | 243 | 传输：`transferView`（坞里的传输视图：进度条 + 速度 + ETA + ⏸/▶/✕）、`transferBar`（文件视图上方的最近四行）、`transferMeta`/`transferETA`/`transferSpeed` |
| `internal/ui/history.go` `snippets.go` `triggers.go` | 60/59/41 | 面板的三个列表视图 |
| `internal/ui/dialogs.go` | 320 | 对话框的窗口骨架与左树：`DialogView`/`dialogBody`/`dialogBar`/`dialogTabs`/`dialogTree`/`dialogFooter`、`manageDialog`、`fieldErr`；协议页在 `dialogs_pages.go`，问一句的卡在 `dialogs_ask.go` |
| `internal/ui/dialogs_pages.go` | 420 | 五个协议页与它们的共用字段：`sshPage`/`shellPage`/`serialPage`/`tcpPage`、`nameField`/`nameHostPort`/`colorGroup`/`descriptionField`/`tagsField`/`algorithmFields`、`dialogPage`/`ChooseTab`/`TabPort` |
| `internal/ui/dialogs_ask.go` | 74 | 问一句的三张卡：`vaultDialog`/`submitVault`/`passwordNote`、`aboutDialog` |
| `internal/ui/settings.go` | 319 | 设置页：左栏分区、六张卡（启动/语言/主题/重连/终端/日志）与取消/应用/确定 |
| `internal/ui/panel.go` `rail.go` `menu.go` `chrome.go` | 487/327/240/98 | 右面板（`groupRows` 递归画会话树，标题与计数来自 `panelOf`）、左右轨（`viewButton`/`railSlot`）、菜单栏（视图菜单三条：`Panel`/`Theme`/`Terminal theme`）、标题栏；菜单的 canvas 在 `menu_draw.go` |
| `internal/ui/icons.go` | 100 | 内嵌的 Remix Icon 集（`icons/svg/*.svg` 走 `//go:embed`）、`loadIcon`、`iconButton`、`closeBox`（标签与对话框栏共用的 ✕） |
| `internal/ui/menu_draw.go` | 174 | 菜单的画法：`menuPopup`/`drawMenu`/`menuPressKeys`/`menuRow`（主面板与子菜单共用，`hi` 为 nil 的行就是子菜单）/`menuSep`/`menuBeside`（子菜单是主面板的兄弟，不能放 Children） |
| `internal/session/session.go` | 323 | `Terminal` 接口与 `Session`（一个 tab：标题、重连、钉住、尺寸） |
| `internal/session/pane.go` | 42 | `MaxPanes = 4` 与 `Pane` 的 `At`/`Add`/`Show` |
| `internal/session/set.go` | 479 | `Set` 的全量：增/切/关/拆/合、`PrunePanes`、`Snapshot`/`Restore` |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` | 241/171/55/66 | hosts.json（含 shell host 与 tags）、settings.json（含 `palette`/`font`/`termTheme` 与界面配置 `ui`）、workspace.json、DPAPI |
| `internal/app/deps_test.go` | 91 | 依赖方向与纯包的规则：`rules` 表（`TestDeps`）、`pure` 切片（`TestPure` 禁 `os`/`filepath`/注册表），用 `go list` 读真实 import |
| `internal/store/dark_windows.go` `dark_other.go` | 61/8 | `SystemDarkMode()`：读系统明暗（advapi32，缓存 2 秒），「跟随系统」的主题靠它；别处恒 false |
| `internal/store/file.go` | 71 | `dataPath`/`readJSON`/`writeJSON`：路径、缺文件不算错、缩进与 0600 |
| `internal/store/snippets.go` `triggers.go` `history.go` | 37/44/37 | snippets.json、triggers.json、history.json |
| `internal/store/vault.go` | 95 | scrypt + AES-GCM：`SealVault`/`OpenVault`/`IsVaultSecret` |
| `internal/i18n/i18n.go` + `lang_*.go` | 300/16/19 | 英文字面量 → 中文 map，系统语言探测 |
| `internal/sshfixture/fixture.go` | 400 | 测试用的 SSH 服务器：密码/公钥认证、pty 回显 shell、SFTP（`sftp.NewServer`）、`direct-tcpip` 与 `tcpip-forward` 两个方向、`Conns` 计数；`Options` 全空则 127.0.0.1:0 + test/test |
