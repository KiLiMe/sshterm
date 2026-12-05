# 路线图

写这份文档的原因：一次需求给了五条主线，做完的部分散在十几个提交里，
没做完的部分散在脑子里。这里把「想要什么」和「做到哪了」分开写清楚，
下一个接手的人（或下一个 AI）照着往下走就行。

需求原文（2026-11-07）在五条主线里各取一句，见每节开头的引用。

---

## 第 0 阶段：地基（已完成）

| 能力 | 提交 | 说明 |
| --- | --- | --- |
| 树状窗格，最多 4 个 | `e20844c` | `internal/layout` 纯数据树，拖动分隔线改的就是存盘的比例 |
| 布局与打开的 tab 随窗口关闭保存 | `e20844c` | `%AppData%\sshterm\workspace.json` |
| 面板文件视图（本地 / SFTP） | `8f5c4b9` | `files.open`，跟随聚焦会话 |
| 上传下载 + 进度条 | `fb1ce01` | 右键下载、路径条上传、`files.upload/download` |
| 拖文件到面板即上传 | `9fd043d` | `Element.DroppedFiles()` |
| 断线自动重连 | `f6b0d85` | 2s/5s/10s 三次，默认关、设置可开（ADR-43） |
| 掉线提示条 + 原地重连 | `37e8279` `f714a65` | 会话上记 8 条 `Ending{At,Why}`，格子顶上 30 高的 `connBar`：「重新连接」「详情（n）」✕；菜单的「重新连接」也改成原地（ADR-29） |
| 关于卡片（同 wt-go） | `0495c58` `1b3bae3` | 版本 / 提交 / mygo / 运行环境 / 终端 / 许可 / 项目主页 / 设置文件（+ 会话日志，日志开着才有），空字段不画；提交号从 `debug.ReadBuildInfo` 读（ADR-30）；只有这一处，设置页的关于段已删（ADR-31）；终端那一行改由 `terminal.ConPTY()` 报，随包带 dll 才写「随程序带的」（ADR-32，`6c749b0`） |
| 广播输入 | `9fc3cb2` | 只发给每个窗格**当前**会话；2026-12-01 删掉（ADR-69，用户「暂时用不到」） |
| 会话菜单（照 WindTerm 补） | `2088f6a` `852e6da` | 菜单栏第一条的清单：新建连接 / 本地终端 / 重新连接 / 断开会话 / 关闭标签页 / 关闭所有标签页 / 保存会话 / 将选择另存为…（永久灰）/ 日志 ▸（开始记录 / 停止记录 / 打开日志文件夹）/ 首选项 ▸ / 退出；右侧只写真绑上的 `Ctrl+Shift+W`/`Ctrl+Shift+Q`，`Alt+字母` 不写不绑（ADR-70）；第二部分把日志放到会话上、断开会话留标签（ADR-71） |
| 片段 Snippets | `870a894` | `%AppData%\sshterm\snippets.json` |
| 触发器 Triggers | `6698826` | 输出匹配 → 回写一行；800ms 冷却 |
| 命令历史 + 搜索 | `0a9fde7` | `%AppData%\sshterm\history.json`，每会话 500 行 |
| telnet | `c0e765a` | 自己实现选项拒绝与 0xFF 转义 |
| 串口 | `cf3bcda` | `go.bug.st/serial`，帧格式可选（数据位/校验/停止位，无流控） |
| TCP 原始套接字 | `1a769ec` | 无协议、无重连、无文件 |
| 加密保管库 | `54dbfe9` `c17d8b9` | scrypt + AES-GCM，启动即问主密码 |
| 端口转发隧道 | `0f50195` | 随会话开关，重连后重开 |

---

## 阶段 1：输入与搜索

> 「智能补全与搜索：能根据历史记录和上下文补全命令、路径；支持在输出、
> 历史记录和远程文件中快速搜索。」

- [x] 历史搜索（面板历史视图 + `history.list {query}`）
- [x] 远程文件搜索（`files.search`，深度 4、300 命中预算）
- [ ] **1.1 Tab 补全（历史）** — 卡在拦截点上，见 `docs/todo.md`
- [x] 1.2 终端输出内搜索（`Ctrl+F` 打开查找条：高亮 + 上/下一个 + 计数；工具 `sessions.find` 也能驱动）
      命中列表；mygo 只给 `Terminal.Text()`，没有滚动定位 API，所以要
      自己记住每帧文本与滚动位置
