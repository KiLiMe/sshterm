# 决策记录

一条决定一段。编号一旦发出去就不再变；作废的留着，状态改「已废弃」并写为什么。每段三行：状态、决定、后果；背景只在它能解释「为什么不是显而易见的那个」时写进决定里。

这里只写**为什么**。代码现在长什么样看 `docs/architecture.md`，改哪一行看 `docs/code-map.md`。新决定追加在表尾与文末，同时把表补一行；改掉某条决定的后果时，回来改那一条的「后果」，不要另起一条。

| 编号 | 决定 | 状态 |
| --- | --- | --- |
| ADR-1 | 窗口用 mygo 的原生窗口，不用 webview | 采纳 |
| ADR-2 | 终端是 libghostty-vt（mygo 的 terminal 插件） | 采纳 |
| ADR-3 | 包之间的依赖方向由测试强制 | 采纳 |
| ADR-4 | 折分树是纯数据，它的 JSON 就是存盘格式 | 采纳 |
| ADR-5 | `internal/session` 只认 `Terminal` 接口 | 采纳 |
| ADR-6 | 版本号只有一个来源 | 采纳 |
| ADR-7 | 文案英文写在代码里，中文进 `i18n` 的 map | 采纳 |
| ADR-8 | 保管库用 scrypt + AES-GCM，Windows 的密码交给 DPAPI | 采纳 |
| ADR-9 | 发行产物只经 `mygo build` 出，许可证是 MIT | 采纳 |
| ADR-10 | 窗口壳重做成「活动栏 + 两侧坞」，参照 NyaTerm | 采纳（活动栏由 ADR-20 删掉） |
| ADR-11 | CI 出便携 zip 并在 tag 上发布，Linux 也发 | 采纳 |
| ADR-12 | 重复照「逐字相同才合并」处理 | 采纳 |
| ADR-13 | 一个窗口：第二次启动把已有的窗口叫到前面 | 采纳 |
| ADR-14 | 文件视图自己拨一条连接，`files.open` 不再有十秒超时 | 采纳 |
| ADR-15 | 端口转发的配置在 host 上，事实在 forwarder 上，错误用固定的码说 | 采纳 |
| ADR-16 | 网络视图是隧道的一面透镜，隧道本身仍挂在主机上 | 采纳 |
| ADR-17 | 主窗口用系统标题栏，会话名进窗口标题 | 采纳 |
| ADR-18 | 新隧道默认不随会话打开，开关在行上的菜单里 | 采纳 |
| ADR-19 | 坞里的高度按权重分配并落盘，分隔按像素排 | 采纳 |
| ADR-20 | 删掉左右图标栏，视图从菜单与面板头开关 | 采纳 |
| ADR-21 | 默认主题是 WindTerm 的深色，不再跟系统 | 已废弃（ADR-75） |
| ADR-22 | 面板头用齿轮与 ✕，不再用「…」 | 采纳 |
| ADR-23 | 主题按窗口上，不按视图 | 采纳 |
| ADR-24 | 桌面画的菜单跟着窗口外观走 | 采纳 |
| ADR-25 | mygo 自己的字跟着界面的语言走 | 采纳 |
| ADR-26 | 面板头不写条目数，数量只在底部那行 | 采纳 |
| ADR-27 | 齿轮换掉这一格面板的功能，不再只往坞里加 | 采纳 |
| ADR-28 | 一条坞里多块面板以标签共存，坞分格、格分标签 | 采纳 |
| ADR-29 | 掉线的原因记在会话上，提示条画在格子里 | 采纳 |
| ADR-30 | 「关于」卡片只读构建期与这台机器的信息，缺的就不画 | 采纳 |
| ADR-31 | 「关于」只有帮助菜单里那一张卡片，设置页不再有一段 | 采纳 |
| ADR-32 | mygo 换成 KiLiMe 的 fork：终端可以跑在 Windows Terminal 的 ConPTY 上 | 采纳 |
| ADR-33 | 便携版就是 exe 旁边有个 `data` 目录 | 采纳 |
| ADR-34 | 隧道跑在自己的链接上，入口是标题栏那颗按钮 | 采纳 |
| ADR-35 | 第三条坞在页面下方，入口是标题栏的「窗格」按钮 | 采纳 |
| ADR-36 | 测试用一条队列假装窗口线程，链接的状态不加锁 | 采纳 |
| ADR-37 | 本地终端有哪些壳由这台机器给出，Windows 与 POSIX 各一份 | 采纳 |
| ADR-38 | Linux 上把 fontconfig 的亚像素关掉，文字才不被染成淡绿 | 采纳 |
| ADR-39 | 高级页给一颗「重新探测」，只加新壳、不动已有的行 | 采纳（ADR-40 收窄「只加」这一半） |
| ADR-40 | 发现来的行记 `discovered`/`hidden`：换路径就改写，壳没了就收起来 | 采纳 |
| ADR-41 | 便携版连 mygo 自己的 locale 与窗口位置一起带走 | 采纳 |
| ADR-42 | 本地终端不再是面板里的一行，跟会话设置走（对齐 wt-go） | 采纳 |
| ADR-43 | 窗口默认什么都不开、断线默认不自动重拨 | 采纳 |
| ADR-44 | 窗口底下加一条 24 高的状态栏 | 采纳 |
| ADR-45 | 菜单条补齐成七条，每条都挂真能跑的条目 | 采纳 |
| ADR-46 | 本地终端也有文件面板，行的右侧写改动时间 | 采纳 |
| ADR-47 | 专注模式藏起菜单、窗格与状态栏，只留一条 24 高的带子 | 采纳 |
| ADR-48 | 一处事实只写一遍：菜单表、面板名表与坞访问器 | 采纳 |
| ADR-49 | 隧道只借链接：连接不知道隧道 | 采纳 |
| ADR-50 | 隧道可以只要系统给的端口，框里能立刻开，Ctrl+T 叫出卡片 | 采纳 |
| ADR-51 | 隧道的类型写成三张卡：标签说是什么，小字说哪边监听 | 采纳 |
| ADR-52 | 隧道的列表与表单是同一个窗口：左列表挑，右表单改 | 采纳（编辑在听隧道的部分由 ADR-54 推翻） |
| ADR-53 | 隧道窗口：表单永远对着一条隧道，确定只挪该挪的东西 | 采纳（「先停再改」由 ADR-54 推翻） |
| ADR-54 | 隧道窗口只有一个「关闭」：关就是存，在听的隧道不许改 | 采纳 |
| ADR-55 | 列表上「+」是菜单，关窗不困人 | 采纳（新建的部分由 ADR-56 取代） |
| ADR-56 | 新建隧道先成为一行，再被改 | 采纳（预填由 ADR-57 取代） |
| ADR-57 | 新隧道什么都不预填：先空着，再填 | 采纳 |
| ADR-58 | 没有能承载隧道的主机时「+」灰着，说不出来的话写在表单上方 | 采纳 |
| ADR-59 | known_hosts 一行读不懂只丢那一行；重连停在提问就答回自己的标签页 | 采纳 |
| ADR-60 | 大文件按断面拆成文件，文件头部写明调用方向；「能不能承载隧道」收到 store | 采纳 |
| ADR-61 | 隧道窗口：每种关法都走保存，状态行能起停，缺什么就说什么 | 采纳（关法与写盘由 ADR-62 推翻） |
| ADR-62 | 隧道窗口的写盘收回到「应用 / 取消 / 确定」三颗按钮上 | 采纳 |
| ADR-63 | Windows 的壳列表从写死的两行改成探测 PATH | 采纳 |
| ADR-64 | `--install` 把构建装到 `~/.local/opt/sshterm`，装过去的那份不带 `data/` | 采纳 |
| ADR-65 | 非 Windows 上「记住密码」用这份拷贝自己的密钥文件 + AES-GCM | 采纳 |
| ADR-66 | 隧道缺凭据单成一码，按 `Start` 就地问 password | 采纳 |
| ADR-67 | 程序自己的界面各开一扇窗，标题条与关闭只留一条门 | 采纳 |
| ADR-68 | 会话设置也独立成窗，窗的默认大小按内容定 | 采纳 |
| ADR-69 | 广播输入删掉：暂时用不到，relay 只留触发器与历史 | 采纳 |
| ADR-70 | 会话菜单照着菜单栏补：加速键只显示真绑上的那几个 | 采纳 |
| ADR-71 | 会话菜单第二部分：断开会话、保存会话、日志放到会话上 | 采纳 |
| ADR-72 | 窄窗口给工作区保留宽度 | 采纳 |
| ADR-73 | 程序自己的五扇窗也交回系统标题条：✕ 是系统的，Escape 留给自己 | 采纳 |
| ADR-74 | 导入 `~/.ssh/config` 只剩工具菜单，导入了什么都进一扇自己的窗说 | 采纳 |
| ADR-75 | 默认主题跟随系统：WindTerm 那套补上浅色半边 | 采纳 |
| ADR-76 | 主题菜单加一组 Fluent 2 配色，只换颜色 | 采纳 |
| ADR-77 | 圆角收成三档、行高收成两档，控件高不跟 Fluent 的 32 | 采纳 |
| ADR-78 | 存盘原子化并留一份旧文件，读不懂的文件不再被覆盖 | 采纳 |
| ADR-79 | 连接窗的保存整条替换主机：表单没有的字段从旧行继承，隧道原样留着 | 采纳 |
| ADR-80 | 启动台不再列已保存的主机 | 采纳 |
| ADR-81 | 窗口状态栏汇总传输，传输面板提供操作 | 采纳 |
| ADR-82 | 保存隧道只写配置，不启动它 | 采纳 |
| ADR-83 | 隧道窗口底部一颗「全部启动/全部停止」，不做标题栏总开关 | 采纳 |
| ADR-84 | 隧道窗口只剩一颗「关闭」，关闭即保存，换行先保存 | 采纳 |
| ADR-85 | 连接窗的保存与连接拆成两颗按钮 | 采纳 |

