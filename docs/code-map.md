# 代码地图

行数为 2026-11-23 实测（`(Get-Content <path>).Count`；`Measure-Object -Line` 不计空行，别用它）。表里「干什么」一栏有时用短文件名（`menu.go`、`chrome.go`…），指的是同一包内的那个文件。

| 路径 | 行数 | 干什么 |
| --- | --- | --- |
| `cmd/sshterm/main.go` | 28 | flag 解析，调 `app.Run` |
| `cmd/toolsmd/main.go` | 48 | 把 `app.ToolsMarkdown()` 写进 `docs/api-tools.md` 的两条标记之间；工具表只由它生成 |
| `cmd/sshfixture/main.go` | 54 | 起一个一次性的 SSH 服务器（`internal/sshfixture`）并打印地址与 host key，Ctrl+C 退出；手工试 sshterm 用 |
| `resources/icon.png` + `LICENSE` | 二进制 / 21 | 图标（由 `tools/genicon` 画出）与 MIT 许可证；`mygo.json` 的 `resources` 让它们被拷到 exe 旁边 |
| `resources/windows-amd64/conpty/` | 3 个文件 1.2 MB | Windows Terminal 的 ConPTY（`conpty.dll` / `OpenConsole.exe` / `ConPTY-LICENSE.txt`）：平台子目录只随该平台走，落在 exe 旁的 `conpty\` 里，由 `useBundledConPTY()` 指给 mygo（ADR-32） |
| `tools/genicon/main.go` | 313 | 画 `resources/icon.png`：超采样 4× 的 Fluent 板（对角渐变 + 石灰色描边）+ 内嵌的深色终端窗口（accent 渐变 `>`、白色光标、连接点与环绕它的圆弧），投影用圆角矩形有符号距离上的 `erfc` 直接算；改图标就改它再重跑 |
| `.github/workflows/ci.yml` | 225 | CI 四个 job：check（gofmt/vet/`test -race`，ubuntu）、test（vet/test，windows）、build（linux/amd64 与 windows/amd64 各出一条便携 zip，断言内容与 exe 的 `FileVersion`，tag 与 `mygo.json` 对账）、release（只在 tag 上：`SHA256SUMS` + `gh release create`） |
| `internal/app/docs.go` | 41 | `ToolsMarkdown()` 与两条标记：69 个工具的表（名字/线程/做什么）由注册表直接拼出来 |
| `scripts/verify.ps1` | 99 | 端到端自检：`go build ./cmd/sshfixture` 起 fixture、`sshterm -host 127.0.0.1 -port … -capture` 连过去截图，图小于 10 KB 算失败（`-SkipBuild`/`-Shot`/`-Port`） |
| `scripts/smoke.ps1` | 80 | 一键自检：临时 `APPDATA`、`go build`、起窗口、等 `/health`、打 `ui.state`、`ui.capture`、关掉 |
| `scripts/build.ps1` | 131 | 唯一的打包入口：`-Test`/`-Clean`/`-Package`/`-Version`；断言两处版本一致，打包后读回 exe 的 `FileVersion` |
| `scripts/build.sh` | 301 | 同一件事的 Linux 入口：`--test`/`--clean`/`--package`/`--full`/`--install`/`--expect`；`go tool mygo build -platform` 后把安装包、`install.sh`、`PKGBUILD`、多尺寸 png 删掉（留 exe、`.so`、`LICENSE`、`icon.png`、`.desktop`、`.png`），构建前把已有的 `data/` 挪到 `mktemp -d`、构完（或失败时）挪回，没有就建空的（便携版，ADR-33/ADR-41）；`--install` 按 `.mygo-files` 装到 `~/.local/opt/sshterm` 并写菜单项，不带 `data/`（ADR-64） |
| `internal/app/run.go` | 269 | 组装 State/App（含 `SettingsDir`/`ProgramDir` 两个目录快照，旧 hosts.json 里整条地址在此 `healed`），开主窗口，`-capture` 截图；`Run` 在开窗前先 `syncMenus` 一次（ADR-24），`i18n.Set` 之后调一次 `speakMygo`（ADR-25），第一下右键就是深色、中文的；便携版先 `setMygoPaths` 把 mygo 的 `PathUserData`/`PathLogs` 指到 `data/`（ADR-41，在单实例锁之前）；第一句 `useBundledConPTY()` 把 `MYGO_CONPTY` 指向 exe 旁的 `conpty\`（ADR-32）；`WhenReady` 里先 `fixTextColor()` 再 `up`（Linux 上挂 fontconfig 去掉亚像素，ADR-38） |
| `internal/app/locale.go` | 42 | `speakMygo()`：把 `i18n.Lang()`（`en`/`zh`）换成 mygo 的标签（`en`/`zh-Hans`），经 `setLocale`（= `mygo.App.SetLanguages("en", "zh-Hans")` + `SetLocale`，可换，测试用）下发；空白 import `github.com/egoist/mygo/locales/zh-Hans` 链接 mygo 自己的简中译文（终端菜单那四个词，ADR-25） |
| `internal/app/caption.go` `caption_windows.go` `caption_other.go` | 70/57/7 | 桌面画的那两样东西的颜色：`syncChrome`（每帧一次）把 `State.WindowTheme()` 的 `Surface`/`Text`/`Border` 交给 `tintCaption`——主窗口与 `a.forms` 里已开的五扇窗各一次（ADR-73），`chromeOf` 是那个四元组的唯一出处（Windows 上打 `DwmSetWindowAttribute`（20/34/35/36）加未公开的 `SetWindowCompositionAttribute(WCA_USEDARKMODECOLORS=19)`，其余系统是空函数），并用 `syncMenus(th)` 把 `Dark` 经 `setAppearance`（= `mygo.Theme.SetSource`，可换，测试用）交给 mygo，原生弹窗菜单跟着变深/变浅（ADR-24） |
| `internal/app/app.go` | 165 | App：UI 线程调度（`Do`；无窗口时可选 `uiQueue` 代替窗口线程，ADR-36）、标题同步（`SyncTitle` 读 `State.TitleText()` 写窗口标题）、`forms`（开着的窗）、各功能的锁、`resetting`（删过设置的窗口不回写） |
| `internal/app/actions.go` | 352 | `ui.Actions` 的实现（打开/关闭/分割/重连/挑路径…）；表单在 `actions_form.go`、主题与设置在 `actions_config.go` |
| `internal/app/about.go` | 117 | 「关于」卡里填什么：`about()`（版本、提交、mygo、Go、平台、便携与否（`store.Portable()`）、设置文件、会话日志）、`revision()`（`debug.ReadBuildInfo` 的 `vcs.revision` 前 7 位，`vcs.modified` 加 `-dirty`；构建走 `go tool mygo build`，没有 ldflags 注入）、`OpenAbout`/`OpenProjectPage`（打不开时把原因写进 `ui.About.Note`；`openPage` 钉 `mygo.Shell.OpenExternal`）；终端那一行在 `console_windows.go`（51 行，读 `terminal.ConPTY()` 的 `Path`，`useBundledConPTY()` 把 `MYGO_CONPTY` 指向 exe 旁的 `conpty\`）/`console_other.go`（18 行，空实现）（ADR-30、ADR-32） |
| `internal/app/actions_form.go` | 287 | 表单那一半：`CloseForm`/`clearFormErr`/`failForm`（失败时切到字段所在的页）、`Submit`（保存并连接）/`SaveForm`（仅保存）/`saveFormHost`/`keepSecret`（返回封不住密码的原因，失败不覆盖旧 secret）/`hostFromForm`/`formBasics`/`formKind`/`formAddress`（读地址与用户/端口框，交给 `address.go`）、`keepSecret`/`saveHost`/`keepRow`（表单没有的 `Admin`/`Discovered`/`Hidden`/`Shell` 从旧行继承，ADR-79） |
| `internal/app/forms.go` | 292 | 程序自己开的窗（ADR-67/68）：`form`（`formConnect`/`formSettings`/`formTunnels`/`formAbout`/`formSession`）、`SaveSessionAs`（菜单「保存会话」，预填新建连接窗，ADR-71）与 `formSpec`（`title` 是 `func(a *App) string`、尺寸与最小尺寸、`StateKey` 记位置、内容、`closed` 抹 flag）；`openForm`（已开就 `SetTitle` 后 `Focus`，新开时按主题 `tintCaption`）、`closeFormWindow`（先抹 flag 再 `Close`）、`hasForm`、`Windows`+`formNames`（给控制接口，固定顺序）、`invalidateForms`、`CloseSurface`；窗口用系统标题条（ADR-73）+ `Parent` 但不模态 |
| `internal/app/address.go` | 147 | 一种地址写法，四个入口：`parseAddress`/`splitPort`（`host`、`user@host`、`host:port`、`user@host:port`、`[::1]:22`）、`mergeAddress` 与 `conflict`（串里与框里给了两个不同答案就报错）、`healed`（旧 `hosts.json` 里整条躺在 `host` 上的地址载入时拆开） |
| `internal/app/actions_config.go` | 267 | 主题与配置：`Palette`/`TerminalPalette`/`RememberUI`（`sameChrome` 比过相同就跳过，`dockWeights` 只留非 1 的有限权重）/`SaveSettings`/`applyLook`/`SetLang`/`wantsPassword` |
| `internal/app/paths.go` | 57 | 设置页「高级」背后的三件事：`OpenSettingsFolder`/`OpenProgramFolder`（`mygo.Shell.OpenPath` 开目录）、`ResetSettings`（删 `settings.json` 后 `mygo.App.Relaunch`，删前置 `App.resetting`） |
| `internal/app/api.go` | 388 | 控制工具的注册表与调度：`var tools = joinTools(…)`、`findTool`/`call`/`onUI`、`uiState`/`hostView`、`obj`/`argStr` 等辅助 |
| `internal/app/api_*.go` | 55/175/252/124/245/251/67/59/40/48/480 | 69 个工具按域分文件（上列数字依次是 ui/hosts/sessions/layout/files/tunnel/snippets/triggers/history/vault/windowtools）：layout 里含 workspace 与 panel，windowtools 里含 settings、menu、dialog、form |
| `internal/app/mcp.go` | 235 | MCP/JSON-RPC over HTTP 与 stdio |
| `internal/app/version.go` | 6 | 版本号的唯一来源：`Version`（`mygo.json` 是打包副本，测试盯着两者一致） |
| `internal/app/ssh.go` | 284 | `config`/`sshConn`（记住 `cfg` 与文件视图的 `fileConn`/`fileJump`）与拨号（`dial`/`dialClient`/`ptyTerm`/`algorithmList`/`checkAlgorithms`/`addr`）；`~/.ssh/config` 在 `sshconfig.go`、认证与 host key 在 `sshauth.go` **2026-11-24 拆开**：`term.go` 收 `buildTerm`/`termLook`。 |
| `internal/app/sshconfig.go` | 169 | `~/.ssh/config`：`sshAliases`/`sshImport`（别名当名字、`sshFile` 可替换）、`sshConfig`/`sshValue`/`jumpHost`（ProxyJump 的 `user@host:port` 走 `address.go` 的 `parseAddress`）/`expandTokens` |
| `internal/app/sshauth.go` | 369 | 认证与 host key：`authMethods`/`keyFile`/`expandHome`、`hostKeyCallback`/`unknownHostKey`（`Trust`）/`changedHostKey`（`Replace`）、`knownHostsPath`/`appendKey`/`forgetHost`/`speaksFor`/`matchesHost`、`readKnownHosts`/`readOnce`/`readableLines`/`writeKnownHosts`（读不懂的行只丢那一行，ADR-59） |
| `internal/app/conn.go` | 189 | 把 session 接到真实终端与连接上（`start` = `buildTerm` + 加 tab，`connectAsync` 是三个协议共用的拨号在 UI 线程外那一层；`shellHostOptions` 是壳主机的启动参数，首次与重连同一份），telnet/serial/tcp/shell 四个分支，`shellCommandOf`/`splitArgs`、`dialAsk`（拨号失败该问什么）与 `answered`（拨号结束把还在等的卡收掉） **2026-11-24 拆开**：本地与本地 shell 会话（`OpenLocal`/`OpenLocalNew`/`startLocal`/`localOptions`）在 `local.go`，shell 行（`OpenShell`/`OpenShellNew`/`startShell`/`startShellHost`/`shellCommandOf`/`defaultShell`/`shellCommand`/`splitArgs`）在 `shellsess.go`，终端视图（`buildTerm`/`termLook`）在 `term.go`。 |
| `internal/app/shells.go` `shells_other.go` `shells_windows.go` | 105/78/41 | 这台机器上有哪些壳：`localShell{Name, Command}`、`discoverShells()` 与「重新探测」用的 `adoptShells`（返回 `shellAdopt`：新增/改路径/藏起来/放回去）与 `shellName`；POSIX 读 `/etc/shells` 并用 `runnable` 滤掉 git-shell/rbash 这类，`$SHELL` 排第一、`/bin/sh` 兜底、按程序名去重（`discover` 把 env/readFile/lookPath 三个答案交进来，便于测试）；Windows 是一张候选表 `pwsh.exe` → `powershell.exe` → `cmd.exe`，逐个 `exec.LookPath`、查不到的不写行，行名去掉 `.exe`、`Command` 存绝对路径（`discover` 只要 lookPath 一个答案；ADR-37、ADR-63） |
| `internal/app/textcolor_linux.go` `textcolor_other.go` | 49/7 | `fixTextColor()`：Linux 上经 purego 取 `FcConfigGetCurrent`/`FcConfigParseAndLoadFromMemory`，把 `rgba=none` 追加进 fontconfig，免得 cairo 喷亚像素把文字染成淡绿；其余系统返回 true（ADR-38） |
| `internal/app/telnet.go` | 130 | 纯 telnet：`telnetConn` 拒绝选项、转义 0xFF、`connectTelnet` |
| `internal/app/tcp.go` | 19 | 裸 TCP：`connectTCP`（`net.DialTimeout`，20s），连不上就 `errorConn(err)` |
| `internal/app/serial.go` | 57 | 串口：`dialSerial`（`go.bug.st/serial`，8N1）、`connectSerial` |
| `internal/app/redial.go` | 72 | 自动重连：`redial`（2s/5s/10s 三次，每次调 `dialOnce`）/`dialDone`/`dropped`（哪些会话不自动重连、三次后放弃、`holdRedial` 一次一个） |
| `internal/app/reconnect.go` | 216 | 重连的全部：`Reconnect`/`ReconnectTab`/`reconnect`（手动，先 `Forgive`）、`dialOnce`（按协议分支的唯一个拨号）、`revive`（同 tab 重建终端）、`watchSSH`（`conn.wait` 的错误写成会话的 `EndWith`，`Detached()` 的会话不写也不重拨）、`endText`/`reportsItsOwnEnd`、`holdRedial`/`releaseRedial`（ADR-29/71） |
| `internal/app/relay.go` | 44 | 触发器与历史的接缝：`relayConn` 的 `Read`/`Write`/`Resize` |
| `internal/app/bell.go` `bell_windows.go` `bell_other.go` | 5/21/7 | 响铃：`bellEnabled`（`Settings.Bell != "none"`）与 `ringBell`（Windows 走 `user32!MessageBeep`，别处空实现） |
| `internal/app/log.go` | 148 | 会话日志：`logConn`（在 relay 外面读什么写什么，往 `session.Log` 里写）、`logFileName`、`logFolder`、`sessionLog`（没连接就不建）、`startLog`/`StartLog`/`StopLog`/`OpenLogFolder`（菜单的三条，ADR-71） |
| `internal/app/disconnect.go` | 34 | 断开会话（ADR-71）：`App.Disconnect`（`SetDetached` → `EndWith("Disconnected")` → `Conn.Close()`，标签留着） |
| `internal/app/triggers.go` | 200 | 输出模式 → 自动输入：切行、去色、800ms 冷却、`trigMu`/`lineMu` |
| `internal/app/vault.go` | 174 | 主密码：`secretOf`/`sealSecret`/`SetVault`（读旧密码再换新）/`UnlockVault` |
| `internal/app/history.go` | 177 | 每会话的输入行：`recordInput`、`HistoryView`、`SendLine`、`historyState` |
| `internal/app/snippets.go` | 104 | 片段：增删、`RunSnippet`、`hostForwards`（表单里的隧道：只 trim 两个地址、整条保留 `Name`/`SOCKS`/`Remote`/`Auto`，ADR-79） |
| `internal/app/link.go` | 183 | 隧道借来的连接（ADR-34、ADR-49）：`link` 只当连接本体（`host`/`client`/`jump`/`dialing`/`why`/`code`（失败按码区分，ADR-66）/`secret`（这次拨号专用的 password）/`waiting`）、`linkTo`/`linkOf`、`borrowLinkWith`（已起来就地答复，否则排队后拨号；带这次拨号专用的 password）、`dialLink`（`dialClient` 拨一条不占标签的连接，回来 `answer` 所有 `waiting`）、`answer`、`closeLink`/`closeLinks` |
| `internal/app/tunnelrun.go` | 236 | 隧道这边、连接之外的一切（ADR-49）：`running`（`forwards`/`wanted`）以 host id 存在 `a.runs`、`runOf`/`runOfOrNil`、`startTunnelOn`（借链接，没起来就先记 `wanted`）、`openWanted`、`openOn`、`stopTunnelOn`（最后一条停掉时删条目并 `closeLink`）、`closeTunnels`/`closeRuns`、`openAutoTunnels`、`usableForward`/`containsForward`/`dropForwarder`（失败态不算在跑，重试时摘掉） |
| `internal/app/forward.go` | 251 | 端口转发：`forwarder`（配置 `store.Forward` + 事实 `ln`/`since`/`code`/`err`/`failed`）、`at()`（实际监听地址，端口 0 时就是系统给的那个）、`openOn`（在一条链接上开一个，失败留带码的 forwarder）、`openForward` 按 `Remote` 选 `client.Listen` 还是 `net.Listen`、`listenCode` 归码（`E_PORT_IN_USE`/`E_FORWARD_DENIED`/`E_LISTEN_DENIED`），链接拨不上另有 `E_NO_LINK` 与「没有凭据」的 `E_NO_CREDS`（ADR-66）、`serve` 分流 `direct`/`socks`/`toLocal`、`carry` 双向拷贝 |
| `internal/app/tunnels.go` | 237 | 隧道的 app 侧：`syncTunnels`（每帧把 `a.runs` 里的 forwarder 拍成 `ui.Tunnel` 快照，含 `Linked`、`At`、`Ready`、`Missing`（`missingForward` 的答案，行上写它缺什么）与链接的 `code`/原文；隧道窗口关着时先把每条链接的失败抹掉，红字不跨窗口留着，ADR-66）、`NewTunnel`/`blankTunnel`/`tunnelHost`/`keepTunnel`（新建当场写一条并选中，只给地址，名字与去处空着，ADR-56/57）、`OpenTunnelForm`/`EditTunnel`/`CloseTunnelForm`（关就是存：调 `saveTunnelIfChanged() error`，写不进去就留窗说原因；表单没选中就是空的，ADR-56/84）、`showTunnelErr`、`DuplicateTunnel`（当场抄一条并选中，有名字才拼 `%s copy`，没名字的照旧无名、列表里按地址显示，地址换成 `freeListen` 找到的空闲端口，ADR-61/62）、`MoveTunnel`（同主机那段里换位并写盘，即自动打开的次序）、`OpenTunnels`、`StartTunnel`/`StopTunnel`/`SetTunnelAuto`/`DeleteTunnel`（先 `saveTunnelIfChanged` 再删，ADR-84）、`readyForward`（= `missingForward(f) == ""`，ADR-57/61）、`forwardAt`、`tunnelSpec` 校验（`port` 1..65535、`listenPort` 0..65535；没填的放过，ADR-57）、`formOf`/`splitAddr`、`dropForward`（ADR-16/18/34/49/50/53/54/56/57） **2026-11-24 拆开**：表单（`OpenTunnelForm`/`NewTunnel`/`EditTunnel`/`CloseTunnelForm`/`saveTunnel`/`formOf`/`tunnelSpec`/`splitAddr`/`port`/`listenPort`/`portFrom`）在 `tunnelform.go`，起停（`StartTunnel`/`StopTunnel`/`freeListen`/`readyForward`）在 `tunnelstart.go`；保存不启动（ADR-82）。 |
| `internal/app/files.go` | 353 | 文件视图的数据：列目录、目录内搜索、`sftpClient` 自己拨一条连接（ADR-14）、`OpenPath`/`openPath`/`handOffFiles` |
| `internal/app/editor.go` | 88 | 编辑器的读写两半：`readFile`/`writeFile`（本地与 SFTP）、`OpenEditor`/`SaveEditor`/`CloseEditor` |
| `internal/app/transfer.go` | 277 | 上传下载：原生对话框、`copyFile`、队列（`addTransfer` 留 20 条、在飞的永不丢）、`stopOn` 让取消停在下一次读 |
| `internal/app/panes.go` | 284 | 本地 shell / 面板数据的桥；`CloseOthers`/`CloseRight`/`MoveTab`/`OpenRename`/`SaveRename` |
| `internal/app/startup.go` | 242 | 启动方式、上次的 tab、工作区的存与恢复（`ParseSide` 把旧四象限值折成 `left`/`right`）；`seedShellHosts` 用 `discoverShells()` 写进壳主机（ADR-37），只写有程序的行、都带 `discovered`（ADR-42 去掉了 `Local shell` 那一行） |
| `internal/app/store.go` | 46 | hosts/settings 的读写包装 |
| `internal/layout/layout.go` | 232 | 折分树：分割/删除/归一化/克隆，JSON 即存盘格式 |
| `internal/ui/ui.go` | 376 | State（每帧重置的字段也在这里，含三条坞的 `DockLeft`/`DockRight`/`DockBottom` 与 `DockWeights`、被收起的坞 `panesPutAway`、提示条详情卡的 `EndingsOpen`/`Endings`、隧道删除的第二次确认 `TunnelDel`）/Actions/Form/Ask/`ChangedKey`、会话的便捷访问器、`takeKeys`、`View`；面板数据在 `ui_hosts.go`、落盘名字在 `ui_names.go` **2026-11-24 拆开**：`Actions`/`Form` 在 `actions.go`，`Ask`/`HostKey`/`ChangedKey` 在 `asks.go`。 |
| `internal/ui/ui_hosts.go` | 199 | 面板的数据：`HostsIn`（每帧要，按 query/排序/主机数/`InvalidateHosts` 缓存；`Hidden` 的行不列出，ADR-40）、`hasTag`、`GroupPath`、`GroupChoices`/`UngroupHosts`、`groupNode`/`groupTree` |
| `internal/ui/ui_names.go` | 37 | 落盘名字：`DockSide`/`ViewName`/`ParseView`/`ParseSide` |
| `internal/ui/view.go` | 205 | 一帧的全部布局（`paint` 把窗口主题放到 context 上，主窗与对话框都先调它；`docksAndBody`：`Row{ dockColumn("left"), pageAndBottom, dockColumn("right") }`，没有图标栏（ADR-20）；`pageAndBottom` 是页面 + 下方的第三条坞 `{ work, dockHandle("bottom"), dockStack("bottom") }`（ADR-35）；`dockColumn`/`dockStack` 叠视图：`dockHeights` 由 `DockWeights` 算每格房间、`dockSplitter` 是两格之间 5px 的拖柄（`resizeDockStack` 拖动折回权重、`resetDockStack` 双击回等分），`dockHandle` 拖坞边（底坞拖高度），`dockRoom(side)` 对侧坞是「窗口高 − `MenuRowHeight` − `StatusRowHeight`」（ADR-44）、对底坞是「窗口宽 − 两条侧坞 − 拖柄」，`nodeView` 递归画折分树、`paneView`、`emptyPane` Launchpad 启动台、`findBar`/`closeFind` 是终端的查找条）；`view()` 的 `Column` 是菜单行 + `docksAndBody` + `statusBar`（`statusbar.go`，ADR-44），专注模式下换成 `Column{ focusStrip, work }`（ADR-47）；标签条在 `tabs.go` **2026-11-24 拆开**：坞的尺寸与拖柄（`dockColumn`/`dockStack`/`dockSplitter`/`dockRoom`/`dockHeights`/`resizeDockStack`/`resetDockStack`/`dockWeightFits`/`setDockWeight`/`dockHandle`）在 `dockview.go`，窗格（`work`/`panesView`/`nodeView`/`paneView`）在 `workarea.go`，启动台（`emptyPane`/`launchCard`）在 `launchpad.go`，查找条（`findBar`/`closeFind`）在 `findbar.go`；本行对坞的描述仍按拆分前的写法，读时以 `dockview.go` 为准。 |
| `internal/ui/tabs.go` | 302 | 标签条：`tabBy`/`tabStrip`/`tabMenu`/`tab`（`wt-go` 风格 30px 顶部圆角分段、中键关页、拖换位）、`tabDrag` |
| `internal/ui/focus.go` | 50 | 专注模式（ADR-47）：`focusStrip` 是开着的整条界面（左「专注模式」、右 `F11` 与退出按钮），`barButton` 是菜单行与状态栏上用的小文字按钮（高 20、12 号字、悬停才亮） |
| `internal/ui/palette.go` | 164 | 命令面板：`commands()` 一张带 `group` 的表、`paletteHits()` 按小写子串过滤、`palette()` 用 `Modal` 画 8 行 `listRow`（跟随选中项滚动、每组一条组名），`openPalette`/`runPalette` |
| `internal/app/search.go` | 180 | 内容搜索的走目录与 `filterTypes` |
| `internal/ui/searchPanel.go` | 76 | 搜索卡与结果行 |
| `internal/store/search.go` | 8 | `SearchHit` |
| `internal/ui/session.go` | 98 | 会话设置窗（ADR-68）：`SessionView` = `formWindow` + `sessionPage`；`sessionPage` 是终端路径/参数/工作目录/标签与 `SessionForm` 的副本（`sessionTab` 已删） |
| `internal/ui/metrics.go` | 30 | 窗口共用的尺度：`RadiusControl = 4`、`RadiusCard = 8`、`RadiusDialog = 12`、`RowItem = 26`、`RowList = 30`；胶囊 10、圆点 3、细条 2、方形标记 1 仍是字面量（ADR-77） |
| `internal/ui/themes.go` | 196 | 窗口主题：`families()` 十个家族各两套 `ink`（末一个 Fluent 2 只有颜色是它的，ADR-76）、`palettes()`（`sync.Once`）、`recolor`、`defaultInk`/`defaultLightInk`/`defaultLook(dark)`（空名与未知名落的 WindTerm 那套，深/浅各一半，跟系统）、`windowTheme`/`WindowTheme`、`themeMenu`、`settingsPalette`、`PaletteNames`/`PaletteLabel`；终端版 `terminalFor`、`TerminalThemeFor(key, dark)`、`DefaultTerminalTheme(dark)`、`ansi`/`defaultANSI`/`defaultLightANSI` 十六色表、`systemDark`/`SystemDark`、`terminalMenu`、`settingsTermPalette` **2026-11-24 拆开**：跟随系统、`WindowTheme`/`windowTheme`、`themeMenu`、`PaletteNames`/`PaletteLabel` 在 `themesystem.go`，终端十六色（`ansi`/`defaultANSI`/`defaultLightANSI`/`terminalFor`/`TerminalThemeFor`/`DefaultTerminalTheme(dark)`/`terminalMenu`/`settingsTermPalette`）在 `terminaltheme.go`。 |
| `internal/ui/editor.go` | 41 | 文件编辑器卡：路径条、未保存、保存/关闭、`TextArea` |
| `internal/ui/rename.go` | 24 | 重命名标签页的小对话框（`renameDialog`） |
| `internal/ui/connbar.go` | 100 | 掉线提示条：`connBarHeight = 30`、`connBar`（最后一条原因 + 重新连接 + 详情（n）+ ✕）、`connButton`（带框的小按钮，`Label` 给测试找）、`openEndings`/`endingsDialog`（快照卡片，ADR-29） |
| `internal/ui/panels.go` | 279 | 三条坞，每条是「格 → 标签」两层（ADR-28/35）：`dockSides`、`pane{Views,Active}`、`dockPanes/setDockPanes/paneKeys/dockKey`（格的房间按槽位 `left:0`/`bottom:0` 存）、`putPanel/putInPanel/takePanel`、`switchPanel`（换活动标签，ADR-27）、`moveTab`（同格换位）、`splitPane`/`movePane`/`closePane`、`toggleDock`/`dockShown`/`dockViewOf`/`docksPutAway`（标题栏「窗格」按钮的收起与放回）、`opensView`/`closesView`/`DockOf`/`rememberChrome`、`Shown`、`Docks`（两层名字）、`RestoreDocks(left,right,bottom)`/`SyncPanels`/`adoptWeights`（按视图名存的旧权重迁到槽位）、坞宽/底坞高的常量与夹取、`ParseSide` 的旧值折算 **2026-11-24 拆开**：改视图位置的命令（`putPanel`/`addTab`/`switchPanel`/`moveTab`/`splitPane`/`closePane`/`dropPanel`/`ShowPanel`/`CloseView`/`toggleDock`）在 `dockcmds.go`，宽高的数与夹取（`dockWidth`/`dockHandle`/`dockDefault`/`dockLimits`/`ClampDockWidth`/`ClampDockHeight`）在 `dockwidth.go`。 |
| `internal/ui/rows.go` | 25 | `listRow`：文件/片段/触发器/历史/设置分区共用的可选行（选中给 `t.Selection` 背景 + 1px `t.Accent` 边框，ADR-53、悬停、指针） |
| `internal/ui/files.go` | 236 | 文件视图：路径条、搜索框、条目行、上传按钮 |
| `internal/ui/transfer.go` | 240 | 传输：`transferView`（坞里的传输视图：进度条 + 速度 + ETA + ⏸/▶/✕）、`transferBar`（文件视图上方的最近四行）、`transferMeta`/`transferETA`/`transferSpeed` |
| `internal/ui/history.go` `snippets.go` `triggers.go` | 60/59/41 | 面板的三个列表视图 |
| `internal/ui/tunnels.go` | 325 | 隧道列表与行（原是网络视图，ADR-34，现在挂在隧道窗口的左半边，ADR-52）：`Tunnel`（`store.Forward` + 事实 `Running`/`At`/`Linked`/`Code`/`Err`/`Failed`/`Ready`/`Missing`，ADR-57/61）、`TunnelOrig`（表单里那条隧道的 `Host`+`Listen`）、`TunnelForm`（`Auto`，没有 `On`，ADR-54）、`kindOption`/`tunnelKinds`（三种类型各带一句「哪边监听」的说明，ADR-51）、`pickedTunnel`（表单对着的那条，用于算 `locked`）、`tunnelPlace`（这条在它主机那段里的序号与段长，给 `↑`/`↓` 用，ADR-55）、`tunnelPickList`（按主机分组，空时写说明）、`tunnelPickRow`（40 高：图标 + 名称 + 状态、地址；**名字空着按监听地址显示**、第二行在没填完时写 `Missing` 的缺项、行内不再重复主机名；行尾 `▶`/`■` 是 12pt 带 `Padding(6,8)` 的命中区，直接 `StartTunnel`/`StopTunnel`；按一下行 `Act.EditTunnel` 填进表单，已选中的再按不动；右键只有 `Copy address`）、`tunnelAddress`/`tunnelWhere`（端口 0 写「任意」，在听时用实际端口，没去处时只说监听地址）/`tunnelKind`/`clip`（按 40/22 字符截断）、`tunnelNote`/`tunnelCode`（ADR-61） |
| `internal/ui/tunnelsdialog.go` | 347 | 隧道窗口（ADR-52/61/67）：`TunnelsView`（`formWindow` 的内容 + 左 `tunnelPicker` + 1px 竖分隔 + 右 `tunnelFields` + 底部左侧 `Start all`/`Stop all` 与右侧一颗 `Close`；标题条是系统的（ADR-73），`Esc` 走 `Act.CloseTunnelForm`，窗口本身由 `internal/app/forms.go` 开与关）、`tunnelStatus` 在在听的隧道下面再写一行「先停止再改」、失败时写一行 `Tunnel.Err`（截到 72 字，全文在 tooltip 里，ADR-66）、`tunnelFields`（没选中时是一句话加一颗 `New tunnel` 主按钮；选中时先 `tunnelStatus` 再滚区里的表单：名称与主机一行、类型三张卡、监听端口 / 目标端口 / 目标地址一行（框下挂 `fieldNote` 的即时校验）、监听于 `pickChip`、`0.0.0.0` 的暴露提示、「随 sshterm 启动时打开」（下一行写「保存只记下这个选择」，ADR-82）、预览）、`tunnelStatus`（`● 状态 + 地址` 与 `Start`/`Stop`，不完整时 `Start` 灰着）、`tunnelStatusTip`、`tunnelFooterHint` 已删（ADR-84）、`tunnelFormHint`、`tunnelsAll`（任一在听 / 任一可启动，给底部的 `Start all`/`Stop all`）、`hasTunnelCarrier`、`tunnelFieldsRoom(c)`（取这扇窗自己的高度）、`tunnelHostField` |
| `internal/ui/tunnelpicker.go` | 158 | 隧道窗口的左半边（ADR-61）：`tunnelPicker`（220 宽、`FillHeight`，列表外框 + `+`（菜单：新建隧道 / 复制所选，ADR-56；没有承载主机时灰着、菜单不挂，ADR-58）/ `-`（**按两次**，第一次写 `Forget?`，`State.TunnelDel` 记 `host+\x00+listen`）/ `↑` / `↓`）、`tunnelPickRoom`、`pickCard`/`pickChip`（类型与绑定地址共用，带 `locked`） |
| `internal/ui/tunneldraft.go` | 152 | 表单的字是什么意思（ADR-61）：`ForwardOf`（表单 → `store.Forward`，勾着 `Auto` 时写 `nil`，因为 `nil` 就是开）、`tunnelPreview`、`orQ`、`portIn`、`fieldNote`、`tunnelListenIssue`（端口不是 0..65535、同主机同地址被占）、`tunnelTargetIssue`（目标端口不是 1..65535、目标地址缺） |
| `internal/ui/dialogs.go` | 337 | 新建连接窗（ADR-67）与问一句的卡：`formWindow`（五扇窗唯一的骨架：`st.paint` + `Column(Fill)` + `OnShortcut(KeyEscape, close)`，自绘标题条已随 ADR-73 删掉）/`ConnectView`/`dialogBody`/`dialogTabs`/`dialogTree`/`dialogFooter`、`fieldErr`；`askDialog`/`replaceKey`/`trustKey`/`submitPassword`/`askAgain` 是问一句的卡（密码、保管库口令、主机密钥）；协议页在 `dialogs_pages.go`，vault 卡在 `dialogs_ask.go`（`passwordNote` 说密码靠什么封：Windows 走 `secretnote_windows.go`，其余走 `secretnote_other.go`，ADR-65），关于卡在 `about.go` |
| `internal/ui/dialogs_pages.go` | 419 | 五个协议页与它们的共用字段：`sshPage`/`shellPage`/`serialPage`/`tcpPage`、`nameField`/`nameHostPort`/`colorGroup`/`descriptionField`/`tagsField`/`algorithmFields`、`dialogPage`/`ChooseTab`/`TabPort` |
| `internal/ui/dialogs_ask.go` | 48 | 问一句的两张卡：`vaultDialog`/`submitVault`/`passwordNote`（「关于」卡搬去了 `about.go`） |
| `internal/ui/surface.go` | 24 | `Surface`：程序自己开的六扇窗的名字（`SurfaceConnect`/`SurfaceSession`/`SurfaceSettings`/`SurfaceTunnels`/`SurfaceAbout`/`SurfaceImport`），关窗只报名字（`Actions.CloseSurface`），谁开的谁关（ADR-67） |
| `internal/ui/importwindow.go` | 92 | 导入 `~/.ssh/config` 的结果窗（ADR-74）：`ImportReport`（`File`/`Hosts`/`Note`）与 `ImportView`（`formWindow` + 滚区：文件那一行、导入了几台、每行「名字 — 地址」，名字与地址正是面板上会写成的那两样；一行也没有就说这次没有新的，`Note` 有话说时用 `t.Danger` 画；底部只有一颗「完成」） |
| `internal/ui/about.go` | 133 | 「关于」窗（ADR-67）：`About` 结构体（空字段不画成空行；`Portable` 决定「运行方式」写便携版还是安装版）、`AboutView`（`formWindow` + 滚区，一行）、`aboutCard`（名称/`v`+版本 + `aboutLine` 的键值表 + `aboutPath` 的路径行 + `Note` + 「打开项目主页」/「完成」，不再 `myui.Modal`）、`platformOf`、`howItRuns`（ADR-30、ADR-33） |
| `internal/ui/modal.go` | 52 | 卡片共用的骨架：`modalCard`（`myui.Modal` 写的是自己的副本，交回来状态才听见）、`cardFooter`/`cardFooterBusy`（卡片底部的取消/确认行，`Shrink(0)` 让矮窗口里按钮留在卡内；`Busy` 时确认键按不下去）、`askNote`（卡里那一行：上次为什么没成，或这次还在拨号） |
| `internal/ui/settings.go` | 183 | 设置窗（ADR-67）：`SettingsView`（`formWindow` + `settingsPage`）、`CloseSettings(keep)`（写盘或还原后 `Act.CloseSurface(SurfaceSettings)`）与 `RestoreSettings`（桌面标题条的 ✕：= `settleSettings(false)`，ADR-73）；左栏四个分区（常规/面板/安全认证/高级；关于那一段已删，ADR-31）、六张卡（启动/语言/主题/重连/终端/日志）、高级页（`settingsAction`/`settingsFolder`：壳的「重新探测」与「删掉这些行」+ 两个目录 + 重置的两步确认 `State.ResetAsk`，结果写在 `State.ProbeNote`）与取消/应用/确定 **2026-11-24 拆开**：六张卡（`settingsGeneral`/`settingsTerminal`/`settingsLogging`/`settingsPanel`/`settingsSecurity`/`settingsAdvanced`）在 `settingspages.go`，探测与起始目录（`probe`/`forgetGone`/`goneShells`/`settingsFolder`）在 `settingsmachine.go`。 |
| `internal/ui/panel.go` `menu.go` `chrome.go` `statusbar.go` | 402/317/101/117 | 左/右面板（`pane`/`paneHeader` 一格一个头：标签条 `paneTab`（可拖动换位，`paneTabDrag`）+ 这个视图的按钮 + 齿轮（拆分这一格、切换面板 ▸、移动至 ▸ 左/右/底部）+ ✕；`panel` 是单个视图自成一体，`blankPane` 是拆分留下的空格子，名字由 `panelLabels`/`panelLabel` 给且不写条目数（ADR-26/27/28/48），数量在底部 `panelStat`、`groupRows` 递归画会话树、`hostProtoTag` 协议徽标、`openedExtra` 开视图后的附带动作）、菜单栏（七条：`menus` 表把名字与条目函数放在一起，每条的条目在 `sessionMenu`…`helpMenu` 里，见 ADR-45/48；视图菜单三条 `Panel`/`Theme`/`Terminal theme`）、系统标题栏下那一行菜单（高 `MenuRowHeight = 30`，左边菜单、右边两颗窗级按钮：「窗格」`iconSplitSide` 下拉三条坞（ADR-35）与「隧道」`iconRoute`（`TunnelsRunning` 时亮起，ADR-34），会话名在窗口标题里，ADR-17）；菜单的 canvas 在 `menu_draw.go` **2026-11-24 拆开**：连接面板的列表（`hostTree`/`hostRow`/`hostIcon`/`rowMenu`/`hostMenu`）在 `hosttree.go`，会话列表（`sessionList`）在 `sessionlist.go`。 |
| `internal/ui/icons.go` | 99 | 内嵌的 Remix Icon 集（`icons/svg/*.svg` 走 `//go:embed`）、`loadIcon`、`iconButton`、`pick`（按状态挑实心/描边）；`route-line`/`route-fill` 是自己画的那颗网络图标 |
| `internal/ui/menu_draw.go` | 211 | 菜单的画法：`menuPopup`/`drawMenu`/`menuPressKeys`/`menuRow`/`menuBeside`/`besideRow`（子菜单是主面板的兄弟，不能放 Children），`menuHint` 画条目右侧的快捷键（ADR-70） |
| `internal/session/session.go` | 432 | `Terminal` 接口与 `Session`（一个 tab：标题、重连、钉住、尺寸、`Ending{At,Why}` 列表（最多 8）与 `EndWith`/`Endings`/`EndingShown`/`DismissEnding`/`Forgive`；新加的 `Closed()`/`Dead()` 给状态栏问状态，不去比 `State()` 的译文；`Log` 与会话级的日志（ADR-71）、`detached`/`SetDetached`/`Detached` 给断开会话用） |
| `internal/session/log.go` | 71 | 会话自己那份日志（ADR-71）：`Log` 的 `Keep`/`Stop`/`Writing`/`Path`/`Write`（没文件就把字节丢掉，读者不知道） |
| `internal/session/pane.go` | 42 | `MaxPanes = 4` 与 `Pane` 的 `At`/`Add`/`Show` |
| `internal/session/set.go` | 260 | `Set` 的全量：增/切/关/拆/合、`PrunePanes`、`Snapshot`/`Restore` **2026-11-24 拆开**：折分（`Split`/`SplitOf`/`Unsplit`/`PrunePanes`/`ensureLayout`）在 `split.go`，关闭（`ClosePane`/`CloseTab`/`CloseKey`/`CloseID`/`CloseCurrent`/`closeIn`）在 `close.go`，落盘（`Snapshot`/`Restore`）在 `snapshot.go`。 |
| `internal/store/dockorder.go` | 29 | `DockOrder`（`[][]string`：一条坞的格与每格的标签）与它的 `UnmarshalJSON`——先按嵌套读，读不出再按旧的扁平 `[]string` 读成每块各一格（ADR-28） |
| `internal/store/config.go` `settings.go` `workspace.go` `secret_windows.go` `secret_other.go` | 291/167/55/66/134 | hosts.json（含 shell host 与 tags、`forwards` 的 `name`/`auto`、发现来的壳的 `discovered`/`hidden` 与 `Host.Gone()`/`Host.CanCarryTunnel()`（「这台主机能不能承载隧道」的唯一判据，ADR-60）、`Forward.Same`（两条隧道是不是同一条，ADR-61），ADR-40）、settings.json（含 `palette`/`font`/`termTheme` 与界面配置 `ui`，其中有 `dockWeights`）、workspace.json、DPAPI；非 Windows 的 `secret_other.go` 是 `Protect`/`Unprotect` 的 AES-GCM 版，密钥为数据目录里的 `secret.key`（`loc1:` 前缀，ADR-65） |
| `internal/app/uithread_test.go` | 25 | 测试的窗口线程（ADR-36）：`uiThread(a)` 挂一条缓冲 64 的队列，`Do` 在无窗口时把回调投进去，返回的 `pump` 在测试自己的 goroutine 上把它们跑掉——链接的字段才不会让拨号 goroutine 与测试双向读写 |
| `internal/app/importssh_test.go` | 137 | `ImportSSH` 之后窗里有什么（ADR-74）：自造 `~/.ssh/config` 并把 `sshConfigPath` 指向它，值由 `sshAnswers`（`sshFile` 的替身）回答，所以不碰这台机器真正的 `~/.ssh/config`；四条：补进了什么（已存的名字不重复、窗里只列新进来的）、文件读不到时窗里说为什么、第二次导入「没有新的」且列空、关窗把 `Import` 抹掉 |
| `internal/ui/importwindow_test.go` | 90 | 导入结果窗（ADR-74）：列表里每行是名字与面板上写的那条地址（未填的按名字回退，与 `hostRow` 一致）、一行也没有时写「没有新的」、`Note` 用 `t.Danger` 画、按 `Esc` 只发一次 `CloseSurface(SurfaceImport)`、一颗「完成」也叫 `Actions.CloseSurface` |
| `internal/app/deps_test.go` | 91 | 依赖方向与纯包的规则：`rules` 表（`TestDeps`）、`pure` 切片（`TestPure` 禁 `os`/`filepath`/注册表），用 `go list` 读真实 import |
| `internal/app/form_test.go` | 129 | 编辑一条主机不把它改坏（ADR-79）：三条隧道（带名字且关掉自动开 / SOCKS / 远程）`formOfHost`→`hostFromForm` 往返后逐字段相等、没人填的隧道行被丢掉、`saveHost` 之后 `Discovered`/`Hidden`/`Admin`/`Shell` 还在（数据目录由 `t.Setenv` 指到临时目录） |
| `internal/store/dark_windows.go` `dark_other.go` | 61/8 | `SystemDarkMode()`：读系统明暗（advapi32，缓存 2 秒），「跟随系统」的主题靠它；别处恒 false |
| `internal/store/file.go` | 119 | `DataDir`（exe 旁有 `data` 目录就是便携版，`Portable()` 报给关于卡片，ADR-33）/`portableDir`/`exeDir`（可换，测试用）/`dataPath`/`readJSON`/`writeJSON`：路径、缺文件不算错、缩进与 0600 |
| `internal/store/snippets.go` `triggers.go` `history.go` | 37/44/37 | snippets.json、triggers.json、history.json |
| `internal/store/vault.go` | 95 | scrypt + AES-GCM：`SealVault`/`OpenVault`/`IsVaultSecret` |
| `internal/i18n/i18n.go` + `lang_*.go` | 27/475/16/19 | 英文字面量 → 中文 map（单数与复数都写，页脚 n==1 走单数），系统语言探测 **2026-11-24 拆开**：那张表本身搬去了 `zh.go`，`i18n.go` 只剩 `Set`/`Lang`/`T`。 |
| `internal/sshfixture/fixture.go` | 400 | 测试用的 SSH 服务器：密码/公钥认证、pty 回显 shell、SFTP（`sftp.NewServer`）、`direct-tcpip` 与 `tcpip-forward` 两个方向、`Conns` 计数；`Options` 全空则 127.0.0.1:0 + test/test |

## 拆开的文件（2026-11-24，ADR-60）

一屏装不下的大文件按职责拆开。每个新文件的第二行起有一段头注释，写明「这里面是什么 / 谁调它 / 为什么单独一个文件」——Go 没有运行时动态加载，文件就是上下文单元，改一处只读一个文件。下表是该头注释的中文版。

### 来自 `internal/app/conn.go`、`internal/app/ssh.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/app/local.go` | 44 | 本机 shell 作为标签页：`OpenLocal`/`OpenLocalNew`/`startLocal`/`localOptions`；程序本身在 `shellsess.go`，这里只是装它的会话 |
| `internal/app/shellsess.go` | 153 | shell 行的程序与选项：`OpenShell`/`OpenShellNew`/`startShell`/`startShellHost`/`shellCommandOf`/`defaultShell`/`shellCommand`/`splitArgs`；只有 `Protocol == "shell"` 的行会走到这里 |
| `internal/app/term.go` | 131 | 一个会话画在哪个终端里：`buildTerm`（主题、回滚、鼠标、铃声）、`termLook`；`openSSH`/`startLocal`/`startShell` 各调一次 |

### 来自 `internal/app/tunnels.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/app/tunnelform.go` | 356 | 造/改一条隧道的表单：`OpenTunnelForm`/`NewTunnel`/`EditTunnel`（**先写盘再换行**，`saveTunnelIfChanged`）/`CloseTunnelForm`（唯一的按钮：写下来再关，存不上把窗口抬起来）/`saveTunnelIfChanged`/`saveTunnel`（写盘前 `forwardsOfAll` 快照、失败 `restoreForwards`）/`tunnelFormChanged`/`formOf`/`tunnelSpec`、端口读法 `splitAddr`/`port`/`listenPort`/`portFrom`（ADR-61/84） |
| `internal/app/tunnelstart.go` | 200 | 一条隧道的起与停：`StartTunnel`（没有开着的主机时借它的链路）/`StartAllTunnels`/`StopAllTunnels`（窗口底部的切换，ADR-83）/`StartTunnelWith`（用卡上刚输的 password 拨这条链路）/`askTunnelPassword`（把 `ui.Ask` 立起来问这条隧道的 password，ADR-66）/`StopTunnel`/`freeListen`/`readyForward`/`missingForward`（缺监听端口 / 缺目标地址 / 缺目标端口） |

### 来自 `internal/ui/view.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/dockview.go` | 303 | 坞这一列与尺寸算术：`dockColumn`/`dockStack`/`dockSplitter`/`dockRoom`/`dockHeights`/`resizeDockStack`/`resetDockStack`/`dockWeightFits`/`setDockWeight`/`dockHandle`；不画会话、不读主机 |
| `internal/ui/workarea.go` | 142 | 标签页里的会话按槽位画出来：`work`/`panesView`/`nodeView`/`paneView`，递归走 `internal/layout` 的折分树 |
| `internal/ui/launchpad.go` | 70 | 启动台（没有会话时那一页）：`emptyPane`/`launchCard`（新建连接、本地终端两张卡 + 命令面板的键）；**不列主机**（ADR-80），只有 `view.go` 调它 |
| `internal/ui/findbar.go` | 74 | 终端的查找条：`findBar`/`closeFind`；只有 `pane.go` 打开它 |

### 来自 `internal/ui/panels.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/dockcmds.go` | 240 | 改视图位置的命令：`putPanel`/`addTab`/`switchPanel`/`moveTab`/`splitPane`/`closePane`/`dropPanel`/`ShowPanel`/`CloseView`/`toggleDock`；改的是 `panels.go` 的模型，两份要一起读 |
| `internal/ui/dockwidth.go` | 84 | 坞有多宽、拖到哪儿为止：`dockWidth`/`dockHandle`/`dockLeftMin`/`dockDefault`/`dockLimits`/`ClampDockWidth`/`ClampDockHeight` |

### 来自 `internal/ui/panel.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/hosttree.go` | 249 | 面板列连接时的内容：`hostTree`/`hostRow`/`hostIcon`/`hostProtoTag`/`rowMenu`/`hostMenu`；行上的命令一律走 `State.Act` |
| `internal/ui/sessionlist.go` | 63 | 面板列会话时的内容：`sessionList`（同一主机开两次时带序号） |

### 来自 `internal/ui/ui.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/actions.go` | 244 | 窗口向 app 提的全部要求：`Actions` 接口 + `Form`；窗口不 import `app`，这个接口就是全部契约 |
| `internal/ui/asks.go` | 64 | 问用户的那张卡：`Ask`/`HostKey`/`ChangedKey`（现在看到与 known_hosts 记得的两枚指纹）；`Ask.TunnelListen` 说这条问题来自某条隧道（ADR-66） |
| `internal/ui/colors.go` | 46 | 标签页的颜色：`tabColors`/`colorOf`/`colorLabel`（调色板的小写名 → 表里大写开头的那个，菜单用）；只发颜色，不画，标签条与会话列表都问它 |

### 来自 `internal/ui/themes.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/themesystem.go` | 112 | 窗口有哪些外观、用哪一个：`systemDark`/`SystemDark`/`WindowTheme`/`windowTheme`/`themeMenu`/`PaletteNames`/`PaletteLabel` |
| `internal/ui/terminaltheme.go` | 200 | 调色板的终端版：`ansi`/`defaultANSI`/`defaultLightANSI` 十六色、`terminalFor`/`TerminalThemeFor`/`DefaultTerminalTheme(dark)`/`terminalMenu`/`settingsTermPalette` |

### 来自 `internal/ui/settings.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/ui/settingspages.go` | 229 | 设置页里六张卡：`settingsGeneral`/`settingsTerminal`/`settingsLogging`/`settingsPanel`/`settingsSecurity`/`settingsAdvanced`；按钮都经 `State.Act` |
| `internal/ui/settingsmachine.go` | 66 | 两件要问这台机器的事：`probe`/`forgetGone`/`goneShells`、`settingsFolder` |

### 来自 `internal/session/set.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/session/split.go` | 105 | 折分：`Split`/`SplitOf`/`Unsplit`/`PrunePanes`/`ensureLayout`，只改 `internal/layout` 的树 |
| `internal/session/close.go` | 114 | 关掉一个会话与它所在的标签页：`ClosePane`/`CloseTab`/`CloseKey`/`CloseID`/`CloseCurrent`/`closeIn`；「关掉」的含义只在这一个文件里 |
| `internal/session/snapshot.go` | 48 | 落盘的形状：`Snapshot`/`Restore`/`Snapshot` 类型；每个会话里面是 store 的，这里只记它们坐在哪儿 |

### 来自 `internal/i18n/i18n.go`

| 文件 | 行数 | 是什么 |
| --- | --- | --- |
| `internal/i18n/zh.go` | 491 | 英文字面量 → 中文的那张 map（`i18n.go` 只剩 `Set`/`Lang`/`T`）；漏掉的字符串会保持英文，看得见而不是消失 |