- [ ] 1.3 路径补全 — SFTP 侧可用 `cl.ReadDir` 逐段补全，本地用
      `os.ReadDir`；触发键用 Ctrl+Space，避开 shell 自己的 Tab
- [x] 1.4 命令面板（Ctrl+Shift+P）— 把 rail 的八个视图、分割、重连
      收进一个可搜列表。`internal/ui/palette.go`：Ctrl+Shift+P 与
      「帮助 → 命令面板…」两个入口，`Modal` 里八个 `listRow`、小写子串过滤、
      箭头选、回车跑；`ui.state` 的 `palette` 给自动化看（真窗口里打字前先点一下输入框，或用粘贴：合成中的字母是 IME 的 marked text，
      见 `docs/todo.md` 的已知问题）

验收：在一个 SSH 会话里打 `git co` 按 Tab 能补成 `git commit -am "…"`；
按 Ctrl+F 能在输出里找到上一屏的错误行。

---

## 阶段 2：文件与传输

> 「内置 SFTP 与文件传输：直接在侧边栏拖拽即可在本地和远程之间传文件，
> 也支持 Zmodem 传输。」

- [x] 上传（右键、拖放、`files.upload`）
- [x] 下载（右键、`files.download`）
- [ ] 2.1 Zmodem — 需要实现 `rz`/`sz` 的帧协议（`ZRQINIT`/`ZFILE`/
      `ZDATA`/`ZEOF`），在 `relayConn.Read` 里嗅探 `**\x18B00` 头；
      先做 **sz 接收**（远端 → 本地写盘），再做 rz 发送
- [ ] 2.2 远程 → 本地拖拽 — 面板行拖出到资源管理器，Windows 侧要
      `IDataObject`，mygo 目前只给了「拖入」。短期改用「拖到终端以外的
      「下载区」」这种自制目标
- [ ] 2.3 双栏文件视图 — 左本地右远程，中间两列都带面包屑；拖动源/目标
- [x] 2.4 传输队列 — `State.Transfers` 留 20 条，有了自己的坞视图（`ViewTransfers`，第一笔拷贝时自动摆到左侧）：行内进度条、速度、ETA，⏸/▶ 暂停继续（`gate.hold` 在 `stream.Read` 里等，已写的字节不丢）、✕ 取消（`stream` 让拷贝在下一次读停下）；工具 `files.pause`/`files.resume`/`files.cancel`。还差：并发上限、失败重试、把队列摆到窗口底部的常驻面板带

验收：在面板里对 `/var/log` 右键下载到桌面；`sz` 一个文件能弹出保存框。

---

## 阶段 3：会话组织

> 「界面像 IDE，带有标签页、可分割窗格、会话树和文件浏览器，布局可保存。」

- [x] 标签页、可分割窗格、布局保存
- [x] 本地终端可保存成 host（程序/参数/工作目录/标签，见 `docs/protocols.md`「本地终端也是一种 host」）
- [ ] 标签栏与按标签分组：`Host.Tags` 目前只参与筛选
- [x] 文件浏览器（面板文件视图）
- [x] 3.1 会话树 — `Host.Group` 用 `>` 分层（`prod>web`），`internal/ui/panel.go` 的
      `groupRows` 递归画、`State.Collapsed` 折叠、组菜单与 `hosts.move`
      归类（`148ea2d`、`cf52fc8`）；**还差拖拽归类**，数据侧仍是字符串
- [ ] 3.2 布局预设 — 保存若干份 `layout.Node`，`layout.split` 之上加
      `layouts.list/save/apply`
- [x] 3.3 标签页颜色与改名 — 右键 tab 的「标签页颜色」（`sessions.colour`，写回
      hosts.json）与「重命名…」（`internal/ui/rename.go`、`Act.OpenRename`/`SaveRename`、
      `sessions.rename`；名字只在内存里，不落盘）

验收：新建一个「生产」分组，把三台机器拖进去，折叠后只剩一行。

---

## 阶段 4：协议与网络

> 「支持端口转发、隧道以及断线自动重连。」（转发与重连已做，剩下的在这里）

- [x] 本地转发（`-L`）
- [x] 断线自动重连
- [ ] 4.1 密钥 passphrase 与 ssh-agent — `x/crypto/ssh` 的
      `ParsePrivateKeyWithPassphrase` + `agent.NewClient`，拨号前试
      `SSH_AUTH_SOCK`；这是 `ProxyJump` 真正的解法