## ADR-1 窗口用 mygo 的原生窗口，不用 webview
- **状态**：采纳（2026-11）。
- **决定**：用 [mygo](https://github.com/egoist/mygo) 的窗口与 canvas 画一切，界面代码在 `internal/ui`；不引 webview，不用 cgo。
- **后果**：没有 HTML/CSS，布局、字体、图标都得自己画（`internal/ui/icons.go`）；菜单的子菜单是主面板的兄弟而不是 Children（`internal/ui/menu_draw.go` 的 `menuBeside`）；键盘归属要在 `takeKeys` 里逐帧算清。
## ADR-2 终端是 libghostty-vt（mygo 的 terminal 插件）
- **状态**：采纳（2026-11）。
- **决定**：终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt，原生库首次运行时下到用户缓存）；本项目只提供连接与界面。
- **后果**：`*terminal.Terminal` 只能挂到**一个** `terminal.View` 上，切 pane/tab 不能复用实例；终端配色另存 `settings.json` 的 `termTheme`；`go run` 下原生库要现下，开发时必然带 console。
## ADR-3 包之间的依赖方向由测试强制
- **状态**：采纳（2026-11）。
- **决定**：`internal/app/deps_test.go` 用 `go list` 读真实 import 图，`TestDeps` 按 `rules` 表比对允许的边；`TestPure` 另外规定纯包（`layout`/`session`/`ui`）不得 import `os`/`os/exec`/`path/filepath`/注册表。
- **后果**：新增包或新增一条边必须同时改 `deps_test.go` 的表，否则测试红——这是有意的摩擦；纯包要读文件时，得把读文件的那半挪到调用方；`i18n` 不在纯包名单里（`lang_other.go` 读环境变量，测试要扫全仓的 `T("…")`），是有意的例外。
## ADR-4 折分树是纯数据，它的 JSON 就是存盘格式
- **状态**：采纳（2026-11）。
- **决定**：`internal/layout` 只放 `Node`（叶子/分割/比率），不 import 任何内部包；`Node` 的 JSON 就是存盘格式。
- **后果**：`internal/store` 直接存工作区形状，`internal/session` 把它当窗格排布，界面递归画它；改 `Node` 的字段等于改存盘格式，要兼容旧文件。
## ADR-5 `internal/session` 只认 `Terminal` 接口
- **状态**：采纳（2026-11）。
- **决定**：`internal/session` 只依赖 `internal/session/session.go` 里的 `Terminal` 接口；测试用假 Terminal。
- **后果**：模型测试是纯 Go、毫秒级、能造出任何连接状态；代价是往接口上加方法要想清楚，它会被所有假实现继承。
## ADR-6 版本号只有一个来源
- **状态**：采纳（2026-11）。
- **决定**：唯一来源是 `internal/app/version.go` 的 `Version`；`mygo.json` 的 `version` 是给打包器的副本；`internal/app/version_test.go` 盯着两者一致；`scripts/build.ps1` 打包后再读回 exe 的 `VersionInfo.FileVersion` 对账。
- **后果**：升版本要改两个文件（测试会提醒）；打包必须走 `scripts/build.ps1`，直接 `go build` 出来的 exe 没有版本资源。
## ADR-7 文案英文写在代码里，中文进 `i18n` 的 map
- **状态**：采纳（2026-11）。
- **决定**：英文原文就是代码里的字面量，`internal/i18n/i18n.go` 的 `zh` map 做查表翻译；查不到就显示英文。
- **后果**：漏翻在中文界面里一眼能看见，不会变成空白；`internal/i18n/i18n_test.go` 扫全仓的 `T("…")` 确认每条都在 map 里；代价是文案改动会动代码（diff 里混着文案与逻辑）。
## ADR-8 保管库用 scrypt + AES-GCM，Windows 的密码交给 DPAPI
- **状态**：采纳（2026-11）。
- **决定**：保管库（`internal/store/vault.go`）用 scrypt 派生密钥、AES-GCM 加密，密文自带版本前缀以便换参数；Windows 上的机器级密码用 DPAPI（`internal/store/secret_windows.go`），不碰 cgo。
- **后果**：换主密码必须先用旧密码把密码全读进内存，再整体重写（见 `docs/architecture.md` 的「落盘与保管库」）；保管库文件丢了或主密码忘了，密码就没了，没有后门；非 Windows 上不背主密码的落脚处见 ADR-65（标准 AES-GCM，密钥是随机字节，不派生、不发明）。
## ADR-9 发行产物只经 `mygo build` 出，许可证是 MIT
- **状态**：采纳（2026-11）。
- **决定**：发行产物一律 `go tool mygo build`（入口是 `scripts/build.ps1` 与 `scripts/build.sh`，CI 用同一套参数，见 ADR-11）；图标由 `tools/genicon` 画进 `resources/icon.png`；项目本身 MIT（`LICENSE`）。
- **后果**：`go build` 只用来快速验证编译；改图标要改 `tools/genicon/main.go` 再重跑；`mygo.json` 的 `resources` 决定哪些文件被拷到 exe 旁边（`LICENSE` 与 `icon.png` 都在里面）。
## ADR-10 窗口壳重做成「活动栏 + 两侧坞」，参照 NyaTerm
- **状态**：采纳（2026-11）；活动栏部分已被 ADR-20 删掉。
- **决定**：面板模型从「四角各一个视图」改成「左右各一条坞，坞里是按顺序堆叠的视图列表」：`ui.State.DockLeft`/`DockRight` 是 `[]int`；坞宽左右各记一份（默认 240/320，夹 160–720、200–720，照 NyaTerm）；面板统一「标题行 + 内容 + 统计尾行」。
- **后果**：`settings.json` 里旧的 `ui.panels`（按角）读进来只保留视图在哪一侧，角信息丢弃；`panel.dock` 的参数从角名改成 `left`/`right`。与 rail 有关的部分（活动栏、`RailSide`、名称显隐）已由 ADR-20 删除，比例改成落盘由 ADR-19 定。
## ADR-11 CI 出便携 zip 并在 tag 上发布，Linux 也发
- **状态**：采纳（2026-11）。
- **决定**：`.github/workflows/ci.yml` 加 `build` 与 `release` 两个 job：`build` 在 linux/amd64 与 windows/amd64 各打一次包、出 `sshterm_<版本>_<平台>_portable.zip` 并断言 zip 里有可执行文件、`ghostty-vt.dll`／`libghostty-vt.so`、`LICENSE`、`.mygo-files`；tag 必须是 `vX.Y.Z` 且去掉 `v` 后与 `internal/app/version.go`、`mygo.json` 同时相等；`release` 只在 tag 上跑，生成 `SHA256SUMS` 后 `gh release create`。
- **后果**：Linux 的暗色仍是 `internal/store/dark_other.go` 的 `SystemDarkMode` 恒 `false`（要手动选主题），密码落脚处见 ADR-65；mygo 顺带写的 `.deb`、`PKGBUILD`、`install.sh`、`tar.gz` 一律不随发行（`-skip-installer -skip-dmg`），`scripts/build.sh` 编完会删掉它们（`--full` 可保留全部）。
## ADR-12 重复照「逐字相同才合并」处理，语义不同的双胞胎写清为什么留两份
- **状态**：采纳（2026-11）。
- **决定**：只合并**逐字相同**的实现并把共用部分抽成同包内的具名函数（`store` 的 `loadFile`/`saveFile`、`session.Set.locate`、`app.connectAsync`/`targetOf`/`byNameOrIndex`）；语义不同的双胞胎**保留两份**并在同一处注释里写清差异；死代码用 `go run golang.org/x/tools/cmd/deadcode@latest ./...` 找。
- **后果**：新增同类功能应当先找这些具名函数，而不是再抄一份；看着多余但改不动的一律留原样并注释（`ui.ClampDockWidth` 套两次、`app.dial` 里第二遍 `sshConfig`）；界面那侧的合并只补上了「对话框卡」（`internal/ui/modal.go` 的 `modalCard`/`cardFooter` 收掉 6 处模态影子拷贝与 8 处按钮行），面板标题表、列表脚手架、菜单绘制、关闭按钮仍未合并。
## ADR-13 一个窗口：第二次启动把已有的窗口叫到前面
- **状态**：采纳（2026-11）。
- **决定**：`internal/app/run.go` 的 `Run` 先取 `mygo.App.RequestSingleInstanceLock()`，拿不到就直接返回；拿到之后注册 `OnSecondInstance`，回调在 UI 线程上跑，`App.raise` 做 `Win.Restore()` + `Win.Focus()`（`Win` 还是 nil 时什么也不做）。
- **后果**：想开两个窗口连不同主机就不再可能，要另想「一个窗口多标签」；`-capture`、`-mcp` 这类脚本用法要求先关掉已经开着的窗口，否则新进程静默退出（`scripts/verify.ps1` 靠 `Start-Process -Wait` 判退出码，撞上这条会立刻返回 0）。
## ADR-14 文件视图自己拨一条连接，`files.open` 不再有十秒超时
- **状态**：采纳（2026-11）。
- **决定**：`internal/app/ssh.go` 的 `sshConn` 记住拨号用的 `config`，`internal/app/files.go` 的 `sftpClient()` 用 `dialClient(c.cfg)` 另拨一条连接再 `sftp.NewClient`（jump host 那一跳一并存进 `fileConn`/`fileJump`，`Close()` 一同关掉）；`OpenPath` 拆成 `openPath`（答布尔值）与 `handOffFiles`（交文件视图），两条早退路径也照样交接。
- **后果**：一个 SSH 会话最多占三条连接（终端、文件、有 jump host 时再各多一跳），SSH 服务器的 `MaxSessions`/`MaxStartups` 要够；`files.*` 的报错现在是「没有会话」「这个协议没有文件」这类实话，而不是超时；**没有**跟着抄 webssh 的单文件 8 MB 上限（sshterm 按需分块读写，加上限是行为变更）。SSH 会话没有可用连接时，文件列表、内容搜索与编辑器报告会话状态；编辑器保存使用打开文件时的会话。
## ADR-15 端口转发的配置在 host 上，事实在 forwarder 上，错误用固定的码说
- **状态**：采纳（2026-11）。
- **决定**：`store.Forward` 增加 `Remote`（服务器监听、回到本机）；运行时留在 `internal/app/forward.go` 的 `forwarder`（`since`、`code`、`err`、`failed`），`listenCode` 把错误归成 `E_PORT_IN_USE`/`E_FORWARD_DENIED`/`E_LISTEN_DENIED`，连接目标失败记 `E_TARGET_UNREACHABLE`；`forwards.list` 答 `state`(`active`/`error`) 与 `code`/`error`，新增 `forwards.stop`（只关运行时）与 `forwards.start`（按配置重开）。
- **后果**：`forwards.list` 的 `running` 从字符串数组变成对象数组（`docs/api-tools.md` 已重生成）；`forwards.delete` 关掉的是配置，`forwards.stop` 才是「先别开」；远程转发依赖服务器 `AllowTcpForwarding`，被拒报 `E_FORWARD_DENIED`；SOCKS 与远程互斥；端口 0 让系统挑，`actualPort` 没进 `forwards.list`。
## ADR-16 网络视图是隧道的一面透镜，隧道本身仍挂在主机上
- **状态**：采纳（2026-11）；`ViewNetwork` 已由 ADR-34 删除，入口改为标题栏的隧道按钮。
- **决定**：新增第八个视图 `ViewNetwork`（`internal/ui/network.go` + `tunneldialog.go`），但**不引入新的顶层实体**：隧道仍是 `store.Forward`、仍挂在 `Host.Forwards` 上、仍随会话开关；`store.Forward` 加 `Name`（空则用地址）与 `Auto *bool`（`nil` 等于 `true`）；`App.syncTunnels()` 每帧把 `forwarder` 拍成 `ui.Tunnel` 快照，ui 既不 import session 也不持有 listener。
- **后果**：一条隧道只能由它所在的主机承载，跨主机「中转」要另立实体；网络视图与连接对话框改同一份数据，删除只在网络视图的右键菜单里；`forwards.add` 多 `name`/`auto` 两个参数；隧道可以从行右键「编辑…」改，入口只在它**没在监听**时可用（隧道独占自己的端口）。视图本身与行菜单已随 ADR-34 删掉。
## ADR-17 主窗口用系统标题栏，会话名进窗口标题
- **状态**：采纳（2026-11）。
- **决定**：主窗口改回 `mygo.TitleBarDefault`（`internal/app/run.go`），页面只画它下面 30 高的菜单行（`internal/ui/chrome.go` 的 `MenuRowHeight = 30`、`menuBar`），不再自绘标题、不再 `DragWindow`；会话名改由窗口标题携带（`App.SyncTitle()` 读 `State.TitleText()` 并加 ` — sshterm`）；菜单仍自绘（要跟主题、要有复选与子菜单）。
- **后果**：窗口顶部比纯自绘多一条（系统那条约 30 + 菜单行 30），换来贴靠、双击、系统窗口菜单、高 DPI 缩放都不必自己实现；深浅色主题只覆盖菜单行与页面，系统那一条跟桌面主题走；标题栏颜色由 `internal/app/caption.go` 每帧交给 DWM（`Surface`/`Text`/`Border` → `DWMWA_CAPTION_COLOR`/`_TEXT_COLOR`/`_BORDER_COLOR` = 35/36/34），只有 Win11 认（Win10 19045 返回 `E_INVALIDARG`，且开着 `HKCU\SOFTWARE\Microsoft\Windows\DWM\ColorPrevalence=1` 时强调色仍赢）；对话框那半已由 ADR-73 推翻。
## ADR-18 新隧道默认不随会话打开，开关在行上的菜单里
- **状态**：采纳（2026-11-22）。
- **决定**：新造的隧道显式写 `auto: false`（`internal/app/tunnels.go` 的 `OpenTunnelForm` 不再填 `Auto: true`，`forwards.add` 省略 `auto` 也是 false），`Auto == nil` 仍读作开；行右键菜单里一项「随连接打开」（`ui.Actions.SetTunnelAuto`），改的是 `store.Forward.Auto` 并立刻生效（开则 `StartTunnel`，关则 `StopTunnel` 但把配置留在主机上）；接口侧对等一个 `forwards.auto`；`openForwards` 改用 `sameForward` 只关消失的、只开缺的。
- **后果**：升级后已有隧道仍随会话开、新造的不开，同一个 `hosts.json` 里两种记录并存，靠 `nil` 与显式 `false` 区分；行上不放开关是因为「自动 + 停止」两个控件并排被读成「自动停止」；手动启动的隧道不再被「新建/编辑另一条隧道」掐掉；`forwards.add` 的默认值变了属于行为变更。
## ADR-19 坞里的高度按权重分配并落盘，分隔按像素排
- **状态**：采纳（2026-11-22）。
- **决定**：`ui.State.DockWeights` 按视图名记权重，落盘到 `settings.json` 的 `ui.dockWeights`（`internal/app/actions_config.go` 的 `dockWeights` 只写非 1 的有限值）；每帧由权重算高度（`internal/ui/view.go` 的 `dockHeights`），拖动把高度折回权重（`resizeDockStack`，两格都不小于 `dockMinPane` 48），双击回到等分，松手才 `RememberUI`；**分隔不交给 mygo**：坞自己排，每格显式 `Height(像素)`（最后一格 `Grow(1)`），中间一条 5px 的拖柄（`dockSplitter`，命中区 5px、中间 1px 线用 `.PassThrough()`），房间 = `st.WindowH - MenuRowHeight`。
- **后果**：坞的高度比例跨重启保持，窗口改变大小时按权重重算；房间按「窗口高 − 菜单栏」估算，再插一条固定高度的行（如 ADR-44 的状态栏 24）`dockRoom` 要跟着改；最小高度由 `dockMinPane` 48 兜底；mygo 的 `SplitVertical`/`SplitVerticalPercent` 不能用（pane basis 是内容高度，实测 75% 在 520 高的坞里只排出 205px，`Basis(0)` 也无效）。
## ADR-20 删掉左右图标栏，视图从菜单与面板头开关
- **状态**：采纳（2026-11-22）。
- **决定**：删掉 `internal/ui/rail.go` 整份与 `internal/ui/view.go` 的 `railAndBody`（改 `docksAndBody`）；`ui.State` 去掉 `RailOff`/`RailSide`/`RailLabels`，`internal/store/settings.go` 的 `UI` 去掉 `Rail`/`Labels`/`RailSides`（读到也忽略）；视图开关只留两处——菜单栏「视图 → 面板」的复选框与面板头 `…`；控制接口删掉 `panel.dock` 与 `panel.labels`，`panel.show` 的 `side` 只收 `left`/`right`。
- **后果**：窗口左右各多出 40px 给坞与终端；视图只在「哪条坞」这一层选，旧设置里的四象限值折成左右、不报错；「隐藏视图」与「关掉视图」变成同一件事；工具从 70 个降到 68 个，脚本里 `panel.dock`/`panel.labels` 会报 `unknown tool`；面板头的 `…` 后来由 ADR-22 换成齿轮与 ✕。
## ADR-21 默认主题是 WindTerm 的深色，不再跟系统
- **状态**：已废弃（2026-12-05，ADR-75：「不跟系统」这半被推翻，默认改回跟随系统；`defaultInk` 的配色与「空名有确定的一套颜色」留下，成了那套的深色半边）。采纳（2026-11-22）。
- **决定**：`internal/ui/themes.go` 加 `defaultInk`（背景与表面同为 `#1c1c1c`、线 `#343434`、正文 `#c8c8c8`、次文 `#8f8f8f`、强调 `#0078d4`，数值取自 WindTerm 截图取样）与 `defaultLook()`（`sync.Once`，`recolor(myui.DarkTheme(), defaultInk)`）；`windowTheme` 的空名与未知名都返回它，`WindowTheme()` 不再返回 `nil`；终端同源：把 16 色装配抽成 `terminalFor(ink, [16]string)`，`DefaultTerminalTheme()` = `terminalFor(defaultInk, defaultANSI)`。
- **后果**：这一版的「palette 为空就是深色」已由 ADR-75 改成浅深两半，`defaultInk` 只剩「深色半边」的角色；`Default` 的名字与 `PaletteNames()` 的首项（空串）保留，控制接口不变；`Settings.TermTheme` 的 `dark`/`light` 仍压过窗口主题；`store.SystemDarkMode()` 只剩 `-auto` 家族与 `ui.SystemDark()` 在用；`surface` 与 `background` 同色，卡片/对话框只靠 1px 线分开——这是 WindTerm 自己的样子。
## ADR-22 面板头用齿轮与 ✕，不再用「…」
- **状态**：采纳（2026-11-22）。
- **决定**：`internal/ui/panel.go` 的 `panelHeader` 末尾改成两颗——齿轮 `iconSettings`（线框 `settings-3-line`，挂着 添加面板 ▸ / 移动至 ▸ / 分隔线 / 设置…）与 ✕ `iconClose`（`closesView(view)`）；菜单里不再有「隐藏」，`iconMore` 删掉；`panelHeader` 的 `MinHeight` 36 → 30、上内边距 3 → 2。
- **后果**：面板头最多三颗按钮；标题行矮了 6 DIP，每块面板多出 6 DIP 给内容（26 的图标按钮上下各余 2，更贴边）；齿轮是菜单不是直达设置，「设置…」要多点一层；验证截图 `tmp_theme/header2.png`（标题行上下边框在 44 与 90 行，@1.5 即 30.7 DIP）。
## ADR-23 主题按窗口上，不按视图
- **状态**：采纳（2026-11-22）。
- **决定**：`internal/ui/view.go` 加 `func (st *State) paint(c *myui.Context)`（内容仍是 `c.SetTheme(st.WindowTheme())`），`view()` 与 `internal/ui/dialogs.go` 的 `DialogView` 都以它开头；mygo 没有 per-window 主题选项，只能每帧上。
- **后果**：主窗与对话框现在是同一套颜色；以后再加一扇窗必须第一句 `st.paint(c)`，忘了就是一整片没画背景的白卡片；哨兵测试 `internal/ui/dialogs_ui_test.go` 的 `TestTheDialogWearsTheWindowTheme` 画 `DialogView` 后在 (2, 30) 取像素，要它等于 `defaultLook().Background`（去掉 `st.paint` 那行实测是 `ffffff`）。
## ADR-24 桌面画的菜单跟着窗口外观走
- **状态**：采纳（2026-11-22）。
- **决定**：`internal/app/caption.go` 的 `syncChrome()` 里加 `syncMenus(th)`：按 `State.WindowTheme().Dark` 选 `mygo.ThemeDark` / `mygo.ThemeLight`，与上次不同才调 `mygo.Theme.SetSource`（进程级，每帧只比一次）；`internal/app/run.go` 的 `Run` 在 `newApp` 之后、开窗之前先调一次；测试经包内变量 `setAppearance` 下发（真调会排到主线程等，测试里没有事件循环）。
- **后果**：右键菜单现在是 Windows 自己的深色（Win11 的 Fluent，`#2C2C2C` 一带），**不是**我们的 `#1c1c1c`——Win32 菜单不收应用配色；菜单项没有快捷键列与图标（`MenuItem.Shortcut` 只是给无障碍读的，原生菜单不画），要对齐只能改成自绘菜单；`syncMenus` 与标题栏的 `syncCaption` 同一个入口。
## ADR-25 mygo 自己的字跟着界面的语言走
- **状态**：采纳（2026-11-22）。
- **决定**：`internal/app/locale.go` 的 `speakMygo()` 把 `i18n.Lang()`（`en`/`zh`）映成 mygo 的标签（`en`/`zh-Hans`），经包内变量 `setLocale`（`mygo.App.SetLanguages("en", "zh-Hans")` + `mygo.App.SetLocale(tag)`）下发；`Run` 在 `i18n.Set` 之后调一次，`Act.SetLang` 改语言之后再调一次；简体译文用空白 import `github.com/egoist/mygo/locales/zh-Hans` 链进来。
- **后果**：终端菜单说 mygo 的译文（`Clear` 译成「清除」，WindTerm 用「清屏」；要换自己的词得为 `mygo.clearTerminal` 这类键建 app catalog）；`SetLocale` 把语言写进 `%APPDATA%\sshterm\locale`（`MYGO_LOCALE` 优先）；测试 `TestMygoSpeaksTheLanguageOfTheInterface` 只看 `setLocale` 收到的标签。
## ADR-26 面板头不写条目数，数量只在底部那行
- **状态**：采纳（2026-11-22）。
- **决定**：面板头只放名字与按钮（`panelHeader` 不再收 `n`），删掉算数量的 `panelTitle(view) (string, int)`，换成只给名字的 `panelName(view) string`；`panelStat` 与底部那行不动。
- **后果**：这一处不再跟 WindTerm（它的面板头有数量）；文件、传输、网络三块面板的条目数只在底部说，会话/片段/触发器/历史没有底部那行，于是界面上不再显示条目数；`panelName` 后来由 ADR-48 的 `panelLabels` 表取代。
## ADR-27 齿轮换掉这一格面板的功能，不再只往坞里加
- **状态**：采纳（2026-11-22）。
- **决定**：齿轮的子菜单改名「切换面板 ▸」，列**全部八块**面板，当前这块用 `Radio(true)` 打勾；选一块就调 `internal/ui/panels.go` 的 `switchPanel(from, to)`——占位不变，目标视图若已在别处显示则两边**对调**，高度权重跟着格子走（`exchangeWeights`）；「多开」仍走菜单条「视图 ▸ 面板」的勾选框。
- **后果**：一块面板的功能随时可换（WindTerm 的模型），但齿轮里再没有「加一块」这条路；`switchPanel` 必须返回**新切片**（`slices.Clone`），在渲染同一帧里原地换栈会让同一个键出现两次，实测 panic `ui: two elements under one parent have the key "dock-pane-left-hosts"`；2026-11-22 之后齿轮里只剩「切换面板 ▸」与「移动至 ▸」两项。
## ADR-28 一条坞里多块面板以标签共存，坞分格、格分标签
- **状态**：采纳（2026-11-22）。
- **决定**：坞从 `[]int` 改成 `[]pane`（`type pane struct { Views []int; Active int }`）；`putPanel` 变成「往该侧最后一格加一个标签」，`switchPanel` 换活动标签的视图，新增 `moveTab`/`splitPane`/`movePane`/`closePane`/`putInPanel`/`showFront`，所有改动都返回新切片（守 ADR-27 那条）；**格的房间按槽位存**（`dockKey(side, at)` 得 `left:0` 这样的键，旧设置里按视图名存的权重由 `adoptWeights()` 迁）；落盘 `ui.dockLeft`/`ui.dockRight` 变**嵌套数组** `[["hosts"],["files"]]`（`internal/store/dockorder.go` 的 `DockOrder` 先按嵌套读，读不出再按旧的扁平 `[]string` 读）；面板头由「名字 + 按钮」变成「标签条（`myui.ScrollHorizontal`）+ 视图按钮 + 齿轮 + ✕」，齿轮第一项是「拆分这一格」。
- **后果**：一列里能像 WindTerm 那样并存多块面板、随时前后换位；关闭分三层（标签的 ✕ 关标签、空格子的 ✕ 关格、菜单勾选框管视图在任何坞里没有），一格的最后一个标签被关掉时格自己也消失；视图仍然只显示一次（`putPanel`/`putInPanel` 先 `takePanel`）；跨格拖动不在这次范围内。
## ADR-29 掉线的原因记在会话上，提示条画在格子里
- **状态**：采纳（2026-11-23）。
- **决定**：`session.Ending{At, Why}`，`Session.endings` 最多 `endingsKept = 8` 条（`Revive()` 收起提示条但不删记录，`Forgive()` 把 `redials` 清零）；三个收尾点写入（拨号失败、`conn.wait()` 的错误、`OnExit`）；**一个拨号**：`internal/app/reconnect.go` 的 `dialOnce(s)` 按协议分支，手动「重新连接」与自动重试（`redial`）都走它，`holdRedial`/`releaseRedial` 保证同时只有一次；提示条是格子的：`internal/ui/connbar.go` 的 `connBar`（高 `connBarHeight = 30`）画在标签条与终端之间，带「重新连接」「详情（n）」与 ✕。
- **后果**：掉线与拨号失败都能看见原因，且一键回到同一 tab（标签名、位置、钉住状态不再丢）；**终端会被重建**，滚动缓冲随之丢掉；重建时要防旧终端的 `OnExit` 误报（`staleExit` + `atomic.Pointer`），否则重连一个还活着的会话会写一条「程序已退出（代码 N）」；提示条多吃 30 高；记录只留 8 条。
## ADR-30 「关于」卡片只读构建期与这台机器的信息，缺的就不画
- **状态**：采纳（2026-11-23）。
- **决定**：`ui.About` 结构体（版本/提交/mygo/Go/平台/终端/设置文件/会话日志/项目主页/`Note`），`State.About *About`（**nil 就是关着**）；每一行由 `internal/app/about.go` 的 `about()` 填，提交号取 `runtime/debug.ReadBuildInfo()` 的 `vcs.revision` 前 7 位、`vcs.modified` 加 `-dirty`；**空字段不画**（`aboutLine`/`aboutPath` 遇到 "" 直接返回），路径单独一行、11px、`Wrap()`。
- **后果**：「打开项目主页」交给 app（`Actions.OpenProjectPage`），打不开就把原因写进 `About.Note` 用 `t.Danger` 画；用的必须是 `mygo.Shell.OpenExternal`——2026-11-30 之前钉的是 `OpenPath`，Linux 上 URL 被当成路径转成 `file:///…`；终端那一行由 mygo 的 `terminal.ConPTY()` 报（ADR-32），随程序带了 dll 就写「随程序带的 ConPTY」并多列一行 dll 路径。
## ADR-31 「关于」只有帮助菜单里那一张卡片，设置页不再有一段
- **状态**：采纳（2026-11-23）。
- **决定**：设置页只剩四段（`settingsSections = []string{"General", "Panel", "Security", "Advanced"}`），`settingsAbout` 整段删掉，`settingsBody` 的 switch 没有 default 分支；`State.About` 回到**单字段** `*About`；`SettingsSectionOf("about")` 落回第一段，`dialog.open about` 另走一支仍抬起那张卡片。
- **后果**：「关于」的信息只有一处，少一份要跟着改的界面；`settings.open` 的 `section` 不再认识 `about`（`docs/api-tools.md` 由 `go run ./cmd/toolsmd -write` 重新生成，`docs_test.go` 盯着它）；`settingsIcons` 与 `settingsSections` 必须等长。
## ADR-32 mygo 换成 KiLiMe 的 fork：终端可以跑在 Windows Terminal 的 ConPTY 上
- **状态**：采纳（2026-11-23）。
- **决定**：`go.mod` 加 `replace github.com/egoist/mygo => github.com/KiLiMe/mygo v0.9.1-0.20261204082120-680cb128acef`（分支 `my-go-custom-gtk3`，2026-12-12 从 2026-11-23 的 `82236d8a91f1` 升上来；`require` 那一行照 wt-go 的写法留着）；终端那一行改由 mygo 报（`internal/app/console_windows.go` 的 `terminalConsole()` 读 `terminal.ConPTY()`）；发行包带 `resources/windows-amd64/conpty/` 下的 `conpty.dll`、`OpenConsole.exe`、`ConPTY-LICENSE.txt`，`useBundledConPTY()` 在 `Run` 的第一句把 `MYGO_CONPTY` 指向那个目录（环境里已有 `system` 或别的目录时一概不碰）。
- **后果**：`mygo.Version` 变成 `0.11.1`（升级前 `0.10.0`），Linux 二进制 15.8 MB（升级前 15.7 MB；16.67 MB 是 2026-11-23 的 Windows 包），deb 的 `Depends` 不变、`Installed-Size` 18556→18664；fork 与上游 API 兼容、源码一行没改；删掉那个目录就退回系统的 ConPTY，卡片跟着改口；CI 的 `portable (windows)` 断言 zip 里有这三个文件，少一个也照样能跑、只是跑在系统 ConPTY 上；出问题时第一条要问的是 `MYGO_CONPTY`。
## ADR-33 便携版就是 exe 旁边有个 data 目录
- **状态**：采纳（2026-11-23）。
- **决定**：`DataDir()` 先看 `portableDir()`：exe 所在目录（`os.Executable()` 再 `EvalSymlinks`）里有 `data` 目录就返回它，否则仍是 `UserConfigDir()/sshterm`（「那个目录在、而且是个目录」就是全部判断，叫 `data` 的**文件**不算）；`store.Portable()` 给界面用（关于卡片多一行「运行方式：便携版／安装版」）；`scripts/build.ps1` 本地构建完在 exe 旁建一个空的 `data\`，发布 zip 不加。
- **后果**：旧数据不搬（发布 zip 没有 `data\`，升级的人不受影响）；便携版连日志一起走（`logFolder()` 是「设置文件所在目录下的 logs」）；`settings.json`、`hosts.json`、`snippets.json`、`triggers.json`、`history.json`、`vault`、`logs` 全在 `DataDir()` 下；mygo 自己的 `locale`、`window-state.json`、`logs/crash.log` 原先仍落 `UserConfigDir()`（ADR-41 补上）；`--install` 的那份不建 `data/`（ADR-64）。
## ADR-34 隧道跑在自己的链接上，入口是标题栏那颗按钮
- **状态**：采纳（2026-11-23）。
- **决定**：隧道跑在**自己的链接**上：`internal/app/link.go` 的 `link` 是「这台主机上几条隧道共用的那一条 SSH」，`a.links` 以 host id 为键；第一条隧道启动时 `dialLink` 用 `dialClient(dialConfig(cfg))` 拨一条不占标签的连接，最后一条停掉时 `closeLink` 连带关掉 client 与 jump；入口搬到标题栏的 `iconRoute` 按钮（`TunnelsRunning` 时亮着），「网络」面板与 `ViewNetwork` 删除（面板视图回到七个）；`auto` 的意思从「随会话打开」变成「随程序启动打开」（`openAutoTunnels()` 在 `up()` 里跑一次）；`forwardState` 的键 `session` → `host`。
- **后果**：隧道与标签彻底无关（关掉标签隧道还在，重连也不碰它）；每条主机最多一条隧道链接，保管库锁着时拿不到密码、链接拨失败写 `E_NO_LINK`；链接不占标签，失败只能写在隧道行与日志里；`forwards.start` 不再要求主机已连接，链接没拨好时回 `{"state": "dialing"}`；卡片是一次性入口。
## ADR-35 第三条坞在页面下方，入口是标题栏的「窗格」按钮
- **状态**：采纳（2026-11-23）。
- **决定**：坞从两条变三条：`ui.State.DockBottom []pane`，`dockSides = []string{"left", "right", "bottom"}`；布局改成 `pageAndBottom`——底部坞有内容时排成 `Column{ 页面, dockHandle("bottom"), dockStack("bottom") }`，页面那一格显式 `Height(窗高 − 菜单行 − 5px 拖柄 − 坞高).Clip()`；入口是标题栏右侧的「窗格」按钮，下拉三行 Radio 走 `toggleDock(side)`（有内容就整条收起、再点回来原样放回）；高度 `DockBHeight` 落 `settings.json` 的 `ui.dockBottomHeight`，夹 120–720、默认 220。
- **后果**：底部坞只吃两侧剩下的宽度；mygo 的 `Row` 竖向居中、子元素按内容宽，所以 `dockStack` 里 `across` 的格子要 `FillHeight()`、`pane()` 的根 `Column` 要 `FillWidth()`，否则整块飘在坞中间；`DockSide(name)` 必须认三值，否则 `dockPanes("bottom")` 回 `DockLeft`，同一父下出现两条同 key 的元素、panic `ui: two elements under one parent have the key "dock-handle-bottom"`；底部坞与两侧共用权重与保存格式（键 `bottom:*`，旧设置照读）。
## ADR-36 测试用一条队列假装窗口线程，链接的状态不加锁
- **状态**：采纳（2026-11-23）。
- **决定**：`App` 多一个 `uiQueue chan func()`（运行时为 nil）：`Do` 在 `Win == nil` 且队列不为 nil 时把回调投进去，其余情况（有窗口 → `Win.Update`；无窗口也没有队列 → 就地跑）不变；测试侧帮手 `uiThread(a) func()`（`internal/app/uithread_test.go`，25 行）挂一条缓冲 64 的队列并返回排空的 `pump`。
- **后果**：`go test -race ./...` 全绿，生产路径没变、`link` 不加锁、`link.go` 的不变量照旧；以后新写会经 `Do` 改状态的测试照抄 `tunnels_test.go`（`pump := uiThread(a)`，读状态前 `pump()`，不排空则拨号 goroutine 堵在 `Do` 上、由 20s deadline 变成红而不是静默通过）；`uiQueue` 运行期不要赋值。
## ADR-37 本地终端有哪些壳由这台机器给出，Windows 与 POSIX 各一份
- **状态**：采纳（2026-11-23）；Windows 那半已由 ADR-63 改成探测。
- **决定**：一台机器上有哪些壳由平台文件回答，签名统一为 `discoverShells() []localShell`（`localShell{Name, Command}`）：`shells_other.go` 读 `$SHELL` 与 `/etc/shells`，用 `runnable` 白名单滤掉 `git-shell`/`rbash`/`systemd-home-fallback-shell` 这类「能当登录壳、不能开终端」的程序，按程序名去重，最后补 `/bin/sh`；纯函数 `discover(envShell, readFile, lookPath)` 收三个答案便于测试；`shellCommand(name)` 不再写死 `cmd.exe`/`powershell.exe`，先 `exec.LookPath`，找不到就用原样名字。
- **后果**：Linux 上第一次运行写进 `hosts.json` 的是 `zsh`、`sh`、`bash`（`Local shell` 那一行已由 ADR-42 去掉）；已经写过 `hosts.json` 的机器不会重写（`seedShellHosts` 见到任何 `protocol: "shell"` 的行就整体不动，这是「删掉的终端别自己长回来」那条）；名字在 PATH 上找不到时按原样交给插件，会在终端里报错，比静默换成用户的壳更诚实。
## ADR-38 Linux 上把 fontconfig 的亚像素关掉，文字才不被染成淡绿
- **状态**：采纳（2026-11-23）。
- **决定**：`internal/app/textcolor_linux.go` 移植 wt-go 那一段（`textColorRules` + `fixTextColor()`，purego 取 `FcConfigGetCurrent`/`FcConfigParseAndLoadFromMemory`，规则追加在后所以盖过系统的），`textcolor_other.go` 返回 true；调用点在 `Run` 的 `mygo.App.WhenReady` 里、`a.up(o)` 之前（第一帧排版之前不调，已经画出来的字形就还是错的）。
- **后果**：`github.com/ebitengine/purego` 从间接依赖变成直接依赖（`go.mod:6`，v0.11.1，无新模块下载）；调不到 fontconfig 时 `fixTextColor` 返回 false，只写一行 log `text: no fontconfig to fix, glyphs keep the color cairo gives them`，不挡启动；本机（cairo 已够新）这个补丁是空转，它是给 wt-go 踩过的那些发行版兜底，验证要走真窗口而不是 `-capture`。
## ADR-39 高级页给一颗「重新探测」，只加新壳、不动已有的行
- **状态**：采纳（2026-11-23）。
- **决定**：`App.RediscoverShells() (found, added int)` 取这台机器的壳、交给纯函数 `adoptShells(hosts, shells)`，`added > 0` 时才 `saveHosts`（`added == 0` 一个字节都不写）；**按程序名认同一个壳**（`shellName(h.Command) == sh.Name`，所以 `/usr/bin/zsh` 与 `/bin/zsh` 都是 `zsh`），`Command` 为空的那行不参与匹配；**只加，不搬**：只 append 缺的行（`Name`=壳名、`Command`=路径、`Group`="Shell"、`Protocol`="shell"），已有行的 `Command`/`Args`/`Dir`/`Group`/`Name` 一个都不改；界面是 `settingsAdvanced` 的第一张卡「壳」（`internal/ui/settings.go`），按钮「重新探测」不弹确认，结果存在 `State.ProbeNote`。
- **后果**：与 wt-go 的差别（有意）：**消失的壳留在面板里**（点了在终端里报错，比删掉用户可能改过名的行诚实）、**路径变了不改写**；改写与收起是 ADR-40 补的；新增的行只在 `Shell` 组、名字是程序名，所以再点一次不会有变化；`TestTheAdvancedSectionShowsWhereTheFilesAre` 的测试窗口从 620 高改成 760（新卡片把「重置」挤出页脚）。
## ADR-40 发现来的行记 `discovered`/`hidden`：换路径就改写，壳没了就收起来
- **状态**：采纳（2026-11-23）。
- **决定**：`store.Host` 加 `Discovered bool` 与 `Hidden bool`，以及 `func (h Host) Gone() bool { return h.Discovered && h.Hidden }`（「壳没了的行」全仓只此一个定义）；播种给壳行 `Discovered: true`；`adoptShells` 返回 `shellAdopt{Added, Moved, Hidden, Unhidden}`：`discovered` 的行跟随机器（程序名对得上就取探到的路径、原本藏着的放回来、探不到就藏起来但**不删**），不是 `discovered` 的行**一个字节都不动**；面板不列 `Hidden` 的行（`hostsOnQuery` 的第一条就是跳过）；「壳」卡片第二行由 `goneShells` 算出有几个、叫什么，按钮「删掉这些行」调 `App.ForgetGoneShells() (dropped int)`（只删 `Gone()` 的行，`dropped == 0` 不写文件）。
- **后果**：`panel.query` 与面板共用筛选结果，隐藏项不计入 `shown`。与 wt-go 一致的三件事（换路径改写、壳没了收起来、装回来放回去），不一致的一件（wt-go 把隐藏项留在「配置文件」页逐行删，sshterm 一次删掉全部 `Gone()` 的行）；用户自己建的行（含改过名的壳行）永远不会被自动藏起来或改写；手改 JSON 写 `"hidden": true` 的面板照样不列，但 `Gone()` 为假，所以「删掉这些行」不会碰它；`RediscoverShells` 按 `shellAdopt.changed()` 写盘并 `InvalidateHosts()`，因为 `HostsIn` 的缓存键只看 `len(Hosts)` 与 `hostsSeq`。
## ADR-41 便携版连 mygo 自己的 locale 与窗口位置一起带走
- **状态**：采纳（2026-11-23）。
- **决定**：`internal/app/run.go` 的 `setMygoPaths(dir, set)` 把 mygo 的两处指到便携数据目录：`PathUserData` → `DataDir()` 本身、`PathLogs` → `DataDir()/logs`，`dir == ""` 表示不是便携版、一个都不动；`Run` 的第一件事判 `store.Portable()` 再调它，位置在 `mygo.App.RequestSingleInstanceLock()` **之前**（单实例锁的文件也落在 `PathUserData` 里）；两个构建脚本在构建前把 `data/` 移到临时目录、`trap … EXIT` 里挪回，否则 `go tool mygo build` 清空 `build/<os>-<arch>/` 时会把本地档案删掉。
- **后果**：便携版 `data/` 里有 `hosts.json`、`locale`、`settings.json`、`window-state.json`、`workspace.json`，`$XDG_CONFIG_HOME`、`$XDG_CACHE_HOME`、`$HOME` 跑完仍是空的（除 Mesa 自己写的 `mesa_shader_cache`）；安装版不变（`~/.config/sshterm/` 里照旧）；两个例外：`~/.ssh/known_hosts` 与 ssh 共用（有意，不搬）、上面那个 GPU 缓存目录。
## ADR-42 本地终端不再是面板里的一行，跟会话设置走
- **状态**：采纳（2026-11-24）。
- **决定**：`seedShellHosts` 只写 `discoverShells()` 的结果、每行都带程序名与 `Discovered: true`，不再写 `Command` 为空的 `Local shell`；「本地终端」这个 tab 由窗口自己开：`Act.OpenLocal` → `startLocal` 用内存里的 `store.Host{Name: "Local shell"}`，程序与目录由 `localOptions()` 从「会话设置」取，没有就用 `defaultShell()`（非 Windows 读 `$SHELL`，Windows 依次试 `pwsh.exe`/`powershell.exe`/`%COMSPEC%`/`cmd.exe`）；入口仍是三处（快速开始卡的「本地终端」、命令面板的 `Local shell`、`启动 → 默认终端`）。
- **后果**：新装时 Shell 组只有探测到的壳（本机 `zsh`、`sh`、`bash`）；已有的 `hosts.json` 不重写，旧文件里的 `Local shell` 行留在原地、也不带 `discovered`，所以「删掉这些行」删不到它，要它走只能手动删；会话设置里改程序（`Settings.Session.Program`）改的正是 `OpenLocal` 跑的东西；`local` 仍用于工作区恢复与控制接口。
## ADR-43 窗口默认什么都不开、断线默认不自动重拨
- **状态**：采纳（2026-11-24）。
- **决定**：`StartupMode()` 对没写的值回答 `StartupNone`（乱写的值同样回 `none`，`StartupLast`/`StartupShell` 仍要显式选）；`ReconnectOn()` 对 `nil` 回答 `false`；`Reconnect` 保持 `*bool`，因为指针区分出了「文件没提这件事」，将来换默认值不必猜；界面不动。
- **后果**：新装、以及 `settings.json` 里没有 `startup`/`reconnect` 的老文件：打开是一个空窗口，断线后 tab 留 `✕` 与提示条等手动重连；靠默认值「重开上次会话」的老用户升级后会变成空窗口，设置里点一下「上次会话」即可恢复；隧道、SFTP、串口、telnet 都不进重连，这次变化只影响 SSH 与本地 shell 的 tab。
## ADR-44 窗口底下加一条 24 高的状态栏
- **状态**：采纳（2026-11-24）。
- **决定**：`internal/ui/statusbar.go` 新增 `statusBar(c)`（`const StatusRowHeight = 24`），排在 `view()` 的 `Column{ menuBar, docksAndBody, statusBar }` 最后一行；左半是前台会话（状态点问的是新加的 `Session.Closed()`/`Dead()`、`State()`、协议 `protocolOf`、`Session.Addr()`），右半是窗口的事实（`Session.Term.Size()` 的 `cols × rows`、`N 个会话`）；没有会话时左半写「无会话」，右半不报尺寸也不报 0。
- **后果**：坞的房间公式全都要多减 24（ADR-19 那条「以后若在 body 上下再插一条固定高度的行，`dockRoom` 要跟着改」兑现了一次），三个既有测试的坐标跟着改；光标行列**没做**（mygo 的 `plugins/terminal` 只给 `Size()` 与 `Text()`，要做得给 fork 加一个 `Cursor()`）、时钟也没做（没有定时重绘的入口，写死 `time.Now()` 只会在别的重绘时跳一下）；「广播输入」那一格随 ADR-69 删了。
## ADR-45 菜单条补齐成七条，每条都挂真能跑的条目
- **状态**：采纳（2026-11-24）。
- **决定**：`internal/ui/menu.go` 加 `var menuNames = []string{"Session", "Search", "Go", "View", "Tools", "Window", "Help"}`，`menus()` 按它对 `st.MenuButtons` 建标签，`MenuButtons` 从 `[3]myui.Element` 改成 `[]myui.Element`；`menuItems(i)` 从三个 `case` 扩到七个，都调已有的 `Act`（`Session` 新建连接/本地终端/导入/重连/关闭标签页/`Preferences`/退出，`Search` 文件搜索与历史，`Go` 上下标签页与叫出连接、文件面板，`Tools` 命令面板/新建隧道/重新探测/上传，`Window` 三条坞的 `Radio` 与 `Split`/`Unsplit`，`Help` 关于与项目主页）；`menu.open` 认七个名字（`session` 保留旧名 `file`，`view` 从 1 挪到 3）。
- **后果**：菜单条从 3 项变 7 项；只有菜单的**名字**进了控制接口，条目本身还不能点（`menu.open` 只负责弹出菜单，点条目仍走它自己的工具）；快捷键表仍没有（条目没有写在右侧的加速键）；测试 291 → 296。
## ADR-46 本地终端也有文件面板，行的右侧写改动时间
- **状态**：采纳（2026-11-24）。
- **决定**：协议判定从「只放行 `ssh`」改成「只拦住 `telnet`/`tcp`/`serial`」（`internal/app/files.go`），本地 shell 走 `localDir()` 列本机目录、`Remote` 仍为 false（上传/下载与拖放不亮）；行右侧在大小前加一列改动时间（`ui.FileEntry.When`，`dynamic` 由 `info.ModTime().Format("2006-01-02 15:04")` 填），名字改成 `Grow(1).SingleLine().Clip()`；底部统计改成「N 项 · 大小 · 选中/总数」，有搜索结果时统计的是结果而不是目录。
- **后果**：本地终端会话第一次有了可用的文件面板；本地面板仍是「从 home 开始」而不是 shell 当前的目录——终端的 cwd 走 OSC 7 由 `Terminal.Dir()` 收回，但 `session.Terminal` 接口没有这个方法，要做得先扩接口；测试 296 → 299。 文件面板只在有选中项时显示序号。刷新和搜索定位按名称恢复选择，目标已消失时不选中其他行。长路径优先显示当前目录名。
## ADR-47 专注模式藏起菜单、窗格与状态栏，只留一条 24 高的带子
- **状态**：采纳（2026-11-24）。
- **决定**：`State.FocusMode` 一个布尔，为真时 `view()` 只画 `focusStrip` 与 `work(c)`，不画 `menuBar`、`docksAndBody`、`statusBar`（`DockLeft`/`DockRight`/`DockBottom` 原样留着——藏的是画，不是模型）；带子 24 高（`focusStripHeight`），左「专注模式」、右 `F11` 与「退出专注模式」按钮；开关五处（标题栏按钮、`F11`、视图菜单、命令面板 `Window` 组、控制接口 `window.focus`，`on` 省略即翻转）；`Escape` **不**绑退出（终端里要交给 shell）。
- **后果**：`pageAndBottom` 的 `room` 算式在专注模式不走（直接 `work(c)`），页面不会被挤短；不记进设置——它是窗口此刻的样子，重启就回到有菜单的样子；`window.focus` 的返回值是**要的那个值**而不是 `a.FocusMode`，因为 `a.Do` 排到 UI 线程执行、读回来时还没跑。
## ADR-48 一处事实只写一遍：菜单表、面板名表与坞访问器
- **状态**：采纳（2026-11-23）。
- **决定**：菜单注册表合成一张：`menu{name string; items func(*State) []menuItem}`，`menus` 表七行用方法表达式，条目拆成 `sessionMenu`/`searchMenu`/`goMenu`/`viewMenu`/`toolsMenu`/`windowMenu`/`helpMenu`，`MenuName()` 与菜单条读同一张表；面板名合成 `panelLabels [panelViewCount]string` + `panelLabel(view)`（菜单勾选、齿轮「切换面板 ▸」、空格子「添加面板」、标签 title/Tooltip 全读它，`panelViews` 与 `panelName` 删掉）；`showPanel(view)` 与 `anyDock()` 提出来；`dock(side) *[]pane` 是唯一分清三个坞的地方；`dockLayout{side, across, keys, room, heights}` 一帧建一次，`dockSplitter` 收下它。
- **后果**：加一条菜单、改一个面板名都只改一张表；**没有动**两处看着像重复但有用的代码（`internal/app/actions_config.go` 的 `ResizeDock` 两次 `ClampDockWidth`、`internal/app/ssh.go` 的 `dial` 第二遍 `sshConfig`）；只报告不改的：菜单「Reset active layout」不清 `DockBottom` 与 `panesPutAway`、`internal/app/shells_windows.go` 只列 `cmd`/`powershell` 而 `defaultShell()` 先找 `pwsh.exe`。
## ADR-49 隧道只借链接：连接不知道隧道
- **状态**：采纳（2026-11-23）。
- **决定**：`link` 只当连接（`host`/`client`/`jump`/`dialing`/`why` 加 `waiting []func(l *link, err error)`，不知道隧道是什么）；`borrowLink(id, up)` 起来就答复、否则排队等 `dialLink` 拨完逐个答复；隧道这边归新文件 `internal/app/tunnelrun.go` 的 `running{forwards []*forwarder; wanted []store.Forward}`，`App.runs map[string]*running` 以 host id 为键；`stopTunnelOn(host, listen)` 收 host id 而不是 `*link`，最后一条停掉时删 `a.runs` 条目并 `closeLink`；`closeRuns()` 先停隧道再关连接（forwarder 比 client 活得久）。
- **后果**：行为不变（拨号失败后行上仍是 `E_NO_LINK`、端口被占仍留带码的 forwarder）；`a.linkOf(x).forwardOn(...)` 一类写法消失，链接为 nil 时不再可能 panic；`internal/app/link.go` 237 → 154，新增 `internal/app/tunnelrun.go` 201；ADR-37 引的旧行号会偏，但「`link` 不加锁、状态只在 UI 线程」的结论不变。
## ADR-50 隧道可以只要系统给的端口，框里能立刻开，Ctrl+T 叫出卡片
- **状态**：采纳（2026-11-23）。
- **决定**：监听端口 0 表示让系统挑（`portFrom(s, low)` 一个函数两个入口，`port` 从 1、`listenPort` 从 0，目标端口仍 1..65535，落盘格式仍是 `127.0.0.1:0`）；系统给的端口往上送：`forwarder.at()` 读 `ln.Addr()`，`ui.Tunnel.At` 由 `syncTunnels` 填，`forwards.list` 的 running 项多一个 `at`；框里加「现在就开」（`ui.TunnelForm.On`，`startIfAsked`）；`Ctrl+T` 打开隧道卡片。
- **后果**：`tunnelSpec` 对监听端口的判词从 1..65535 改成 0..65535（空串仍报错），「a listen port of zero」那条测试从「该拒」改成「该收」；`forwards.add` 工具仍传 `false`（只要求保存，开不开由 `auto` 决定）；隧道仍挂主机不挂会话。
## ADR-51 隧道的类型写成三张卡：标签说是什么，小字说哪边监听
- **状态**：采纳（2026-11-23）。
- **决定**：三种类型改成三张并排的卡（`myui.Radio` + 一行 10pt 灰色说明，`kindOption{label, kind, note}` 三对常量：本地「本机监听，送到远端」、远程「远端监听，送回本机」、SOCKS5「本机代理，走远端网络」）；`kindCard` 与 `bindCard` 合成 `pickCard(c, value *string, pick, label, note)`；「主机」从与类型并排的一行挪出来独占一行；顺便压高度：`tunnelGap` 10 → 8、卡片纵向 padding 8 → 6、预览改成单行。
- **后果**：删掉 `tunnelKindLabels`/`kindLabel`/`kindFromLabel`，类型只剩 `tunnelKinds` 一张表；高 640 的窗口里字段区仍要滚（字段约 590、`tunnelFieldsRoom()` 约 463），「现在就开」压完重新落在折叠线以上、「预览」仍在折叠线下；英文界面里卡片宽 144、说明栏宽约 120，最长那句折成两到三行。
## ADR-52 隧道的列表与表单是同一个窗口：左列表挑，右表单改
- **状态**：采纳（2026-11-23）。
- **决定**：两处合成一个窗口：`internal/ui/tunnelsdialog.go` 的 `tunnelsDialog`（宽 720，左 `tunnelPicker`、一条 1px 竖分隔、右 `tunnelFields`，底部一行提示 + `Cancel`/`OK`），左栏列表 220 宽、下面 `+`（新隧道）与 `−`（删掉表单里那条）；行不再自带动作：`tunnelRow` 换成 `tunnelPickRow`（只有图标、名字、`状态 · 地址`，按一下就 `Act.EditTunnel(host, listen)` 填进右表单），右键只剩 `Copy address`；一个窗口一个标志：`ui.State.TunnelsOpen` 顶掉原来的 `TunnelsOpen` + `TunnelOpen`，`DialogName()` 只认 `tunnels`。
- **后果**：删掉 `internal/ui/tunneldialog.go`（242 行），`tunnelsdialog.go` 67 → 305 行；表单重排以放进 1000×620 的窗口（默认窗口高度就是 620）；「在听的隧道也允许编辑」与底部 `Cancel`/`OK` 两个按钮已由 ADR-54 推翻，`−` 直接删、没有二次确认是这一版的决定。
## ADR-53 隧道窗口：表单永远对着一条隧道，确定只挪该挪的东西
- **状态**：采纳（2026-11-23）。
- **决定**：`OpenTunnels` 在 `!a.TunnelsOpen && a.TunnelFrom == nil` 时把表单重置成 `draftTunnel()`（窗口已开着时不动用户正在输的字）；保存先比地址：新增 `sameEnds(a, b store.Forward) bool` 只比 `Listen`/`To`/`SOCKS`/`Remote`，相同就跳过 `stopTunnelOn`、起停交给 `switchTunnel(host, listen, on)`；左列 `Row` 改 `AlignItems(myui.Stretch)`、`tunnelPicker` 的列加 `FillHeight()`、列表盒 `Grow(1)`，`+`/`−` 落到列底；`internal/ui/rows.go` 的 `listRow` 在 `selected` 分支加 `BorderWidth(1).BorderColor(t.Accent)`。
- **后果**：`listRow` 是文件、片段、触发器、历史、设置分区共用的行，选中态从此都带一条 accent 边（一处改、全部一致）；`sameEnds`/`switchTunnel` 已由 ADR-54 删掉（能改的时候隧道一定是停的）；跨主机同地址的重复检查仍只查同一台主机（两台主机各记 `127.0.0.1:8080` 时第二台会 `E_PORT_IN_USE`）。
## ADR-54 隧道窗口只有一个「关闭」：关就是存，在听的隧道不许改
- **状态**：采纳（2026-11-23），取代 ADR-52/ADR-53 中「在听的隧道也允许编辑、确定时先停再改」与「`Cancel`/`OK` 两个按钮」的部分
- **决定**：底部只剩一个 `Close`（`cardFooter(c, "", nil, "Close", …)`），**关闭即保存**——`internal/app/tunnels.go` 的 `CloseTunnelForm` 调新增的 `saveTunnel() bool`，成功才关窗、写不进去就把窗口留着并显示原因；在听的隧道表单只读：`internal/ui/tunnels.go` 新增 `pickedTunnel()` 按 `TunnelFrom` 的 Host+Listen 在 `st.Tunnels` 里找，表单据此算 `locked`（文本 `ReadOnly(true)`、类型卡/绑定卡/`Auto` 全 `Disabled(true)`），`saveTunnel` 里再加一道 `Stop the tunnel before changing it.`；删掉「现在就开」：`ui.TunnelForm.On`、`startIfAsked` 的 `on`、`sameEnds`/`switchTunnel` 一并删。
- **后果**：起停只剩两个入口（行上的 `▶`/`■` 与「连接时自动打开」的 `Auto`）；新建隧道关窗后不会自己启动；`internal/app/tunnels.go` 416 → 374；「关闭即保存」与行上那套由 ADR-55/56/57/58 与 ADR-61/62 继续改。
## ADR-55 列表上「+」是菜单，关窗不困人
- **状态**：采纳（2026-11-23），取代 ADR-54 中「窗口关不掉」与 ADR-52/53 中「`+` 只有一个动作」的部分
- **决定**：`+` 变成菜单（`myui.Button(c, "+").Menu(...)`）：「新建隧道」= `OpenTunnelForm`（空白草稿）、「复制所选」= `DuplicateTunnel()`（抄当前这条，名字 `fmt.Sprintf(i18n.T("%s copy"), name)`，地址换成同主机里第一个空闲的 `freeListen`，`TunnelFrom` 置空）；`−`/`↑`/`↓` 与 `+` 并排（`DeleteTunnel` 与 `MoveTunnel(host, listen, delta)`，顺序就是 `Forwards` 的顺序、也就是自动打开时的启动顺序，段首段尾的箭头 `Disabled(true)`）；`CloseTunnelForm` 三条规则：草稿一个字段都没动 → 直接关；动过但不合法、且还没存过（`TunnelFrom == nil`）→ 连窗口一起丢掉；已在主机上的那条写不进去 → 窗口留着、原因写进 `TunnelErr`；`saveTunnel` 从 `bool` 改成 `error`。
- **后果**：新建隧道不再可能把人关在窗口里；复制出来的一定是另一个端口，改回来会被「同主机同地址」挡住；`ui.Actions` 多 `DuplicateTunnel()` 与 `MoveTunnel(host, listen string, delta int)`；`internal/app/tunnels.go` 374 → 456、`internal/ui/tunnels.go` 281 → 298（`tunnelPlace`）、`tunnelsdialog.go` 322 → 350；「新建 = 空白草稿」已由 ADR-56 取代。
## ADR-56 新建隧道先成为一行，再被改
- **状态**：采纳（2026-11-23），取代 ADR-55 中「新建 = 空白草稿、没存成的新隧道连窗口一起丢掉」的部分
- **决定**：「+ → 新建隧道」变成 `NewTunnel()`：当场在主机上写一条隧道并选中它、表单随即编辑这一行（名字 `New tunnel`、重名依次 `New tunnel (1)`…，监听 `freeListen(主机, "127.0.0.1", 8080)`，去处默认 `127.0.0.1:80`，一律停着）；没有选中行时表单整块 `Disabled(ro)`（半透明、不给点、不给聚焦），顶部说明仍在灰框之外；`DuplicateTunnel` 同样当场写一条并选中；`CloseTunnelForm` 只剩一条规则——选着一条就保存（写不进去就留窗说原因），没选就关；`keepTunnel` 落盘失败会还原内存里的 `Forwards`。
- **后果**：一条隧道不再需要先填完整才能存在；`saveTunnel` 原先「摘旧 + 追加」会把改中间那条挪到段尾，现在同一主机同一监听地址时原位替换；`internal/app/tunnels.go` 456 → 559；没有 SSH 主机时的解释见 ADR-58（`+` 灰着、原因写在表单上方）；预填的名字与去处在 ADR-57 里删掉。
## ADR-57 新隧道什么都不预填：先空着，再填
- **状态**：采纳（2026-11-23），取代 ADR-56 中「新隧道预填名称 `New tunnel`、去处 `127.0.0.1:80`」的部分
- **决定**：`blankTunnel` 只给两样：主机，和监听地址里的端口（`freeListen(主机, "127.0.0.1", 8080)`），名称、目标端口、目标地址一律空着（端口不能空，因为**地址是主机区分两条隧道的依据**）；校验从「保存时」挪到「启动时」：`tunnelSpec` 只拒绝「填了但填错」的，新增 `readyForward(store.Forward) bool`，`startIfAsked` 与 `StartTunnel` 都先问它；行上 `Tunnel` 加 `Ready bool`，没填完的行名字显示 `T("New tunnel")`（只显示、不落盘）、第二行写「未填完」、`▶` 灰着。
- **后果**：`hosts.json` 里可能出现「有端口、没去处」的半成品隧道，它不会被自动打开、启动会被拒并给原因；写了一半又填错的（端口写成 `http`）仍然存不下来，窗口留着说原因；`internal/app/tunnels.go` 559 → 567、`internal/ui/tunnels.go` 298 → 324、`tunnelsdialog.go` 367 → 379；真正的「空地址」隧道没做（要另一套身份，等于改存储格式）。
## ADR-58 没有能承载隧道的主机时「+」灰着，说不出来的话写在表单上方
- **状态**：采纳（2026-11-23），补 ADR-56 里「不是无声无息」那一条
- **决定**：新增 `canCarryTunnel(store.Host) bool`（`Protocol` 为 `""` 或 `"ssh"`）与 `State.hasTunnelCarrier() bool`（`internal/ui/tunnelsdialog.go`），`tunnelHostField` 的过滤改用它，与 app 侧 `sshHost` 是同一句判断；没有承载主机时 `+` 直接 `Disabled(true)` 并带 `Tooltip`（菜单根本不挂）；`State.TunnelErr` 从 `Scroll` 里搬到表单上方，红字常驻可见；顶部说明交给 `tunnelFormHint(carrier bool)`（有承载主机时是「点 + 新建隧道……」、没有时就是拒绝原因本身）。
- **后果**：只有本地 shell / 串口 / TCP 主机的窗口里 `+` 点不动、有 tooltip；任何 `TunnelErr` 都出现在表单上方、不需滚动；反向验证：把 `+` 的禁用条件改成恒假，`TestTheAddButtonSaysWhenNoHostCanCarryATunnel` 报 `offered ["New tunnel" "Duplicate the tunnel in front"]`，把错误行移回 `Scroll` 末尾，`TestTheTunnelErrorSitsAboveTheForm` 报 `the error is drawn after the form (29 > 1)`。
## ADR-59 known_hosts 一行读不懂只丢那一行；重连停在提问就答回自己的标签页
- **状态**：采纳（2026-11-29）。
- **决定**：`internal/app/sshauth.go` 用 `readKnownHosts(path)` 取代 `knownhosts.New(path)`：按同一套文法逐行判定，能 `ssh.ParsePublicKey` 的行保留、读不懂的只丢那一行、空行与 `#` 注释保留，再经 `knownhosts.Line` 写进 `tmp_<pid>.knownhosts`（0600、`rename` 原子落盘、退出删）；只有「读得懂的行还有、确实丢了行」时才替换（`readableLines` 返回 `(kept, readable, dropped)`，`readable == 0` 与 `dropped == 0` 都原样交回错误）；提问的归属看 `ui.Ask.Session`，`connectAsk` 见它非 nil 就调 `Actions.ReconnectWith(s, srh)` 在原标签页重拨。
- **后果**：known_hosts 里混进一行读不懂的算法（如 OpenSSH 10 的 `ssh-mldsa44-ed25519`），只让那一台主机变成「换个主机指纹」的提问，其余主机照旧连；重连失败停在密码/指纹问题时，回答后重拨的是同一个标签页；`os.ErrNotExist` 只能靠 `strings.Contains(err.Error(), …)` 判（`knownhosts.New` 对「没有这个文件」抛的是纯文本错误）；已知局限仍开放：不读 `UserKnownHostsFile`、ssh-agent 未接、跳板没有独立拨号超时。
## ADR-60 大文件按断面拆成文件，文件头部写明调用方向；「能不能承载隧道」收到 store
- **状态**：采纳（2026-11-24）。
- **决定**：按「一个断面一个文件」拆（断面取调用关系上自然的一刀），15 个源文件拆出 24 个新文件；**不新建包**（包边界已有 `TestDeps` 守着，为拆文件造包会凭空多出跨包 API 与 import 缝）；每个新文件在 `package` 之后写一段头注释（文件名、里面有什么、谁调它、为什么单独一个文件）；同义判据收成一个 `store.Host.CanCarryTunnel()`，`ui` 的 `canCarryTunnel` 与 `app` 的 `sshHost` 保留成薄包装；**数据表不拆**（`internal/app/api_windowtools.go` 与 `internal/i18n/zh.go`）。
- **后果**：`ui/view.go` 746→190（拆出 `dockview.go` 303、`workarea.go` 142、`launchpad.go` 114、`findbar.go` 74）、`ui/panel.go` 691→400、`ui/ui.go` 654→372、`app/tunnels.go` 567→211、`session/set.go` 495→260 等，代码总账 20 个文件 `+109 / −3347`；import 图不变，不存在包级循环；**机械搬声明的唯一副作用是注释**——原文件里某条声明的注释块会留在下一个声明头上（查出 17 处，例如 `dockColumn` 头上顶着 `shortcutDef` 的说明），检查办法：一个注释块的首个词如果是库里某个声明的名字、却不是紧跟其后的那个声明，它就是悬空的；约定：以后一个文件超过约 400 行就问一句「这里有第二件事吗」，数据表不算。
## ADR-61 隧道窗口：每种关法都走保存，状态行能起停，缺什么就说什么
- **状态**：采纳（2026-11-24）。
- **决定**：四种关法同一条门（`tunnelsDialog` 记下画卡之前的 `shown`，画完若 `shown && !st.TunnelsOpen` 就 `st.Act.Do(CloseTunnelForm)`，`Do` 在下一轮主线程跑，保存失败时 `CloseTunnelForm` 又把 `TunnelsOpen` 抬起来）；`EditTunnel` 换行前先保存；`saveTunnel` 写盘前 `saved := a.forwardsOfAll()`、失败 `a.restoreForwards(saved)`，成功后把 `TunnelFrom` 更新成刚写下的 `Host`+`Listen`；表单顶部加状态行（`tunnelStatus`：`● 已停止 127.0.0.1:8080` + 一颗 `Start`/`Stop`，画在被 `Disabled(locked)` 包住的表单之外）；缺项说缺项：判断收进 `missingForward` → `ui.Tunnel.Missing` → 行第二行与 `Start` 的 tooltip，`readyForward` 改成 `missingForward(f) == ""`；`-` 改成两次（第一次把 `TunnelDel` 记成 `host+"\x00"+listen` 并把按钮写成 `Forget?`）；输入即校验（`tunnelListenIssue`/`tunnelTargetIssue`）；顺手按 ADR-60 的规矩拆出 `tunnelpicker.go` 与 `tunneldraft.go`。
- **后果**：写盘失败会回滚且重试不重复追加；状态行可起停；空名行按监听地址区分；`-` 要按两次；四种填写错误在框下就出现；`internal/ui/tunnelsdialog.go` 398 → 332（+`tunnelpicker.go` 158、`tunneldraft.go` 160）；「Esc/点遮罩保存」「切行先保存」两条已由 ADR-62 推翻（改成取消与拦下），其余决定不变。
## ADR-62 隧道窗口的写盘收回到「应用 / 取消 / 确定」三颗按钮上
- **状态**：采纳（2026-11-24）。
- **决定**：表单是缓冲区，只有三颗按钮写它：`Apply`（`ApplyTunnel`，写、留在原行）、`OK`（`CloseTunnelForm`，写、关窗）、`Cancel`（`CancelTunnel`，不写、关窗并清空 `TunnelForm`/`TunnelFrom`/`TunnelErr`），顺序 Apply / Cancel / OK、OK 是主按钮；`Esc` 与点遮罩走 `CancelTunnel`；`Apply` 只在有改动时可达（`!picked || locked || !dirty` 时 `Disabled(true)`，`dirty` 是 `!tn.Spec.Same(ForwardOf(st.TunnelForm))`）；切行不再写盘也不再丢：`tunnelBusy()` 在有未写改动时置 `TunnelErr = "Apply the change, or cancel it, before picking another tunnel."` 并返回真，`EditTunnel`/`NewTunnel`/`DuplicateTunnel` 直接返回；底部那句话改成说「现在有什么可写」。
- **后果**：Esc 与点遮罩不再保存而是丢弃；有未写改动时切行、`+`、复制被拦下并说明原因；`Apply` 写完不关窗、成功后清掉上一次的错误；被本 ADR 推翻的 ADR-61 三条是：四种关法都走保存→走取消、换行前先保存→拦下不换行、底部说关闭会保存→说有什么可写；`internal/ui/tunnelsdialog.go` 332 → 351、`internal/app/tunnelform.go` 341 → 381；反向验证：dismiss 改回 `CloseTunnelForm` → `internal/ui/tunnels_test.go:652`「dismissing the box skipped the cancel」。
## ADR-63 Windows 的壳列表从写死的两行改成探测 PATH
- **状态**：采纳 2026-11-24
- **决定**：Windows 侧也探测：候选表 `pwsh.exe` → `powershell.exe` → `cmd.exe`，逐个 `exec.LookPath`，查不到的**不写行**；行的名字去掉 `.exe`（`pwsh`、`powershell`、`cmd`），`Command` 存探测到的绝对路径；不抄 wt-go 的 WSL 发行版（那要读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss` 并拼 `wsl.exe -d <distro>`），留到有人要的时候。
- **后果**：新机器种出 `pwsh`/`powershell`/`cmd`（有哪个写哪个），`shell:cmd` 这类记住的 tab id 不变；已经在用的机器要靠设置页「高级 → 重新探测」（ADR-39），它补上 `pwsh` 并把 `cmd`/`powershell` 两行的程序改写成绝对路径；`cmd.exe` 不在 PATH 上的畸形机器不再有 cmd 行（一行跑不起来的壳不如没有，用户可以用 `+` 自己指定绝对路径）。
## ADR-64 `--install` 把构建装到 `~/.local/opt/sshterm`，装过去的那份不带 `data/`
- **状态**：采纳 2026-11-30
- **决定**：`scripts/build.sh --install` 只认 Linux 桌面，与 `--package` 互斥（`scripts/build.sh:90-93`，exit 2）；源是产物旁 mygo 写的 `.mygo-files`（不是脚本里再抄一份文件表），`data` 与 `sshterm.desktop` 两个条目跳过；每个文件先 `cp` 成 `<name>.new` 再 `mv -f` 过去（跑着的 sshterm 占着可执行文件，Linux 拒绝原地写、`ETXTBSY`，换名字总是允许的）；**不给安装目录建 `data/`**（设置留在 `~/.config/sshterm`，关于卡片写「安装版」）；菜单项的 `Exec` 改写成 `"$app_dir/sshterm"`、`Icon` 改成 `$app_dir/icon.png`，落到 `${XDG_DATA_HOME:-$HOME/.local/share}/applications/sshterm.desktop`。
- **后果**：与 wt-go 的差异有理由（wt-go 装过去的那份是便携的，而 sshterm 再塞一个 `data/` 只会让 `store.Portable()` 把菜单里点开的那份叫成「便携版」，与「装到本机」对不上）；本地档案不跟着装（装好的那份从空档案开始，照 ADR-37 种一遍探测到的壳）；`scripts/build.ps1` 不加 `-Install`（Windows 的本地安装是 NSIS 安装器）；卸载就是删三样：`~/.local/opt/sshterm/`、`~/.local/share/applications/sshterm.desktop`、`~/.config/sshterm/`。
## ADR-65 非 Windows 上「记住密码」用这份拷贝自己的密钥文件 + AES-GCM
- **状态**：采纳（2026-11-30）。
- **决定**：非 Windows 上 `internal/store/secret_other.go` 的 `Protect`/`Unprotect` 用 AES-256-GCM，密钥是数据目录里 `secret.key` 的 32 个随机字节（首次封装时 `O_EXCL` 建，0600；两个窗口同时启动只会有一个赢），密文加 `loc1:` 前缀与 `vault1:`、DPAPI blob 区分（base64 字母表里没有 `:`）；`Unprotect` 从不造密钥，密钥文件没了就报错 `%s: gone, so the srh is sealed cannot be read` 这一类，不静默返回空。
- **后果**：威胁模型写明——它挡住的是「`hosts.json` 单独外泄」与「顺手 grep 到明文」，挡不住能读整个数据目录的人，和这份拷贝自己的 ssh 私钥同一档；便携版把 `data/` 一起搬走时密码跟着能读（这正是便携版想要的），把 `secret.key` 与 `hosts.json` 一起发给别人等于把密码也发了；从 Windows 搬来的 DPAPI 密文在 Linux 上读不出、连接改问密码；不接 keyring、不做密钥轮换。
## ADR-66 隧道缺凭据单成一码，按 Start 就地问 password
- **状态**：采纳（2026-11-30）。
- **决定**：`internal/app/link.go` 的 `link` 多记一个 `code`：`linkCode` 把 `wantsPassword(err)` 认成 `codeNoCreds`（`E_NO_CREDS`），其余仍是 `codeLinkFailed`（`E_NO_LINK`），`syncTunnels` 用它；用户自己按的 `Start`（`tunnelAsk{asked: true}`）失败在 `E_NO_CREDS` 时，`askTunnelPassword` 把 `ui.Ask` 立起来（`Ask.TunnelListen` 说明来自哪条隧道，按钮「启动隧道」）；答完走 `ui.Actions.StartTunnelWith(host, listen, srh)` → `startTunnelOn(..., tunnelAsk{asked: true, secret: srh})` → `borrowLinkWith`，`link.secret` 只喂这一次拨号；表单状态行下面再画一行 `Tunnel.Err`（截 72 字，全文在 tooltip）。
- **后果**：隧道与标签页在「没有凭据」这条路上终于一致（问一次、能记住、记住了就不必再问）；一条隧道问出来的密码默认只活这一次，要留住靠卡片上那个「记住密码」勾（写的仍是主机上的 `secret`）；`borrowLinkWith` 只在 UI 线程写入、拨号一开始就清空；清理 `l.why` 必须放在 `syncTunnels` 开头（放末尾没用，列表已经拍好了快照）；`forwards.start` 走不弹卡的路径，失败在 `forwards.list` 里以 `E_NO_CREDS` 显形。
## ADR-67 四处界面各开一扇窗：关于、隧道、设置、新建连接不再共用一张卡
- **状态**：采纳（2026-12-01，分四段落地：关于 → 隧道 → 设置 → 新建连接）。
- **决定**：四处**各开一扇独立系统窗口**：`internal/app/forms.go` 是唯一的开窗处，`form`（`formConnect`/`formSettings`/`formTunnels`/`formAbout`）对应 `ui.Surface` 的同名值，每扇窗的标题、尺寸、最小尺寸、`StateKey`（记住位置）、内容、关闭时该抹掉的 flag 都写在 `formSpec` 一张表里；**都不是模态**（`Parent` 指向主窗口、不设 `Modal`）；每扇窗自己画标题条 `ui.windowBar`（40 高、`DragWindow`、右侧 ✕），✕ 与 Esc 都走 `Actions.CloseSurface(ui.Surface)`；**窗口在 = 开着**（`formSpec.closed` 在窗口关闭时把对应状态还原）；一次问答的临时卡片（密码/主机键 `askDialog`、保管库 `vaultDialog`、重命名、结束进程、命令面板）仍是主窗口上的模态卡。
- **后果**：新窗口必须第一句 `st.paint(c)`（ADR-23 的教训），否则就是一整片没画背景的空白；`a.dialog` 与 `openDialog`/`closeDialog`/`dropDialogs` 随第四段删掉；`ui.state` 多一个 `windows`（开着的窗的名字，固定顺序），`dialog.open`/`dialog.close` 的答复也带上它；设置不再是标签页（`tabs.go` 里 `SettingsOpen` 的伪标签分支要删，`Ctrl+,` 只开窗）；五扇窗后来共用骨架 `internal/ui/dialogs.go` 的 `formWindow(c, title, close, body)`（`paint` + `Column(Fill)` + `windowBar` + `Esc` 同 ✕），`dialogBar` 随之删掉。
## ADR-68 会话设置也独立成窗，窗的大小按内容定
- **状态**：采纳（2026-12-01）。
- **决定**：会话设置是**第五扇窗**：`ui.SurfaceSession`、`app.formSession`（620×440、最小 520×380、`StateKey: "form-session"`、内容 `ui.SessionView`、`closed` 抹 `SessionOpen`），和另外四扇同一套 `formSpec`、同一条 `windowBar` + `CloseSurface` 门；**标签条只说会话**：`sessionTab` 删掉，`tabStrip` 的 `extra ...func()` 参数删掉，`tabs.go` 三处 `!st.SessionOpen` 一起删；窗的默认高度**按内容定**（关于 460×430 最小 420×340，会话设置 620×440），尺寸表写在 `formSpec` 里。
- **后果**：`Cancel`/✕/`Esc`/`session.settings open:false` 都只关窗不写盘（表单仍是副本，ADR-62 的规矩），`OK` 先 `Act.SaveSession(s)` 再关；`OpenSessionSettings` 已开着就不再重置副本（`hasForm(formSession)` 挡住）；`leavePage()` 关这扇窗而不写盘；`session.settings` 的 `open` 改成读 `hasForm(formSession)`；代价是 `SessionOpen` 与窗口两处判断，所以只由 `formSpec.closed` 一处写 false、别处只读。
## ADR-69 广播输入删掉：暂时用不到，relay 只留触发器与历史
- **状态**：采纳并已落地（2026-12-01）。
- **决定**：整条删掉，不留「关着」的开关：`ui.State.Broadcast`、`internal/app/relay.go` 的 `relay`、`App.raw`/`rawMu`、`Act.SetBroadcast`/`Act.ToggleBroadcast`、标签页右键与命令面板的两条、状态栏那一段、两处镜像、`sessions.broadcast` 工具、`snippets.run` 的广播分支、i18n 的「广播输入」；触发器回写的路径因此从 `a.raw[s]` 换成直接写 `s.Conn`（当成 `io.Writer`）。
- **后果**：`relayConn` 只剩两件事（`Read` 先 `feedTriggers` 再返回，`Write` 先写下去再 `recordInput`），`internal/app/relay.go` 77 → 44 行；触发器**行为不变**（仍直接落在服务器上、不进历史、不进日志文件），只是不再借 `App.raw` 表；工具表 69 → 68（`go run ./cmd/toolsmd -write docs/api-tools.md`），`ui.state` 少一个顶层键；要做回来得从头改四个地方。
## ADR-70 会话菜单照着菜单栏补：加速键只显示真绑上的那几个
- **状态**：采纳并已落地第一部分（2026-12-01）；第二部分见 ADR-71。
- **决定**：会话菜单按 WindTerm 的次序补齐**真能跑**的项（新建连接 / 本地终端 / 导入 SSH 配置 → 重新连接 / 关闭标签页 / 关闭所有标签页 → 将选择另存为…（永久灰） → 首选项 → 退出）；右侧的键只在**确实绑了**的时候显示（`menuItem.hint`），现在是 `Ctrl+Shift+W`（`scCloseTab`）与 `Ctrl+Shift+Q`（`scQuit`）；`Alt+字母` 一族**不显示也不绑**（终端里 `Alt+N` 是 `ESC N`，菜单要了它 shell 就收不到）；「关闭窗口」不单独出现（单窗口 + 单实例锁，它和「退出」是同一件事）。
- **后果**：`menuRow`/`besideRow` 的标签 `Grow(1)` 之后画 `menuHint`（11px、`TextMuted`），子菜单的箭头在它右边；两个快捷键在 `view()` 里 `c.OnShortcut` 绑定，都先 `CloseMenu()` 再做；`TestTheSessionMenuShowsTheKeysItBinds` 与 `TestTheKeysTheMenuShowsDoWhatTheRowsDo` 守着；「打开会话…」「最近打开」与顶层 编辑/选择/模式 仍未做（前两条见 ADR-71 为什么不做）。
## ADR-71 会话菜单第二部分：断开会话、保存会话、日志放到会话上
- **状态**：采纳并已落地（2026-12-01），「最近打开」明确不做。
- **决定**：**断开会话**（`internal/app/disconnect.go`）：`App.Disconnect` 先 `s.SetDetached(true)`、`s.EndWith(i18n.T("Disconnected"))`，再 `s.Conn.Close()`，标签、终端与回滚都留着；`Session` 多一个 `detached` 标记，`watchSSH` 的编译结束分支先看它（**人关的线不是要重拨的断线**）。**日志**：照 WindTerm 放一层子菜单（`开始记录`/`停止记录`/`打开日志文件夹`），`internal/session/log.go` 的 `Log{Keep(f, path), Stop(), Writing(), Path(), Write(p)}` 挂在 `Session.Log` 上，`logConn` 从「自己握着文件」改成「往 `*session.Log` 写」，所以运行中的会话能开关日志。**保存会话：做**（`App.SaveSessionAs` 拿当前会话预填新建连接窗，名字加「 - 副本」，凭据不拷）；**打开会话…：不做**（连接本来就在左面板随时点）；**最近打开：不做**（要新文件 `recent.json`，收益只是「刚才连过谁」的清单）。
- **后果**：测试 370 条、69 个文件；`SetDetached` 让手动断开不写第二条 ending、不自动重拨，`Revive` 清掉标记；`s.Close()` 与 `logConn.Close()` 都 `Log.Stop()`；工具表不变（68，三条新动作直接落在 `Actions` 上）；会话菜单里那条「导入 SSH 配置」随后删掉，**功能还在**（面板空白处右键与工具 `hosts.import` 是它本来的位置）。
## ADR-72 窄窗口给工作区保留宽度
- **状态**：采纳。
- **决定**：侧坞实际宽度为工作区留出 240 DIP；空间不足时先按比例缩减超过各自拖动下限的部分，再按比例缩减下限，底坞与工作区使用同一套宽度计算；首页卡片根据实际可用宽度换行，超出高度时可以滚动。
- **后果**：缩放窗口只改变绘制尺寸，窗口放宽后恢复已保存的宽度；极窄时两侧的面板标题与内容会被截断，仍可通过「窗格」收起停靠区。
## ADR-73 程序自己的五扇窗也交回系统标题条：✕ 是系统的，Escape 留给自己
- **状态**：采纳。
- **决定**：新建连接、设置、隧道、关于、会话设置五扇窗不再自绘标题条：`ui.windowBar` 与 40 高的拖动条一起删掉，`internal/ui/formwindow_test.go` 只留「窗里既没有标题字也没有 `Close`」这一条断言。✕ 归桌面：设置窗的 ✕ 走 `State.RestoreSettings()`（= `settleSettings(false)`，等价 Cancel），隧道窗走 `Act.CancelTunnel`，一律不写盘。`Esc` 仍由 `formWindow` 自己接（`OnShortcut(KeyEscape, close)`），因为那是键盘不是标题条。窗口标题改由 `formSpec.title`（`func(a *App) string`）交给系统，`openForm` 里已开就 `SetTitle` 后 `Focus`。
- **后果**：五扇窗都得到贴靠、双击最大化与系统窗口菜单，`formWindow` 少一处自绘；代价是标题的字只能从 `specOf(f).title(a)` 出，新建连接窗在 `Edit >= 0` 时那一句要写 `T("Edit connection")` 而不是新建（`TestEveryWindowHasATitleOfItsOwn` 守着）；标题栏颜色得靠 `internal/app/caption.go` 每帧 `tintCaption`，不比自绘可控。
## ADR-74 导入 `~/.ssh/config` 只剩工具菜单，导入了什么都进一扇自己的窗说
- **状态**：采纳（2026-11-24）。
- **决定**：入口只留**工具菜单**一条（「导入 SSH 配置…」，顺序在「重新探测本机终端」之后、分隔线之前），首页空窗格的按钮与面板空白的右键菜单里那条**删掉**；导入不再原地静默完成：`App.ImportSSH` 改成开一扇自己的窗（`internal/ui/importwindow.go` 的 `ImportView`，`ui.State.Import` 是 `*ImportReport`，`SurfaceImport` 走 ADR-67 那套开窗与关窗），窗里写三样——读的是哪个文件（`File`）、补进来几台与每台的**名字和地址**、以及没有新的/读不到时的原因（`Note`，读不到时红字）；`sshAliases` 把「没有家目录」「打不开」「解析失败」三种情形当 `error` 返回。
- **后果**：导入只有一个入口且在任何视图都找得到，按下之后用户第一次看见「导入了什么」——以前只有 `hosts.import` 的调用者看得见；代价是导入多开一扇窗（`ui.state` 的 `windows` 多报一个 `import`），新用户要靠菜单条（`docs/usage.md` 的首次连接一节写明这条路）；控制工具 `hosts.import` **不开窗**（它把结果当返回值给脚本），共用同一份 `sshImport`。
## ADR-75 默认主题跟随系统：WindTerm 那套补上浅色半边
- **状态**：采纳（2026-12-05）。
- **决定**：`internal/ui/themes.go` 在 `defaultInk` 之外加 `defaultLightInk`（背景与表面同为 `#ffffff`、线 `#d9d9d9`、正文 `#1f1f1f`、次文 `#6f6f6f`、强调仍是 `#0078d4`），`defaultLook(dark bool)` 一次 `sync.Once` 建好两半（`recolor(myui.DarkTheme(), defaultInk)` / `recolor(myui.LightTheme(), defaultLightInk)`），`windowTheme(dark)` 的空名与未知名都返回 `defaultLook(dark)`；`WindowTheme()` 仍是 `windowTheme(SystemDark())`，调用点一处不用改；终端同源：`DefaultTerminalTheme(dark bool)` 亮色那半用 VS Code 浅色终端的 16 色（`defaultLightANSI`），`internal/app/term.go` 的 `termLook()` 传 `ui.SystemDark()`。
- **后果**：新装与 `palette: ""` 的旧配置跟着系统明暗走（系统深色是原来那套 WindTerm 深色，系统浅色是它的白底双胞胎）；代价是「默认」这一行**不再是固定的深色**，要钉死一种就得挑某个家族的 `-dark`/`-light`；`ui.state` 的 `dark` 不再恒为真，`a.Dark` 与 `syncMenus` 因此会在浅色系统下发 `mygo.ThemeLight`；`surface` 与 `background` 同色这个 WindTerm 特征在浅色半边照抄，白卡片仍靠 1px 线分开；测试 `themes_test.go` 的空名两处改 `defaultLook(true)`，新增 `TestTheDefaultLookFollowsTheSystem`。
## ADR-76 主题菜单加一组 Fluent 2 配色，只换颜色
- **状态**：采纳（2026-12-09）。
- **决定**：`internal/ui/themes.go` 的 `families()` 末尾加一组 `fluent`，用 Fluent 2 的设计令牌：亮色 `#f3f3f3`（canvas）/`#ffffff`（card）/`#d1d1d1`（stroke1）/`#242424`（foreground1）/`#616161`（foreground2）/`#0f6cbd`（brand）；暗色 `#1f1f1f`/`#292929`/`#404040`/`#ffffff`/`#adadad`/`#115ea3`，`onAccent` 两半都是 `#ffffff`。仍走既有的 `recolor`：`SurfaceHover`/`SurfacePressed`/`Selection`/`Scrollbar` 等由 `Mix`/`Alpha` 推出来，不另写一份。终端那半：`internal/ui/terminaltheme.go` 的 `ansi` 表加 `"fluent": {defaultANSI, defaultLightANSI}`——Fluent 2 没有自己的终端配色，用窗口默认 look 穿的那两套 VS Code 16 色，坐在它的 canvas 与 card 上不打架。
- **后果**：主题菜单多三行（`Fluent 2 Dark` / `Fluent 2 Light` / `Fluent 2 Follow system`），`themes_test.go` 按 `3*len(families())` 与 `1+len(palettes())` 动态算，不加断言也绿；家族名不翻译（与 `Nord`、`GitHub` 同类，品牌名）；**只有颜色是 Fluent 的**——半径（`Radius(4)`×8、`Radius(6)`×13、`Radius(5)`×6、`Radius(8)`×4、`Radius(10)`×4 等 40 处硬编码在调用点）与控件高（`.Height(30)`×5、`.Height(26)`×5 等）仍是窗口自己的一套，选它看到的是 Windows 11 的配色，不是 Fluent 2 的几何。**加家族必须同时动两处**：`families()` 给 7 个颜色，`ansi` 给一对 16 色；只改前者时 `TerminalThemeFor` 从 map 里拿到零值 `[16]string`，`myui.Hex("")` 直接 panic（`themes_test.go` 的 `TestTheTerminalWearsTheWindowPalette` 遍历 `PaletteNames()` 时必红），加家族的成本因此是一对文件不是一行。
## ADR-77 圆角收成三档、行高收成两档，控件高不跟 Fluent 的 32
- **状态**：采纳（2026-12-09）。
- **决定**：新建 `internal/ui/metrics.go`，把散在各文件调用点上的半径与行高收成常量：`RadiusControl = 4`（行、按钮、输入、菜单项）、`RadiusCard = 8`（卡片、浮层、下拉、设置分组）、`RadiusDialog = 12`（对话框本体）、`RowItem = 26`（菜单项、面板页签、面板尾行）、`RowList = 30`（列表行、标签条、标签页）。替换 33 处 `Radius(...)`（25 处 `RadiusControl`、8 处 `RadiusCard`）与 11 处 `Height(...)`；原来 22/24/26/28/30 六种行高只在同语义间对齐（顶层菜单项 22 → 26 与子菜单项一致，面板页签 24 → 26，hosts 分组行 28 → 30 与 host 行一致）。**不跟 Fluent 2 的 32 控件高**：`MenuRowHeight` 是 30（Windows Terminal 的 DIP，ADR-17），32 的触摸尺度会让这个紧凑布局一屏少两行。
- **后果**：同语义的圆角与行高不再一文件一个值，改一处尺度只改 `metrics.go`；胶囊（chip 的 10 = 20 高的一半）、6×6 圆点（3）、3 高进度条（2）、钉住标记（1）仍是字面量，因为它们是形状不是尺寸，`metrics.go` 的注释写明。代价：`internal/ui` 里 33 处调用点的 diff 是机械的，`docs/ui-shell.md` 的尺寸表与 `docs/code-map.md` 得跟着改；菜单项 26 让 `MenuRowHeight = 30` 内只剩 2 上下留白，比原来的 4 紧，这是刻意的（与子菜单项同高）。
## ADR-78 存盘原子化并留一份旧文件，读不懂的文件不再被覆盖
- **状态**：采纳（2026-12-09）。
- **决定**：`internal/store/file.go` 的 `writeJSON` 改为先写 `X.tmp`（新增 `writeSynced`：`OpenFile` → `Write` → `Sync` → `Close`），把旧文件 `os.Rename` 成 `X.bak`，再把 `X.tmp` `os.Rename` 成 `X`；`readJSON` 遇到 `json.Unmarshal` 失败**原样保留文件**并返回错误，不改名、不删除。`internal/app/startup.go` 抽出 `loadHosts()`：`store.LoadHosts()` 出错时返回 `nil, err`，**不**补种 shell 行也**不**写回；`internal/app/run.go` 的 `newApp` 只 `log.Printf("hosts: %v", err)`，面板按读到的空列表起步。
- **后果**：进程在保存中途被杀（关窗口、注销、断电、`kill`）只会留下旧的 `X` 或新的 `X`，不会有半截 JSON——这正是"主机配置老是丢"的入口：`writeJSON` 原先用 `os.WriteFile` 原地截断写，半截文件读出来是 `json.Unmarshal` 错误，而 `newApp` 把它当成首次运行、`seedShellHosts` 补三行 shell、`saveHosts` 立刻写回，用户的主机就只剩那三行；现在这条路被 `loadHosts` 的提前返回切断。每次保存多留一份 `X.bak`（`hosts.json`/`settings.json`/`workspace.json`/`window-state.json`/`history.json` 都有，各几 KB），坏文件时面板显示空列表、恢复靠手工改名或修 `.bak`，`.bak` 只有一步历史。ADR-13 的单实例锁仍是"多进程同写一份文件"的唯一防线，本决定不替代它。
## ADR-79 连接窗的保存整条替换主机：表单没有的字段从旧行继承，隧道原样留着
- **状态**：采纳（2026-12-10）。
- **决定**：编辑一条主机是「`formOfHost` 填表单 → 用户改 → `hostFromForm` 拼一条新的 → `saveHost` 整条替换」，所以**表单没有的字段必须从旧行拿回来**：`internal/app/actions_form.go` 新增 `keepRow(h, old)`，`saveHost` 在 `a.Edit` 指向旧行时先过一遍它，继承 `Admin`/`Discovered`/`Hidden`/`Shell`（前三个是窗口自己的记录，最后一个供 ADR-42 之前那种只写 shell 名的行用）；`internal/app/snippets.go` 的 `hostForwards()` 不再重建 `store.Forward{Listen, To}`，改成 trim 两个地址后原样保留整条（`Name`/`SOCKS`/`Remote`/`Auto` 都留下），判空按 `!SOCKS` 分开——代理本来就没有目标地址。`ui.Form` 不因此加字段：它表达的是「用户能改的那些」，不是主机的一份拷贝。控制接口同一个口子：`form.fill` 的 `forwards` 数组也接受 `name` 与 `auto`，所以脚本填的表单与手填的存出同一条。
- **后果**：此前编辑任何一条主机都会重写它的隧道：SOCKS 那条因为 `To` 为空被整条丢掉，`Remote: true` 变回本地（监听与去处两头的语义反了），`Auto: false` 变回 `nil`（`Opens()` 读成开，与 ADR-18 相反），隧道名变空；探测来的 shell 行一编辑就丢 `Discovered`，「重新探测」从此不管它，丢 `Hidden` 则让已隐藏的行重新列出来。现在这些由 `keepRow` 与 `hostForwards` 保住，回归测试是 `internal/app/form_test.go` 的三条（三条隧道往返、空行丢掉、`Discovered`/`Hidden`/`Admin`/`Shell` 往返）。仍然会变的是这条边界的另一侧：端口空着的行编辑后显式写 `22`、`Protocol: "ssh"` 写成空串（同义），以及在错的协议页按 OK 仍按 `formKind` 清空不属于该协议的字段（有意的，没有二次确认）。代价：这四个字段是「保存时继承」而不是「表单可见」，将来要让用户改它们得走 `ui.Form`，不能往 `keepRow` 里继续加名单。
## ADR-80 启动台不再列已保存的主机
- **状态**：采纳（2026-12-12）。
- **决定**：`internal/ui/launchpad.go` 的 `emptyPane` 删掉「已保存的主机」那一组 chip 与 `hostChip`（113 → 70 行），启动台只剩「快速开始」两张卡与命令面板的键；i18n 的 `Saved hosts` 键一起删掉，`panel_test.go` 里点 chip 的那条测试换成断言启动台不再列主机。
- **后果**：主机只剩面板一个入口——那里面是全部主机、带分组与筛选，而启动台原来只放前六条（`len(hosts) == 6` 截断）、按 `hosts.json` 的顺序、与面板的排序无关，同一台机器在两处的位置还不一样；启动台也没有了第二条打开连接的路（`ConnectNew`），要连一台主机就在面板里点它。代价是空窗口时少了「一眼看见常用主机」的那块，习惯了点 chip 的人要多一步去左边面板；主机少于四台时启动台现在比原来空。

## ADR-81 窗口状态栏汇总传输，传输面板提供操作

- **状态** 采纳（2026-12-12）。
- **决定** 传输队列有记录后，状态栏和专注模式顶栏显示可点击的摘要。摘要对未结束的传输按字节汇总，任何一项大小未知时显示已复制的字节数。完整队列和暂停、恢复、取消操作放在现有的传输面板。
- **后果** 开始复制时当前面板保持原位。收起传输面板后仍可用摘要打开，点击时会激活传输面板所在的格子。专注模式中的摘要会返回普通工作区，以便显示该面板。

## ADR-82 保存隧道只写配置，不启动它

- **状态**：采纳（2026-12-13），恢复 ADR-54 的后果。
- **决定**：`internal/app/tunnelform.go` 的 `saveTunnel` 不再调 `a.startIfAsked(host, spec)`，`internal/app/tunnelstart.go` 的 `startIfAsked` 整个删掉；`forwards.add`（`internal/app/api_tunnel.go`）同样只往 `hosts.json` 里写一条，`forwards.auto` 只写 `auto` 字段、不再顺手 `StartTunnel`/`StopTunnel`，启停各自的工具是 `forwards.start`/`forwards.stop`；表单里那颗勾选框改名为 `Open it when sshterm starts`（中文「随 sshterm 启动时打开」），下面一行写「保存只记下这个选择，现在要开请按 Start」。`Auto` 的含义固定为 `openAutoTunnels()` 在 `up()` 里读的那一次。
- **后果**：勾着 chip 按 `OK` 不再拨号、不再借链接，也不会在保存动作里弹出密码卡（ADR-66 的 `ui.Ask` 只由显式 `Start` 触发）；按 OK 之后隧道仍显示 `Stopped`，要它现在听就按行上的 `▶` 或状态行的 `Start`。`SetTunnelAuto(host, listen, true)` 不再立即启动，脚本要显式再调 `forwards.start`；`forwards.add` 带 `auto: true` 只影响下一次程序启动。ADR-54 的「起停只剩两个入口」因此才真正成立：`▶`/`■` 与状态行按钮管这一次，`Auto` 管下一次启动。

## ADR-83 隧道窗口底部一颗「全部启动/全部停止」，不做标题栏总开关

- **状态**：采纳（2026-12-13）。
- **决定**：`internal/ui/tunnelsdialog.go` 的 `TunnelsView` 在底部 `Apply`/`Cancel`/`OK` 这一行的最左加一颗切换按钮：有隧道在听时写 `Stop all`，否则写 `Start all`（没有 `Ready` 的隧道时灰着并说「还没有可以启动的隧道」）；`tunnelsAll()` 算这两个状态，`internal/ui/actions.go` 新增 `StartAllTunnels`/`StopAllTunnels`，实现在 `internal/app/tunnelstart.go`：前者遍历每台主机的隧道、跳过 `!readyForward` 的，用 `tunnelAsk{}`（不弹密码卡）借链接；后者把每台 `a.runs` 里 `forwards` 与 `wanted` 的地址逐个 `stopTunnelOn`，最后一条停掉即 `closeLink`。标题栏那颗「隧道」按钮仍是直接开这扇窗，不改成带开关的菜单：mygo 的菜单项只有 `Checked`/`Radio`，做不出截图里「行内右侧 switch」的样子，自绘弹层不值得。
- **后果**：全开只按配置启动，缺凭据的主机在行上显示 `E_NO_CREDS`，要输密码得按那一行的 `▶`（一次一条，`ui.Ask` 只有一张卡）；全关会连 `wanted` 一起清掉，所以拨号中按「全部停止」不会留下一条偷偷开起来的隧道。为了让「全部启动」真的能重来，`internal/app/tunnelrun.go` 的 `startTunnelOn`/`openOn` 不再把「有 forwarder」当成「在跑」：`f.ln == nil` 的失败态先被 `dropForwarder` 摘掉再试，这也修掉了「端口被占之后按多少次 Start 都没反应」的老毛病。`Stop all` 优先于 `Start all`：两者同时成立时按钮只说停。

## ADR-84 隧道窗口只剩一颗「关闭」，关闭即保存，换行先保存

- **状态**：采纳（2026-12-13），取代 ADR-62。
- **决定**：隧道窗口底部只留一颗主按钮 `Close`（`CloseTunnelForm`），`Apply`/`Cancel`/`OK` 与那行「已改动 / 还没有改动」的提示一起删掉（`tunnelFooterHint`、`tunnelHintH` 没了，`tunnelFieldsRoom` 的 chrome 从「2×padding + 3×gap + 提示 + 按钮行」改成「2×padding + 1×gap + 按钮行」）；`Close`、`Esc`（`formWindow` 的 close）与桌面标题条的 ✕（`formSpec.closed`）走同一条门：先 `saveTunnelIfChanged()` 再关，按钮这一步写不进去就把窗口留着说原因，✕ 那一步窗已经没了，只能 `log.Printf`。`ApplyTunnel`/`CancelTunnel`/`tunnelBusy` 删除；`EditTunnel`/`NewTunnel`/`DuplicateTunnel`/`DeleteTunnel` 先 `saveTunnelIfChanged()`，失败就把原因写进 `TunnelErr` 并留下窗，不再有「先应用或取消」那句拦人的话。
- **后果**：没有「放弃改动」的出口——改错了只能改回去再关窗，这是删掉 `Cancel` 换来的；点另一行、`+`、复制、删别的行都会先把当前表单写下去，所以「看一眼别的隧道」不再是一次可能丢字的动作。正在听的隧道仍只读，状态行下面那行「先停止，再改」还在（原来由底部提示说，现在挪到状态行下面）。ADR-62 的「表单是缓冲区、按钮才写」只剩「关窗才写」这一半。

## ADR-85 连接窗的保存与连接拆成两颗按钮

- **状态**：采纳（2026-12-13）。
- **决定**：连接窗底部从 `[取消] [保存]` 改成 `[取消] [仅保存] [保存并连接]`（`internal/ui/dialogs.go` 的 `dialogFooter`）；`internal/app/actions_form.go` 的 `Submit` 拆成 `SaveForm`（只 `saveFormHost`：写 `hosts.json`、清错误、关窗）与 `Submit`（`saveFormHost` 之后 `Connect`），两者共用 `saveFormHost`，`Connect` 用的 password 在关窗前取出；主按钮跟着表单是什么走——`st.Edit >= 0` 时「仅保存」是 `PrimaryButton`，新建时「保存并连接」是；协议不支持提交时两颗一起灰着。控制接口新增 `form.save`，`form.submit` 的描述改成「保存并连接」，两者都保留。
- **后果**：编辑一台已保存的主机按「仅保存」不再顺手重连（原来 `saveHost` 还会先 `CloseID` 关掉它原来的标签），新建时想先存下来稍后再连也有了按钮；「保存」这个名字不再意味着「保存并连接」，`form.submit` 的脚本行为不变。代价是多一颗按钮，和 WindTerm 的单按钮不同。 同一提交里修掉了 `keepSecret` 的老毛病：`sealSecret` 失败（保管库锁着）不再把 `h.Secret` 写成空串，主机保留原来的密码，`saveFormHost` 把原因写进 `FormErr`（`failForm("password", …)`，落在 SSH 页）并**不保存、不关窗**；未勾「记住密码」时输入的新密码同样不写，行里原来的密码留着（原来编辑一次就会把它清掉）。
