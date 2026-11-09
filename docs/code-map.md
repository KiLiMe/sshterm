# 代码地图

行数为 2026-11-09 实测（`(Get-Content <path>).Count`；`Measure-Object -Line` 不计空行，别用它）。表里「干什么」一栏有时用短文件名（`rail.go`、`menu.go`…），指的是同一包内的那个文件。

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 28 | flag 解析，调 `app.Run` |
| `internal/app/run.go` | 168 | 组装 State/App，开主窗口，`-capture` 截图 |
| `internal/app/app.go` | 187 | App：UI 线程调度、标题同步、模态对话框窗口、各功能的锁 |
| `internal/app/actions.go` | 702 | `ui.Actions` 的实现（打开/关闭/分割/重连/挑路径…）；`Submit` 拆成 `hostFromForm`/`keepSecret`/`saveHost` |
| `internal/app/api.go` | 380 | 控制工具的注册表与调度：`var tools = joinTools(…)`、`findTool`/`call`/`onUI`、`uiState`/`hostView`、`obj`/`argStr` 等辅助 |
| `internal/app/api_*.go` | 55/163/252/174/223/113/85/66/40/48/445 | 66 个工具按域分文件（上列数字依次是 ui/hosts/sessions/layout/files/tunnel/snippets/triggers/history/vault/windowtools）：layout 里含 workspace 与 panel，windowtools 里含 settings、menu、dialog、form |
| `internal/app/mcp.go` | 235 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/ssh.go` | 529 | `~/.ssh/config`（`sshAliases`/`sshImport` 供导入用）、拨号、host key、ProxyJump |
| `internal/app/conn.go` | 448 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab），telnet/serial/tcp/shell 四个分支，`shellCommandOf`/`splitArgs` |
| `internal/app/telnet.go` | 142 | 纯 telnet：`telnetConn` 拒绝选项、转义 0xFF、`connectTelnet` |
| `internal/app/tcp.go` | 31 | 裸 TCP：`connectTCP`（`net.DialTimeout`，20s），连不上就 `errorConn(err)` |
| `internal/app/serial.go` | 68 | 串口：`dialSerial`（`go.bug.st/serial`，8N1）、`connectSerial` |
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
| `internal/app/startup.go` | 210 | 启动方式、上次的 tab、工作区的存与恢复 |
| `internal/app/store.go` | 46 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 232 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 772 | State/Actions/Form/Ask、面板的过滤排序（筛选也匹配 `Host.Tags`）、`GroupPath`/`groupTree` |
| `internal/ui/view.go` | 585 | 一帧的全部布局（`nodeView` 递归画折分树）；`tabStrip(c, i, extra...)`/`tab` 画方角分段标签（设置的卡是 `extra`），`tab` 与 `tabMenu` 分开；`findBar`/`closeFind` 是终端的查找条 |
| `internal/ui/palette.go` | 174 | 命令面板：`commands()` 一张带 `group` 的表、`paletteHits()` 按小写子串过滤、`palette()` 用 `Modal` 画 8 行 `listRow`（跟随选中项滚动、每组一条组名），`openPalette`/`runPalette` |
| `internal/app/search.go` | 180 | 内容搜索的走目录与 `filterTypes` |
| `internal/ui/searchPanel.go` | 77 | 搜索卡与结果行 |
| `internal/store/search.go` | 8 | `SearchHit` |
| `internal/ui/session.go` | 120 | 会话设置卡：`sessionTab` 是标签条里的那张、`sessionPage` 是终端路径/参数/工作目录/标签与 `SessionForm` 的副本 |
| `internal/ui/themes.go` | 408 | 窗口主题：`families()` 九个家族各两套 `ink`、`palettes()`（`sync.Once`）、`recolor`、`windowTheme`、`themeMenu`、`settingsPalette`、`PaletteNames`/`PaletteLabel`；终端版 `TerminalThemeFor(key, dark)`/`TerminalTheme(key)`、`ansi` 十六色表、`systemDark`/`SystemDark`、`terminalMenu`、`settingsTermPalette` |
| `internal/ui/editor.go` | 41 | 文件编辑器卡：路径条、未保存、保存/关闭、`TextArea` |
| `internal/ui/rename.go` | 34 | 重命名标签页的小对话框（`renameDialog`） |
| `internal/ui/panels.go` | 133 | 每条边的面板：`Panels`、`putPanel/dropPanel/togglePanel`、`Shown`、`Edges` |
| `internal/ui/rows.go` | 24 | `listRow`：文件/片段/触发器/历史/设置分区共用的可选行（选中、悬停、指针） |
| `internal/ui/files.go` | 211 | 文件视图：路径条、搜索框、条目行、上传按钮 |
| `internal/ui/transfer.go` | 86 | 传输队列：最近四行进度、在飞的每行一个 ✕、多出来的报「还有 N 个」 |
| `internal/ui/history.go` `snippets.go` `triggers.go` | 60/59/41 | 面板的三个列表视图 |
| `internal/ui/dialogs.go` | 820 | 连接/管理/关于/密码/主机密钥对话框、五个协议页（`sshPage`/`shellPage`/`serialPage`/`tcpPage`）、标签 chips |
| `internal/ui/settings.go` | 340 | 设置页：左栏分区、六张卡（启动/语言/主题/重连/终端/日志）与取消/应用/确定 |
| `internal/ui/panel.go` `rail.go` `menu.go` `chrome.go` | 408/303/439/98 | 右面板（`groupRows` 递归画会话树）、左右轨（`viewButton`/`railSlot`/`railEmpty`）、菜单栏（视图菜单三条：`Panel`/`Theme`/`Terminal theme`）、标题栏 |
| `internal/session/session.go` | 864 | Pane/Tab/Set 模型（窗格 ≤ 4、树排布、快照）与 Terminal 接口 |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` | 256/171/55/66 | hosts.json（含 shell host 与 tags）、settings.json（含 `palette`/`font`/`termTheme` 与界面配置 `ui`）、workspace.json、DPAPI |
| `internal/store/dark_windows.go` | 61 | `SystemDarkMode()`：读系统明暗（advapi32，缓存 2 秒），「跟随系统」的主题靠它 |
| `internal/store/file.go` | 50 | `dataPath`/`readJSON`/`writeJSON`：路径、缺文件不算错、缩进与 0600 |
| `internal/store/snippets.go` `triggers.go` `history.go` | 37/44/37 | snippets.json、triggers.json、history.json |
| `internal/store/vault.go` | 95 | scrypt + AES-GCM：`SealVault`/`OpenVault`/`IsVaultSecret` |
| `internal/i18n/i18n.go` + `lang_*.go` | 300/16/19 | 英文字面量 → 中文 map，系统语言探测 |