- [x] 4.2 动态转发（`-D`，SOCKS5）— `store.Forward.SOCKS` 把监听地址变成代理：
      `forwarder.serve` 分流到 `direct`/`socks`，`socksTarget` 读握手与 CONNECT（无认证，
      只 CONNECT），`socksAddr` 认 IPv4/域名/IPv6；对话框每行可加代理（`+ Add SOCKS proxy`），
      工具 `forwards.add {socks: true}`、`forwards.list` 带 `socks`/`label`
- [x] 4.5 SSH 算法按主机选 — `Host.Kex`/`Mac`/`Cipher`/`HostKey`（逗号分隔、按顺序），`internal/app/ssh.go` 的 `algorithmList` 填进 `ssh.ClientConfig` 的 `KeyExchanges`/`Ciphers`/`MACs` 与 `HostKeyAlgorithms`，提交前用 `checkAlgorithms` 对 `ssh.SupportedAlgorithms()` 校验（库对不认识的名字是静默丢弃），错了把对话框切到 SSH 页
- [x] 4.6 远程转发（`-R`）— `store.Forward.Remote` 让服务器 `client.Listen` 监听、每条连接由 `toLocal` 从本机拨 `spec.To`；对话框每行的箭头就是方向，点一下掉转，`Label()` 写成 `to ← listen`；工具 `forwards.add {remote: true}`，`forwards.list` 带 `remote`。服务器拒绝（没开 `AllowTcpForwarding`）报 `E_FORWARD_DENIED`。
      验证：`internal/app/fixture_test.go` 的 `TestARemoteTunnelIsListenedOnByTheServer`（fixture 的 `tcpip-forward` 实现真监听并回 `forwarded-tcpip`）；`scripts/verify.ps1` 连上后的截图 `tmp_verify/sshterm.png`。
- [x] 4.7 转发的运行时与错误码 — `forwarder` 带 `since`/`code`/`err`/`failed`，开不了不丢、错误分 `E_PORT_IN_USE`/`E_LISTEN_DENIED`/`E_FORWARD_DENIED`/`E_TARGET_UNREACHABLE`；`forwards.stop` 只关这一次、`forwards.start` 在现有会话上重开、`forwards.delete` 关掉配置（ADR-15）。
      验证：`TestATakenPortSaysWhy`（占着的端口报 `E_PORT_IN_USE`）+ `forwards.list` 的 `state`/`code`。
- [x] 4.8 网络视图与「新建隧道」卡片（ADR-16）— 第八个视图 `ViewNetwork`：每台主机的隧道摊成一张按主机分组的列表（名称、`监听 → 目标`、监听中/已停止/无会话/错误码），行内一颗 启动/停止，右键有 复制地址、编辑… 与 删除（编辑只在没在监听时可用）；标题行的 `+` 打开卡片（名称/类型/主机/两个端口/目标地址/监听于/连接时自动打开/预览）。`store.Forward` 加 `Name` 与 `Auto *bool`（`nil` = 随会话开），`App.syncTunnels()` 每帧拍快照给 ui，工具 `forwards.add` 多 `name`/`auto`。
      验证：`TestATunnelRowStartsOrStops`（有会话才给 Start）、`TestATunnelRowSaysWhatIsWrong`（码 → 一句话、tooltip 是原文）、`TestTheTunnelDialogSaysWhatItWillDo`（卡片字段与预览，SOCKS 时没有目标）、`TestATunnelFormBecomesATunnel`（表单 → `store.Forward` 的三个方向）、`TestTheTunnelFormIsCheckedBeforeItIsSaved`（卡片交给 app 的表单校验：主机、两个端口的范围、目标地址，SOCKS 不要目标）。还差：分类（`分类` 那一栏没做）、跨主机中转。
- [x] 4.8b 编辑已有的隧道 — 行右键多一项 编辑…（运行中灰着，见下）：`Act.EditTunnel(host, listen)` 用 `formOf(store.Forward)` 把地址拆回四个字段预填卡片，`State.TunnelFrom`（`ui.TunnelOrig{Host, Listen}`）记住开框时那条；保存时先 `dropForward` 摘掉原条目再追加新的，所以能改端口、也能换主机（换主机等于搬家：旧的那一刻本来就没在监听）。保存后**不自动监听**，与「先停止才能改」同一条规矩。验证：`TestATunnelReadsBackAsTheBoxThatMadeIt`（`store.Forward` → 表单 → `ForwardOf` 回到原样）、`TestAnAddressSplitsAtItsLastColon`、`TestEditingATunnelOpensTheBoxOnIt`、`TestDroppingATunnelKeepsTheRest`、`TestATunnelRowStartsOrStops`（运行中点不动编辑、停着能点、`EditTunnel("h1","127.0.0.1:8080")`）、`TestTheTunnelDialogSaysWhatItWillDo`（标题换 `Edit tunnel`）。
- [x] 4.8f 一条坞里多块面板以标签共存（ADR-28）— 用户贴 WindTerm 的标签条与「拆分(S)」说「在同一列下方再开一格 空标签 先只做同一格内前后排序」：坞从「一格一视图」改成 `[]pane`（`Views`/`Active`），`putPanel` 往最后一格加标签，`switchPanel` 换活动标签，新增 `moveTab`/`splitPane`/`movePane`/`closePane`/`putInPanel`/`showFront`；格的房间改按槽位 `dockKey(side, at)` 存，旧设置里按视图名存的权重由 `adoptWeights()` 迁过来；`ui.dockLeft`/`ui.dockRight` 变两层数组，`store.DockOrder` 兼读旧的扁平格式；面板头变成标签条（`myui.ScrollHorizontal`）+ 齿轮（拆分这一格 / 切换面板 ▸ / 移动至 ▸）+ ✕。验证：`TestTheGearSplitsThePane`/`TestAnEmptyPaneCanBeClosed`/`TestATabMovesAlongItsStrip`/`TestTheWeightsOfOlderSettingsFindTheirPanes`/`TestAPaneMovesToTheOtherSide`/`TestSwitchingATabKeepsThePane`/`TestOpeningAPanelAddsATab`/`TestTheGearSwitchesThePanel`。
- [x] 4.9 设置页的「高级」分区 — 第五个分区 `Advanced`：设置目录与程序目录两条只读事实（`store.DataDir()` 与 `os.Executable()` 在 `newApp` 里取好，经 `ui.State.SettingsDir`/`ProgramDir` 交给界面），各自一颗「打开」走 `mygo.Shell.OpenPath` 开目录；重置卡的「删除并重启」删 `settings.json` 再 `mygo.App.Relaunch()`，删前置 `App.resetting` 让 `onClosed` 不回写标签/界面/工作区。工具 `dialog.open` 的 `section` 改由 `ui.SettingsSectionOf` 解。验证：`TestTheAdvancedSectionShowsWhereTheFilesAre`。
- [x] 4.8c 隧道默认不随会话打开（ADR-18）— 用户实测「一启动连接隧道就一起启动」，因为 ADR-16 的 `Auto` 缺省为开。现在新造的隧道显式写 `auto: false`（卡片默认不勾、`forwards.add` 省略 `auto` 也是 false，旧记录没有这个字段仍读作开），网络视图行的右键菜单多一项「随连接打开」（`internal/ui/network.go` 的 `tunnelRow`，行上只留一个 `auto` 小标签）改「下一次连接要不要开」，改完立刻生效：开就在现有会话上开，关就关掉但留在主机上；接口侧对应 `forwards.auto`。顺手修了 `openForwards`：以前先 `stopForwards` 再重开，加一条隧道会把同主机手动启动的隧道一起掐掉，现在按 `sameForward` 留下仍一致的、只关消失的、只开缺的。验证：`TestATunnelRowTurnsOpeningWithTheSessionOff`、`TestANewTunnelDoesNotOpenWithTheSession`、`TestTurningATunnelOffIsSaved`（`hosts.json` 里真有 `"auto": false`）。
- [x] 4.8d 坞的份额与隧道行照 NyaTerm 重排（ADR-19）— 坞里视图的高度改成按**权重**分（`ui.dockWeights` 落盘，等于 1 不写），拖动把高度折回权重、视图增减时按权重重算，双击分隔条回等分；**分隔是坞自己排的**（每格显式高度 + 5px 拖柄 `dockSplitter`，中间 1px 线 `.PassThrough()`），因为 mygo 的 `SplitVertical*` 的 pane basis 是内容高度（实测 75% 只排出 205/520，`Basis(0)` 包装还会塌成 40px 标题栏）。隧道行改成两行：名称 + 状态 + `auto` 只读标签 / 地址（超 40 字符截断，种类进 Tooltip），行上的 `Auto` 复选框换成右键菜单项「随连接打开」；顺手补了页脚单数的中文（`1 tunnel` 这类以前回落英文）。验证：`internal/ui/dock_test.go` 八个用例（等分、拖动折回权重、3:1、无效权重当平均、拖不到 100%、加视图按权重重算、`dockRoom` 减菜单栏、无头拖动与双击），`TestATunnelRowTurnsOpeningWithTheSessionOff`、`TestTheDockWeightsAreKept`。
- [x] 4.10 隧道与会话解耦，入口搬到标题栏（ADR-34）— 用户贴 WindTerm 的「隧道」对话框与菜单条按钮说「把隧道功能做出来并保持独立链接」「标题栏按钮 「网络」面板不保留」。隧道不再跑在标签里：`internal/app/link.go` 的 `link` 是这台主机隧道共用的那条 SSH（`dialClient` 拨，不占标签），`a.links` 以 host id 为键，第一条隧道拨它、最后一条停掉才关；`StartTunnel` 不再需要会话，`forwards.start` 在链接还没连上时回 `state: dialing`，链接拨不上写 `E_NO_LINK`。「网络」面板与 `ViewNetwork` 删除（面板视图回到七个），隧道列表进标题栏那颗 `iconRoute` 按钮抬起的卡片（`internal/ui/tunnelsdialog.go`，宽 560、列表 80~320 高、底部 `New tunnel…`），左侧菜单/命令面板里不再有这一项。`auto` 的含义从「随会话打开」变成「随程序启动打开」（`openAutoTunnels()` 在 `up()` 里跑一次）。验证：`TestALinkGoesWithItsLastTunnel`、`TestATunnelRowStartsOrStops`（没有标签也给 Start）、`TestTheTunnelDialogSaysWhatItWillDo`、`go test ./internal/...` 全绿。
- [x] 4.11 第三条坞在页面下方（ADR-35）— 用户先说「新增第三条坞」，再补「这个做出来」（标题栏按钮的下拉：左侧窗格/右侧窗格/底部窗格）。`ui.State` 多一条 `DockBottom []pane` 与 `DockBHeight`，`dockSides` 成三值，`DockSide` 认 `bottom`；布局里 `pageAndBottom` 把页面那格排成 `Column{ work, dockHandle("bottom"), dockStack("bottom") }`，底坞只吃两侧剩下的宽度、格子横排（5px 竖拖柄、权重即宽度份额），高度默认 220、夹 120–720、落 `ui.dockBottomHeight`；标题栏右侧新一颗「窗格」按钮（`iconSplitSide`，下拉三条坞各一行 Radio，勾＝该坞有内容），`toggleDock` 整条收起再原样放回（`panesPutAway`），从没开过的坞用 `dockViewOf` 给默认视图（底坞是传输）；面板齿轮「移动至 ▸」多一行「底部」。修掉两个真 bug：`DockSide` 不认 bottom 导致底坞被当左坞、同父两条 `dock-handle-bottom` panic；mygo 的元素创建即挂父，`dockHandle`/`dockSplitter` 建了丢再建也会撞 key。验证：`internal/ui/dockbottom_test.go` 五个用例 + `TestTheBottomDockMeasuresTheWidthTheSidesLeave`，`go test ./...` 全绿（266 个测试/54 个文件）。

- [x] 4.12 隧道窗口：每种关法都走保存，状态行能起停，缺什么就说什么（ADR-61）— 用户贴隧道窗口的截图问「查看这个页面的保存逻辑」，再问「你想想界面究竟该怎么优化」，然后说「开始吧，走你的建议」。先查清保存链路：没有保存按钮，`Close` → `CloseTunnelForm` → `saveTunnel`（校验 → 在跑的拒绝改 → 同主机同地址冲突 → 原位替换保序 → `saveHosts`/`saveFile("hosts.json")` → `startIfAsked`）。修掉三处漏：Esc 或点遮罩由 mygo 的 `coreDialogBase` 直接 `*open=false`，绕过保存还留着旧表单（`tunnelsDialog` 记下画前的 `TunnelsOpen`，画完被收掉就 `Act.Do(CloseTunnelForm)`，失败再把窗口抬起来）；切行 `EditTunnel` 无条件覆盖（改成先 `saveTunnel`，`tunnelFormChanged` 比对 `Forward.Same`，存不上不换行）；写盘失败后内存已改、重试会再 append 同一条（`saveTunnel` 先 `forwardsOfAll` 快照、`restoreForwards` 还原，成功后把 `TunnelFrom` 指到刚写下的那条）。界面：表单顶上一条 `● 状态 + 监听地址` 与 `Start`/`Stop`（不完整时 `Start` 灰着并说明缺什么）；行名空着就显示监听地址（原来一律 `New tunnel`，三条分不出）；`Not finished` 换成 `Missing`（`missingForward` 给「缺监听端口/缺目标地址/缺目标端口」，`readyForward` 变成它的 `== ""`）；端口与目标框下即时报错（`portIn`/`tunnelListenIssue`/`tunnelTargetIssue`/`fieldNote`）；`0.0.0.0` 加一句暴露提示；Auto 不再占一个叫「状态」的字段；`-` 改成按两次（第二次写 `Forget?`，`State.TunnelDel` 记 `host+\x00+listen`）；没选中时右边不是灰表单而是一句话加 `New tunnel` 主按钮；左行的 `▶`/`■` 命中区从 11pt 无内边距涨到 `FontSize(12).Padding(6,8)`；类型与监听地址共用 `pickChip`，字段区预计省 70~90 DIP。按 ADR-60 把涨到 604 行的 `internal/ui/tunnelsdialog.go` 拆成 `tunnelsdialog.go`（332，卡片 + 右半边 + 状态行）、`tunnelpicker.go`（158，左半边）、`tunneldraft.go`（160，表单的字是什么意思）。验证：`go vet ./...` 无输出、`go test ./...` 全绿；新增 9 条测试（状态行起停、不完整不能启、输入即校验、`0.0.0.0` 提示、删除按两次、Esc 也保存、底部提示说清楚、写盘失败留原样、切行先保存）；三处反向验证都如期红（去掉 `Act.Do(CloseTunnelForm)` → `tunnels_test.go:649: dismissing the box skipped the save`；去掉 `restoreForwards` → `tunnels_test.go:761: a write that failed left "renamed" in the list`；行名回退改回 `New tunnel` → `tunnels_test.go:300: a tunnel that is not finished is not named as one`）。
- [x] 4.13 隧道窗口的写盘收回到「应用 / 取消 / 确定」三颗按钮上（ADR-62）— 用户看完两行同名隧道后说「改一下，增加 确定 取消 应用」。ADR-61 的「关就是存」退成三颗按钮：`Apply`（`ApplyTunnel`，写下来留在原行）/ `OK`（`CloseTunnelForm`，写下来再关）/ `Cancel`（`CancelTunnel`，不写就关并把表单清空）；`Esc` 与点遮罩从「保存」改成「取消」（`tunnelsDialog` 的 dismiss 分支改调 `CancelTunnel`）。`Apply` 在没选中、在听、没改动三种情况下灰着；写成功后清掉上一次的 `TunnelErr`。**切行不再偷偷写盘也不再丢**：新增 `tunnelBusy()`，有未写改动时把「先应用或取消」写进 `TunnelErr` 并拦下 `EditTunnel`/`NewTunnel`/`DuplicateTunnel`，`DeleteTunnel` 只在删的正是表单那条时拦。底部提示改说「现在有什么可写」：没选中 / 在听 / 有改动（accent）/ 没有改动。顺手清掉 ADR-61 拆分时留下的三处重复注释（`tunneldraft.go` 的 `tunnelFooterHint` 孤块、`orQ` 与 `ForwardOf` 各两遍）。验证：`go vet ./...` 无输出、`go test ./...` 全绿；测试改三并发一（`TestDismissingTheBoxDropsWhatWasTyped`、`TestTheFooterSaysWhatThereIsToWrite`、`TestPickingAnotherTunnelWaitsForTheButtons`、新增 `TestCancelDropsWhatWasTyped`）；三处反向验证都如期红（dismiss 改回 `CloseTunnelForm` → `tunnels_test.go:652: dismissing the box skipped the cancel`；`apply.Disabled` 短路成 `false` → `tunnels_test.go:711: Apply kept a form with nothing typed in it`；`tunnelBusy` 恒返回假 → `app/tunnels_test.go:805: the box moved to &{Host:root@10.0.0.2:22 Listen:127.0.0.1:8082} with a change nothing wrote`）。行数：`tunnelsdialog.go` 332→351、`app/tunnelform.go` 341→381、`ui/actions.go` 234→244、`zh.go` 486→487。

- [x] 4.8e 删掉左右图标栏，视图改成面板形式（ADR-20）— 用户贴 WindTerm 对比图说「不使用左边的图标了」「删掉左栏和右栏 图标 改成面板形式」：`internal/ui/rail.go` 整份删掉，`railAndBody` 改 `docksAndBody`（左坞 + 工作区 + 右坞），视图的开关只剩菜单条「视图 → 面板」的复选框与面板头齿轮的「添加面板」/✕（ADR-22 又把 `…` 换成齿轮与 ✕），面板头不再另放一颗「打开面板」的 `+`（会和「新建连接/新建隧道」的 `+` 抢位置）；`ui.State` 去掉 `RailOff`/`RailSide`/`RailLabels`，`store.UI` 去掉 `Rail`/`Labels`/`RailSides`，`ParseSide` 把旧四象限值折成左右；控制接口删 `panel.dock`/`panel.labels`（70 → 68 个工具）。验证：`TestPanelSubmenuHidesThePanel`/`TestPanelSubmenuBringsItBack`/`TestMenuItemTakesTheChoice`/`TestPanelResetGoesBackToTheStart`/`TestPanelMenuTicksTheViewsOnShow`、`TestAViewShowsOnOneSideAtATime`、`TestTheChromeNamesRoundTrip`（旧四象限折成左右）。
- [ ] 4.3 跳板机的密码 — 现在 `ProxyJump` 只能用无口令密钥
- [x] 4.4 串口参数 — 数据位 5–8、校验 None/Even/Odd/Mark/Space、
      停止位 1/1.5/2 都进了对话框，存进 `Host.SerialBits`/`SerialParity`/
      `SerialStop`。**流控做不了**：`go.bug.st/serial` v1.8.0 的
      `serial.Mode` 只有 `BaudRate/DataBits/Parity/StopBits/InitialStatusBits`，
      没有流控字段（原先这里写“已经支持”是错的）；要就得换 `x/sys` 自己开
      串口，不值。

验收：`ssh-add` 一个有口令的密钥后，`ProxyJump` 到第三跳能连上。

验收（转发）：`sshterm -host <服务器> -port <端口>` 连上后，本机 `curl 127.0.0.1:8080` 拿到服务器那侧的页面；把箭头点成 `←` 后，在服务器上 `curl 127.0.0.1:8080` 拿到本机的页面；`forwards.list` 两个都能看到 `state: active`。

## 阶段 5：可测性与工程习惯

> 参照 `webssh-demo`（mygo Web 模式）挑出来的五件事，都做完了。

- [x] 5.1 单实例锁 —— 第二个进程静默退出，`OnSecondInstance` 把已有窗口叫到前面（ADR-13）
- [x] 5.2 `internal/sshfixture` + `scripts/verify.ps1` —— 一次性 SSH 服务器（pty 回显、SFTP、两个方向的转发），让终端/SFTP/转发都有真连接的测试；`go test ./...` 里有 5 个用例跑在它上面，`verify.ps1` 端到端截一张 `tmp_verify/sshterm.png`
- [x] 5.3 文件视图自己拨一条连接（ADR-14），`files.open` 不再白等十秒
- [x] 5.4 隧道的配置/运行时分离、错误码、远程转发（ADR-15）
- [x] 5.5 文档与工程习惯 —— ADR-13/14/15、`docs/commands.md` 的自检一节、`docs/testing.md` 的端到端一层、本文件
- [ ] 5.6 `internal/terminal` 那样的 `Backend` 缝隙（sshterm 的终端接口在 `internal/session`，没有 `-demo` 这类可换后端）——fixture 已经能当「假服务器」，接口缝隙暂不需要

---

## 阶段 5：打磨

- [x] 记住窗口大小与位置 — 不用写：mygo 的 `WindowOptions.StateKey: "main"`
      自己记（`internal/app/run.go` 的 `StateKey: "main"`），落 `%AppData%\sshterm\window-state.json`
      （`main` 与 `connection-dialog` 两条，含最大化状态）
- [x] **字体、字号、行高、配色** — 设置→常规→终端（`settings.json` 的 `font`/`fontSize`/`lineHeight`/`termTheme`；`App.applyLook()` 对已开的终端立即生效）；窗口的字体仍是 mygo 的默认，只换了终端
- [x] **窗口主题** — 视图 → 主题 ▸ / 设置 → 常规 → 主题：九个家族（Dracula/Nord/Solarized/Gruvbox/Tokyo Night/One Dark/Rosé Pine/Catppuccin/GitHub）各深/浅两套，外加 `Default`（内置 WindTerm 那套的深/浅两面，2026-12-05 起跟系统，见 ADR-75）；`internal/ui/themes.go` 在 mygo 的 `LightTheme()/DarkTheme()` 上重刷颜色，`view()` 开头 `c.SetTheme`，存 `settings.json` 的 `palette`，工具 `settings.set {palette}`。
  **对话框也跟窗口**：主题现在挂在窗口上（`ui.State.paint(c)`，主窗的 `view()` 与 `DialogView` 都先调），对话框不再是白底卡片（ADR-23）。
**桌面画的菜单也跟着**：右键菜单是 Win32 原生的，颜色归 mygo 的进程级外观；`internal/app/caption.go` 的 `syncMenus` 每帧把它对到 `WindowTheme().Dark`（`mygo.Theme.SetSource`），深色页旁边不再挂白菜单；颜色是 Windows 自己的深色（`#2C2C2C` 一带），没有 WindTerm 那种快捷键列与图标（ADR-24，自绘菜单才做得到，没做）。
  **终端默认跟着窗口主题，也可另选一套**：`ui.TerminalThemeFor(key, dark)` 给出同家族的背景/前景/光标与十六色（`ansi` 表），空名时用 `ui.DefaultTerminalTheme(ui.SystemDark())`；`视图 → 终端主题 ▸` 与设置里的「终端配色」写 `settings.json` 的 `termPalette`（首项「跟随窗口主题」= 空），`termLook()` 的优先级是 `termPalette` → `termTheme` 三档 → 窗口的 `palette` → 默认那一套，`Act.Palette`/`Act.TerminalPalette` 都即时 `applyLook()`
      **没做**：自定义主题（用户自备 JSON）
- [x] **界面配置保存** — 面板的位置与开关、面板的视图、轨道上关掉的按钮存进 `settings.json` 的 `ui`（`App.RememberUI()` 在每次工具调用后与关窗时写，UI 改动调 `st.rememberChrome()`），启动时 `newApp` 回灌；主题与字体本来就在 `settings.json`
- [x] **响铃开关** — `settings.json` 的 `bell`（空/`sound`，`none` 静音），`buildTerm` 的 `terminal.Options.OnBell` → `a.Do` → `ringBell()`（`user32!MessageBeep`，无 cgo）；设置 → 常规 → 终端 → 响铃
- [x] **会话日志** — `settings.json` 的 `log`/`logDir`（空则 `%AppData%\sshterm\logs`），`buildTerm` 把 `Conn` 包进 `internal/app/log.go` 的 `logConn`（在 relay 外面，广播写出去的不记），每会话一个 `名字-yyyymmdd-hhmmss.log`；本地 shell 没有可读管道，不记
- [x] **底部状态栏** — `internal/ui/statusbar.go`（ADR-44，2026-11-24 照 WindTerm 那条加的）：左半是前台会话的状态点（工作中/掉线/已关）、`已连接`、协议（本地/Shell/SSH/Telnet/串口/TCP）与地址，右半是广播开着时的「广播输入」、前台终端的 `列 × 行`、`N 个会话`；没有会话写「无会话」。光标行列与时钟没做（mygo 不给光标位置、没有定时重绘）
- [ ] 快捷键表与自定义（现在散在 `internal/ui/menu.go` 与 `internal/ui/view.go`）
- [ ] 多窗口（现在是单实例单窗口，`State` 全局单例；第二次启动由 `RequestSingleInstanceLock` 叫回已有窗口，ADR-13）
- [ ] 首次启动的引导（现在直接空窗口）

---

## 顺序建议

1. 1.1 Tab 补全（半小时，卡点已定位）
2. ~~1.2 输出搜索~~（已做）
3. 3.1 只剩拖拽归类（半天，视觉上最像「IDE」的一块只剩这一个口）
4. 2.1 Zmodem（一天，协议活）
5. 4.1 ssh-agent（半天，解锁一批现有功能）
6. 其余按需

每完成一项，在 `docs/code-map.md`（代码地图）与 `docs/api-tools.md`（工具表）里同步，别让它腐。
