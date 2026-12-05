# 决策记录

一条决定一段。编号一旦发出去就不再变；作废的留着，状态改「已废弃」并写为什么。每段四行：状态、背景、决定、后果。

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

## ADR-1 窗口用 mygo 的原生窗口，不用 webview

- **状态**：采纳（2026-11）。
- **背景**：终端要处理每一帧的键盘、鼠标、拖拽与焦点，webview 方案要在 Go 与 JS 之间来回搬状态，掉一个事件就是一次错位；而原生窗口能把界面直接画在 Go 里，一个进程、一个调试器。
- **决定**：用 [mygo](https://github.com/egoist/mygo) 的窗口与 canvas 画一切，界面代码是 `internal/ui`。不引 webview，不用 cgo。
- **后果**：没有 HTML/CSS 可用，布局、字体、图标都得自己画（图标见 `internal/ui/icons.go`）；菜单的子菜单是主面板的兄弟而不是 Children（`internal/ui/menu_draw.go` 里的 `menuBeside` 解释了为什么）；键盘归属要在 `takeKeys` 里逐帧算清。

## ADR-2 终端是 libghostty-vt（mygo 的 terminal 插件）

- **状态**：采纳（2026-11）。
- **背景**：自己写 VT 解析器等于重写终端仿真：转义序列、宽字符、滚动区、备用屏幕，每一项都是几十年的兼容性债。
- **决定**：终端仿真是 mygo 的 terminal 插件（Ghostty 的 libghostty-vt，原生库首次运行时下到用户缓存）；本项目只提供连接与界面。
- **后果**：`*terminal.Terminal` 只能挂到**一个** `terminal.View` 上，所以切 pane/tab 不能复用实例；终端配色另存 `settings.json` 的 `termTheme`，与窗口主题分开；`go run` 下原生库要现下，所以开发时必然带 console。

## ADR-3 包之间的依赖方向由测试强制

- **状态**：采纳（2026-11）。
- **背景**：依赖方向靠人记，两三次「顺手 import 一下」就成环，而 Go 的循环导入报错发生在你最不想改结构的时候。
- **决定**：`internal/app/deps_test.go` 用 `go list` 读真实 import 图，`TestDeps` 按 `rules` 表比对允许的边；`TestPure` 另外规定纯包（`layout`/`session`/`ui`）不得 import `os`/`os/exec`/`path/filepath`/注册表。
- **后果**：新增包或新增一条边，必须同时改 `deps_test.go` 的表，否则测试红——这是有意的摩擦；纯包要读文件时，得把读文件的那半挪到调用方。`i18n` 不在纯包名单里：非 Windows 上 `lang_other.go` 要从环境变量读语言，那就是碰了机器；它的测试还要扫全仓的 `T("…")`，两边都是有意的例外。

## ADR-4 折分树是纯数据，它的 JSON 就是存盘格式

- **状态**：采纳（2026-11）。
- **背景**：窗格的排布既要在界面上递归画出来，又要原样存进 `workspace.json`、原样交给 `internal/session` 排 tab；如果各自一套结构，就得写两个转换器并保证它们永远同步。
- **决定**：`internal/layout` 只放 `Node`（叶子/分割/比率），不 import 任何内部包；`Node` 的 JSON 就是存盘格式。
- **后果**：`internal/store` 可以直接存工作区形状，`internal/session` 可以把它当成窗格排布，界面递归画它；改 `Node` 的字段等于改存盘格式，要兼容旧文件。

## ADR-5 `internal/session` 只认 `Terminal` 接口

- **状态**：采纳（2026-11）。
- **背景**：会话模型（tab、窗格、重连、尺寸）如果直接抓 `*terminal.Terminal`，测试就得起真的终端与真的连接，一个模型测试变成集成测试。
- **决定**：`internal/session` 只依赖 `internal/session/session.go` 里的 `Terminal` 接口；测试用假 Terminal。
- **后果**：模型测试是纯 Go、毫秒级、能造出任何连接状态；代价是往接口上加方法要想清楚，它会被所有假实现继承。

## ADR-6 版本号只有一个来源

- **状态**：采纳（2026-11）。
- **背景**：版本号在三个地方被读：About 卡、MCP 的 `serverInfo`、exe 的文件属性。前者在程序里，后者由打包器写进资源；两份各自维护必然对不上，而「产物自称 0.1.0、属性写 0.2.0」这种错只有用户装完才发现。
- **决定**：唯一来源是 `internal/app/version.go` 的 `Version`；`mygo.json` 的 `version` 是给打包器的副本；`internal/app/version_test.go` 盯着两者一致；`scripts/build.ps1` 打包后再读回 exe 的 `VersionInfo.FileVersion` 对账。
- **后果**：升版本要改两个文件（测试会提醒）；打包必须走 `scripts/build.ps1`，直接 `go build` 出来的 exe 没有版本资源；语义化版本规则见 `AGENTS.md` 约定 8。

## ADR-7 文案英文写在代码里，中文进 `i18n` 的 map

- **状态**：采纳（2026-11）。
- **背景**：模板化的文案系统（key + 两个资源文件 + 代码生成）在只有两种语言时是纯开销，而它最大的风险是「key 打错」——那时界面上什么都没有。
- **决定**：英文原文就是代码里的字面量，`internal/i18n/i18n.go` 的 `zh` map 做查表翻译；查不到就显示英文。
- **后果**：漏翻在中文界面里一眼能看见，不会变成空白；`internal/i18n/i18n_test.go` 扫全仓的 `T("…")` 确认每条都在 map 里；代价是文案改动会动代码（diff 里混着文案与逻辑）。

## ADR-8 保管库用 scrypt + AES-GCM，Windows 的密码交给 DPAPI

- **状态**：采纳（2026-11）。
- **背景**：密码要落盘，落盘就得出事：明文不行，自己发明的加密等于没有。
- **决定**：保管库（`internal/store/vault.go`）用 scrypt 派生密钥、AES-GCM 加密，密文自带版本前缀以便换参数；Windows 上的机器级密码用 DPAPI（`internal/store/secret_windows.go`），不碰 cgo。
- **后果**：换主密码必须先用旧密码把密码全读进内存，再整体重写（见 `docs/architecture.md` 的「落盘与保管库」）；保管库文件丢了或主密码忘了，密码就没了，没有后门。2026-11-30 起非 Windows 上不开保管库时密码也有落脚处（`internal/store/secret_other.go`，ADR-65），原来那句「自己发明的加密等于没有」仍然成立：那边只用标准 AES-GCM，密钥是随机字节，不派生、不发明。

## ADR-9 发行产物只经 `mygo build` 出，许可证是 MIT

- **状态**：采纳（2026-11）。
- **背景**：图标、manifest、版本资源、`-H windowsgui` 与 native 库，`go build` 一样都不带；自己拼这些等于重写打包器。而在此之前仓库根没有许可证，按法律等于「保留所有权利」，别人连用都不许。
- **决定**：发行产物一律 `go tool mygo build`（入口是 `scripts/build.ps1` 与 `scripts/build.sh`，CI 用同一套参数，见 ADR-11），图标由 `tools/genicon` 画进 `resources/icon.png`；项目本身 MIT（`LICENSE`），第三方许可见 `README.md` 的 License 节。
- **后果**：`go build` 只用来快速验证编译；改图标要改 `tools/genicon/main.go` 再重跑（图标是代码画的，不是二进制）；`mygo.json` 的 `resources` 决定哪些文件被拷到 exe 旁边（`LICENSE` 与 `icon.png` 都在里面）。

## ADR-10 窗口壳重做成「活动栏 + 两侧坞」，参照 NyaTerm

- **状态**：采纳（2026-11）；活动栏部分已被 ADR-20 删掉。
- **背景**：原来的壳把面板摊在四个角（`left-top`/`left-bottom`/`right-top`/`right-bottom`），每个角一个视图：设置按角存、右键菜单要在四个方向里选、控制工具要传角名；可真实用起来左右各一条就够，而「同一侧同时看两个视图」反而得占掉两个角、每个角只剩半屏。`refs/nyaterm`（Rust + GPUI，只读参考）的壳是一条 48px 活动栏 + 一个能竖向堆叠多个面板的侧坞，坞宽可拖、点图标收展。
- **决定**：面板模型从「四角各一个视图」改成「左右各一条坞，坞里是按顺序堆叠的视图列表」：`ui.State.DockLeft`/`DockRight` 是 `[]int`（视图，自上而下）；`RailSide` 只剩 `left`/`right`；坞宽左右各记一份（默认 240/320，夹 160–720、200–720，照 NyaTerm）。rail 保留「写不写图标名」两种宽度（NyaTerm 也有），面板统一「标题行 + 内容 + 统计尾行」。
- **后果**：`settings.json` 里 `ui.panels`（按角）读进来时只保留视图在哪一侧，角信息丢弃；`panel.dock` 工具的参数从角名改成 `left`/`right`；工具名称显隐和按钮所在侧各自触发落盘。同一坞内多个视图可拖动比例，比例只在本次运行保留（见 `docs/ui-shell.md`）。2026-11-22 起这条里与 rail 有关的部分作废：活动栏、`RailSide`、名称显隐与 `panel.dock` 都已删（ADR-20），比例也改成落盘（ADR-19）。

## ADR-11 CI 出便携 zip 并在 tag 上发布，Linux 也发

- **状态**：采纳（2026-11）。
- **背景**：ADR-9 只定了产物怎么造，没定谁造。此前 CI 只有 `gofmt`/`vet`/`test` 三个检查，`go tool mygo build` 这条路只有人手动跑 `scripts/build.ps1` 时才被走到——打包器升级、`mygo.json` 写错、`icon.png` 没拿到，都要发版的人自己撞上；发出去的包也没有校验和，下载到的东西无法自证完整。
- **决定**：`.github/workflows/ci.yml` 增加 `build` 与 `release` 两个 job：`build` 在 linux/amd64 与 windows/amd64 各打一次包、出 `sshterm_<版本>_<平台>_portable.zip` 并断言 zip 里有可执行文件、`ghostty-vt.dll`／`libghostty-vt.so`、`LICENSE`、`.mygo-files`；tag 必须是 `vX.Y.Z` 且去掉 `v` 后与 `internal/app/version.go`、`mygo.json` 同时相等。`release` 只在 tag 上跑，生成 `SHA256SUMS` 后 `gh release create`。`scripts/build.sh` 与 `scripts/build.ps1` 用同一套 mygo 参数，本地产物与线上发的是同一种东西。
- **后果**：Windows 包功能完整；Linux 的暗色仍是 `internal/store/dark_other.go` 的 `SystemDarkMode` 恒 `false`（要手动选主题）；**2026-11-30 起 Linux 包也有密码落脚处**——`internal/store/secret_other.go` 原来直接返回 `saving passwords needs Windows`，现在用这份拷贝自己的密钥文件 + AES-GCM（ADR-65）。mygo 在 Linux 上顺带写的 `.deb`、`PKGBUILD`、`install.sh`、`tar.gz` 仍然生成，但**不随发行**；安装器与 macOS 磁盘镜像在 CI 里一律 `-skip-installer -skip-dmg`。本地构建不需要它们，所以 `scripts/build.sh` 编完会删掉：包与安装脚本、`*-<宽>x<高>.png`；留着可执行文件、原生库、`LICENSE`、`icon.png`、`<name>.png` 与 `<name>.desktop`（与 wt-go 的 `build/<os>-<arch>/` 同形；2026-11-23 起，`--full` 可保留全部）；CI 的 `build` job 直接调 `go tool mygo build -o dist`，不受影响。
## ADR-12 重复照「逐字相同才合并」处理，语义不同的双胞胎写清为什么留两份

- **状态**：采纳（2026-11）。
- **背景**：功能是一块块加进来的，同一件事因此有了两三份实现：`locate`/`locateKey`、`Load*/Save*` 的六段样板、三个协议的拨号模板、两套调色板菜单、五处 ✕ 按钮、四个模态对话框的影子拷贝、`Find`/`Show`/`FindProfile` 三个同形循环。全仓 `grep` 看不出哪些是复制、哪些是巧合，改动时容易只改一份。反过来，长得像而语义不同的（`PrunePanes` 落 `len-1` 与 `ClosePane` 落 `0`；`ui.HostsIn` 筛 tags 与 `app.HostsIn` 不筛）一旦合并就是把 bug 焊进代码。
- **决定**：只合并**逐字相同**的实现，并把共用部分抽成同包内的一个具名函数（`store` 的 `loadFile`/`saveFile`、`session.Set.locate`、`app.connectAsync`/`targetOf`/`byNameOrIndex`）；语义不同的双胞胎**保留两份**，在同一处注释里写清差异。死代码用 `go run golang.org/x/tools/cmd/deadcode@latest ./...` 找，报出来的就删（导出签名能不动就不动）。界面那一侧（面板标题表、对话框卡、列表脚手架、菜单绘制、关闭按钮）的合并是按四象限坞与 wt-go 标签之前的代码写的，与那轮重写冲突，因此没进这一版：等新结构稳定下来再照着重做一遍。看着多余但改不动的一律留原样并在注释里说明：`ui.ClampDockWidth` 套两次（`w <= 0` 时它答默认宽度，单次夹取会得到不同结果）、`app.dial` 里第二遍 `sshConfig`（按 `Host` 当别名再查一次，`Host 1.2.3.4` 这类配置会再改名）。
- **后果**：新增同类功能应当先找这些具名函数，而不是再抄一份；`docs/code-map.md` 的行数与符号名随重构更新，`docs/handover.md` 是 2026-11-08 的历史快照，里面旧的符号名不再维护。合并默认按「行为不变」执行，**看上去像 bug 的地方只记进报告**（`sameChrome` 漏 `Labels`/`RailSides`、`files.open` 在非 SSH 会话白等十秒、`files.download`/`upload` 读未声明的 `id` 等），等确认后各自单独改。2026-11 把「对话框卡」那一半补上了：`internal/ui/modal.go` 的 `modalCard`/`cardFooter` 收掉了 6 处模态影子拷贝与 8 处按钮行（逐像素对比确认无视觉变化），面板标题表、列表脚手架、菜单绘制、关闭按钮仍未合并。
## ADR-13 一个窗口：第二次启动把已有的窗口叫到前面

- **状态**：采纳（2026-11）。
- **背景**：`hosts.json`、`settings.json`、`known_hosts`、保管库都只有一个文件，读写没有跨进程的锁：两个窗口同时开着改主机、存密码时互相覆盖，`known_hosts` 还可能被两个进程各写半行，从此每次连都问「主机密钥变了」。参考的 `webssh-demo` 在 `main.go` 里第一件事就是 `RequestSingleInstanceLock`，代价只有一次 socket 连接。
- **决定**：`internal/app/run.go` 的 `Run` 先取 `mygo.App.RequestSingleInstanceLock()`，拿不到就直接返回（新进程退出，配置还在老进程手里）；拿到之后注册 `OnSecondInstance`，回调在 UI 线程上跑，`App.raise` 做 `Win.Restore()` + `Win.Focus()`，`Win` 还是 nil 时什么也不做（第二次启动可能早于窗口建好）。
- **后果**：想让两个窗口连不同主机（比如并排比对）就不再可能，要另想「一个窗口多标签」；`-capture`、`-mcp` 这类脚本用法要求先关掉已经开着的窗口，否则新进程静默退出——脚本里跑之前要么杀干净，要么接受它什么也没做（`scripts/verify.ps1` 靠 `Start-Process -Wait` 判退出码，撞上这条会立刻返回 0，所以这条限制写在这里）。

## ADR-14 文件视图自己拨一条连接，`files.open` 不再有十秒超时

- **状态**：采纳（2026-11）。
- **背景**：原先是「一个 ssh client 只有一条 SFTP 客户端」，注释的理由是一条会话占一个 channel、能省则省；但 SFTP 与 shell 共用一条 client 之后，列一个卡住的远端目录会把终端一起拖住，而且 `files.open` 用「同一个值走两条路」的实现（`filesChan` 通道）在两条早退路径上不送值，telnet/串口会话里点文件面板要白等十秒才报一句误导性的超时。参考的 `webssh-demo` 走的是另一头：文件面板自己 `ssh.Dial` 一条连接，注释写明「避免和终端会话的生命周期互相牵连」。
- **决定**：`internal/app/ssh.go` 的 `sshConn` 记住拨号用的 `config`，`internal/app/files.go` 的 `sftpClient()` 用 `dialClient(c.cfg)` 另拨一条连接再 `sftp.NewClient`，这条连接（以及 jump host 那一跳）存进 `sshConn` 的 `fileConn`/`fileJump`，`Close()` 一并关掉；`OpenPath` 拆成「答布尔值的 `openPath`」和「把文件视图交出去的 `handOffFiles`」，无会话与协议不是 ssh 这两条早退路径也照样交接，`files.open` 等到的是一句话而不是超时。
- **后果**：一个 SSH 会话最多占三条连接（终端一条、文件一条、有 jump host 时再各多一跳），SSH 服务器的 `MaxSessions`/`MaxStartups` 要够；jump host 的握手多一次，文件面板第一次打开慢几十毫秒；`files.*` 的报错现在是「没有会话」「这个协议没有文件」这类实话，而不是超时。**没有**跟着抄 webssh 的单文件 8 MB 上限与 `ErrTooLarge`：sshterm 现在按需分块读写，加上限是行为变更，留在待办里。

## ADR-15 端口转发的配置在 host 上，事实在 forwarder 上，错误用固定的码说

- **状态**：采纳（2026-11）。
- **背景**：原来 `forwards.list` 只答 `running`/`saved` 两个布尔，端口被别人占了就 `log.Printf` 一句、界面和工具都看不见为什么；`Forward` 也只有「本机监听 → 服务器那侧」一个方向，够不着「服务器上开个口子回到本机」。参考文档（`webssh-demo` 的 `docs/tunnel-backend.md`）把这件事拆成两半：`autoOpen` 是配置、`state` 是事实，各自一个真源，错误码固定成几个前端能映射的字符串。
- **决定**：`store.Forward` 增加 `Remote`（服务器监听、回到本机），`Label()` 按三个方向写成 `listen → to` / `listen → SOCKS5` / `to ← listen`；运行时留在 `internal/app/forward.go` 的 `forwarder`：`since`、`code`、`err`、`failed` 计数，`openForward` 按 `Remote` 选 `client.Listen` 还是 `net.Listen`，`listenCode` 把错误归成 `E_PORT_IN_USE`/`E_FORWARD_DENIED`/`E_LISTEN_DENIED`，连接目标失败记 `E_TARGET_UNREACHABLE`；`forwards.list` 答 `state`(`active`/`error`) 与 `code`/`error`，新增 `forwards.stop`（只关运行时、留着 host 的配置）与 `forwards.start`（按配置在现有会话上重开）。host 表单里的每条隧道用中间的箭头表示方向并可点击掉转（`→` 本机监听、`←` 服务器监听）——一行要塞进 `×` 旁边，勾选框放不下。
- **后果**：`forwards.list` 的 `running` 从字符串数组变成对象数组，旧脚本读它会拿到对象（`docs/api-tools.md` 已重生成）；配置与运行时分开之后，`forwards.delete` 关掉的是配置，`forwards.stop` 才是「先别开」；远程转发依赖服务器 `AllowTcpForwarding`，被拒会报 `E_FORWARD_DENIED` 而不是静默；SOCKS 与远程互斥（代理只在本机监听）；端口 0 让系统挑端口，`actualPort` 没进 `forwards.list`（`forwarder` 只存 listener，需要时从 `ln.Addr()` 取，界面还没读它）。

## ADR-16 网络视图是隧道的一面透镜，隧道本身仍挂在主机上

- **状态**：采纳（2026-11）。
- **背景**：隧道此前只有两个入口：连接对话框里那一节（`forwardsField`，一行要塞下监听、方向箭头、目标、`×`），和 `forwards.*` 工具。想建一条隧道得先编辑主机、滚到那一节；建完也看不见它在不在监听、为什么没起来——`forwardState` 有 `code`/`error`/`failed`，但只有控制接口读得到。NyaTerm 把它提成一个视图（「网络」），配一张「新建隧道」的卡片（截图见 2026-11 的 `NyaTerm_MzGM0AWfDI.jpg`）。
- **决定**：新增第八个视图 `ViewNetwork`（`internal/ui/network.go` + `tunneldialog.go`），但**不引入新的顶层实体**：隧道仍然是 `store.Forward`、仍然挂在 `Host.Forwards` 上、仍然随会话开关；网络视图只是把这些摊平成一张按主机分组的列表（名称、`监听 → 目标`、状态、启动/停止、右键菜单），新建走一张卡片。为了让列表和卡片有话说，`store.Forward` 加两个字段：`Name`（列表上叫它什么，空则用地址）与 `Auto *bool`（连接时自动打开，`nil` 等于 `true`，所以旧文件照旧随会话开，`openForwards` 多跳过一种 `!Opens()`）。事实仍然只有一份（`forwarder`）：`App.syncTunnels()` 每帧把它拍成 `ui.Tunnel` 快照，ui 既不 import session 也不持有 listener。
- **后果**：一条隧道只能由它所在的主机承载，跨主机的「中转」要另立实体，那时再改；网络视图与连接对话框改的是同一份数据，两处都能建，删除只在网络视图的右键菜单里；`forwards.add` 多 `name`/`auto` 两个参数，`forwards.list` 的 `saved` 多 `name`/`auto`、`running` 多 `name`（这张表只列工具名与一句话，参数没进表，所以 `docs/api-tools.md` 重生成后不变）；这颗 rail 按钮常驻（与 `ViewTransfers` 不同），因为「还没有隧道」正是最需要 `+` 的时候；`ui.State` 多一个每帧重写的字段，`internal/app/run.go` 的 `Content` 闭包因此多一行 `a.syncTunnels()`；主机表单里那一节没有删，两个入口并存是这一版有意接受的重复。隧道可以从行右键菜单「编辑…」改（2026-11-22 加）：入口只在它**没在监听**时可用（运行中置灰），因为隧道独占自己的端口，停下的那一刻改才只有一种结局；保存走「摘旧条目 + 追加新条目」（`dropForward` 后 append），所以改端口和换主机是同一条路径，写完不自动监听。

## ADR-17 主窗口用系统标题栏，会话名进窗口标题

- **状态**：采纳（2026-11）。
- **背景**：窗口一直设 `TitleBarStyle: TitleBarHidden`，由页面自绘 40 高的标题带：三个菜单在左、会话名居中、中间那段 `DragWindow()`、两侧按 `c.TitleBar()` 的 `Left`/`Right` 给窗口按钮让位（`docs/ui-shell.md` 记着对 NyaTerm 的出入，它那条是 40）。用户实测这条带连同边框 42，比旁边的 VSCodium 高，问怎么优化；再问「用系统标题栏」。自绘意味着贴靠、双击最大化、系统的窗口菜单（Alt+空格）、高 DPI 下按钮的缩放都得自己对位，而这三样桌面本来就给。同用 mygo 的 wt-go（`D:\Sou\Go\wt-go`）走的是另一条路：`internal/ui/tabs.go:13` 的 `TitleBarHeight = 30` 当标题栏，菜单塞进标题栏右键（`internal/ui/tab_menus.go:16`）。
- **决定**：主窗口改回 `mygo.TitleBarDefault`（`internal/app/run.go`），系统画的那一条负责标题与按钮；页面只画它下面 30 高的菜单行（`internal/ui/chrome.go` 的 `MenuRowHeight = 30`、`menuBar`），不再自绘标题、不再 `DragWindow`。会话名改由窗口标题携带：`App.SyncTitle()` 读 `State.TitleText()` 并加 ` — sshterm`，仍在 `internal/ui/view.go` 每帧调一次（`ui.Actions.SyncTitle` 因此去掉了 `*session.Session` 参数，标题只跟「前台会话」这一件事）。菜单仍是自绘的：要跟应用主题、要有复选与子菜单（`menuItem`），系统的菜单栏两样都给不了。
- **后果**：窗口顶部比纯自绘多一条（系统那条约 30 + 菜单行 30），换来贴靠、双击、系统窗口菜单、高 DPI 缩放都不必自己实现；`State.TitleText()` 的用途从「带上的字」变成「窗口标题的字」，`api.go` 的 `title` 与既有测试不变；深浅色主题只覆盖菜单行与页面，系统那一条跟桌面主题走，两边可能不一致；~~对话框仍是自己的窗口、仍自绘 40 的条~~（**这一句由 ADR-73 推翻**：五扇窗也改用了系统标题条，`DialogBarHeight` 与 `windowBar` 已删），因为它是浮层、要跟主题；以后若要把菜单也交给系统（能省这 30 行），删的是 `menuBar` 与 `menu_draw.go` 的整套 canvas 菜单，那是另一条 ADR。标题栏的颜色由 `internal/app/caption.go` 每帧交给 DWM（`Surface`/`Text`/`Border` → `DWMWA_CAPTION_COLOR`/`_TEXT_COLOR`/`_BORDER_COLOR` = 35/36/34），但这三个只有 Windows 11 认（Win10 19045 上返回 `E_INVALIDARG`）；Win10 只剩 `DWMWA_USE_IMMERSIVE_DARK_MODE`(20) 与未公开的 `SetWindowCompositionAttribute(WCA_USEDARKMODECOLORS=19)`，而桌面开着「在标题栏上显示强调色」时（`HKCU\SOFTWARE\Microsoft\Windows\DWM\ColorPrevalence=1`）强调色仍然赢：2026-11-19 在 19045 上实测两个调用都成功（返回 `S_OK` / `1`），标题栏仍是 `rgb(0,120,215)`，所以这台 Win10 上是一条蓝的系统栏——要主题色标题栏只有回到自绘（`TitleBarHidden`），或者用户关掉那个强调色开关（系统级，不归我们改）。

## ADR-18 新隧道默认不随会话打开，开关在行上的菜单里

- **状态**：采纳（2026-11-22）。
- **背景**：ADR-16 给 `store.Forward` 加了 `Auto *bool`，`nil` 读作开，新建隧道卡片的复选框默认勾上。用户 2026-11-22 实测后提"如果我启动连接隧道就会一起启动，这是一个优化点"——隧道占的是本机端口，端口被无声占掉是用户能看见的副作用，而当时的唯一开关在"新建隧道"卡片里，改一条已有隧道还要打开卡片（且运行中不能编辑，见 ADR-16 后果）。另一条约束是隧道只活在会话里（`App.forwards` 以 `*session.Session` 为键），没有会话时启动隧道什么都不会发生，所以"关着"必须是可长期保存的状态，不能只是"这一次别开"。
- **决定**：新造的隧道显式写 `auto: false`（`internal/app/tunnels.go` 的 `OpenTunnelForm` 不再填 `Auto: true`，`forwards.add` 省略 `auto` 也是 false）；`Auto == nil` 仍读作开，旧 `hosts.json` 照旧随会话开。网络视图行的右键菜单里一项「随连接打开」（`internal/ui/network.go` 的 `tunnelRow`，勾选＝`Auto` 开，`ui.Actions.SetTunnelAuto`），行上只留一个 `auto` 只读小标签（开了才出现），改的是 `store.Forward.Auto` 并立刻生效：开则在现有会话上 `StartTunnel`，关则 `StopTunnel` 但把配置留在主机上。接口侧对等一个 `forwards.auto`。同一版里修掉 `openForwards` 的重开方式：它原先先 `stopForwards` 再全量重开，于是"加一条隧道"会掐掉同主机上手动启动（`auto` 关）的隧道；现在用 `sameForward`（比 `Name`/`Listen`/`To`/`SOCKS`/`Remote`，不比 `Auto`）留下仍然一致的在跑者，只关消失的、只开缺的。
- **后果**：升级后已有隧道仍随会话开、新造的不开，同一个 `hosts.json` 里两种记录并存，靠 `nil` 与显式 `false` 区分，界面上一律看 `auto` 标签在不在；行上不放开关是因为「自动 + 停止」两个控件并排被读成「自动停止」，而且中文界面里两颗并排的字挤在一行；手动启动的隧道不再被"新建/编辑另一条隧道"掐掉；`auto` 关着时重连也不会开（开关在会话打开时读一次，与 ADR-16 一致）；隧道仍不能脱离会话（没有会话时 `StartTunnel` 什么都不做，行上写"无会话"），headless 后台连接是 roadmap 4.10 的事；`ui.State` 与 `ui.Tunnel` 不变（`Auto` 本来就在 `Spec` 里），`forwards.add` 的默认值变了属于行为变更，脚本若依赖"省略即开"要显式传 `auto: true`。
## ADR-19 坞里的高度按权重分配并落盘，分隔按像素排

- **状态**：采纳（2026-11-22）。
- **背景**：坞里多个视图原先各占一半（份额固定 50），拖动只在本次运行里记着（`State.DockLSplit`/`DockRSplit`），关窗就没了；用户 2026-11-22 贴图说「坞的纵向分配不合理」，并指定照 NyaTerm 做。NyaTerm 的做法是每个面板一个持久化权重（`panel_stack_sizes`，`desktop/src/features/shell/state.rs:86`），拖动按权重换算并保持成对权重和不变（`state.rs:1220`）。
- **决定**：`ui.State.DockWeights` 按视图名记权重，落盘到 `settings.json` 的 `ui.dockWeights`（`internal/app/actions_config.go` 的 `dockWeights` 只写非 1 的有限值，空则不写这个键）；每帧由权重算出高度（`internal/ui/view.go` 的 `dockHeights`：缺权重的视图取已知权重的平均值），拖动把高度折回权重（`resizeDockStack` 把每格都写成占坞高的分数，两格之间此消彼长、都不小于 `dockMinPane` 48），双击回到等分（`resetDockStack`），松手才 `RememberUI`。**分隔不交给 mygo**：`ui.SplitVertical`/`SplitVerticalPercent` 的 pane basis 都是内容高度（`ui/split.go:163-199` 的 `a.Grow(share)`），内容矮的面板永远只拿到「内容高 + 份额×剩余」，实测 75% 在 520 高的坞里只排出 205px；`Basis(0)` 包装也无效（父 pane 的 basis 取 min-content，实测网络面板塌成 40px 标题栏）。所以坞自己排：每格显式 `Height(像素)`（最后一格 `Grow(1)` 吃舍入余数），中间一条 5px 的拖柄（`dockSplitter`，命中区 5px、中间 1px 线用 `.PassThrough()` 让指针落到拖柄上，否则按在线上拖不动），房间 = `st.WindowH - MenuRowHeight`（`internal/ui/chrome.go:23`，30）。
- **后果**：坞的高度比例跨重启保持；窗口改变大小时按权重重算，不按像素记忆；房间按「窗口高 − 菜单栏」估算，以后若在 body 上下再插一条固定高度的行，`dockRoom` 要跟着改；最小高度由 `dockMinPane` 48 兜底（与 `internal/ui/panel.go:38` 的 `MinHeight(48)` 一致，不再受 mygo `minPane = t.Space(10)` = 40 DIP 限制）；坞里不再有 mygo 分隔的 `SplitReset` 双击语义，改由 `dockSplitter` 自己做；`ui.State` 不再需要 `DockLSplit`/`DockRSplit`（拖动状态全在权重里），升级 mygo 后若它的分隔改成按份额排（basis 0），可以换回 `SplitVerticalPercent`。
## ADR-20 删掉左右图标栏，视图从菜单与面板头开关

- **状态**：采纳（2026-11-22）。
- **背景**：窗口原先左右各一条 40px 的活动栏（`internal/ui/rail.go`，每格 36 高，写出图标名时 92 宽），一个视图一颗按钮，按钮还能单独选停靠象限（`left-top`/`left-bottom`/`right-top`/`right-bottom`）。2026-11-22 用户贴 WindTerm 与 sshterm 的对比图说「不使用左边的图标了」「删掉左栏和右栏 图标 改成面板形式」：图标栏只为八个视图服务，占掉 80px 宽；面板头已经有自己的按钮，再放一颗「打开面板」的 `+` 会和「新建连接/新建隧道」的 `+` 并排，读不出哪颗是加东西、哪颗是加面板。
- **决定**：删掉 `internal/ui/rail.go` 整份与 `internal/ui/view.go` 的 `railAndBody`（改 `docksAndBody`：`Row{ dockColumn("left"), work, dockColumn("right") }`）；`ui.State` 去掉 `RailOff`/`RailSide`/`RailLabels`，`internal/store/settings.go` 的 `UI` 去掉 `Rail`/`Labels`/`RailSides`（读到也忽略）；视图的开关只留两处——菜单栏「视图 → 面板」的复选框（`checked: st.Shown(view)`，`internal/ui/menu.go` 的 `panelMenu`）与面板头 `…` 的「添加面板 ▸ / 隐藏 "名称"」（`internal/ui/panel.go` 的 `panelHeader`）；`internal/ui/panels.go` 加 `opensView`/`closesView`/`DockOf`/`rememberChrome`，删 `dockOf`；`ParseSide` 只认 `left`/`right`，旧的四象限值折成所在侧；控制接口删掉 `panel.dock` 与 `panel.labels`，`panel.show` 的 `side` 只收 `left`/`right`（空则 `DockOf(view)`）。
- **后果**：窗口左右各多出 40px 给坞与终端；每颗视图按钮原来能选四个停靠象限，现在视图只在「哪条坞」这一层选（面板头「移动至」或 `panel.show`），旧设置里的四象限值折成左右，不报错；「隐藏视图」与「关掉视图」变成同一件事（都在坞里），不再有"按钮没了但视图还在"的状态；工具从 70 个降到 68 个，脚本里 `panel.dock`/`panel.labels` 会报 `unknown tool`；`internal/ui/railmenu_test.go` 与 `docs/testing.md` 里三条 rail 测试随文件删除；设置页的「面板位置」下拉只剩左/右两项。

## ADR-21 默认主题是 WindTerm 的深色，不再跟系统

- **状态**：已废弃（2026-12-05，ADR-75：「不跟系统」这半被推翻，默认改回跟随系统；`defaultInk` 的配色与「空名有确定的一套颜色」留下，成了那套的深色半边）。采纳（2026-11-22）。
- **背景**：2026-11-22 用户贴 WindTerm 截图说「默认主题模仿这个」。ADR-20 已按同一组对比图删掉左右图标栏，界面本来就在往 WindTerm 靠。此前 `Default`（`settings.json` 的 `palette` 为空）留 `nil`，交给 mygo 自己的 `LightTheme()`/`DarkTheme()` 跟着系统明暗走：这台机器的系统是浅色，空面板就是白底，与 WindTerm 的观感完全两样；`families()` 那九个家族又都是别人的配色，没有一个像它。
- **决定**：`internal/ui/themes.go` 加 `defaultInk`（背景与表面同为 `#1c1c1c`、线 `#343434`、正文 `#c8c8c8`、次文 `#8f8f8f`、强调 `#0078d4`；数值取自 WindTerm 截图取样：页面/面板/状态栏一律 `#1c1c1c`，输入框与选中的行 `#333333`，分隔线 `#343434` 与 `#171717`）与 `defaultLook()`（`sync.Once`，`recolor(myui.DarkTheme(), defaultInk)`）；`windowTheme` 的空名与未知名都返回它，`WindowTheme()` 不再返回 `nil`，`internal/ui/view.go` 直接 `c.SetTheme(st.WindowTheme())`，`internal/app/caption.go` 的 `syncCaption` 去掉 nil 分支。终端同源：把 16 色装配抽成 `terminalFor(ink, [16]string)`，`DefaultTerminalTheme()` = `terminalFor(defaultInk, defaultANSI)`（`defaultANSI` 是 VS Code 深色那 16 色），`termLook()` 的第一顺位从按 `a.Dark` 选 `terminal.DarkTheme()/LightTheme()` 换成它。`TerminalThemeFor` 的语义不变：空名仍是 `nil`（「没有自己的主题」），变的只是空名时窗口落在哪套颜色。
- **后果**：新装与 `palette: ""` 的旧配置一启动就是深色（系统是浅色也一样），要浅色得挑某个家族的 `-light` 或 `-auto`，`Default` 这一行不再有浅色版；`Default` 的名字与 `PaletteNames()` 的首项（空串）保留，控制接口不变，只是颜色不再是 mygo 自带；`Settings.TermTheme` 的 `dark`/`light` 仍压过窗口主题（老的显式覆盖），此时可能出现深色窗口配浅色终端，那是用户显式要的；`store.SystemDarkMode()` 只剩 `-auto` 家族与 `ui.SystemDark()` 在用，`ui.state` 的 `dark` 恒为真（`a.Dark` 仍从 `c.Theme().Dark` 取）；`defaultInk` 里 `surface` 与 `background` 同色，卡片/对话框只靠 1px 线分开——这是 WindTerm 自己的样子，但背景与表面不再有层次，以后要加回抬升感只改这一个 `ink`。

## ADR-22 面板头用齿轮与 ✕，不再用「…」

- **状态**：采纳（2026-11-22）。
- **背景**：2026-11-22 用户贴 WindTerm 与 sshterm 面板头的对比图（WindTerm 的会话面板头右侧是 ⚙ 与 ✕，sshterm 是 `+` 与 `…`）说「没有齿轮和x」。ADR-20 把「添加面板 / 移动至 / 隐藏 "名称"」收进面板头的 `…`，三件事都得先点进去；关掉一块面板只有这一条路（再加菜单栏「视图 → 面板」的复选框），而 WindTerm 上关掉面板是面板头自己的 ✕。
- **决定**：`internal/ui/panel.go` 的 `panelHeader` 末尾改成两颗——齿轮 `iconSettings`（线框 `settings-3-line`，`Label`/`Tooltip` 是 `T("Panel options")`）挂着原来那份菜单（添加面板 ▸ / 移动至 ▸ 左或右 / 分隔线 / 设置… → `st.Act.OpenSettings`），与 ✕ `iconClose`（`closesView(view)`，`Label`/`Tooltip` 沿用 `Hide "名称"`）。菜单里不再有「隐藏」那一条（✕ 就是它）；`internal/ui/icons.go` 的 `iconMore` 变量删掉（`more-line.svg` 仍留在 `internal/ui/icons/`，`loadIcon` 按名字取，没人引用就不进二进制），`internal/i18n/i18n.go` 加 `"Panel options": "面板选项"`，`"More"` 那条留着没删。同一张对比图的第二张（用户「太高了」，`m00329`，会话面板 358×65 设备像素 @1.5）说标题行比 WindTerm 的髙：`panelHeader` 的 `MinHeight` 36 → 30、上内边距 3 → 2（26 的图标按钮 + 2+2 正好 30，不再靠 MinHeight 撑），`docs/ui-shell.md` 的尺寸表与示意图跟着改。
- **后果**：面板头最多三颗按钮（视图自己的动作 + 齿轮 + ✕），比原来多一颗；标题行矮了 6 DIP（36 → 30），每块面板多出 6 DIP 给内容，图标仍是 `iconButton` 那颗 26，30 高时上下各余 2——先前 36 高时图标上下各余 5，现在更贴边；齿轮是菜单不是直达设置，「设置…」要多点一层，直达入口仍是 会话 → 首选项 与命令面板的 `Ctrl+Shift+P`；「关掉这块面板」现在有 ✕、菜单栏复选框两个入口，命令面板与工具不受影响（`panel.show` 未动）；只剩一处「按名字隐藏某视图」的措辞（`Hide "名称"`）挂在 ✕ 的提示上，不再出现在菜单文字里；验证截图 `tmp_theme/header.png`（36 高的那次）与 `tmp_theme/header2.png`（30 高，标题行上下边框在 44 与 90 行，@1.5 即 30.7 DIP）。

## ADR-23 主题按窗口上，不按视图

- **状态**：采纳（2026-11-22）。
- **背景**：2026-11-22 用户贴了一张窗口截图（左边深色面板与终端、右边「新建会话」整张白底黑字的卡片）说「还是主题 主题架构有问题」。原因不在配色表：主题只在 `internal/ui/view.go` 的 `view()` 里 `c.SetTheme(st.WindowTheme())`，而对话框是 `internal/app/app.go:159` 用 `mygo.NewWindow` 开的第二扇窗，`Content: myui.View(ui.DialogView)` 从没上过主题，`c.Theme()` 拿到的是 mygo 给新 context 的默认（跟着系统，这台机是浅色）。即主题挂在「画的地方」，不挂在「窗口」上，多开一扇窗就漏。
- **决定**：`internal/ui/view.go` 加 `func (st *State) paint(c *myui.Context)`（内容仍是 `c.SetTheme(st.WindowTheme())` 与那句「palette 骑在系统给的主题上，必须第一句」的注释），`view()` 与 `internal/ui/dialogs.go` 的 `DialogView` 都以它开头；mygo 没有 per-window 主题选项（窗口颜色随 context 走，只有 web 页那套是 CSS），只能每帧上。哨兵测试 `internal/ui/dialogs_ui_test.go` 的 `TestTheDialogWearsTheWindowTheme` 画 `DialogView` 后取 `tt.Image()` 在 (2, 30) 的像素，要它等于 `defaultLook().Background`；把 `st.paint(c)` 那行去掉时实测是 `ffffff`，装上后 `1c1c1c`。
- **后果**：主窗与对话框现在是同一套颜色；以后再加一扇窗（独立设置窗、飞出的浮层之类）必须第一句 `st.paint(c)`，忘了就是今天这张白卡片，而测试只守住对话框这一处；`tt.Image()` 的像素断言是这类「颜色没接上」唯一能守住的手段，`myui.NewTester` 的坐标是 DIP、`SetScale` 会变像素尺寸，写断言时取 (2, 30) 这种必定落在背景上的点。ADR-21 的默认色与 ADR-22 的标题行不受影响。

## ADR-24 桌面画的菜单跟着窗口外观走

- **状态**：采纳（2026-11-22）。
- **背景**：2026-11-22 用户贴两张右键菜单截图没说别的（`m00502` 我们标签页的菜单白底黑字：标签颜色 / 复制地址 / 重新连接 / 清屏 / 上下分屏 / 左右分屏 / 合并所有窗格 / 广播输入 / 固定标签页 / 重命名；`m00506` WindTerm 的同类菜单深灰底白字、右侧带 `Ctrl+Shift+D` 这类快捷键）：深色页旁边挂着一张白菜单。原因不在配色：这些菜单不是我们画的——`internal/ui/tabs.go:298`、`internal/ui/panel.go:329/382/529`、`internal/ui/files.go:169` 等处用 `myui.ContextMenu`，走的是 Win32 原生 `TrackPopupMenu`，颜色由 uxtheme 的 preferred app mode 决定；mygo 在启动时按**它自己的**外观下发一次（`internal/windows/app.go:163` 的 `b.applyMenuTheme()`，`uxtheme` 序号 135 `SetPreferredAppMode` / 136 `FlushMenuThemes`，Win10 18362+），而那个外观默认读注册表 `AppsUseLightTheme`，与我们画的主题无关。
- **决定**：`internal/app/caption.go` 的 `syncChrome()`（原 `syncCaption()`，改名因为它现在管两件事）里加 `syncMenus(th)`：按 `State.WindowTheme().Dark` 选 `mygo.ThemeDark` / `mygo.ThemeLight`，与上次不同才调 `mygo.Theme.SetSource`（进程级，下发一次，每帧只比一次）；`internal/app/run.go` 的 `Run` 在 `newApp` 之后、开窗之前先调一次，第一次右键就是对的。`mygo.Theme.SetSource` 会在 mygo 的主线程上等结果，测试里没有事件循环，所以经包内变量 `setAppearance`（= `mygo.Theme.SetSource`）下发；`internal/app/caption_test.go` 的 `TestTheMenusTakeTheWindowsAppearance` 用它看请求：空主题（ADR-21 的 WindTerm 深色）→ `ThemeDark`，`nord-light` → `ThemeLight`，同一主题的第二帧不再下发。
- **后果**：右键菜单现在是 Windows 自己的深色（Win11 的 Fluent，`#2C2C2C` 一带、悬停是圆角背板），**不是**我们的 `#1c1c1c`——Win32 菜单不收应用配色；外观是进程级的，浅色家族（`-light`，或 `-auto` 落到浅色系统）会把菜单也切成浅色，切主题时按帧比一次就够了；菜单项没有快捷键列与图标（WindTerm 有，mygo 的 `MenuItem.Shortcut(mods, key)`/`Tooltip` 只是给无障碍读的，原生菜单不画），要对齐只能改成自绘菜单（`internal/ui/menu_draw.go` 那套 canvas 菜单），目前不做；`syncMenus` 与标题栏的 `syncCaption` 同一个入口，第三扇窗（ADR-23）不会再漏这一项。

## ADR-25 mygo 自己的字跟着界面的语言走

- **状态**：采纳（2026-11-22）
- **背景**：用户贴两张终端右键菜单截图：WindTerm 的是中文（复制/粘贴/全选/清屏…），我们的是 `Copy` / `Paste` / `Select All` / `Clear`。这些字不是我们写的——`plugins/terminal/view.go` 的 `menu()` 用 `l10n.In(v.lang)` 取标签，`v.lang = c.Locale()` 是 app 的 locale；我们从没声明过语言（没有 catalog 时 mygo 的 `appLanguages` 只有 `en`），所以 mygo 一律说英文，`internal/i18n` 那张英文→中文的表管不到它。
- **决定**：`internal/app/locale.go` 的 `speakMygo()` 把 `i18n.Lang()`（`en`/`zh`）映成 mygo 的标签（`en`/`zh-Hans`），经包内变量 `setLocale`（= `mygo.App.SetLanguages("en", "zh-Hans")` + `mygo.App.SetLocale(tag)`，测试可换）下发；`internal/app/run.go` 在 `i18n.Set(set.Lang)` 之后调一次，`Act.SetLang` 改语言之后再调一次（终端视图每帧读 `c.Locale()`，下一次画就是新语言）。简体译文用空白 import `github.com/egoist/mygo/locales/zh-Hans` 链接进来（它的 `init` 调 `l10n.Add`，mygo 自己的文档就要求没有 catalog 的 app 这么导）。
- **后果**：终端菜单现在说「复制 / 粘贴 / 全选 / 清除」——是 mygo 的译文，不是我们表里的词（`Clear` 译成「清除」，WindTerm 用「清屏」；要换自己的词得为 `mygo.clearTerminal` 这类键建 app catalog，现在没建）；`SetLocale` 会把选的语言写进 `%APPDATA%\sshterm\locale`（`MYGO_LOCALE` 环境变量优先于它，可用于单次调试）；语言只有 `en`/`zh` 两档，与设置页同一份取值，切了之后我们自己的字立刻变、mygo 的字下一次画才变；`internal/app/locale_test.go` 的 `TestMygoSpeaksTheLanguageOfTheInterface` 只看 `setLocale` 收到的标签——真的调 `mygo.App.SetLocale` 会排到主线程上等，测试里没有事件循环，`go test` 会卡住（同 ADR-24 的 `setAppearance`）。
## ADR-26 面板头不写条目数，数量只在底部那行

- **状态**：采纳（2026-11-22）
- **背景**：2026-11-22 用户贴面板截图问「数字是什么意思」——「会话 1」「文件 48」是 ADR-22 照着 WindTerm 抄过来的「标题 + 数量」，但它是个光秃秃的数字：没有单位、没有说明，`48` 既可能是行数也可能是字节数。同一份信息底部那行（`internal/ui/panel.go` 的 `panelStat`）本来就说全了：「48 items · 12.3 MB」「1 session」「2.0 MB/s」。头部那个数字只是它的缩写，而缩写读者解不出。
- **决定**：面板头只放名字与按钮（`panelHeader` 不再收 `n`），删掉算数量的 `panelTitle(view) (string, int)`，换成只给名字的 `panelName(view) string`（`Hide "名称"` 的提示也用它）；`panelStat` 与底部那行不动。`internal/ui/panel_test.go` 的 `TestTheHeadSaysNoNumber` 用 `tt.Find("3")` 守住：三个保存的连接时，画出来的文字里不许出现独立的 `3`（把数字加回去实测红）。
- **后果**：这一处不再跟 WindTerm（它的面板头有数量，ADR-22 的「标题 + 数量 + ⚙ + ✕」只剩 ⚙ 与 ✕ 还对得上）；文件、传输、网络三块面板的条目数只在底部说，会话/片段/触发器/历史没有底部那行，于是它们在界面上不再显示条目数——要显示得先给它们也加 `panelFooter`；`panelTitle` 这个名字不再存在，新增视图改在 `panelName` 里登记。
## ADR-27 齿轮换掉这一格面板的功能，不再只往坞里加

- **状态**：采纳（2026-11-22）
- **背景**：2026-11-22 用户贴 WindTerm 的窗格菜单（拆分 / 浮动 / 资源管理器 / 文件管理器 / 历史命令 / 发送 / 会话 / Shell / 传输，勾着当前那块）说「改成这样可以随意切换面板功能的」。我们齿轮里的「添加面板 ▸」只列**还没显示**的视图，加进来就是坞里多一格——一块面板一旦开出来，功能就定了，想换只能 ✕ 掉再开。WindTerm 的窗格是「一格装什么随便换」的模型。
- **决定**：齿轮的子菜单改名「切换面板 ▸」，列**全部八块**面板，当前这块用 `Radio(true)` 打勾；选了一块就调 `internal/ui/panels.go` 的 `switchPanel(from, to)`——占位不变（这块面板在栈里的位置与高度都留着），目标视图若已在别处显示，两边**对调**（视图只显示一次，对调既不丢面板也不塌掉另一条坞）；高度权重跟着格子走（`exchangeWeights`：原来这一格的权重给新视图，对调时两边互换）。**多开**仍走菜单条「视图 ▸ 面板」的勾选框，齿轮不再负责新增。
- **后果**：一块面板的功能现在随时可换（WindTerm 的模型），代价是齿轮里再没有「加一块」这条路，两处入口要记清；`switchPanel` 必须返回**新切片**（`swapped` 用 `slices.Clone`）——mygo 按视图名给窗格 `Key("dock-pane-<side>-<name>")`，在渲染**同一帧**里原地换掉栈会让同一个键出现两次，实测 panic `ui: two elements under one parent have the key "dock-pane-left-hosts"`（菜单的 `Chosen()` 在本帧里就跑了 `Act.Do`）；新增视图要同时进 `panelViews`（菜单）与 `panelName`（标题）；2026-11-22 之后齿轮里只剩`「切换面板 ▸」与「移动至 ▸」两项`——分隔线与「设置…」也拿掉了（ADR-22 列的那条不再存在，设置只剩菜单条与命令面板两处）；`Hide "%s"` 的提示与底部统计随新视图走，不需要改。

## ADR-28 一条坞里多块面板以标签共存，坞分格、格分标签

- **状态**：采纳（2026-11-22）
- **背景**：ADR-27 的「切换面板」只能**换掉**这一格的功能，两块面板要在同一列并存就得上下各占一格，而「添加面板 ▸」加进来的面板也没法在列内换位。2026-11-22 用户贴 WindTerm 的两张图（左列顶端并排两个标签「资源管理器」「文件管理器」、齿轮菜单第一项「拆分(S)」）定下的模型是「同一列下方再开一格 空标签 先只做同一格内前后排序」：一条坞 = 若干格，一格 = 若干标签，格内可拖动排序。
- **决定**：
  - `internal/ui/panels.go` 的坞从 `[]int`（一格一个视图）改成 `[]pane`，`type pane struct { Views []int; Active int }`；`putPanel` 变成「往该侧最后一格加一个标签」，`switchPanel` 换**活动标签**的视图（目标视图在同一格时两个标签互换位置，在别的格时两边互换），新增 `moveTab`（同格内前后排序）、`splitPane`（在指定格之后插一个空 `pane{}`）、`movePane`（整格搬到另一侧）、`closePane`、`putInPanel`、`showFront`；所有改动都返回新切片（`slices.Clone`/`slices.Delete`，守 ADR-27 那条「同一帧里换栈会让同一个 Key 出现两次」）。
  - **格的房间按槽位存**：`dockKey(side, at)` 得 `left:0` 这样的键，不按视图名——最初按「这一格第一个标签的视图名」做键，两侧互相交换首标签时权重会串味。旧设置里按视图名存的权重由 `adoptWeights()` 迁到槽位键（`SyncPanels()` 里跑一次）。
  - 落盘 `ui.dockLeft`/`ui.dockRight` 变**嵌套数组** `[["hosts"],["files"]]`；`internal/store/dockorder.go` 的 `DockOrder` 先按嵌套读，读不出再按旧的扁平 `[]string` 读（扁平 = 每块各占一格）。
  - 面板头由「名字 + 按钮」变成「**标签条**（`myui.ScrollHorizontal`，横向可滚，不让窄坞把按钮挤出边界）+ 这个视图自己的按钮 + 齿轮 + ✕」；齿轮第一项变成「拆分这一格」（空格子没有这一项），空格子里给一颗「添加面板 ▸」。
  - 拖动先只做**同一格内**的前后排序：`paneTabDrag{side, at, tab}` 挂 `myui.Drag`，`myui.DragOver` 画 2px 落点线，`myui.Drop` 调 `moveTab`；跨格拖动不在这次范围内。
- **后果**：
  - 一列里能像 WindTerm 那样并存多块面板、随时前后换位；每格有自己的一份房间，拆分出来的新格没有权重所以上下各半，拖分隔条再分。
  - 关闭分三层：标签的 ✕ 关**标签**（`closesView`）、空格子的 ✕ 关**格**（`closePane`）、菜单条「视图 ▸ 面板」的勾选框管**视图在不在任何坞里**；一格的最后一个标签被关掉，格自己也跟着消失（不会留下空格子）。
  - 视图仍然只显示一次：`putPanel`/`putInPanel` 先 `takePanel`，把已显示的面板放进另一格等于把它从原格搬走。
  - 测试按两层断言：`st.Docks()` 现在答 `map[string][][]string`（每侧的格，每格的视图名），`internal/ui/dockfixture_test.go` 的 `panes(...)` 把若干视图摆成各占一格、`dockKeys(...)` 给只测高度的用例造键。
  - 空格子不能拆分自己（齿轮里没有那一项），否则能无限套空格子。

## ADR-29 掉线的原因记在会话上，提示条画在格子里

- **状态**：采纳（2026-11-23）
- **背景**：2026-11-23 用户贴 WindTerm 的掉线截图（终端上方一条通栏：「会话已断开: SSH connection task ended」，右边「重新连接会话」「详情 (1)」与 ✕）。当时我们的代码里：`Session.State()`（`internal/session/session.go`）写着 `Disconnected` 但**全仓库无人调用**；`conn.wait()` 的错误只进 `log.Printf`；`opts.OnExit` 连退出码都不接；拨号失败把红字写进终端就完了（`errorConn`/`failConn` 永不 EOF）；菜单与命令面板的「重新连接」是**关掉标签再开新标签**，标签名、分屏位置、钉住状态全丢。
- **决定**：
  - **原因存会话上**：`session.Ending{At, Why}`，`Session.endings` 最多 `endingsKept = 8` 条（`EndWith`/`Endings`/`EndingShown`/`DismissEnding`）；`Revive()` 收起提示条但**不删记录**（下一条掉线值得与旧的比）；`Forgive()` 把 `redials` 清零，让手动重连之后自动重试的次数重新算。
  - **三个收尾点写入**：拨号失败（`Could not connect：<err>`）、`conn.wait()` 的错误（`endText(err)`，`nil`/`io.EOF` 说「连接已结束」）、`OnExit`（`reportsItsOwnEnd(s)` 为假时写「程序已退出（代码 N）」：ssh 由连接自报结束，退出码只说同一件事）。
  - **一个拨号**：`internal/app/reconnect.go` 的 `dialOnce(s)` 按协议分支（本地 shell 与 `Protocol == "shell"` 的主机走 `shellHostOptions`、telnet、serial、tcp、ssh），手动「重新连接」（`Reconnect`/`ReconnectTab` → `reconnect`）与自动重试（`internal/app/redial.go` 的 `redial`）**都走它**，成功后同一个 `revive` 在同一 tab 里重建终端；`holdRedial`/`releaseRedial` 保证一个会话同时只有一次拨号。
  - **提示条是格子的**：`internal/ui/connbar.go` 的 `connBar`，高 `connBarHeight = 30`，画在 `paneView` 的标签条与终端之间：`会话已断开：<最后一条原因>` + 「重新连接」+ 「详情（n）」+ ✕（收起）。详情是 `endingsDialog`，打开时**快照**（`State.Endings`），卡片里列时间与原因，Done 关闭。
  - 菜单与命令面板的「重新连接」改成原地（`Actions.ReconnectTab(pi, ti)`）。
- **后果**：
  - 掉线与拨号失败都能看见原因，且有一键回到同一 tab；标签名、位置、钉住状态不再丢。
  - **终端会被重建**，滚动缓冲随之丢掉（`buildTerm` 而不是 `start`）——这是 mygo 的终端不能重复使用的代价，与之前的自动重连一致。
  - 重建时要先关掉旧终端，而旧终端的 reader 随后会报一个 `OnExit`：`buildTerm` 用 `atomic.Pointer` 记下自己做的那台，`OnExit` 先问 `staleExit`（`internal/app/reconnect.go`），`s.Term` 已换成新的就丢掉。不丢的话，重连一个**还活着**的会话（标签页右键、菜单条、命令面板都是这一条）会把刚起来的终端又写一条「程序已退出（代码 N）」：提示条回来、状态「已断开」，看着就是「重连连不上」。
  - 本地 shell/串口程序退出也留一条提示条（用户选的），但 `dropped` 不会自动重连它们（`Host.Host == ""` 或非 ssh 协议直接返回）。
  - 提示条多吃 30 高：`-capture` 的终端高度比之前少 30，测试里画 `connBar` 用 `myui.NewTester(..., 800, connBarHeight)`。
  - 拨号失败时**两处都说同一件事**：终端里的红字（`errorConn`，仍保留，因为它是用户改设置时的线索）与提示条的那一行。
  - 记录只留 8 条，第 9 条掉线把第 1 条挤掉。

## ADR-30 「关于」卡片只读构建期与这台机器的信息，缺的就不画

- **状态**：采纳（2026-11-23）
- **背景**：2026-11-23 用户看了 wt-go 的「关于」（`D:\Sou\go\wt-go` HEAD `1740a9f` 的 `internal/ui/about.go`：版本 + 提交 + mygo + 运行环境 + 运行方式 + 终端/ConPTY + 设置文件 + 日志 + 许可 + 项目主页，路径单独一行换行）要求做成同款，并问「ConPTY 要不要做」。我们的卡原来只有图标、名称、`v0.1.0`、一句标语与主页地址，`State.About` 是个 bool，信息只靠 `st.Version` 一个字符串。
- **决定**：
  - `ui.About` 结构体（版本/提交/mygo/Go/平台/终端/设置文件/会话日志/项目主页/`Note`），`State.About *About`：**nil 就是关着**，`Done`/`Esc` 置 nil，不再另设 bool。
  - 每一行都由 app 填（`internal/app/about.go` 的 `about()`）：提交号取 `runtime/debug.ReadBuildInfo()` 的 `vcs.revision` 前 7 位、`vcs.modified` 加 `-dirty`——构建走 `go tool mygo build`，没有 ldflags 注入；还有 `mygo.Version`、`runtime.Version()`、`GOOS/GOARCH`、`store.SettingsPath()`；会话日志只在设置里开着日志时给（`logFolder`）。
  - **空字段不画成空行**：`aboutLine`/`aboutPath` 遇到 "" 直接返回——不在 checkout 里构建的二进制没有提交可写。
  - 路径单独一行、11px、`Wrap()`：路径要完整才有用，截断的路径什么都不指。
  - 按钮「打开项目主页」交给 app（`Actions.OpenProjectPage`），打不开就把原因写进 `About.Note`，用 `t.Danger` 画：点了没反应的按钮会让人一直点。
  - 终端那一行的字：Windows 是「系统自带的 ConPTY」（`internal/app/console_windows.go`），其他系统是「系统自带的 pty」（`console_other.go`）。
- **后果**：
  - **终端那一行由 mygo 自己报**：ADR-32 之后 mygo 是支持 `MYGO_CONPTY` 的 fork，`terminal.ConPTY()` 回 `{Path, Reason}`；随程序带了 conpty.dll 就写「随程序带的 ConPTY」并把 dll 路径单独列一行，否则仍是「系统自带的」，`Console` 那一行为空就不画。
  - 两处「关于」：2026-11-23 之后只剩一处——帮助 ▸ 关于 sshterm 的卡片，设置页的那一段删掉了（ADR-31）。
  - 开发期会常见 `-dirty`：工作区有改动时构建出来的二进制就写 `6ddd7fb-dirty`，那是事实。
  - 关掉日志设置时卡片没有「会话日志」那一行——程序唯一落盘的东西就是会话日志，用户可能以为什么都没有。
  - 「打开项目主页」用的是 `mygo.Shell.OpenExternal`（`internal/app/about.go` 的 `openPage`）：2026-11-30 之前钉的是 `OpenPath`，Linux 上 URL 被当成路径转成 `file:///…/https:/…`，卡片写的是「打不开项目主页：获取文件"…"的信息时出错：没有那个文件或目录」（`docs/mygo.md` 第 17 条）。

## ADR-31 「关于」只有帮助菜单里那一张卡片，设置页不再有一段

- **状态**：采纳（2026-11-23）
- **背景**：ADR-30 之后，「关于」在两处：帮助 ▸ 关于 sshterm 的 Modal 卡片（`internal/ui/about.go` 的 `aboutDialog`）与设置页左栏最后一段（`internal/ui/settings.go` 的 `settingsAbout`），后者只有名称、版本与一句标语。2026-11-23 先是要「合并」，用户看过合并后的样子（设置页显示与卡片同一张表）之后改口：「设置里面的关于不要了 只留帮助里面的」。
- **决定**：
  - 设置页只剩四段：`settingsSections = []string{"General", "Panel", "Security", "Advanced"}`，`settingsIcons` 同步四张图；`settingsAbout` 整段删掉，`settingsBody` 的 switch 没有 default 分支。
  - `State.About` 改回**单字段**：`*About`，nil 就是关着（合并期试过 `About`（内容）+ `AboutOpen`（卡片举起）两字段、启动时 `refreshAbout` 预填，设置页删掉之后那个拆分失去理由，一并回退）。
  - `SettingsSectionOf("about")` 落回第一段（General）：`dialog.open about` 另走一支，仍然抬起那张卡片。
  - i18n 删掉 `"About": "关于"`（只有设置页左栏那一条用它），菜单项仍是 `"About sshterm"`。
- **后果**：
  - 「关于」的信息只有一处：更不容易两边说法不一，也少一份要跟着改的界面。
  - 工具 `settings.open` 的 `section` 不再认识 `about`，`docs/api-tools.md` 由 `go run ./cmd/toolsmd -write` 重新生成；`docs_test.go` 会盯着它。
  - 设置页左栏矮了一行，`settingsIcons` 与 `settingsSections` 必须等长（多一张图不会报错，但那张图从此没人用）。

## ADR-32 mygo 换成 KiLiMe 的 fork：终端可以跑在 Windows Terminal 的 ConPTY 上

- **状态**：采纳（2026-11-23）
- **背景**：2026-11-23 用户 (m02184) 要求「ConPTY 采用和 my-go 同款 mygo」。wt-go（`D:\Sou\go\wt-go`）用的不是上游 mygo，而是它自己的 fork：`go.mod` 里 `replace github.com/egoist/mygo => github.com/KiLiMe/mygo v0.9.1-0.20261120123916-d61500dac222`（注释「Our fork of mygo: the console it makes is the ConPTY of Windows Terminal」）。fork 的 `plugins/terminal/internal/pty/conpty_windows.go` 有 `chooseConPTY()`：先看 `MYGO_CONPTY`（`system` 就是强制用系统的），再看 exe 旁边（`EvalSymlinks` 之后）的 `conpty.dll` + `OpenConsole.exe`，都不行才落回 kernel32 的 ConPTY；`conpty()`/`ConPTY()` 之外还导出了 `terminal.ConPTY()` 报 `ConPTYInfo{Path, Reason}`。上游 v0.8.3 只有 kernel32 一条路。
- **决定**：
  - `go.mod` 加同一条 `replace`（带一行注释说明为什么），`require github.com/egoist/mygo v0.8.3` 照 wt-go 的写法留着。
  - 终端那一行改成由 mygo 报：`internal/app/console_windows.go` 的 `terminalConsole()` 读 `terminal.ConPTY()`——有 `Path` 就是「随程序带的 ConPTY」，否则「系统自带的 ConPTY」；`terminalPath()` 给 dll 路径。
  - `ui.About` 加 `Console` 字段，`aboutPath(c, "conpty.dll", a.Console)` 只在非空时画：没带 dll 的发行包不该指一个不存在的文件。
  - **发行包带上它**：`conpty.dll`（119 608 B）、`OpenConsole.exe`（1 089 376 B）与 `ConPTY-LICENSE.txt` 放在 `resources/windows-amd64/conpty/`——mygo 的平台资源目录只随对应平台走，解包后落在 exe 旁的 `conpty\` 里；`internal/app/console_windows.go` 的 `useBundledConPTY()` 在 `Run` 的第一句把 `MYGO_CONPTY` 指向那个目录（mygo 自己只在 exe 正旁边找 `conpty.dll`），环境里已经有人命名的目录或 `system` 时一概不碰。
- **后果**：
  - `mygo.Version` 变成 `0.10.0`，构建输出是「MyGo!!!!! v0.10.0 build」，二进制 16.67 MB（v0.8.3 时 16.01 MB）。
  - fork 与上游 API 兼容：`go build ./...`、`go vet ./...`、`go test ./...` 全部不改一行即通过（ui/app/i18n/store/session/layout 都是绿的）。
  - 发行包里现在带着这对文件（1.2 MB，来自 `Microsoft.Windows.Console.ConPTY` 1.25.260930003，`conpty.dll` 的 sha256 是 `feeef341…805a`，与 wt-go 的 `scripts/conpty.json` 一致），所以卡片的「终端」写「随程序带的 ConPTY」，并多一行 `conpty.dll` 的路径；把那个目录删掉就退回系统的 ConPTY，卡片跟着改口。`mygo.json` 的 `resources` 不用改：平台的资源目录总是随包走。
  - 实测：`-mcp` 起窗后 `sessions.open` 开本地 shell，`sessions.read` 读到 `PowerShell 7.6.8` 的提示符——终端确实建在这个 dll 上。
  - `MYGO_CONPTY` 生效：设成某个目录就用那里的 dll，设成 `system` 就强制用系统的——出问题时这是第一条要问的。
  - `go.sum` 多出 fork 的哈希与 `purego` 等间接依赖；换回上游只需删掉那行 `replace`。
  - fork 的钉子跟着上游走：2026-11-23 从 `v0.9.1-0.20261120123916-d61500dac222` 换到 `v0.9.1-0.20261123021119-82236d8a91f1`（`my-go-custom` 的 HEAD，`git describe` 是 `v0.9.0-330-g82236d8`，merge 了上游 `egoist:main`）。`root`/`ui`/`plugins/terminal` 在这一段里导出符号只增不减（`-0 +0`），所以源码一行没改：`gofmt`/`go vet`/`go test -race ./...`/`scripts/build.sh` 全绿，`-capture` 的截图与升级前逐字节相同（md5 `a1e7560bd249760a4d263aa7c8216ab0`），`mygo.Version` 仍是 `0.10.0`。下次怎么升见 `docs/mygo.md` 第 14 条。
  - 发布流程（`.github/workflows/ci.yml` 的 `portable (windows)`）断言 zip 里有 `conpty/conpty.dll`、`conpty/OpenConsole.exe`、`conpty/ConPTY-LICENSE.txt`：少一个也照样能跑，只是跑在系统的 ConPTY 上——没人会发现，直到某个 bug report。

## ADR-33 便携版就是 exe 旁边有个 data 目录

**背景**：数据一直是 `os.UserConfigDir()/sshterm`（`%APPDATA%\sshterm`），出处只有 `internal/store/file.go` 的 `DataDir()`。用户先说「本地构建默认是便携」，在两个方案里选了标记式：不要静默迁移已有数据，也不要「主机全没了」。

**决定**：
- `DataDir()` 先看 `portableDir()`：exe 所在目录（`os.Executable()` 再 `EvalSymlinks`，从链接启动也算同一份）里有 `data` 目录就返回它，否则仍是 `UserConfigDir()/sshterm`。「那个目录在、而且是个目录」就是全部判断（wt-go 的 `internal/sys/paths.go` 也这么判）；一个叫 `data` 的**文件**不算。
- `store.Portable()` 给界面用：关于卡片多一行 `运行方式：便携版／安装版`（`ui.About.Portable`，`internal/app/about.go` 用 `store.Portable()` 填）。
- `scripts/build.ps1` 本地构建完在 exe 旁建一个空的 `data\`，所以本地产物默认就是便携的；发布 zip 不加。

**后果**：
- 旧数据不搬：`%APPDATA%\sshterm` 里的东西只有在「exe 旁没有 data」时才被读到，而发布 zip 里没有 `data\`，所以升级的人不受影响；本地 `build/windows-amd64/data/` 是另一份干净档案。
- 便携版连日志一起走：`internal/app/log.go` 的 `logFolder()` 是「设置文件所在目录下的 logs」，数据目录换了它跟着换（`data\logs`）。
- 保管库仍是 DPAPI 按用户加密：文件夹拷到另一台机器，主机与设置都在，保管库要重新输密码。
- 判断只在这一处：`settings.json`、`hosts.json`、`snippets.json`、`triggers.json`、`history.json`、`vault`、`logs` 全在 `DataDir()` 下，没有第二处写 `%APPDATA%`。
- 测试里 `exeDir` 是可换变量（`internal/store/portable_test.go` 换掉它，在临时目录里放 `data`），否则「exe 旁有没有 data」会让 `TestPaths` 随构建目录变化。
- 当时只算了 sshterm 自己写的文件：mygo 自己的 `locale`、`window-state.json`、`logs/crash.log` 仍落在 `UserConfigDir()/sshterm`，也就是「便携版」在别的机器上会丢语言与窗口位置。ADR-41 补上。
- `scripts/build.sh --install` 装到 `~/.local/opt/sshterm` 的那份**不建** `data/`，所以它落回安装版、设置仍在 `~/.config/sshterm`（ADR-64）。

## ADR-34 隧道跑在自己的链接上，入口是标题栏那颗按钮

**状态**：采纳（2026-11-23）

**背景**：用户贴了 WindTerm 的隧道对话框（类型/会话/监听端口/目标主机/目标端口/仅接受本地连接/启动时自动打开/「对话框关闭后将刷新隧道」）和它菜单条右侧那颗隧道按钮，说「把隧道功能做出来并保持独立链接」，随后答「标题栏按钮 「网络」面板不保留」。原来隧道以 `*session.Session` 为键（`a.forwards`），关标签隧道就断、没标签就开不了，第八个面板视图「网络」也只在这些会话上说话，主机没连接时只能写「无会话」。

**决定**：
- 隧道跑在**自己的链接**上：`internal/app/link.go` 的 `link` 是「这台主机上几条隧道共用的那一条 SSH」，`a.links` 以 host id 为键。第一条隧道启动时 `dialLink` 用 `dialClient(dialConfig(cfg))` 拨一条不占标签的连接（不是 `dial`——那会再开一个 shell 会话），把 `wanted` 里的隧道逐个 `openOn`；最后一条停掉时 `closeLink` 连带关掉 client 与 jump。`dialConfig`（`internal/app/ssh.go`）就是 `dial` 开头那三步：`sshConfig(cfg)` 读 ~/.ssh/config 的别名/端口/用户/密钥、端口缺省 22、用户缺省当前用户——少了它，主机没写端口就会拨到 `:0`，隧道行只能写「连不上这台主机」。
- `forwarder` 的事实用 `a.links` 承载，`openForwards`/`sameForward`/`startForward`/`stopForward`/`stopForwards`/`pruneForwards` 删掉：不再有「按主机配置对齐会话」这件事，`StartTunnel` 直接开、`StopTunnel` 直接关。会话开、重连、关标签都不再碰隧道。
- 入口搬到标题栏：`menuBar` 右侧一颗 `iconRoute` 按钮（`TunnelsRunning` 时亮着），抬起 `internal/ui/tunnelsdialog.go` 的卡片；「网络」面板与 `ViewNetwork` 删除（面板视图回到七个），左侧菜单、命令面板、`viewNames` 一并去掉，`ui.Tunnel.Session` 改名 `Linked`。
- `auto` 的意思从「随会话打开」变成「随程序启动打开」：`openAutoTunnels()` 在 `up()` 里跑一次。
- 接口跟着改：`forwardState` 的键 `session` → `host`；`forwards.start` 不再要求主机已连接，链接没拨好时回 `{"state": "dialing"}`；`forwards.list` 遍历 `a.links`；链接拨不上写 `E_NO_LINK`。

**后果**：
- 隧道与标签彻底无关：没有标签也能开，关掉标签隧道还在，重连也不会碰它——用户要自己点 Stop。
- 每条主机最多一条隧道链接（不分协议、不弹密码框）：保管库锁着时拿不到密码，链接会拨失败并写 `E_NO_LINK`；跳板机复用 `dialClient` 的 `jump`。
- 链接不占标签，所以它的失败只能写在隧道行上和日志里（`log.Printf`），没有终端可以写红字。
- 「刷新隧道」这件事没了：以前改配置靠 `resyncForwards` 推给会话，现在保存后由 `startIfAsked` 决定要不要就地开。
- 卡片是一次性入口（没有 `+` 常驻在坞里）：隧道再多也不占面板宽度，代价是要多点一次按钮。

## ADR-35 第三条坞在页面下方，入口是标题栏的「窗格」按钮

**状态**：采纳（2026-11-23）

**背景**：用户先说「新增第三条坞」，再把标题栏那颗按钮的下拉说清：「这个做出来」——左侧窗格 / 右侧窗格 / 底部窗格。ADR-20 把图标栏删掉之后，视图的开关只剩菜单条「视图 → 面板」的复选框与面板头齿轮；坞本身只有 `DockLeft`/`DockRight` 两条，传输视图挤在左坞里，窗口下方一直是空的（`docs/ui-shell.md` 的「还没做」第 2 条就是它）。

**决定**：
- 坞从两条变三条：`ui.State.DockBottom []pane`（格子结构、权重、标签条与两侧完全一样，`internal/ui/ui.go:311-322`），`dockSides = []string{"left", "right", "bottom"}`（`internal/ui/panels.go:12`），`dockPanes`/`setDockPanes`/`findView`/`syncPanel` 全都走这三值。
- 布局：`docksAndBody` 还是 `Row{ 左坞, 页面, 右坞 }`，中间那格换成 `pageAndBottom`——底部坞有内容时排成 `Column.Grow(1).Shrink(1){ 页面, dockHandle("bottom"), dockStack("bottom") }`（`internal/ui/view.go:141-161`）。**底部坞只吃两侧剩下的宽度**，两侧因此保持整窗高度（2026-11-23 修正：页面那一格显式写成 `Height(窗高 − 菜单行 − 5px 拖柄 − 坞高).Clip()`，因为 `work` 自己 `Fill()`、`Grow/Shrink` 拦不住它按内容高度画，见「后果」）。
- 底部坞横着排：`dockStack` 的 `across := side == "bottom"` 用 `Row`、每格 `MinWidth(dockMinPane)`，`dockSplitter` 是 5px 的竖条 + `CursorResizeEW`。权重还是 `ui.dockWeights` 那一套（键 `bottom:0`，`dockKey`），`dockHeights(keys, room)` 对底部坞的 `room` 是**宽度**：`dockRoom("bottom")` = 窗口宽 − 每条开着的侧坞的宽度 − 它的 5px 拖柄（`internal/ui/view.go:277-288`），所以 `dockRoom` 从无参改成 `dockRoom(side string)`。
- 高度：`DockBHeight`，落 `settings.json` 的 `ui.dockBottomHeight`（`internal/store/settings.go:83`、`internal/app/actions_config.go:78`）；`ResizeDock("bottom", d)` 直接加在高度上（拖柄向上是 `moved = -dy`），夹 120–720，默认 220（`dockBottomHeight`/`dockBottomMin`/`dockBottomMax`，`internal/ui/panels.go:45-46`，`ClampDockHeight`/`DefaultDockHeight` 只是把 `ClampDockWidth("bottom", …)` 包一层）。
- 入口是标题栏右侧那颗「窗格」按钮（`iconButton(c, iconSplitSide, T("Panes"), st.docksPutAway())`，`internal/ui/chrome.go:32`）：下拉 `dockToggles`（`internal/ui/chrome.go:50-54`）三行 Radio，勾态是 `dockShown(side)`；按下走 `toggleDock(side)`（`internal/ui/panels.go:541`）——有内容就整条收起（格子克隆进 `panesPutAway`、`setDockPanes(side, nil)`、`syncPanel(-1, "")`），再点回来原样放回；这轮从没开过的坞用 `dockViewOf(side)`，左→主机、右→会话、底→传输。按钮本身在被收起的坞尚可恢复时显示按下态（`docksPutAway`）。
- 面板齿轮的「移动至 ▸」多一行 `panelDocks` 的 `{"bottom", "Bottom"}`（`internal/ui/panel.go:369-373`），把一格搬到页面下方（`movePane` 已按三值写）。
- 文案进 `internal/i18n/i18n.go`：`Panes`=窗格、`Left pane`=左侧窗格、`Right pane`=右侧窗格、`Bottom pane`=底部窗格。

**后果**：
- **页面不会自己让高度**（2026-11-23 修正，原判断错）：`work` 那一格是 `Fill()`，高度取内容的自然高度，`Grow(1).Shrink(1)` 对它无效——起始页内容 385 时，620 高的窗口里底部坞从 420 开始、要画到 640，尾行「共 N 项」被切在窗口外。现在页面那一格显式 `Height(窗高 − MenuRowHeight − dockHandle − dockHeight).Clip()`（`internal/ui/view.go:151-158`）：坞拿它要的高度，页面不够就裁，和两侧「页面让宽度」同一方向。
- **mygo 的 `Row` 竖向居中、子元素按内容宽**：`Row(c)` 的文档就是「lays its children out from left to right, centered vertically」（`ui/widgets.go:20-22`），而 Row 的子元素不会自己撑满高/宽。底坞的格子是 Row 的子元素，所以两处都要显式：`dockStack` 里 `across` 的格子加 `FillHeight()`（否则标签行、正文、尾行整块飘在坞中间，上面留一条空 surface），`pane()` 的根 `Column` 加 `FillWidth()`（否则标签行与尾行只有正文那么宽：空态那行 145px、齿轮与 ✕ 挤在左边、尾行分隔线也 145px）。侧坞是 `Column` 的子元素（`Column` 横向拉伸），两处都不受影响。
- 验证补了 `internal/ui/dockbottom_test.go` 的 `TestThePaneUnderThePageFillsTheDock`（齿轮在坞顶 +3、尾行在坞脚且不出窗口、齿轮在坞宽 80% 之后、空态字居中）；拿掉上面两处修复它报 `the header sits at 464.5, 64.5 px into a dock that starts at 400`。
- `DockSide(name)`（`internal/ui/ui_names.go:6`）必须认三值，原来只认 `right`/`left`，`"bottom"` 落回 `left`：`dockPanes("bottom")` 于是回 `DockLeft`，底部坞的面板被画进左坞再被收起，同一父下出现两条同 key 的元素，panic `ui: two elements under one parent have the key "dock-handle-bottom", and share one state: give each a key of its own (D:/Sou/go/sshterm/internal/ui/view.go:390)`。现在是依次 `HasPrefix` `right`/`bottom`/`left`。
- mygo 的元素**在创建时就挂到父上**：原来 `dockHandle`/`dockSplitter` 先建一个元素、给 bottom 再整个建第二个丢掉第一个，两次都调 `.Key(...)` 就成了两条同 key 的兄弟（同一个 panic）。现在一律 `var h myui.Element; if across {…} else {…}` 各建一次，最后单独 `.Key()` 一次；`dockStack` 里的格子本来就是这个写法。
- 底部坞与两侧共用权重与保存格式：`store.UI.DockWeights` 的键从 `left:*`/`right:*` 扩到 `bottom:*`，旧设置照读（没有 `bottom:*` 就当等分）；`RestoreDocks(left, right, bottom [][]string)` 多一个参数（`internal/app/run.go:124`、`internal/ui/pane_test.go` 的调用点都改了）。
- 传输视图不再只有左坞一个去处：`panelDocks` 里能搬到页面下方，但**它不是 NyaTerm 那条「底部面板带」**（默认 120/180、夹 36–520、常驻、装快捷命令）——那一条仍是 `docs/ui-shell.md` 的未做项；这里做出来的是第三条坞，退出/回来/拖大小/拆格全部和两侧一样。
- 验证：`internal/ui/dockbottom_test.go` 五个用例（菜单三行与顺序、点掉再点回来还是原来的格子、从没开过的坞显示传输、拖页面与底部坞之间的 5px 拖柄要 `ResizeDock("bottom", 60)` 并在松手后落盘、底部两格之间 5px 竖拖柄把宽度折成 `bottom:0` 的权重）、`internal/ui/dock_test.go` 的 `TestTheBottomDockMeasuresTheWidthTheSidesLeave`；`go vet ./...`、`go test ./...` 全绿（266 个测试、54 个测试文件）。

## ADR-36 测试用一条队列假装窗口线程，链接的状态不加锁

**状态**：采纳（2026-11-23）

**背景**：ubuntu 的 CI（`.github/workflows/ci.yml:54`，`go test -race -count=1 ./...`）在 `internal/app` 上一直是红的，而本地不带 `-race` 时看不出来。`internal/app/link.go:31-33` 写着「链接的状态在 UI 线程上」，真窗口靠 `Do` → `Win.Update` 把回调搬到窗口线程，这才成立；测试里没有窗口，`internal/app/app.go` 的 `Do` 走 `a.Win == nil` 那条、就地执行回调，于是 `dialLink` 在拨号的 goroutine 上写 `l.why`（`link.go:163`、`:168` 的 `fmt.Errorf`）与测试主 goroutine 在 `syncTunnels` 里读 `link.why`（`tunnels.go:50`、`:54`）撞车——`TestATunnelDialsItsOwnLink`、`TestATunnelCarriesConnectionsWithoutATab` 两条都被 race detector 抓住。另一条路是给 `link` 的字段加锁，但那正好与那三行注释的不变量相反，还要改 `docs/architecture.md` 与 ADR-34 的「后果」。

**决定**：
- `App` 多一个 `uiQueue chan func()`（`internal/app/app.go`，运行时为 nil）：`Do` 在 `Win == nil` 且队列不为 nil 时把回调投进去，其余情况（有窗口 → `Win.Update`；无窗口也没有队列 → 就地跑，第一帧仍在 `NewWindow` 里执行）不变。
- 测试侧帮手 `uiThread(a) func()`（`internal/app/uithread_test.go`，25 行）挂一条缓冲 64 的队列，返回排空函数 `pump`：测试在「窗口要画下一帧」的位置调它，回调就在测试自己的 goroutine 上跑，跟窗口里一样只有一条线程碰链接。

**后果**：
- `go test -race ./...` 全绿；两条隧道用例 `-count=5` 连跑 9.28s 也是绿的。生产路径没变，`link` 不加锁，`link.go` 的不变量照旧。
- 以后新写会经 `Do` 改状态的测试，照抄 `tunnels_test.go` 的写法：`pump := uiThread(a)`，读状态前 `pump()`。测试不排空时拨号 goroutine 会堵在 `Do` 上（队列 64），用例的 20s deadline 会把它变成红，不会静默通过。
- `uiQueue` 是测试的替身，运行期不要赋值：真窗口只有 `Win.Update` 一条路。
- 顺带把 ADR-35 漏在索引表外的行补上（ADR-35 的正文早就在）。

## ADR-37 本地终端有哪些壳由这台机器给出，Windows 与 POSIX 各一份

**状态**：采纳（2026-11-23）

**背景**：`seedShellHosts`（`internal/app/startup.go`）第一次运行时往 `hosts.json` 写死三台壳主机：`Local shell`、`cmd`（`cmd.exe`）、`powershell`（`powershell.exe`），`shellCommand` 也只认这两个名字。这在 Linux 上是三行点了没反应的行：`cmd.exe` 不存在，`$SHELL` 是 `zsh` 的人看到的第一个终端列表里没有自己的壳。wt-go 那边把这层放在 `internal/sys/shell_{other,windows}.go` 的 `Discover()`（读 `/etc/shells`、按 PATH 过滤、`$SHELL` 排第一、`/bin/sh` 兜底），这就是参照的形状。

**决定**：
- 一台机器上有哪些壳由平台文件回答，签名统一为 `discoverShells() []localShell`（`localShell{Name, Command}`，`internal/app/shells.go:5-19`）：`shells_other.go`（`//go:build !windows`）读 `$SHELL` 与 `/etc/shells`，用 `runnable` 白名单滤掉 `git-shell`/`rbash`/`systemd-home-fallback-shell` 这类「能当登录壳、不能开终端」的程序，按程序名去重，最后补 `/bin/sh`；`shells_windows.go` 不改行为，仍旧给 `cmd.exe` 与 `powershell.exe` 两行。〔ADR-63 把 Windows 这一半也改成探测：`pwsh.exe` → `powershell.exe` → `cmd.exe`，查不到的不写行〕
- 纯函数 `discover(envShell, readFile, lookPath)` 收三个答案，测试用假的 `/etc/shells` 与假的安装表（`internal/app/shells_other_test.go`，5 个用例）。
- `seedShellHosts` 只写 `Local shell` + `discoverShells()` 的结果，顺序是「本机的壳 → 文件里的 → `/bin/sh`」，`Local shell` 那一行没有 `Command`（跟会话设置走）。〔`Local shell` 那一行已于 ADR-42 去掉〕
- `shellCommand(name)` 不再写死 `cmd.exe`/`powershell.exe`：先 `exec.LookPath`，找不到就用原样的名字，空名字留空（= 交给终端插件起登录壳）。

**后果**：
- Linux 上第一次运行写进 `hosts.json` 的是 `Local shell`、`zsh`、`sh`、`bash`（本机 `$SHELL=/usr/bin/zsh`，`/etc/shells` 里 `rbash`/`git-shell`/`fallback-shell` 被滤掉，`/bin/sh` 与 `/usr/bin/sh` 合成一行）；点开 `shell:zsh` 真能起一个 zsh（`sessions.read` 读回 `~ ❯`）。
- 已经写过 `hosts.json` 的机器不会重写：`seedShellHosts` 见到任何 `protocol: "shell"` 的行就整体不动（这是「删掉的终端别自己长回来」那条），所以老 Windows 用户升级后不会多出一堆行，Linux 用户已经跑过一次的要删掉 `cmd`/`powershell` 两行再重启才会重新播种。
- Windows 侧行为完全没变（同样的两行、同样的 `cmd.exe`/`powershell.exe`），`GOOS=windows go build ./...` 与 `GOOS=darwin` 都过。〔已由 ADR-63 推翻：Windows 现在也按 PATH 探测，装了 PowerShell 7 的机器种出 `pwsh` 那一行〕
- `shellCommand` 现在把名字解析成绝对路径再交给终端插件，Windows 上 `cmd` 会变成 `C:\Windows\system32\cmd.exe`；名字在 PATH 上找不到时按原样交给插件（会在终端里报错，比静默换成用户的壳更诚实）。
- 注释里的 `"cmd"`/`"powershell"` 改成「这台机器有的壳」（`internal/store/config.go:27-28`、`internal/ui/ui.go:37`、`internal/app/conn.go:55-58`、`internal/session/session.go:109`）。

## ADR-38 Linux 上把 fontconfig 的亚像素关掉，文字才不被染成淡绿

**状态**：采纳（2026-11-23）

**背景**：mygo 先把字形按灰度栅格化，只有通道不一致的字形才当彩色字形自己上色；cairo 1.17.8 之前，只要 fontconfig 匹配到的字体带亚像素顺序，cairo 就按亚像素栅格化，于是每个字形都是「白 + 绿 alpha」，浅色填充与 tooltip 上几乎读不出来。wt-go 在 `internal/sys/textcolor_linux.go` 用 purego 直接调 fontconfig 的 `FcConfigParseAndLoadFromMemory` 追加一条 `rgba=none` 规则解决，理由是「没有 fontconfig 就没什么可改的」（它随 mygo 加载的 GTK 一起来）。

**决定**：`internal/app/textcolor_linux.go` 移植同一段（`textColorRules` + `fixTextColor()`，purego 取 `FcConfigGetCurrent`/`FcConfigParseAndLoadFromMemory`，规则追加在后所以盖过系统的），`textcolor_other.go`（`//go:build !linux`）返回 true。调用点在 `Run` 的 `mygo.App.WhenReady` 里、`a.up(o)` 之前（`internal/app/run.go:52-58`）：第一帧排版之前不调，已经画出来的字形就还是错的。

**后果**：
- `github.com/ebitengine/purego` 从间接依赖变成直接依赖（`go.mod:6`，版本不变 v0.11.1，无新模块下载）。
- 调不到 fontconfig（字库不同、GTK 没带）时 `fixTextColor` 返回 false，只写一行 log：`text: no fontconfig to fix, glyphs keep the color cairo gives them`，不挡启动。
- 本机（cairo 已够新、`ui.capture` 出来的图）文字本来就是灰白的，这个补丁在这台机器上是空转；它是给 wt-go 踩过的那些发行版兜底。
- 只用 `-capture` 跑不出差异，验证要走真窗口：换到 cairo < 1.17.8 的机器上看 tooltip 与浅色填充上的文字是否还是灰白。

## ADR-39 高级页给一颗「重新探测」，只加新壳、不动已有的行

**状态**：采纳（2026-11-23）

**背景**：`hosts.json` 只在第一次运行时写一次（ADR-37），之后 `seedShellHosts` 见到任何 `protocol:"shell"` 的行就整体不动。于是 `sudo apt install zsh` 之后面板里没有 `zsh`，也没有任何入口：只能删掉那一行壳主机、重启，或者手写 JSON。wt-go 在设置页「高级」里有这颗按钮（`internal/ui/advanced.go` 的 `AskAdvanced(AskRediscover)` → `internal/app/advanced.go` 的 `a.rediscover()` → `adoptAgain`：消失的壳标 `Hidden`、命令改写成新路径、缺的补上）。sshterm 照它的位置和措辞做，机制按自己的模型收窄。

**决定**：
- `App.RediscoverShells() (found, added int)`（`internal/app/actions.go:56-70`）：`discoverShells()` 取这台机器的壳，交给纯函数 `adoptShells(hosts, shells)`（`internal/app/shells.go:27-52`），`added > 0` 时才 `saveHosts`（`added == 0` 一个字节都不写），返回「机器上有几个」与「新增几个」给卡片说。
- **按程序名认同一个壳**：`shellName(h.Command) == sh.Name`（`/usr/bin/zsh` 与 `/bin/zsh` 都是 `zsh`），所以用户改过名字的行不会被重复添加；`Command` 为空的那行（`Local shell`，跟会话设置走）不参与匹配。
- **只加，不搬**：只 append 缺的行（`Name`=壳名、`Command`=路径、`Group`="Shell"、`Protocol`="shell"），已有行的 `Command`/`Args`/`Dir`/`Group`/`Name` 一个都不改。理由是 `store.Host` 没有 `Discovered` 标记，分不清「播种写的」和「用户改过的」，改写就是在赌。
- 界面：`settingsAdvanced` 的第一张卡「壳」（`internal/ui/settings.go:344-370`），按钮「重新探测」不弹确认（只增不减），点完把那行说明换成结果：`This machine has %d shells: %d added.` / `This machine has %d shells, none new.`，存在 `State.ProbeNote`，关设置页时清掉。

**后果**：
- 与 wt-go 的差别（有意）：**消失的壳留在面板里**（点了在终端里报错，比删掉用户可能改过名的行诚实），**路径变了不改写**（`shellCommand` 会 `exec.LookPath` 再兜一层）。要 wt-go 那两种行为，得先给 `store.Host` 加 `discovered`/`hidden` 两个字段，那是另一件决定。
- 新增的行只在 `Shell` 组、名字是程序名：与播种那批一模一样，所以再点一次不会有变化。
- 测试：`internal/app/shells_other_test.go` 的 `TestAdoptingAShellThatIsNotThereYet`/`TestAdoptingAShellByTheProgramItRuns`/`TestAdoptingNothingWhenTheMachineHasNothingNew`；`internal/app/startup_test.go` 的 `TestRediscoveringTheShellsWritesWhatIsNew`（`XDG_CONFIG_HOME` 指向 `t.TempDir()`，真写 `hosts.json` 再读回，第二次探测 `added == 0`）；`internal/ui/settings_ui_test.go` 的 `TestTheProbeButtonSaysWhatItFound`（点按钮 → `idle.RediscoverShells` 被调 → 卡片换成结果那句话，两句话各验一次）。
- `TestTheAdvancedSectionShowsWhereTheFilesAre` 的测试窗口从 620 高改成 760：新卡片把「重置」挤到页脚下面，`ClickAt` 点不到（`tt.HasText("Delete settings.json and start again? …")` 报红）。

## ADR-40 发现来的行记 `discovered`/`hidden`：换路径就改写，壳没了就收起来

**状态**：采纳（2026-11-23）

**背景**：ADR-39 的探测只加不改，理由是 `store.Host` 分不清「播种写的行」和「用户改过的行」。后果是：卸载一个壳之后那一行永远留在面板里，点开必失败；`/usr/bin/zsh` 挪到 `/usr/local/bin/zsh` 之后行里还是旧路径。wt-go 的 `adoptAgain`（`/home/user/Sou/wt-go/internal/app/advanced.go:156-186`）把这两件事都做了，靠的是 `Profile.Discovered`/`Hidden` 两个字段。但 wt-go 有「设置 → 配置文件」那一页列出隐藏的项，sshterm 没有：只藏不给入口，行就变成写进 JSON 却谁也看不见的东西。

**决定**：
- `store.Host` 加两个字段（`internal/store/config.go:30-37`）：`Discovered bool json:"discovered,omitempty"`（这行是窗口从机器上找出来的，不是人建的）与 `Hidden bool json:"hidden,omitempty"`（面板不再列出这一行）。加方法 `func (h Host) Gone() bool { return h.Discovered && h.Hidden }`（`internal/store/config.go:226-230`），「壳没了的行」全仓只此一个定义。
- 播种（`internal/app/startup.go:17-42`）给三台以上的壳行 `Discovered: true`；不带程序的 `Local shell` **不带** —— 它不是机器点名的壳（跟会话设置走），带上的话第一次探测就会把它藏起来。〔这行已于 ADR-42 不再播种；旧文件里的那一行不带 `discovered`，探测照样不动它〕
- `adoptShells`（`internal/app/shells.go:49-92`）返回 `shellAdopt{Added, Moved, Hidden, Unhidden}`，语义照 wt-go：`discovered` 的行跟随机器 —— 程序名对得上就取探到的路径（`Moved`）、原本藏着的放回来（`Unhidden`）、探不到就藏起来（`Hidden`，**不删**）；不是 `discovered` 的行**一个字节都不动**，哪怕它跑的是同一个壳（可能是用户改过名、带参数和目录的行）。新壳照旧 append 到末尾、`Discovered: true`。
- 面板不列 `Hidden` 的行：`hostsOnQuery`（`internal/ui/ui_hosts.go:31-39`）的第一条就是 `if h.Hidden { continue }`，所以藏起来的行不必等下一次探测就从面板消失。
- 藏起来的行由「壳」卡片第二行处理：`internal/ui/settings.go` 的 `goneShells`（按 `Host.Gone()` 收名字、排序）算出有几个、叫什么，标题 `有 N 个壳这台机器上已经没有了`，说明里列出名字，按钮「删掉这些行」调 `App.ForgetGoneShells() (dropped int)`（`internal/app/actions.go:79-96`）：只删 `Gone()` 的行，写完 `hosts.json` 才返回；`dropped == 0` 时不写文件。没有藏着的行时这一行整行不出现。
- `RediscoverShells` 现在按 `shellAdopt.changed()`（`Added+Moved+Hidden+Unhidden` 有值）写文件，不再只看 `Added`；并调 `InvalidateHosts()`，因为 `HostsIn` 的缓存键只看 `len(Hosts)` 与 `hostsSeq`，改 `Hidden` 不改长度。

**后果**：
- 与 wt-go 一致的三件事：换路径改写、壳没了收起来、装回来放回去。不一致的一件：wt-go 把隐藏的项留在「配置文件」页里可删，sshterm 把入口放在同一张「壳」卡片上（`删掉这些行`），一次把全部 `Gone()` 的行删掉，不做逐行勾选。
- 用户自己建的行（含改过名的壳行）永远不会被自动藏起来或改写，所以「重命名 + 自带参数」这种用法不受影响；反之，一个用户建的 `zsh` 行会让 `zsh` 的发现行不再生成（按程序名认，ADR-39 的规则不变）。
- `hidden` 只由探测写；手改 JSON 写 `"hidden": true` 的面板照样不列，但 `Gone()` 为假，所以「删掉这些行」不会碰它（`discovered` 还缺着）。
- 测试：`internal/app/shells_other_test.go` 的 `TestAdoptingAShellThatIsNotThereYet`（新增 + 改路径）、`TestAUserRowIsNotAdopted`、`TestAShellThatIsGoneIsHiddenNotDeleted`（藏起来、再探一次不变、装回来连路径一起放回来）；`internal/app/startup_test.go` 的 `TestTheLocalTerminalsAreSeededOnce`（壳行 `discovered`、`Local shell` 不是）、`TestRediscoveringHidesAShellThisMachineNoLongerHas`（真写 `hosts.json`，`ForgetGoneShells` 只删那一行，第二次 `dropped == 0`）；`internal/ui/hosts_cache_test.go` 的 `TestThePanelSkipsAShellThisMachineNoLongerHas`；`internal/ui/settings_ui_test.go` 的 `TestTheGoneShellsRowSaysWhichAndDeletesThem` 与 `TestNoGoneRowWithoutGoneShells`。
- 实拍（`tmp_shot/gone.js` 那套脚本，手写一行 `discovered+hidden` 的 `tssh`）：面板列 bash/fish/Local shell/sh/zsh 五行，`tssh` 不在；卡片显示 `有 1 个壳这台机器上已经没有了`，说明里点名 `tssh`。

## ADR-41 便携版连 mygo 自己的 locale 与窗口位置一起带走

**状态**：采纳（2026-11-23）

**背景**：ADR-33 的判定只看 sshterm 自己的文件。实测（exe 旁放 `data/`，`HOME`/`XDG_*` 指到临时目录，开设置页、截图一次、改主题后退出）发现 `$XDG_CONFIG_HOME/sshterm/` 下仍然出现三样：`locale`（`zh-Hans`）、`window-state.json`（窗口位置尺寸 `1000×620`）、空的 `logs/crash.log`。它们来自 mygo 的 `PathUserData`/`PathLogs`（`go/pkg/mod/github.com/egoist/mygo@v0.9.2/paths.go:80-105` 的 `defaultPath`：`UserConfigDir()/App.Name()`），与 `store.DataDir()` 无关。后果是「把文件夹拷到另一台机器就带着全部档案」这句话不成立：语言和窗口位置留在被插过的机器上。

**决定**：
- `internal/app/run.go` 的 `setMygoPaths(dir, set)`（`internal/app/run.go:23-30`）把 mygo 的两处指到便携数据目录：`PathUserData` → `DataDir()` 本身，`PathLogs` → `DataDir()/logs`；`dir == ""` 表示不是便携版，一个都不动。
- `Run` 的第一件事（`internal/app/run.go:50-65`）判 `store.Portable()` 再调它，位置在 `mygo.App.RequestSingleInstanceLock()` **之前**：单实例锁的文件也落在 `PathUserData` 里。
- `scripts/build.sh` 构建完照样在 exe 旁建一个空的 `data/`（与 `scripts/build.ps1` 同一件事），所以 Linux、Windows 的本地产物都直接是便携版。
- 两个脚本都得先把它挪开再编：`go tool mygo build` 会清空 `build/<os>-<arch>/`，否则重编一次就把本地档案（设置、主机、语言、窗口位置）删了。`scripts/build.sh:186-214` 在构建前把 `data/` 移到 `mktemp -d`，`trap … EXIT` 里挪回（构建失败也挪回），本来没有就构完建一个空的；`scripts/build.ps1:96-119` 同一套，用 `Move-Item` 与 `%TEMP%` 下的暂存目录。`--clean`/`-Clean` 先删整个 `build/`，那是要一份新档案的意思，挪不开也理所当然。

**后果**：
- 便携版实测：`app/data/` 里有 `hosts.json`、`locale`、`settings.json`、`window-state.json`、`workspace.json`，`$XDG_CONFIG_HOME`、`$XDG_CACHE_HOME`、`$HOME` 三个目录跑完仍是空的（只剩 Mesa 自己写的 `mesa_shader_cache`，那是显卡驱动的缓存，不归我们管）。
- 安装版不变：没有 `data/` 时 `setMygoPaths` 什么都不做，`~/.config/sshterm/` 里照旧出现 `locale`、`window-state.json`、`logs/crash.log` 与那三个 JSON。
- 仍有两个例外，`docs/usage.md` 里如实写着：`~/.ssh/known_hosts` 与 ssh 共用（有意，不搬），以及上面那个 GPU 缓存目录。
- `logs` 只给 mygo 自己的 `PathLogs`；sshterm 的会话日志仍由 `internal/app/log.go` 的 `logFolder()` 决定，便携时同样是 `data/logs`，两处一致。
- 实拍（重编一次）：`build/linux-amd64/data/marker.txt` 在 `./scripts/build.sh` 之后仍在；`GOFLAGS=-invalidflag ./scripts/build.sh` 编译失败之后也仍在；删掉 `data/` 再编则得到空目录。
- 测试：`internal/app/portable_test.go` 的 `TestAPortableCopyKeepsMygosFilesWithTheRest`（两次 `SetPath`，`PathUserData` 是数据目录本身、`PathLogs` 是它下面的 `logs`）、`TestAnInstalledCopyLeavesMygoAlone`（`dir == ""` 一次都不调）。

## ADR-42 本地终端不再是面板里的一行，跟会话设置走

**状态**：采纳（2026-11-24）

**背景**：ADR-37 播种时写了 `Local shell`（`Command` 空）加上探测到的壳。这一行的用处只有一个：跑会话设置里的程序，没有就用 `$SHELL`。wt-go 没有这一行 —— `profile.Resolve`（`/home/user/Sou/wt-go/internal/profile/profile.go:82-125`）的列表只有探测到的壳，加上设置里没被匹配的 profile；「新标签页跑什么」是 `profile.Default(profiles, settings.DefaultProfile, device)`（同文件 `141-155`），`device` 是 `Device(found)`（`157-172`）＝找到的第一个壳，一个壳都没有时返回零值 `Profile`，`CommandLine()` 给 nil，交给终端插件自己起登录壳。sshterm 这一行与探测结果重复：本机 `$SHELL=/usr/bin/zsh`，`Local shell` 与 `zsh` 跑同一个程序；而且它在面板里按名字排序落在 `bash` 与 `sh` 之间，读不出「默认终端」的意思。

**决定**：
- `seedShellHosts`（`internal/app/startup.go:17-42`）只写 `discoverShells()` 的结果，每行都带程序名与 `Discovered: true`；不再写 `Command` 为空的 `Local shell`。
- 「本地终端」这个 tab 由窗口自己开：`Act.OpenLocal` → `startLocal`（`internal/app/conn.go:38-41`）用内存里的 `store.Host{Name: "Local shell"}`，程序与目录由 `localOptions()`（`conn.go:44-53`）从「会话设置」取，没有就用 `defaultShell()`（`conn.go:162-178`：非 Windows 读 `$SHELL`，Windows 依次试 `pwsh.exe`/`powershell.exe`/`%COMSPEC%`/`cmd.exe`）。入口仍是三处：快速开始卡的「本地终端」、命令面板的 `Local shell`、`启动 → 默认终端`。
- 已有的 `hosts.json` 不重写（ADR-37 那条「见到任何 `protocol: "shell"` 的行就整体不动」），旧文件里的 `Local shell` 行留在原地；`shellHostOptions`（`conn.go:89-104`）的空程序分支保留，它照旧跑会话设置里的程序。
- 探测不受影响：`adoptShells` 跳过的仍是「不带 `Discovered` 或没有程序」的行（`internal/app/shells.go:63-67`）。

**后果**：
- 新装时 `hosts.json` 的 Shell 组只有 `zsh`、`sh`、`bash` 三行（本机），面板 Shell 组三项，不再有第四行。
- 实测（`tmp_shot/adr42.sh`，配置目录隔离，二进制拷出 `build/` 免得被 `data/` 影响）：新装 `hosts.list` 的 Shell 组是 `[zsh sh bash]`；`sessions.open {"id":"local"}` 仍开出一个 tab（`profile: "local"`、`title: 本地终端`、`state: 已连接`）。手写一份含 `Local shell` 行的 `hosts.json` 再启动，面板是 `Local shell`、`sh`、`zsh` 三行，文件没被改写（`tmp_shot/adr42-legacy.png`）。
- 老用户的那一行不会自己消失，也不带 `discovered`，所以「删掉这些行」删不到它 —— 要它走只能手动删。这是不重写文件的代价，与 ADR-37 一致。
- 默认本地终端的标签和窗口标题沿用 wt-go 的命名优先级。手动改名优先，其次是有效的程序标题，最后回退到实际启动的程序名。`local` 仍用于工作区恢复和控制接口。
- 会话设置里改程序（`Settings.Session.Program`）时，改的正是 `OpenLocal` 跑的东西，与 wt-go 的 `defaultProfile` 同义；差别只在 wt-go 把它写成一个设置项，sshterm 放在连接表单的「会话设置」里。
- 测试：`internal/app/startup_test.go` 的 `TestTheLocalTerminalsAreSeededOnce` 改成断言「播下的行数 == 探测到的壳数，每行都有程序、都带 `discovered`」；`internal/app/shells_other_test.go` 里带 `Local shell` 的 fixture 保留，当作「旧版本写的行」。总数仍是 284。

## ADR-43 窗口默认什么都不开、断线默认不自动重拨

**状态**：采纳（2026-11-24）

**背景**：两个「没写就等于要」的默认值都是往「自己动起来」的方向偏的：`StartupMode()`（`internal/store/settings.go:123-130`）对没写的 `startup` 回答 `last`，`ReconnectOn()`（同文件 `105-110`）对 `reconnect` 为 `nil` 回答 `true`。后果：装好第一次启动就重开上一次的 tab（并且按 workspace 恢复窗格，等于一开窗就拨号）；断线后窗口自己重拨三次，用户看到的是一个正在打字却被重建的终端。用户按界面要求把这两项改成「无会话」＋「自动重连」不勾，那就不该只是改一次界面，而是改默认值本身。

**决定**：
- `StartupMode()` 对没写的值回答 `StartupNone`（`internal/store/settings.go:123-130`），乱写的值同样回 `none`；`StartupLast`/`StartupShell` 仍要显式选。
- `ReconnectOn()` 对 `nil` 回答 `false`（`internal/store/settings.go:105-110`）；`Reconnect` 保持 `*bool`，因为「没写」（关）与「写了 false」（也是关）在界面上同义，但指针区分出了「文件没提这件事」，将来要换默认值时不必猜。
- 界面不动：`internal/ui/settings.go:185-210` 的两张卡照旧，勾选框与单选钮从 `Settings` 读值。
- 手动「重新连接」（提示条、tab 菜单、命令面板）不受影响，`redial` 的三次退避照旧（`internal/app/redial.go:52-70` 的 `dropped` 先看 `ReconnectOn()`）。

**后果**：
- 新装、以及 `settings.json` 里没有 `startup`/`reconnect` 的老文件：打开是一个空窗口，断线后 tab 留 `✕` 与提示条等手动重连。
- 老用户如果之前靠默认值在享受「重开上次会话」，升级后会变成空窗口 —— 这是这次要的语义，`上次会话` 在设置里点一下即可恢复；`docs/usage.md` 写明默认值与怎么改。
- 隧道、SFTP、串口、telnet 都不进重连（原有规则），所以这次变化只影响 SSH 与本地 shell 的 tab 是否被自动重拨。
- 测试：`internal/store/store_test.go` 的 `TestStartupMode` 改成「`""` 与乱写都读成 `none`」，新增 `TestReconnectIsOffUnlessAsked`（`nil`/`false` 关、`true` 开）。总数 284 → 285。

## ADR-44 窗口底下加一条 24 高的状态栏

**状态**：采纳（2026-11-24）

**背景**：`docs/ui-shell.md` 原先写着「没有全局底部状态栏」，理由是 NyaTerm 也没有，状态字散在终端空态头行、面板头胶囊与面板尾行统计里。用户贴 WindTerm 的整窗截图（2026-11-24）说「当前界面还差很多」，图中窗口最底下那条是 `● 远程模式 │ 窗口 31×121 │ 行 2 字符 18 │ linux │ 16:04:08 │ WindTerm Issues │ 0 锁屏`：连接状态、终端格数、光标行列、系统、时间。这些事实 sshterm 一个都没地方写——会话状态只在标签上有颗颜色点与断线提示条，尺寸只有 SFTP 与终端自己知道，光标行列根本没有出口。

**决定**：
- `internal/ui/statusbar.go`（117 行）新增 `statusBar(c)`，`const StatusRowHeight = 24`，排在 `view()` 的 `Column{ menuBar, docksAndBody, statusBar }` 最后一行：底色 `Surface`、上边 1px `Border`、左右 10、间距 8、12px 字。
- 左半是前台会话：状态点（`Accent` 工作中 / `Danger` 掉线 / `TextMuted` 已关，问的是新加的 `Session.Closed()`/`Dead()`，不去比 `State()` 的中文串）、`State()`、`·`、协议（`protocolOf`：Serial/Telnet/TCP/Shell，`Host.Host` 为空时是「Local」，其余 `SSH`）、地址（`Session.Addr()`，长了就让它先让位：`Shrink(1).Clip()`）。
- 右半是窗口的事实：广播开着时先一颗 `Accent` 色的「广播输入」、前台终端的 `cols × rows`（`Session.Term.Size()`，`session.Terminal` 接口本来就有这个方法）、`N 个会话`（`1 session` 单数走 i18n）。
- 没有会话时左半写「无会话」，右半不报尺寸也不报 0（一行 `0 × 0` 是假的）。
- 高度从三处扣：`pageAndBottom` 给页面的 `room`、`dockRoom` 的竖侧、以及它们背后的两个既有测试。

**后果**：
- 坞的房间公式变成「窗口高 − 菜单栏 − 状态栏」（竖侧）与「窗口高 − 菜单栏 − 状态栏 − 拖柄 − 坞高」（底部坞里的页面），`docs/decisions.md` ADR-19 那条「以后若在 body 上下再插一条固定高度的行，`dockRoom` 要跟着改」的预言兑现了一次。
- 光标行列**没做**：mygo 的 `plugins/terminal` 只给 `Size()` 与 `Text()`，没有光标位置的出口；要做得给 fork 加一个 `Cursor() (col, row int)`，那是改依赖，单独一轮再说。时钟也没做：mygo 没有定时重绘的入口，写死 `time.Now()` 只会在别的重绘时跳一下，看着像坏了。
- 与 WindTerm 对齐的只有「一条底栏 + 这些事实」，样式（38 高的分隔块、右下角的 Issue 链接与锁屏计数）不做。
- 测试 287 → 291：`internal/ui/statusbar_test.go` 四条（前台会话的五个事实、没会话时清空、广播时的字样、多会话计数），另改 `dock_test.go` 的 `TestTheDockMeasuresItsRoomBelowTheMenuBar` 与 `dockbottom_test.go` 的两处坐标（都按新的扣法算）。
- 2026-12-01 后续：右半的第一样「广播输入」随 ADR-69 删了（广播功能整体移除），`statusbar_test.go` 剩下三条（断言广播那一条一并删）；`docs/ui-shell.md` 的界面草图同步少那一格。

## ADR-45 菜单条补齐成七条，每条都挂真能跑的条目

**状态**：采纳（2026-11-24）

**背景**：用户贴 WindTerm 整窗截图说「当前界面还差很多」，随后的对比列了五处差距，第一条是「菜单条只有三项（会话、视图、帮助），WindTerm 有十项」。ADR-44 之前的状态栏是第四条，这条是第一条：缺的不是功能，是**入口**——命令面板里有、状态栏外没地方找的命令（导入 `~/.ssh/config`、历史、上下标签页、隧道、上传、三条坞、拆分）全都只藏在快捷键、齿轮或标题栏按钮后面。

**决定**：
- `internal/ui/menu.go` 加 `var menuNames = []string{"Session", "Search", "Go", "View", "Tools", "Window", "Help"}`，`menus()` 按它对 `st.MenuButtons` 建标签；`MenuButtons` 从 `[3]myui.Element` 改成 `[]myui.Element`（长度在 `menus()` 里对齐，`menu_draw.go` 本来就按 `len()` 用）。`MenuName()` 直接答 `menuNames[MenuOpen]`，不再写 switch。
- `menuItems(i)` 从三个 `case` 扩到七个，都调已有的 `Act`：`Session` 新建连接 / 本地终端 / 导入 SSH 配置 / 重连 / 关闭标签页 / `Preferences` 子菜单 / 退出（没有会话时 `Reconnect`、`Close tab` 置 `off`）；`Search` 在文件里搜索、历史（把 `ViewHistory` 放进坞并 `Act.RefreshHistory()`）；`Go` 上/下一个标签页（`st.tabBy(±1)`，经 `Act.Do`）与叫出连接、文件两块面板；`Tools` 命令面板、新建隧道、重新探测本机终端、上传；`Window` 三条坞的 `Radio`（与标题栏「窗格」下拉共用 `dockToggles`，勾选来自 `dockShown`）加 `Split`/`Unsplit`；`Help` 关于窗口、项目主页。
- 顺序照 WindTerm 的菜单习惯：新建连接在前，查找居中，颜色与外观在「视图」，工具与窗口在后，帮助收尾。「面板的八块视图」仍只有「视图 → 面板」一个入口，不在新菜单里再列一遍。
- i18n 补六条：`Import SSH config`、`Next tab`、`Previous tab`、`Rediscover shells`、`Tools`、`Go`。
- `internal/app/api_windowtools.go` 的 `menu.open` 认七个名字（`session` 保留旧名 `file`，`view` 从 1 挪到 3），schema 说明同步。

**后果**：
- 菜单条从 3 项变 7 项，`docs/ui-shell.md` 的结构图与 `docs/architecture.md` 的菜单段都按新的写；`docs/code-map.md` 的 `menu.go` 191 → 266 行。
- 只有菜单的**名字**进了控制接口，条目本身还不能点：`menu.open` 只负责把某个菜单弹出来，要点条目仍得走它自己的工具（`sessions.open`、`panel.show`、`dialog.open` 等）。这是有意的——工具表已经按动作切好，再给菜单条目开一套 id 就是两套动作表。
- 快捷键表仍没有：这些条目没有写在标签右侧的加速键，`docs/roadmap.md` 里「快捷键表」那一项照旧未做。
- 测试 291 → 296：`internal/ui/menu_test.go` 加五条（七条菜单都有条目且 `MenuName()` 对得上、`Tools` 的四条与「重新探测」真调、`Window` 的三条坞与 `Split`/`Unsplit`、`Go` 的上下标签页走一圈、`Search` 的历史放进坞），并把「视图是第 2 个菜单」改成第 4 个。

## ADR-46 本地终端也有文件面板，行的右侧写改动时间

**状态**：采纳（2026-11-24）

**背景**：对照 WindTerm 截图，第三条差距是文件管理器：它有「名称 / 修改时间」两列、面包屑与底部「1/13 项」，我们的行只有名字与大小，且**本地终端会话的文件面板是空的**——`internal/app/files.go:48` 原先对所有非 `ssh` 协议一律答「这个会话没有文件」，包括 `shell`。而本地 shell 就是这台机器，WindTerm 的本地会话文件面板列的正是本机磁盘（截图里 `/home/user）。Do`）。

**决定**：
- 协议判定从「只放行 `ssh`」改成「只拦住 `telnet`/`tcp`/`serial`」（`internal/app/files.go:45-53` 的 `switch`）：本地 shell 走 `localDir()`，列本机目录，`Remote` 仍为 false，所以上传/下载与拖放不亮（那是没意义的动作，不是漏做）。
- 行右侧在大小前加一列改动时间（`ui.FileEntry.When`，11 位 muted，`dynamic` 由 `entriesOf` 的 `info.ModTime().Format("2006-01-02 15:04")` 填），名字改成 `Grow(1).SingleLine().Clip()`，长了先让位。
- 底部统计（`panelStat` 的 `case ViewFiles`）改成「N 项 · 大小 · 选中/总数」，如 `13 项 · 1.2 MB · 3/13`；搜索有结果时统计的是**结果**而不是目录（原先数的是 `Entries`，结果行在另一个切片里，数值会对不上）。
- 不新增第二条底栏：面板头下方已经有 `panelStat` 这一行，再加一条就是同一个数字写两遍。

**后果**：
- 本地终端会话第一次有了可用的文件面板；`docs/usage.md` 的文件段与 `docs/architecture.md` 的文件段各补一句「本地会话列本机磁盘」。
- 本地面板仍是「从 home 开始」而不是 shell 当前的目录：终端的 cwd 走 OSC 7 由 `Terminal.Dir()` 收回，但 `session.Terminal` 接口没有这个方法，要做得先扩接口——留给后面的「跟随 cwd」。
- 测试 296 → 299：`internal/app/files_test.go` 新增两条（本地 shell 的真列本机临时目录、telnet 仍然说没有文件），`internal/ui/lists_test.go` 新增 `TestTheFileListSaysHowManyAndWhich`（三行、选中第三个、行上有时刻）。

## ADR-47 专注模式藏起菜单、窗格与状态栏，只留一条 24 高的带子

**状态**：采纳（2026-11-24）

**背景**：用户贴 WindTerm 标题栏截图，右侧四个按钮里第三个是「专注模式」，问「这个功能做一下」。窗口是给终端用的，但菜单条（30）、两侧窗格、底坞与状态栏（22）常年在，只有一屏终端时这些占的全是终端的行。

**决定**：
- `State.FocusMode` 一个布尔。为真时 `view()` 只画 `focusStrip` 与 `work(c)`（`internal/ui/view.go:57`），不画 `menuBar`、`docksAndBody`、`statusBar`。`DockLeft`/`DockRight`/`DockBottom` 原样留着，关掉就回来——藏的是画，不是模型。
- 带子 24 高（与状态栏同高，一上一下换了位置，`focusStripHeight`）：左「专注模式」，右 `F11` 与「退出专注模式」按钮。WindTerm 只靠快捷键退出，这里把出口摆在看得见的地方——sshterm 没有全屏，否则快捷键是唯一出路。
- 页签条留着：换会话是页面自己的事。
- 开关五处：标题栏「专注模式」按钮（`chrome.go`，在「窗格」「隧道」旁，用新的 `barButton`：高 20、12 号字、无边框、悬停才亮）、`F11`（`scFocus`）、视图菜单（带勾）、命令面板 `Window` 组、控制接口 `window.focus`（`on` 省略即翻转；`ui.state` 多一个 `focus`）。
- `Escape` **不**绑退出：终端里 `Escape` 要交给 shell。

**后果**：
- `pageAndBottom` 的 `room` 算式用 `MenuRowHeight`/`StatusRowHeight`，专注模式下不走它（直接 `work(c)`），底坞的 `dockHeight` 也不参与，页面不会被挤短。
- 专注模式不记进设置：它是窗口此刻的样子，不是布局；重启就回到有菜单的样子。
- `window.focus` 的返回值是**要的那个值**而不是 `a.FocusMode`：`a.Do` 排到 UI 线程执行，读回来时还没跑（第一版就踩了，返回值一直是旧值）。
- 测试 299 → 301：`internal/ui/focus_test.go` 两条（带窗格与状态栏的窗口开专注模式后三者都不画、退出按钮能回来；没有会话的空窗口也能进出）。

## ADR-48 一处事实只写一遍：菜单表、面板名表与坞访问器

**状态**：采纳（2026-11-23）

**背景**：行为没变、结构在长。菜单是两条平行的表——`menuNames`（七条名字）与 `menuItems(i)` 的 `switch`（七个 `case` 加一个 `default` 兜 Help），加一条菜单要同时改两处，顺序错了也不报错；面板名也是两处（`menu.go` 的 `panelViews{key,label}` 与 `panel.go` 的 `panelName` 七分支 `switch`，两批字符串必须一字不差）；三个坞的 `dockPanes`/`setDockPanes` 是同构的两个 `switch`，「有没有坞」的写法在 `normalizeDocks`、`syncPanel` 里各写一遍；`dockSplitter` 每帧把 `paneKeys(side)` 与 `dockRoom(side)` 再算一次；`shellCommandOf` 手抄了 `shellCommand` 的 `LookPath` 分支，而 `defaultShell` 返回的 `name` 两个调用处都丢弃。

**决定**：
- 菜单注册表合成一张：`menu{name string; items func(*State) []menuItem}`，`menus` 表七行用方法表达式（`(*State).sessionMenu`…），`menuItems(i)` 越界返 `nil`，条目本身拆成 `sessionMenu`/`searchMenu`/`goMenu`/`viewMenu`/`toolsMenu`/`windowMenu`/`helpMenu`。`MenuName()` 与菜单条都读同一张表，没有 `default` 兜底（条数由表定）。
- 面板名合成一张：`panelLabels [panelViewCount]string`（按 `ViewHosts`…`ViewTransfers` 的 iota 序）+ `panelLabel(view)`，越界读作 hosts（与旧 `panelName` 的兜底同）。菜单勾选、齿轮的「切换面板 ▸」、空格子的「Add a panel」、标签 title/Tooltip/`Hide "%s"` 全读它；`panelViews` 与 `panelName` 删掉。
- 去面板/去坞的重复动作提成 `showPanel(view)`（只 `opensView`，**不带** `openedExtra`——菜单打开 History 不重读、打开 Files 不清路径，与旧行为一致）与 `anyDock()`。
- 坞访问器合一：`dock(side) *[]pane` 是唯一分清三个坞的地方（`DockSide` 归一，未知读作左），`dockPanes/setDockPanes` 各一行。
- `dockLayout{side, across, keys, room, heights}`：`dockStack` 一帧建一次，`dockSplitter(c, l, at)` 收下它，拖拽与双击不再向窗口要第二遍同样的数。
- `internal/app/conn.go`：`shellCommandOf` 的非空分支改 `append(shellCommand(program), splitArgs(h.Args)...)`；`defaultShell() []string` 丢掉没人读的 `name`（`filepath` 随之从 `conn.go` 的 import 里去掉）。非 Windows 仍返回 `nil`（让插件起登录 shell），Windows 仍是 `pwsh.exe → powershell.exe → %COMSPEC% → cmd.exe`。
- 边角：删 `internal/ui/panels.go` 的 `SideName`（全仓唯一一处无人调用的导出函数）；`internal/ui/files.go` 的 `contains` 换成 `strings.ContainsRune`；`internal/ui/settings.go` 被挤开的 `settingsFolder` 文档注释挪回它自己的函数上。

**后果**：
- 加一条菜单、改一个面板名都只改一张表；`internal/ui/menu_test.go` 的 `TestTheBandHasTheMenusAMenuBarHas` 从读 `menuNames` 改成读 `menus[i].name`，其余断言未动，测试条数不变。
- `internal/app` 的 `TestRediscoveringTheShellsWritesWhatIsNew` 仍红：`startup_test.go:97` 报 "probing twice added 2 more of 2 shells"。在 `dfe907a` 的干净工作树上同样红（`git worktree add` 另开 HEAD 复现），与本轮改动无关，是这台机器上探测去重的事。
- **没有动**两处看着像重复但有用的代码：`internal/app/actions_config.go` 的 `ResizeDock` 两次 `ClampDockWidth`，`internal/app/ssh.go` 的 `dial` 第二遍 `sshConfig`（按 Host 当别名再查）。
- 只报告不改（改了就变行为）：菜单「Reset active layout」不清 `DockBottom` 与 `panesPutAway`；`internal/app/shells_windows.go` 只列 `cmd`/`powershell`，而 `defaultShell()` 在 Windows 先找 `pwsh.exe`。
- 行数（`(Get-Content).Count`）：`internal/ui/menu.go` 270 → 282（七个方法各自带签名与注释），`internal/ui/panel.go` 690 → 691，`internal/ui/panels.go` 574 → 576，`internal/ui/view.go` 730 → 740，`internal/app/conn.go` 471 → 460，`internal/ui/files.go` 235 → 226；`docs/code-map.md` 同步。

## ADR-49 隧道只借链接：连接不知道隧道

**状态**：采纳（2026-11-23）

**背景**：ADR-34 让隧道跑在「自己的一条链接」上，但把隧道的账记进了 `link`：`link{host, client, jump, forwards, wanted, dialing, why}` 同时是连接和「这台主机跑着哪几条隧道」，`startTunnelOn`/`stopTunnelOn`/`openOn`/`openAutoTunnels`/`usableForward`/`containsForward` 全在 `internal/app/link.go`（237 行），`syncTunnels` 与 `forwards.list` 也绕过隧道直接读 `a.links[...]`。连接与隧道是两件事：连接只该被借、被还，隧道才是配置与事实的主人。顺带一处会 panic 的写法：`api_tunnel.go` 的 `a.linkOf(host).forwardOn(listen)` 在链接为 nil 时于 nil 上取字段。

**决定**：
- `link` 只当连接：`host`/`client`/`jump`/`dialing`/`why` 加 `waiting []func(l *link, err error)`，不知道隧道是什么。
- `borrowLink(id, up)`：链接已起来就地答复；否则排队后 `dialLink`。`dialLink` 拨完（成功、失败、或发现链接已被 `closeLink` 弃掉）先 `answer(l, err)` 逐个答复 `waiting`。
- 隧道这边归新文件 `internal/app/tunnelrun.go`：`running{forwards []*forwarder; wanted []store.Forward}`，`App.runs map[string]*running` 以 host id 为键；`runOf`/`runOfOrNil`（`running.forwardOn` 收 nil 接收者、返 nil）；`startTunnelOn` 借链接，链接没起来就把请求记进 `wanted`；拨号回来的回调查 `a.runs[id] != r`（主机在拨号途中被删就不再开）后 `openWanted`；`stopTunnelOn(host, listen)` 收 host id 而不是 `*link`，最后一条停掉时删 `a.runs` 条目并 `closeLink`；`closeTunnels(host)`（`DeleteHost` 用）与 `closeRuns()`（`closeLinks` 先停隧道再关连接：forwarder 比 client 活得久）。
- 调用方改读隧道这边：`syncTunnels`（`r.forwardOn(...)`，`E_NO_LINK` 仍从 `linkOf(...).why` 取）、`EditTunnel`、`StopTunnel`、`api_tunnel.go` 的 `forwards.list`（遍历 `a.runs`）/`forwards.stop`/`forwards.start`。
- 释放链接时补关 `jump`：旧代码在「拨回来时链接已被弃掉」这条路上只关 client。

**后果**：
- 行为不变：拨号失败后 `r.wanted = nil`、行上仍是 `E_NO_LINK`；端口被占仍留带码的 forwarder；`forwards.start` 仍可能回 `dialing`。`TestATunnelDialsItsOwnLink`、`TestATunnelCarriesConnectionsWithoutATab`、`TestALinkGoesWithItsLastTunnel` 全绿，测试条数不变。
- `a.linkOf(x).forwardOn(...)` 一类写法消失，链接不存在时不再可能 panic。
- 行数（`(Get-Content).Count`）：`internal/app/link.go` 237 → 154，新增 `internal/app/tunnelrun.go` 201，`internal/app/tunnels.go` 341 → 349，`internal/app/app.go` 225 → 229（多一个 `runs` 字段）；`docs/code-map.md` 与 `docs/architecture.md` 的端口转发一节同步。
- ADR-34 的结论（隧道不跟标签走）不变；ADR-37 引的 `internal/app/link.go:31-33`、`:163`、`:168` 与 `internal/app/tunnels.go:50`、`:54` 是改动前的行号，按本 ADR 之后的文件读会偏，但那条 ADR 的结论（`link` 不加锁、状态只在 UI 线程）不变。

## ADR-50 隧道可以只要系统给的端口，框里能立刻开，Ctrl+T 叫出卡片

**状态**：采纳（2026-11-23）

**背景**：与 WindTerm 的隧道框对了一遍：它监听端口默认「动态端口分配」、框里有「状态」开关、标题栏「隧道」是带 `Ctrl+T` 的下拉。我们这三点都没有——`internal/app/tunnels.go` 的 `port()` 只收 1..65535，0 直接判错；`ui.TunnelForm` 只有「连接时自动打开」，新建的隧道保存后要去行上再点一次「启动」；卡片只能点标题栏的 `iconRoute` 才打开。

**决定**：
- 监听端口 0 表示让系统挑：`portFrom(s, low)` 一个函数两个入口（`port` 从 1，`listenPort` 从 0），目标端口仍 1..65535。落盘格式不动，仍是 `127.0.0.1:0`。
- 系统给的端口往上送：`forwarder.at()` 读 `ln.Addr()`（没监听时回 spec 的地址）；`ui.Tunnel.At` 由 `syncTunnels` 在监听时填；行上 `tunnelWhere` 有它就用它，没有就把 `:0` 写成 `:任意`。`forwards.list` 的 running 项多一个 `at` 字段，`listen` 仍是请求的地址。
- 框里加「现在就开」（`ui.TunnelForm.On`）：`startIfAsked(host, spec, on)` 在 `on || spec.Opens()` 时打开。`forwards.add` 工具仍传 `false`：工具只要求保存，开不开由它可能带的 `auto` 决定。
- `Ctrl+T` 打开隧道卡片（`internal/ui/view.go` 的 `scTunnels`），与标题栏那颗按钮同一个动作。

**后果**：
- 行为变化：`tunnelSpec` 对监听端口的判词从 1..65535 改成 0..65535（0 让系统挑），空串仍报错；`internal/app/tunnels_test.go` 的「a listen port of zero」从「该拒」改成「该收」。
- 编辑一条 `Auto` 为真的隧道，保存后仍会立刻打开（走 `spec.Opens()` 那条路，与改动前一致）；把「现在就开」关掉不改 `auto`。
- 行数（`(Get-Content).Count`）：`internal/app/tunnels.go` 349 → 361，`internal/app/forward.go` 236 → 245，`internal/app/api_tunnel.go` 219 → 227，`internal/ui/tunnels.go` 303 → 322，`internal/ui/tunneldialog.go` 228 → 233，`internal/ui/view.go` 740 → 746；`docs/code-map.md` 同步。后两个文件的行数在 ADR-51 里又变。
- 新增测试：`internal/ui/tunnels_test.go` 的 `TestATunnelOnAPickedPortSaysWhichOneItGot`、`internal/app/tunnels_test.go` 的 `TestATunnelTheBoxOpensNowStartsAtOnce`。
- 没照抄 WindTerm：隧道仍挂主机不挂会话（ADR-34）；「仅接受本地连接」仍是两张绑定卡；列表内增删仍分开（新隧道进框、删除在行菜单）。

## ADR-51 隧道的类型写成三张卡：标签说是什么，小字说哪边监听

**状态**：采纳（2026-11-23）

**背景**：`internal/ui/tunneldialog.go` 的「类型」原来是与「主机」并排的 `myui.Select`，三项只有「本地 / 远程 / SOCKS5 代理」三个词，而这三个词正好不说明关键的那件事——谁在监听、谁在被连。方向只在框底的预览里出现，选完才知道。

**决定**：
- 三种类型改成三张并排的卡，与下面「监听于」的两张绑定卡同一种形态：一行标签（`myui.Radio`）+ 一行 10pt 的灰色说明（`kindOption{label, kind, note}` 三对常量：本地「本机监听，送到远端」、远程「远端监听，送回本机」、SOCKS5「本机代理，走远端网络」）。
- 卡片本身只写一遍：`kindCard` 与 `bindCard` 合成 `pickCard(c, value *string, pick, label, note)`，两处都只是它的两层调用壳。
- 「主机」从与类型并排的一行挪出来独占一行（类型要整行宽才放得下三张卡）。
- 顺便压高度：`tunnelGap` 10 → 8、卡片纵向 padding 8 → 6、预览从「标题 + 一行」的两行块改成单行一行、「现在就开」与「连接时自动打开」并排一行。

**后果**：
- 删掉 `tunnelKindLabels`/`kindLabel`/`kindFromLabel` 与 `tunnelKinds` 的匿名结构体，类型只剩 `tunnelKinds` 一张表；`internal/ui/tunnels_test.go` 与 `internal/app/tunnels_test.go` 都没有依赖这三个名字，未改。
- 行数（`(Get-Content).Count`）：`internal/ui/tunnels.go` 322 → 297，`internal/ui/tunneldialog.go` 233 → 242；`docs/code-map.md` 同步。
- 新文案三句进 `internal/i18n/i18n.go`，`TestEveryLabelHasAChinese` 通过。
- 高 640 的窗口里字段区仍要滚（字段约 590，`tunnelFieldsRoom()` 约 463）：类型卡一行比下拉高约 20，压高度后「现在就开」一行重新落在折叠线以上，「预览」在 640 下仍在折叠线下、在 900 高下完整可见。
- 英文界面里卡片宽 144、说明栏宽约 120，最长那句折成两到三行；中文界面里三句都只占一行。
- ADR-52 把列表与表单合成一个窗口，表单的行因此重排（名称与主机、两个端口与目标地址各占一行），类型卡本身不变。

## ADR-52 隧道的列表与表单是同一个窗口：左列表挑，右表单改

**状态**：采纳（2026-11-23）

**背景**：ADR-50 之后隧道有两处入口——一个只列隧道的卡片（`internal/ui/tunnelsdialog.go` 的 `tunnelsCardWidth = 560`、列表 320 高、底部 `New tunnel…`），和一个单独的表单卡片（`internal/ui/tunneldialog.go`，标题在「新建隧道」与「编辑隧道」之间切）。同一个东西被分成「看」和「改」两个窗口，用户看了一条隧道、想改它，还得回去找行菜单；而 WindTerm 的隧道对话框是左边列表、右边表单、底下一排确定取消。

**决定**：
- 两处合成一个窗口：`internal/ui/tunnelsdialog.go` 的 `tunnelsDialog`（宽 720，左 `tunnelPicker`、一条 1px 竖分隔、右 `tunnelFields`，底部一行提示 + `Cancel`/`OK`）。左栏列表 220 宽、下面 `+`（新隧道）与 `−`（删掉表单里那条，没选中时灰着）；右栏是原来的字段，顺序不变。
- 列表行不再自带动作：`internal/ui/tunnels.go` 的 `tunnelRow` 换成 `tunnelPickRow`，行里只有图标、名字、`状态 · 地址`，按一下就 `Act.EditTunnel(host, listen)` 填进右表单；右键只剩 `Copy address`。启动/停止从前是行菜单的 `Start`/`Stop`，现在由表单的「现在就开」管；`On connect` 与 `Edit…` 也从行菜单删掉，前者就是表单的「连接时自动打开」复选框。
- 在听的隧道也允许编辑：`EditTunnel` 不再因为「它在听」而返回，`SaveTunnel` 在自己那条从 `TunnelFrom` 来时先 `stopTunnelOn(from.Host, from.Listen)`（ADR-53 起只在地址或去处变了时才停），写盘后再按 `On` 决定要不要重开（`OpenTunnelForm`/`EditTunnel` 把当前是否在听写进 `TunnelForm.On`，所以不改状态就是原样回去）。**这一点已由 ADR-54 推翻：在听的隧道不许改，`On` 字段、`sameEnds`、`switchTunnel` 一并删掉；底部 `Cancel`/`OK` 也换成单个 `Close`。**
- 一个窗口一个标志：`ui.State.TunnelsOpen` 顶掉原来的 `TunnelsOpen` + `TunnelOpen`；`DialogName()` 只认 `tunnels`（`internal/app/api.go`），`dropDialogs()` 只清一个字段。
- `−` 直接删（用户确认照 WindTerm）：`DeleteTunnel` 关掉在跑的、从主机上摘掉、写盘；删的正是表单里那条时，表单换成空白的新隧道，窗口不关。
- 底部提示写的是真事：`Changes take effect when you press OK. A tunnel that is listening stops first.`

**后果**：
- 删掉 `internal/ui/tunneldialog.go`（242 行）；`internal/ui/tunnelsdialog.go` 从 67 行长到 305 行，`internal/ui/tunnels.go` 从 297 行变 244 行，`internal/app/tunnels.go` 从 361 行变 378 行；`docs/code-map.md` 同步。
- 表单重排以放进 1000×620 的窗口（默认窗口高度就是 620）：名称与主机一行、监听端口 + 目标端口 + 目标地址一行，「监听于」两张卡的说明改成地址本身（`127.0.0.1` / `0.0.0.0`），因此 `tunnelFieldsRoom()` 在 620 高时能装下状态与预览，不再需要滚。
- `internal/ui/tunnels_test.go` 的「行内启停」两个测试换成 `TestATunnelRowPicksTheTunnelForTheForm`（右键菜单只剩 `Copy address`；按一下把那条填进表单；按已选中的那条不再 `EditTunnel`，免得冲掉表单里还没保存的输入）；`TestATunnelBoxFitsAShortWindow` 改断言 `Tunnels`/`Cancel`/`OK`。
- i18n 增 `Status`（状态）与那句提示，删掉 `New tunnel…`/`Edit tunnel` 与两句已被地址取代的绑定说明；`forwards.add` 的描述改成「只在隧道自带 auto 时立刻打开」，`docs/api-tools.md` 重生成。
- 没照抄 WindTerm：隧道仍挂主机不挂会话（ADR-34），所以列表按主机分组而不是选「会话」；没有「对话框关闭后刷新」这句提示，因为列表每帧都由 `syncTunnels` 重算。
## ADR-53 隧道窗口：表单永远对着一条隧道，确定只挪该挪的东西

**状态**：采纳（2026-11-23）

**背景**：ADR-52 把列表与表单合成一个窗口之后，真机上还有三处不对（用户 2026-11-23 的截图与描述）：①`ctrl+T` 的 `OpenTunnels` 只设 `TunnelsOpen`，表单留着上一条隧道的字，列表里却一行都没选中；②`SaveTunnel` 在 `TunnelFrom` 分支无条件 `stopTunnelOn` 再 `startIfAsked`，什么都没改的隧道也会断一下，端口若在这一瞬被占就起不来；③左列用 `AlignItems(myui.Start)` 不拉伸，列表盒只有内容高，`+`/`−` 悬在半空，而 1px 竖分隔线 `FillHeight` 撑到表单那么高；选中的行只有 `t.Selection` 背景，深色主题下和卡片背景几乎同色。

**决定**：
- 打开窗口时表单与列表对应：`internal/app/tunnels.go` 的 `OpenTunnels` 在 `!a.TunnelsOpen && a.TunnelFrom == nil` 时把表单重置成 `draftTunnel()`；窗口已经开着时不动用户正在输的字。
- 保存先比地址：新增 `sameEnds(a, b store.Forward) bool`，只比 `Listen`/`To`/`SOCKS`/`Remote`（名字与 `Auto` 不是「去处」）；相同就跳过 `stopTunnelOn`，只写盘，起停交给新的 `switchTunnel(host, listen, on)`，按开关把还留在原地的隧道打开或关掉。
- 左列铺满：`internal/ui/tunnelsdialog.go` 的 `Row` 改 `AlignItems(myui.Stretch)`，`tunnelPicker` 的列加 `FillHeight()`，列表盒 `Grow(1)` 吃满，`+`/`−` 落到列底。
- 选中的行看得见：`internal/ui/rows.go` 的 `listRow` 在 `selected` 分支加 `BorderWidth(1).BorderColor(t.Accent)`。

**后果**：
- `internal/app/tunnels.go` 378→416 行（`switchTunnel`、`sameEnds` 与注释）；`internal/ui/tunnelsdialog.go` 仍是 305 行（两处属性）；`internal/ui/rows.go` 24→25 行；`docs/code-map.md` 同步。
- `listRow` 是文件、片段、触发器、历史、设置分区共用的行，选中态现在都带一条 accent 边：一处改，全部一致。
- 新增测试：`internal/app/tunnels_test.go` 的 `TestOpeningTheTunnelsWithNothingPickedSaysANewOne`（表单回到 `Kind:"local"`/`Bind:"127.0.0.1"` 的空白草稿）与 `TestSameEndsIsTheEndsAndNotTheName`（改名与只改 `Auto` 算相同，换监听端口/去处/SOCKS/远程算不同）；`internal/ui/tunnelsdialog_test.go` 的 `TestTheListFillsTheWindowBesideTheForm`（760×620 窗口里 `+` 落在行下至少 200）。
- 没做（用户没要）：未保存改动的标记、`−` 的二次确认、「监听于」两张卡与「类型」三张卡等宽；跨主机同地址的重复检查仍只查同一台主机（两台主机各记 `127.0.0.1:8080` 时第二台会 `E_PORT_IN_USE`）。

## ADR-54 隧道窗口只有一个「关闭」：关就是存，在听的隧道不许改

**状态**：采纳（2026-11-23），取代 ADR-52/ADR-53 中「在听的隧道也允许编辑、确定时先停再改」与「`Cancel`/`OK` 两个按钮」的部分

**背景**：真机截图（用户 2026-11-23）之后又提三条：①底部 `取消`/`确定` 对「随时可关的窗口」是多余的一步，改完还得再点一次；②行上只有名字，分组标题滚出视野就不知道是哪台设备；③启动/停止藏在表单的「现在就开」开关里，要开关一条隧道必须先进表单，失败原因也只写在表单里。用户随后定了一条更硬的规则：**只有隧道停止后才能修改**——一条在听的隧道占着端口，改它必须先把端口让出来。

**决定**：
- 底部只剩一个 `Close`：`cardFooter(c, "", nil, "Close", …)`。**关闭即保存**——`internal/app/tunnels.go` 的 `CloseTunnelForm` 调新增的 `saveTunnel() bool`，成功才关窗；写不进去（端口不是数字、超出 0..65535、同主机已有同地址、目标为空）就把窗口留着，原因显示在表单底部。`ui.Actions` 里的 `SaveTunnel` 删掉（少一个入口），`internal/ui/tunnelsdialog.go` 的 OK 按钮随之不见。
- 在听的隧道表单只读：`internal/ui/tunnels.go` 新增 `pickedTunnel()`（按 `TunnelFrom` 的 Host+Listen 在 `st.Tunnels` 里找），表单据此算 `locked`；锁定时文本 `ReadOnly(true)`、类型卡/绑定卡/「连接时自动打开」`Disabled(true)`、`pickCard` 拿不到 `OnClick`，状态行右侧多一句「正在监听：先在左表里停止，再改。」；`saveTunnel` 里再加一道 `Stop the tunnel before changing it.`（窗口跨着列表里的一次启动开着时才会走到）。
- 「现在就开」删除：`ui.TunnelForm.On` 字段与 `startIfAsked` 的 `on` 参数一起删掉，`sameEnds`/`switchTunnel` 因此没有用处，也一并删掉——能改的时候隧道一定是停的，保存不需要先停再开。起停只剩两个入口：行上的 `▶`/`■`（`StartTunnel`/`StopTunnel`）与「连接时自动打开」的 `Auto`。
- 行上带设备名、带启停、带原因：`tunnelPickRow` 第一行 `名称 · HostName`（10pt 灰），第二行 `监听中/已停止 · 地址`；失败时第二行整行换成红字原因（`tunnelNote` 的 `bad`），地址让位给原因，全文仍在 tooltip 里。

**后果**：
- 行数：`internal/app/tunnels.go` 416→374（删 `switchTunnel`/`sameEnds`，`SaveTunnel` 换成 `saveTunnel() bool`）、`internal/ui/tunnels.go` 244→281、`internal/ui/tunnelsdialog.go` 305→322、`internal/ui/ui.go` 634（`Actions` 少一个方法）；`docs/code-map.md` 同步。
- 行为变化（有意为之）：新建隧道关窗后不会自己启动，要点行上的 `▶` 或勾「连接时自动打开」；已经保存的隧道改完关窗即生效，没有第二次确认。
- 测试：`internal/app/tunnels_test.go` 的 `TestATunnelTheBoxOpensNowStartsAtOnce` 换成 `TestATunnelTheBoxKeepsOpensOnlyByItself`（不勾 `Auto` 不启动、勾了在关窗时启动），`TestSameEndsIsTheEndsAndNotTheName` 删除（函数没了），新增 `TestATunnelThatListensIsNotWrittenBack`（真的 `net.Listen` 占住端口，改 `ToPort` 再关窗：`hosts.json` 里 `To` 不变、窗口不关、`TunnelErr` 有话说）；`internal/ui/tunnels_test.go` 新增 `TestATunnelRowStartsAndStopsItsTunnel`（`▶`/`■` 各自转给 `Act.StartTunnel`/`StopTunnel`）与 `TestTheFormOfATunnelThatListensIsReadOnly`；`TestTheTunnelBoxFitsAShortWindow` 与 `TestTheCardListsTheTunnels` 的 `Cancel`/`OK` 断言改成 `Close`。
- i18n：删 `Open it now`（现在就开）与 `Changes take effect when you press OK…`；加「关闭即保存；正在监听的隧道要先在左表里停止才能改。」「正在监听：先在左表里停止，再改。」「先停止隧道，再改它。」
- 没做：`−` 的二次确认、未保存改动的标记（窗口不再有「未保存」这个概念），以及 ADR-53 里那条跨主机同地址的重复检查。
## ADR-55 列表上「+」是菜单，关窗不困人

**状态**：采纳（2026-11-23），取代 ADR-54 中「窗口关不掉」与 ADR-52/53 中「`+` 只有一个动作」的部分

**背景**：用户截图（WindTerm 的「可执行程序」栏：`+` 带下拉「从文件添加… / 添加空 / 复制所选」，另有 `−`、`↑`、`↓`）说"逻辑有问题 + 应该做成这种逻辑"。复现到三处：①打开隧道窗口什么都不碰就点「关闭」→ `listenPort("")` 失败 → 窗口关不掉；②没有 SSH 主机时 `Host` 为空，同样一关就报错；③想照着一条改一条时只能重新填一遍。

**决定**：
- `+` 是菜单：`myui.Button(c, "+").Menu(...)` 两项，「新建隧道」= `OpenTunnelForm`（空白草稿），「复制所选」= 新增的 `DuplicateTunnel()`，没选中时 `.Disabled(true)`。「从文件导入」在隧道里没有对应物，不做。
- 复制就是抄一条新的：`DuplicateTunnel` 用 `formOf` 抄当前这条，名字 `fmt.Sprintf(i18n.T("%s copy"), name)`，`TunnelFrom` 置空（它是新隧道，不是那一条），地址换成同主机里第一个空闲的（`freeListen`：从被复制的端口往上找，没有就换 1）——主机一条地址只留一条隧道，复制必须立刻能存。
- `−` `↑` `↓` 与 `+` 并排：`−` = `DeleteTunnel`，`↑`/`↓` = 新增的 `MoveTunnel(host, listen, delta)`，在同主机那一段里换位并写盘；`MoveTunnel` 的顺序就是 `Forwards` 的顺序，也就是「连接时自动打开」时的启动顺序。走到段首/段尾的箭头 `.Disabled(true)`（`internal/ui/tunnels.go` 的 `tunnelPlace` 给出行内序号与段长）；没选中时三个都灰着。
- 关窗的三条规则，写在 `internal/app/tunnels.go` 的 `CloseTunnelForm`：
  1. 草稿一个字段都没动（`a.TunnelForm == a.draftTunnel()`）→ 直接关，不校验、不写盘；
  2. 动过但不合法、且是**还没存过的新隧道**（`TunnelFrom == nil`）→ 连窗口一起丢掉（列表里没有它，留着只会把人关在窗口里）；
  3. 已在主机上的那条写不进去 → 窗口留着，原因写进 `TunnelErr`，改动不丢。
- `saveTunnel` 从 `bool` 改成 `error`：三条规则要分别处理原因，而窗口自己不再需要「成没成」。

**后果**：
- 行数：`internal/app/tunnels.go` 374→456（`DuplicateTunnel`、`MoveTunnel`、`freeListen`，`saveTunnel` 改签名）、`internal/ui/tunnels.go` 281→298（`tunnelPlace`）、`internal/ui/tunnelsdialog.go` 322→350（`+` 的菜单与四个按钮）；`docs/code-map.md` 同步。
- 接口：`ui.Actions` 多两个方法 `DuplicateTunnel()`、`MoveTunnel(host, listen string, delta int)`；`internal/ui/menu_test.go` 的 `idle` 跟着加。
- 行为变化：新建隧道不再可能把人关在窗口里；复制出来的一定是另一个端口，改回来会被「同主机同地址」挡住。
- 测试：`internal/app/tunnels_test.go` 新增 `TestAWindowThatWasNeverTypedInJustCloses`、`TestAnUnfinishedTunnelGoesWithTheWindow`、`TestACopiedTunnelIsANewOne`、`TestMovingATunnelMovesItAmongItsHostsOwn`；`internal/ui/tunnels_test.go` 新增 `TestTheAddButtonOffersANewTunnelAndACopy`、`TestTheArrowsMoveATunnelAmongItsHostsOwn`、`TestATunnelsPlaceIsWhereItSitsAmongItsHostsOwn`。
- i18n：加「新建隧道」「复制所选」「删除所选」「上移」「下移」「%s 副本」。
- 没做：`−` 的二次确认、「从文件导入」、拖动排序（用箭头足够）。

## ADR-56 新建隧道先成为一行，再被改

**状态**：采纳（2026-11-23），取代 ADR-55 中「新建 = 空白草稿、没存成的新隧道连窗口一起丢掉」的部分

**背景**：用户点「+ → 新建隧道」后只看到右侧表单，填完点「关闭」，列表里什么也没有——ADR-55 的规则 2 把没写进去的新隧道连窗口一起丢掉了。用户原话「新建隧道应该显示一个新隧道，然后编辑，这个界面目前都没有添加成功过」，并给出 WindTerm 的对照：`+ → 添加空` 立刻在列表里出现「新的可执行程序」，再在右边改。

**决定**：
- 「+ → 新建隧道」变成 `NewTunnel()`：当场在主机上写一条隧道并选中它，表单随即编辑这一行。名字取 `New tunnel`，重名时依次 `New tunnel (1)`…；监听地址是 `freeListen(主机, "127.0.0.1", 8080)`，去处默认 `127.0.0.1:80`；一律是停着的。
- 没有选中行时表单不只读，而是整块 `Disabled(ro)`（半透明、不给点、不给聚焦），与 Steam 那种空白对话框一致；顶部那行说明在变灰的框外，仍读得清。
- `DuplicateTunnel` 同样当场写一条并选中它，不再只填表单。
- `CloseTunnelForm` 只剩一条规则：选着一条就保存（写不进去就留窗说原因），没选就关。
- `keepTunnel` 落盘失败会还原内存里的 `Forwards`；没有主机可承载时 `showTunnelErr` 把原因写进窗口并把窗口抬起来。
- 顺带修一处次序问题：`saveTunnel` 原先「摘旧 + 追加」，改中间那条会把整条挪到段尾；现在同一主机同一监听地址时原位替换，与 `↑`/`↓` 的次序一致。

**后果**：
- 行数：`internal/app/tunnels.go` 456→559（新增 `NewTunnel`/`blankTunnel`/`newTunnelName`/`tunnelHost`/`keepTunnel`/`showTunnelErr`，删 `draftTunnel`）、`internal/ui/tunnelsdialog.go` 350→367（整块 `Disabled` 的半透明灰、说明行提到滚动区外）、`internal/ui/ui.go` 634→642（`Actions` 加 `NewTunnel()`）、`internal/ui/menu.go` 282（菜单里的「新建隧道」改调 `NewTunnel`）；`docs/code-map.md` 同步。
- 行为变化：一条隧道不再需要先填完整才能存在；没有 SSH 主机时「+」在窗口里说明（「先存一台主机：隧道是由它承载的。」），不是无声无息——这条当时只落在滚区底部一行红字上，2026-11-23 由 ADR-58 做实（`+` 灰着、原因写在表单上方）。改 `Host` 把隧道搬到另一台主机仍走旧路径（旧条目摘掉、新主机追加）。
- 测试：`internal/app/tunnels_test.go` 的 `TestATunnelTheBoxKeepsOpensOnlyByItself` 改为先 `NewTunnel` 再改字段（直接塞空表单的场景已不存在）、`TestACopiedTunnelIsANewOne` 断言复制当场落盘并选中、`TestOpeningTheTunnelsWithNothingPickedSaysANewOne` 改名 `TestOpeningTheTunnelsWithNothingPickedIsBlank`；新增 `TestANewTunnelIsInTheListAtOnce`、`TestANewTunnelNeedsAHost`。`internal/ui/tunnels_test.go` 的 `TestTheAddButtonOffersANewTunnelAndACopy` 加「新建隧道」一支、`TestTheTunnelDialogSaysWhatItWillDo` 先摆一条已存的隧道（没选中就没有预览）、新增 `TestTheFormSaysNothingUntilATunnelIsPicked`；`internal/ui/menu_test.go` 的 `idle` 加 `created` 与 `NewTunnel`。
- i18n：加「点 + 新建隧道：它会出现在左表里，这个表单就改它。」
- 没做：`−` 的二次确认、「从文件导入」、拖动排序。

## ADR-57 新隧道什么都不预填：先空着，再填

**状态**：采纳（2026-11-23），取代 ADR-56 中「新隧道预填名称 `New tunnel`、去处 `127.0.0.1:80`」的部分

**背景**：用户点「+」后问「怎么点+会有这些默认」——名称「新建隧道」、监听端口 8080、目标端口 80、目标地址 127.0.0.1 都是程序编的，既不是用户的意思，灰着的示例文字（80 / 127.0.0.1）在深色主题里还读起来像已经填好。用户要求「要空白的」。

**决定**：
- `blankTunnel` 只给两样：主机，和监听地址里的端口（`freeListen(主机, "127.0.0.1", 8080)`）。名称、目标端口、目标地址一律空着。端口不能空，因为**地址是主机区分两条隧道的依据**（`saveTunnel` 的重名检查、`EditTunnel`/`stopTunnelOn`/`MoveTunnel` 都靠它），两条空隧道会是同一个地址、同一条。
- 校验从「保存时」挪到「启动时」：`tunnelSpec` 只拒绝「填了但填错」的（端口不是数字、写了目标端口却没写地址），没填的留着；新增 `readyForward(store.Forward) bool`（有监听端口，且非 SOCKS 时有目标地址与端口）。`startIfAsked` 与 `StartTunnel` 都先问它，`forwards.start` 工具直接报错而不是假装在拨号。
- 行上：`Tunnel` 加 `Ready bool`（`syncTunnels` 逐条算）；没填完的行名字显示 `T("New tunnel")`（**只显示、不落盘**），第二行写「未填完」而不是地址，右侧 `▶` 是 `Disabled(true)`（提示「先填好它监听的端口和去处，再启动。」）。
- 表单：`ForwardOf` 在目标地址与端口都空时给 `To: ""`，不再拼出 `":"` 这种地址；预览把「哪儿都还没有」写成 `?`；目标端口/目标地址的示例文字去掉（灰着的 80 会被当成已填）。

**后果**：
- 行数：`internal/app/tunnels.go` 559→567（`blankTunnel` 变短、删 `newTunnelName`、`tunnelSpec` 放松、新增 `readyForward`、`StartTunnel` 加判定）、`internal/app/api_tunnel.go` 230（`forwards.start` 加判定）、`internal/ui/tunnels.go` 298→324（`Ready`、行上的名字回退、「未填完」、`▶` 灰着、`tunnelWhere` 没去处时只说监听地址）、`internal/ui/tunnelsdialog.go` 367→379（`ForwardOf` 的空去处、预览的 `?`、去掉两处示例文字）。
- 行为变化：`hosts.json` 里可能出现「有端口、没去处」的半成品隧道；它不会被自动打开，启动会被拒并给原因。写了一半又填错的（端口写成 `http`）仍然存不下来，窗口留着说原因。
- 测试：`internal/app/tunnels_test.go` 的 `TestANewTunnelIsInTheListAtOnce` 改断言「名字与去处都是空」、新增 `TestATunnelThatIsNotFinishedIsKeptAsItIs`（关窗即存、启动被拒且写了原因）与 `TestATunnelThatIsNotFinishedIsNotOpened`（勾了自动打开也不生成 run）；`TestTheTunnelFormIsCheckedBeforeItIsSaved` 增加「no target port yet」「nothing but the address」两个该收的 case，`no target port` 那条改成「填了但不是数字」；`internal/ui/tunnels_test.go` 新增 `TestATunnelRowSaysWhenItIsNotFinished`（名字「新建隧道」、第二行「未填完」、点 `▶` 不启动），`aTunnel` 帮手补 `Ready: true`，新增 `aHalfTunnel`。
- i18n：加「未填完」「先填好它监听的端口和去处，再启动。」。
- 没做：真正的「空地址」隧道（要另一套身份，等于改存储格式）；`−` 的二次确认；拖动排序。
## ADR-58 没有能承载隧道的主机时「+」灰着，说不出来的话写在表单上方

**状态**：采纳（2026-11-23），补 ADR-56 里「不是无声无息」那一条

**背景**：用户报「点新建隧道无效」。实际是本机 `data/hosts.json` 里只有四台 `protocol: "shell"` 的本地 shell、一台 SSH 主机也没有：`tunnelHost()`（`internal/app/tunnels.go:131`）找不到承载者，`NewTunnel` 走 `showTunnelErr`，一条隧道也没建。而那句原因当时画在 `internal/ui/tunnelsdialog.go` 的 `myui.Scroll` **内部**、表单最后一行，外面还套着 `.Disabled(ro)` 的半透明灰；窗口 498 高时 `tunnelFieldsRoom()` 只剩 295 DIP，表单比它高、滚动条停在顶部，红字落在视口外——「+ → 新建隧道」的全部反馈就是一句看不见的字。ADR-56 的后果里写了「没有 SSH 主机时『+』在窗口里说明……不是无声无息」，落地时窗口里只有「点 + 新建隧道……」那一句，拒绝的原因仍在滚区底部。

**决定**：
- 新增 `canCarryTunnel(store.Host) bool`（`Protocol` 为 `""` 或 `"ssh"`）与 `State.hasTunnelCarrier() bool`（`internal/ui/tunnelsdialog.go`）；`tunnelHostField` 的过滤改用前者，与 app 侧 `sshHost`（`internal/app/tunnels.go:460`）是同一句判断。
- 没有承载主机时 `+` 直接 `Disabled(true)`，带 `Tooltip`「先保存一台主机：隧道要由一台主机来承载。」，菜单根本不挂：菜单里两项都只会报同一个错，那一次点击就是白点的。
- `State.TunnelErr` 从 `Scroll` 里搬到表单上方，红字常驻可见；有错误时不再画「点 + 新建隧道……」，两句话不叠在一起。
- 顶部那句说明交给 `tunnelFormHint(carrier bool)`：有承载主机时是「点 + 新建隧道：它会出现在左表里，这个表单就改它。」，没有时就是拒绝原因本身。

**后果**：
- 行数：`internal/ui/tunnelsdialog.go` 379→419（`canCarryTunnel`/`hasTunnelCarrier`/`tunnelFormHint`、`+` 分成挂菜单与灰着两支、说明行与错误行移出 `Scroll`）、`internal/ui/tunnels_test.go` 403→475（`aCarryingHost` 帮手；`TestTheAddButtonOffersANewTunnelAndACopy` 与 `TestTheFormSaysNothingUntilATunnelIsPicked` 各补一台 SSH 主机；新增 `TestTheAddButtonSaysWhenNoHostCanCarryATunnel`、`TestTheTunnelErrorSitsAboveTheForm`）。
- 行为变化：只有本地 shell / 串口 / TCP 主机的窗口里 `+` 点不动、有 tooltip；任何 `TunnelErr`（「先保存一台主机」「这个主机已经有隧道在监听那个地址」「停掉隧道再改」）都出现在表单上方，不需要滚动。
- 反向验证：把 `+` 的禁用条件改成恒假，`TestTheAddButtonSaysWhenNoHostCanCarryATunnel` 报 `offered ["New tunnel" "Duplicate the tunnel in front"]`；把错误行移回 `Scroll` 末尾，`TestTheTunnelErrorSitsAboveTheForm` 报 `the error is drawn after the form (29 > 1)`。
- i18n：没有新增 key，复用 `internal/i18n/i18n.go:212` 的「先保存一台主机：隧道要由一台主机来承载。」。

## ADR-59 known_hosts 一行读不懂只丢那一行；重连停在提问就答回自己的标签页

**状态**：采纳（2026-11-29）

**背景**：连 `frp.example:27839` 时 `knownhosts.New` 返回 `knownhosts: /home/user/.ssh/known_hosts:9: ssh: short read`，整份文件被判不可读，于是**所有**主机（连 `workstation` 也一起）都被问「是不是这台机器」，点「确认并连接」又拿同一个错再报一遍。手动 `ssh` 连得上：OpenSSH 10 给每种算法各写一行（`ssh-ed25519`、`ssh-rsa`、`ssh-mldsa44-ed25519`），x/crypto 没有后量子算法，只读不懂那一行；`knownhosts.New` 与 `hashedHosts` 都是「读不懂就整份报错、零个 host」，没有容错。另一处是重连：`redial` 再失败时只把标签页的 banner 写成「重新连接失败: …」，用户没有地方回答那句密码。

**决定**：
- `internal/app/sshauth.go` 用 `readKnownHosts(path)` 取代 `knownhosts.New(path)`：按 `knownhosts.New` 的同一套文法逐行判定（可选 `@marker`、names、算法、base64 的 key），能 `ssh.ParsePublicKey` 的行保留，读不懂的只丢那一行，空行与 `#` 注释保留；再经 `knownhosts.Line` 写进 `tmp_<pid>.knownhosts`（0600、`rename` 原子落盘、退出删）交给 `knownhosts.New`。原文件只读，权限、符号链接、`~` 展开不变。
- 只有「读得懂的行还有、确实丢了行」时才替换：`readableLines` 返回 `(kept, readable, dropped)`，`readable == 0`（没有一行能读）与 `dropped == 0`（不是本改动能解释的故障）都把原错误原样交回，仍报 `known_hosts` 的原话——否则文件权限错误也会变成「换个主机指纹」的提问。
- `os.ErrNotExist` 靠 `strings.Contains(err.Error(), os.ErrNotExist.Error())` 判（`readOnce`）：`knownhosts.New` 对「没有这个文件」抛的是纯文本错误，不是 `%w` 包装。
- 提问的归属看 `ui.Ask.Session`：来自重连（含「主机指纹没有记录」）的提问记下那个 `*session.Session`；`ui` 的 `connectAsk` 见 `Session != nil` 就调 `Actions.ReconnectWith(s, password)` 在原标签页重新拨号，否则仍 `ConnectNew` 开新标签页。
- `app.dialAsk(h, addr, password, s, err) *ui.Ask` 是无副作用的纯函数（不复用原来的 `askAbout`），谁来放提问由调用方决定：`connect` 在 goroutine 里 `a.Do(func() { a.Ask = q })`（独立拨号，开自己的标签页），`redial` 直接写进当前标签页；`a.Do`/`a.Win.Update` 的分派不变。

**后果**：
- 行数：`internal/app/sshauth.go` 292→369（`readKnownHosts`/`readOnce`/`readableLines`/`writeKnownHosts`）、`internal/app/conn.go` 408→465（`connect` 里三段判断抽成 `dialAsk`）、`internal/app/reconnect.go` 196→213（`redial` 的失败分支走 `dialAsk`）、`internal/ui/dialogs.go` 300→328（`connectAsk`，`replaceKey`/`trustKey`/`submitPassword` 改走它）、`internal/ui/ui.go` 629→650（`Ask.Session`、`Actions.ReconnectWith`）、`internal/app/sshauth_test.go` 106→203（`unparsableKeyBlob` 帮手 + 两条新测试）、`internal/app/reconnect_test.go` 74→100（`TestADialAsksInTheTabItCameFrom`）、`internal/ui/dialogs_ui_test.go` 218→264（`TestAPasswordAskedByADroppedSessionDialsItsOwnTab`）、`internal/ui/menu_test.go`/`internal/app/idle_test.go` 的假 `Actions` 各加 `ReconnectWith`。
- 行为变化：known_hosts 里混进一行读不懂的算法，只让那一台主机变成「换个主机指纹」的提问，其余主机照旧连；该行主机确实无法凭证校验，这正是 SSH 的规矩。重连失败停在密码/指纹问题时，回答后重拨的是同一个标签页，不再多出一个。
- 反向验证：把 `readableLines` 的过滤关掉（`kept, readable, dropped := body, 1, 0`），`TestALineThisLibraryCannotReadDoesNotHideTheOthers` 报 `a readable line was lost to an unreadable one: known_hosts: knownhosts: /tmp/.../.ssh/known_hosts:1: ssh: unknown key algorithm: ssh-mldsa44-ed25519`；把 `readable == 0` 那个早退删掉，`TestAFileWithNothingToReadStillSaysWhy` 报 `a file that could not be read became a question about unknown host key for workstation:22: SHA256:3qeezSkR8BvssDuxYQMoDfSpPc/zbQU3USOF0hEM9SQ`。
- 已知局限（仍开放，记在 `docs/todo.md` 的「三、技术债」）：不读 `UserKnownHostsFile`（P0-2）、ssh-agent 未接（P1-3）、跳板没有独立拨号超时与密码复用（P2-6/P2-7）。
- 没做：不解析 `known_hosts` 的行内 `@cert-authority`/通配符到我们自己实现——那等于重写 `knownhosts`，过滤只做「能不能读」，匹配仍交给 x/crypto。

## ADR-60 大文件按断面拆成文件，文件头部写明调用方向；「能不能承载隧道」收到 store

**状态**：采纳（2026-11-24）

**背景**：几个文件长到一屏之外，改一处要读上千行：`internal/ui/view.go` 746、`internal/ui/panel.go` 691、`internal/ui/ui.go` 654、`internal/ui/panels.go` 576、`internal/app/tunnels.go` 567、`internal/app/conn.go` 480、`internal/i18n/i18n.go` 468（整份是一张 map）、`internal/session/set.go` 495、`internal/ui/settings.go` 454、`internal/ui/themes.go` 439。Go 一次编一个包、没有运行时动态加载，所以**文件不是加载单元，只是上下文单元**：读一个文件就是读一个文件，越大越贵。另外「这台主机能不能承载隧道」在两处各写了一遍（`internal/ui/tunnelsdialog.go` 的 `canCarryTunnel`、`internal/app/tunnels.go` 的 `sshHost`），ui 不能 import app，于是同一条判断有了两个实现。

**决定**：
- 按「一个断面一个文件」拆，断面取调用关系上自然的一刀：命令/提问/框架/内容/尺寸算术/数据各一处。15 个源文件拆出 24 个新文件，`internal/ui/view.go` 拆法见 `docs/code-map.md` 的「拆开的文件」。
- **不新建包**。包边界已有 `docs/architecture.md` 的依赖图与 `internal/app/deps_test.go` 的 `TestDeps` 守着；为拆文件造包会凭空多出跨包 API 与 import 缝，而且同包文件之间本来就无循环可谈。
- 每个新文件在 `package` 之后写一段头注释：文件名、里面有什么（关键函数名）、谁调它、为什么单独一个文件。`internal/ui/ui.go`、`internal/app/app.go`、`internal/session/set.go` 补了包注释，写明「Go 整包链接，没有动态加载，所以文件边界就是上下文边界」。
- 同义判据收成一个：`store.Host.CanCarryTunnel()`（`Protocol` 为 `""` 或 `"ssh"`，`internal/store/config.go`，与 `Host.Gone()` 并排）。`ui` 的 `canCarryTunnel` 与 `app` 的 `sshHost` 保留成薄包装（各自调用点读起来仍然是本地语气），实现只有一处。
- **数据表不拆**：`internal/app/api_windowtools.go`（461 行，一张 `[]tool`，顺序牵着 `cmd/toolsmd` 生成的 `docs/api-tools.md`）与 `internal/i18n/zh.go`（475 行，一张 map）。拆数据只会搬行，不减少要读的东西。

**后果**：
- 行数（拆分前→源文件 / 新文件）：`ui/view.go` 746→190 / `dockview.go` 303、`workarea.go` 142、`launchpad.go` 114、`findbar.go` 74；`ui/ui.go` 654→372 / `actions.go` 241、`asks.go` 61、`colors.go` 35；`ui/panel.go` 691→400 / `hosttree.go` 249、`sessionlist.go` 63；`ui/panels.go` 576→279 / `dockcmds.go` 240、`dockwidth.go` 84；`ui/settings.go` 454→194 / `settingspages.go` 229、`settingsmachine.go` 66；`ui/themes.go` 439→171 / `themesystem.go` 114、`terminaltheme.go` 187；`app/tunnels.go` 567→211 / `tunnelform.go` 278、`tunnelstart.go` 118；`app/conn.go` 480→189 / `local.go` 44、`shellsess.go` 153；`app/ssh.go` 258→284 / `term.go` 126；`session/set.go` 495→260 / `split.go` 105、`close.go` 114、`snapshot.go` 48；`i18n/i18n.go` 468→27 / `zh.go` 475。代码总账（不含文档）：20 个文件 `+109 / −3347`。
- 没有新包，`TestDeps` 的 import 图不变（`ui -> {session, store, i18n, layout, mygo/ui}`、`app -> 全部`、`session -> {store, layout, i18n}`、`store -> layout`、`layout -> ()`），因此不存在需要「合并或抽离公共模块」的包级循环。
- 测试同包，未改断言；只有 import 与 helper 位置随搬动调整（`internal/ui/*_test.go` 五处、`internal/app/*_test.go` 两处）。
- 文档：`docs/code-map.md` 每行改新行数并注明搬去了哪，末尾加「拆开的文件」全表；`docs/architecture.md` 加「文件级的模块边界」一节（含「想改什么去哪」对照表）。
- 验证：`go build ./...`、`go vet ./...`、`gofmt -l`、`go test ./...` 全绿（`TestDeps`／`TestPure` 在 `internal/app` 里）。
- 约定：以后一个文件超过约 400 行就问一句「这里有第二件事吗」；数据表不算。
- **机械搬声明的唯一副作用是注释**：原文件里某条声明的注释块会留在下一个声明的头上（拆分后在 24 个新文件里查出 17 处，例如 `dockColumn` 头上顶着 `shortcutDef` 的说明、`freeListen` 头上顶着 `syncTunnels` 的），已逐条删掉悬空的那几行、并把 `sessionList` 丢掉的说明补回。检查办法写在这里，以后拆文件照做：一个注释块的首个词如果是库里某个声明的名字、却不是紧跟其后的那个声明，它就是悬空的。同一检查跑出了 5 处**本次之前就有**的错位（`internal/app/panes.go` 的 `CloseOthers` 说明压在 `MoveTab` 上、`internal/store/settings.go` 的 `Settings` 说明压在 `Session` 上、`internal/app/address_test.go`、`internal/ui/dialogs_ui_test.go`、`internal/ui/palette_test.go` 各一处），这次没动，记在 `docs/todo.md`。

## ADR-61 隧道窗口：每种关法都走保存，状态行能起停，缺什么就说什么

**状态**：采纳（2026-11-24）

**背景**：用户贴出隧道窗口的截图问「查看这个页面的保存逻辑」，随后说「你想想界面究竟该怎么优化」。读码后确认了三处会丢数据或说谎的地方，以及一串只差一句措辞的地方（ADR-53/54/55/56/57/58 之后逐条补丁留下的缝）：
- **Esc 与点遮罩绕过保存**：`internal/ui/modal.go` 的 `modalCard` 把 `TunnelsOpen` 交给 `myui.Modal`，mygo 的 `coreDialogBase` 在 `back.Clicked() || back.OverlayShortcut(0, KeyEscape)` 时直接 `*open=false`，不经过 `CloseTunnelForm`；而 `TunnelForm` 没有重置、`TunnelFrom` 还在，重开再点 `Close` 会把「已经被关掉丢弃」的输入写盘。
- **切行丢输入**：`EditTunnel` 无条件用存储值覆盖表单，敲了一半的名字点另一行就没了。
- **写盘失败会重复追加**：`saveTunnel` 先改内存再 `saveHosts`，失败不回滚；重试时 `TunnelFrom.Listen` 在内存里已经不存在（换了端口），走「新条目」分支把同一个 spec 再追加一次。
- **「状态」名下没有状态**：表单里只有一个 `Auto` 复选框，真正的起停是左行 11px 的 `▶`/`■`（命中区约 11×11），界面上没有任何一个字说这条隧道现在在不在听。
- 其余：空名行一律显示 `New tunnel`（几条并列时分不清）、`Not finished` 不说缺什么、行内重复主机名、`-` 一颗按钮点一下就地删除、监听端口与目标地址要等保存才报错、表单比 640 高的窗口还高（ADR-51 记过）。

**决定**：
- 四种关法同一条门：`tunnelsDialog` 记下画卡之前的 `shown`，画完若 `shown && !st.TunnelsOpen`（Esc、点遮罩的路径）就 `st.Act.Do(func(){ st.Act.CloseTunnelForm() })`，`Do` 在下一轮主线程跑，保存失败时 `CloseTunnelForm` 又把 `TunnelsOpen` 抬起来。`Close` 按钮原本就走 `CloseTunnelForm`，两条路从此一样。
- `EditTunnel` 换行前先保存：`TunnelFrom != nil` 且目标不是当前这条、且 `tunnelFormChanged()` 为真时先 `saveTunnel()`，失败就停在原行（窗口不关、报错写在 `TunnelErr`）。
- `saveTunnel` 写盘前 `saved := a.forwardsOfAll()`，`saveHosts` 失败 `a.restoreForwards(saved)`；保存成功后把 `TunnelFrom` 更新成刚写下的 `Host`+`Listen`，所以第二次关闭是「改」而不是「再追加一条」。
- 表单顶部加状态行（`tunnelStatus`）：`● 已停止 127.0.0.1:8080` + 一颗 `Start`/`Stop`（直接 `Act.StartTunnel`/`StopTunnel`，与行尾 glyph 同一对动作）；不完整的隧道 `Start` 灰着并带 tooltip 说缺什么。它画在被 `Disabled(locked)` 包住的表单之外，所以在听的那条也按得到 `Stop`。
- 缺项说缺项：`store.Forward` 的判断收进 `missingForward` → `ui.Tunnel.Missing` → 行第二行与 `Start` 的 tooltip；`readyForward` 改成 `missingForward(f) == ""`，只有一个地方说「缺什么」。
- 空名行按监听地址显示（`tn.Spec.Listen`，tooltip 仍是完整 `Title()`），删掉行内重复的 `· 主机名`。
- `-` 改成两次：第一次把 `TunnelDel` 记成 `host+"\x00"+listen` 并把按钮写成 `Forget?`，第二次才 `DeleteTunnel`；换行、关窗都清空它。
- 输入即校验（`tunnelListenIssue`/`tunnelTargetIssue`）：监听端口不是 0..65535、目标端口不是 1..65535、目标地址缺、同主机同地址被另一条占着，四种都在框下红字说，不必等保存。app 侧 `tunnelSpec` 仍保留同一批判断——ui 不能 import app，这是 ADR-60 记过的同类重复，只在措辞上对齐。
- 选 `0.0.0.0` 时下面红字说「同网段的机器都能连到这个端口」；`Auto` 不再挂在 `Status` 名下，单独一行。
- 没选中时右半边不再是一整块灰表单，而是一句话加一颗 `New tunnel` 主按钮（没有承载主机时灰着，原因写在上面）。
- 布局压扁：类型三张卡与「监听于」两张卡换成 `pickChip`（`Row` + `Radio` + 地址，`Padding(3,8)`），`pickCard` 只剩类型用；省下的高度留给预览与提示。
- 顺手按 ADR-60 的规矩拆文件：`tunnelsdialog.go` 398 行改完 604，问一句「这里有第二件事吗」——有，左边列表与「表单的字是什么意思」各一件，于是 `tunnelpicker.go`（`tunnelPicker`/`tunnelPickRoom`/`pickCard`/`pickChip`）、`tunneldraft.go`（`ForwardOf`/`tunnelPreview`/`orQ`/`portIn`/`fieldNote`/`tunnelListenIssue`/`tunnelTargetIssue`）。
- `ForwardOf` 里勾着 `Auto` 时不再写 `Auto: &false`：`store.Forward.Opens()` 把 `nil` 读作开，勾着就等于默认，写 `nil` 才让「没动过的表单」与存储值相等（`tunnelFormChanged`/底部提示依赖这一点）。

**后果**：
- 行数（改前→改后）：`internal/ui/tunnelsdialog.go` 398 → 332，`internal/ui/tunnelpicker.go` 新增 158，`internal/ui/tunneldraft.go` 新增 160；`internal/ui/tunnels.go` 303→323（`Missing` 字段、行名回退地址、glyph 命中区 11→`FontSize(12)+Padding(6,8)`）；`internal/app/tunnelform.go` 258→341（`tunnelFormChanged`/`forwardsOfAll`/`restoreForwards`，`EditTunnel`/`CloseTunnelForm`/`saveTunnel` 三处判断）；`internal/app/tunnelstart.go` 118→127（`missingForward`）；`internal/app/tunnels.go` 211→212；`internal/store/config.go` +9（`Forward.Same`）；`internal/ui/ui.go` 372→376（`State.TunnelDel`）；`internal/i18n/zh.go` 455→486（20 条新译条）；测试 `internal/ui/tunnels_test.go` 431→706、`internal/app/tunnels_test.go` 661→820。
- 行为变化（其中「Esc/点遮罩保存」「切行先保存」两条已被 ADR-62 推翻，改成取消与拦下）：Esc 与点遮罩现在保存；切行先保存、保存不了不切；写盘失败回滚且重试不重复追加；状态行可起停；空名行按地址区分；`-` 要按两次；四种填写错误在框下就出现；勾着「连接时自动打开」的表单与存储值相等（底部不再一开窗就说「已改动」）。
- 反向验证（改回一处，看测试报什么）：`tunnelsDialog` 的 `if shown && !st.TunnelsOpen` 关掉 → `TestDismissingTheBoxSavesWhatWasTyped`「dismissing the box skipped the save」；`saveTunnel` 不调 `restoreForwards` → `TestARefusedWriteLeavesTheTunnelsAsTheyWere`「a write that failed left \"renamed\" in the list」；行名回退改回 `T("New tunnel")` → `TestATunnelRowSaysWhenItIsNotFinished`「a tunnel that is not finished is not named as one」。
- 新增测试：ui 的 `TestTheStatusLineStartsAndStopsTheTunnel`、`TestATunnelThatIsNotFinishedCannotStart`、`TestTheFormSaysWhatIsWrongBeforeTheSave`、`TestEveryInterfaceSaysWhatItOpens`、`TestForgettingATunnelAsksTwice`、`TestDismissingTheBoxSavesWhatWasTyped`、`TestTheFooterSaysWhatClosingWouldDo`；app 的 `TestARefusedWriteLeavesTheTunnelsAsTheyWere`、`TestPickingAnotherTunnelSavesTheOneOnScreen`（`configIn`/`blockedConfig` 帮手把 `hosts.json` 指到可写目录与一个「不是目录」的路径）。
- 没做：删除仍无撤销（只是多了一次确认）；状态行没有「重试」按钮，失败原因在 tooltip 与行第二行；`tunnelSpec` 与 ui 的两处校验仍是两份实现（ADR-60 同类问题，若要合一得把「一条隧道缺什么」整体搬到 store）。

## ADR-62 隧道窗口的写盘收回到「应用 / 取消 / 确定」三颗按钮上

**状态**：采纳（2026-11-24）

**背景**：用户看完两行同名隧道后要求「改一下，增加 确定 取消 应用」。ADR-61 把「关就是存」贯彻到每条出路，代价是：想放弃改动的人只能按 `−` 删掉重来或手动改回原值；点错一行就把半截输入写进 `hosts.json`，事后分不清哪次是自己要的；没有「保存但不关」，改完想立刻起停一次得先关窗再点行尾的 `▶`。

**决定**：
- 表单是缓冲区，只有三颗按钮写它：`Apply`（`ApplyTunnel`，写、留在原行）、`OK`（`CloseTunnelForm`，写、关窗）、`Cancel`（`CancelTunnel`，不写、关窗并清空 `TunnelForm`/`TunnelFrom`/`TunnelErr`）。顺序是 Apply / Cancel / OK，OK 是主按钮。
- `Esc` 与点遮罩走 `CancelTunnel`：`tunnelsDialog` 仍记 `shown`，画完若 `shown && !st.TunnelsOpen` 就 `Act.Do(CancelTunnel)`。ADR-61 的「四种关法同一条门」保留，门从「保存」换成「取消」。
- `Apply` 只在有改动时可达：`!picked || locked || !dirty` 时 `Disabled(true)`，`dirty` 是 `!tn.Spec.Same(ForwardOf(st.TunnelForm))`；`ApplyTunnel` 自己再查 `TunnelFrom != nil && tunnelFormChanged()`，写成功后清 `TunnelErr`（上一次的拒绝已经过期）。
- 切行不再写盘也不再丢：`tunnelBusy()` 在有未写改动时置 `TunnelErr = "Apply the change, or cancel it, before picking another tunnel."` 并返回真，`EditTunnel`/`NewTunnel`/`DuplicateTunnel` 直接返回；`DeleteTunnel` 只在删的正是表单上那条时拦；`MoveTunnel` 不换表单，不拦。
- `CancelTunnel` 清空表单而不从存储回填：`OpenTunnelForm` 在 `TunnelFrom == nil` 时本来就会清，回填等于把取消做成一次隐式读取。
- 底部一句话改成说「现在有什么可写」：无选中 → `Nothing picked: OK or Cancel closes this box, and + makes a tunnel.`；在听 → `It is listening: stop it before you change it.`；有改动 → `Changed: Apply keeps it, OK keeps it and closes, Cancel drops it.`（`t.Accent`）；否则 `Nothing changed yet.`。

**后果**：
- 行数（ADR-61 之后 → 本 ADR 之后）：`internal/ui/tunnelsdialog.go` 332 → 351（底部三颗按钮、`tunnelFooterHint` 改写），`internal/app/tunnelform.go` 341 → 381（`ApplyTunnel`/`CancelTunnel`/`tunnelBusy`，`EditTunnel` 的一次判断换成一次 `tunnelBusy()`），`internal/ui/actions.go` 234 → 244（接口加 `ApplyTunnel`/`CancelTunnel`），`internal/i18n/zh.go` 486 → 487（换掉 3 条、加 4 条），`internal/ui/tunnels_test.go` 706 → 732，`internal/app/tunnels_test.go` 820 → 862。
- 行为变化：Esc 与点遮罩不再保存而是丢弃；切行、`+`、复制在有未写改动时被拦下并说明原因；`Apply` 写完不关窗、成功后清掉上一次的错误；`OK` 与原来的 `Close` 同义（写不进去仍留窗并说明）。
- 被本 ADR 推翻的 ADR-61 三条：「四种关法都走保存」→ 走取消；「`EditTunnel` 换行前先保存」→ 拦下不换行；「底部一句话说关闭会保存」→ 说有什么可写。ADR-61 其余决定（状态行、缺项、空名回退地址、两次删除、输入即校验、拆文件）不变。
- 测试：`TestDismissingTheBoxSavesWhatWasTyped` → `TestDismissingTheBoxDropsWhatWasTyped`（`closing` 替身同时记 `cancelled` 与 `saved`）；`TestTheFooterSaysWhatClosingWouldDo` → `TestTheFooterSaysWhatThereIsToWrite`（无改动时点 `Apply` 不许动，`applying` 替身记 `applied`）；`TestPickingAnotherTunnelSavesTheOneOnScreen` → `TestPickingAnotherTunnelWaitsForTheButtons`；新增 `TestCancelDropsWhatWasTyped`（取消后存储没变，重开读到原值）。
- 反向验证：dismiss 改回 `CloseTunnelForm` → `internal/ui/tunnels_test.go:652`「dismissing the box skipped the cancel」；`apply.Disabled` 的判断短路成 `false` → `internal/ui/tunnels_test.go:711`「Apply kept a form with nothing typed in it」；`tunnelBusy` 恒返回假 → `internal/app/tunnels_test.go:805`「the box moved to &{Host:root@10.0.0.2:22 Listen:127.0.0.1:8082} with a change nothing wrote」。
- 没做：`OK` 在表单有错时与 `Apply` 一样留窗说原因，没有单独的「有错就不许关」；取消不删掉 `+` 刚建的空隧道（要靠 `−` 两次）；三颗按钮没有键盘快捷键（`Esc` 已占给取消）。

## ADR-63 Windows 的壳列表从写死的两行改成探测 PATH

- **状态**：采纳 2026-11-24
- **背景**：`internal/app/shells_windows.go` 原来是一个写死的表：`cmd.exe` 与 `powershell.exe`，注释的理由是「Windows 一定带着这两个 console host，缺了是机器坏了」。POSIX 一侧一直是问机器（`internal/app/shells_other.go`：`$SHELL` + `/etc/shells` + `exec.LookPath`），于是装了 PowerShell 7 的 Windows 机器永远种不出 `pwsh` 那一行，用户只能自己 `+` 建一条。`D:\Sou\go\wt-go` 的 `internal/sys/shell_windows.go` 早就是候选表 + `exec.LookPath`（`pwsh7`/`powershell`/`bash`/`cmd`/`nu`，再加注册表里的 WSL 发行版），并且写明「不在 PATH 上的壳不列：常见安装位置是猜的，猜错的那台最需要它」。
- **决定**：
  1. Windows 侧也探测：候选表 `pwsh.exe` → `powershell.exe` → `cmd.exe`，逐个 `exec.LookPath`，查不到的**不写行**。
  2. 行的名字去掉 `.exe`（`pwsh`、`powershell`、`cmd`），`Command` 存探测到的绝对路径；这与既有约定一致（`internal/app/shells.go:50-53`：一行读作 `cmd` 而程序是 `cmd.exe`），也让「重新探测」能按路径把发现来的行挪到新位置（ADR-40）。
  3. 不抄 wt-go 的 WSL 发行版：那要读 `HKCU\Software\Microsoft\Windows\CurrentVersion\Lxss` 并拼 `wsl.exe -d <distro>`，与本次需求无关，留到有人要的时候。
- **后果**：
  - 新机器种出 `pwsh` / `powershell` / `cmd` 三行（有哪个写哪个），行名与程序分开，`shell:cmd` 这类记住的 tab id 不变。
  - 已经在用的是 `hosts.json` 里的行，启动不会再种（`seedShellHosts` 只在没有壳行时动手），要靠设置页「高级 → 重新探测」（ADR-39）：它补上 `pwsh`，并把 `cmd`/`powershell` 两行的程序改写成绝对路径。
  - `cmd.exe` 不在 PATH 上的畸形机器不再有 cmd 行——按 ADR-40 的口径，一行跑不起来的壳不如没有，用户可以用 `+` 自己指定绝对路径。
  - 新增 `internal/app/shells_windows_test.go` 四条：三行齐全且顺序是 pwsh 先、缺的壳不种、行名去掉 `.exe` 而程序是绝对路径、PATH 空则无行。

## ADR-64 `--install` 把构建装到 `~/.local/opt/sshterm`，装过去的那份不带 `data/`

- **状态**：采纳 2026-11-30
- **背景**：要在 Linux 桌面上本机装一份跑，照 `/home/user/Sou/wt-go/Scripts/build.sh` 的 `--install` 做：按产物旁的 `.mygo-files` 复制到一个目录，写一份菜单项。wt-go 那份顺手把 `data/` 也带过去——它的 `data/` 是设置所在，升级要留着。sshterm 的 `data/` 不是设置目录的别名，而是「便携版」的判据（ADR-33）：exe 旁有 `data/` 是便携版，没有才是安装版、设置写 `~/.config/sshterm`，关于卡片的「运行方式」也按这个说。
- **决定**：
  - `scripts/build.sh --install`：只认 Linux 桌面（macOS 出 `.app`、Windows 出安装器，都不是「一个目录 + 一个可执行文件」），与 `--package` 互斥（`scripts/build.sh:90-93`，exit 2）。
  - 源是产物旁 mygo 写的 `.mygo-files`，不是脚本里再抄一份文件表：mygo 自己的安装器按同一份升级，两边不会各说一套。`data` 与 `sshterm.desktop` 两个条目跳过。
  - 每个文件先 `cp` 成 `<name>.new` 再 `mv -f` 过去：跑着的 sshterm 占着可执行文件，Linux 拒绝原地写（ETXTBSY），换名字总是允许的（`scripts/build.sh:276-284`）。
  - **不给安装目录建 `data/`**：设置留在 `~/.config/sshterm`，升级不必搬档案，关于卡片写「安装版」。
  - 菜单项：`sshterm.desktop` 的 `Exec` 改写成 `"$app_dir/sshterm"`、`Icon` 改成 `$app_dir/icon.png`（mygo 写的是程序名，只有站在那个目录里才解析得到），落到 `${XDG_DATA_HOME:-$HOME/.local/share}/applications/sshterm.desktop`，旁边有 `update-desktop-database` 就刷一次菜单缓存。
- **后果**：
  - 与 wt-go 的差异有理由：wt-go 装过去的那份是**便携**的（`data/` 里就是它的 `settings.json`）而 sshterm 的设置本来就在 `~/.config/sshterm`，再塞一个 `data/` 只会让 `store.Portable()` 把菜单里点开的那份叫成「便携版」（ADR-33），与「装到本机」这个动作对不上。
  - 本地档案不跟着装：`build/linux-amd64/data/` 里真机测出来的 hosts、主题不会被带过去，装好的那份从空档案开始（照 ADR-37 种一遍探测到的壳）。
  - `scripts/build.ps1` 不加 `-Install`：Windows 的本地安装是 NSIS 安装器，本仓库不随发行（ADR-11）。
  - 卸载就是删三样：`~/.local/opt/sshterm/`、`~/.local/share/applications/sshterm.desktop`、`~/.config/sshterm/`；脚本不留别的状态。
  - 实拍（`HOME` 指到临时目录，跑两遍 `./scripts/build.sh --install`）：装出 6 个文件——`sshterm`、`libghostty-vt.so`、`LICENSE`、`icon.png`、`sshterm.png`、`sshterm.desktop`（`Exec="/…/.local/opt/sshterm/sshterm"`、`Icon=/…/.local/opt/sshterm/icon.png`），没有 `data/`；第二遍仍是这 6 个，没有 `.new` 残留；`--package --install` 打印 `[ERR] --package 只出分发包，--install 装到本机：只能挑一个。` 并 exit 2。
  - 行数：`scripts/build.sh` 239 → 301（参数、`--help`、头部注释、末尾的安装段）。
  - 没做：不写 `~/.local/bin` 的软链（PATH 上的命令名留给打包器与包管理器），不卸载，不校验 `Exec` 指的那份是不是同一个版本（菜单项与目录一起被覆盖，这里只能是新的）。

## ADR-65 非 Windows 上「记住密码」用这份拷贝自己的密钥文件 + AES-GCM

- **状态**：采纳（2026-11-30）。
- **背景**：设置里的「记住密码」在 Linux 上一直是坏的——`internal/store/secret_other.go` 的 `Protect` 只返回 `saving passwords needs Windows`，于是勾了也没用，每次连接都再问一遍密码（隧道那边还会因此写 `E_NO_LINK`，见 ADR-60 与 `docs/todo.md`）。ADR-11 把它记成「Linux 用户只能靠私钥或交互输入密码」，用户报的「这个项目记住密码是坏的」就是这条。
- **决定**：非 Windows 上 `Protect`/`Unprotect` 用 AES-256-GCM，密钥是这份数据目录里 `secret.key` 的 32 个随机字节（首次封装时 `O_EXCL` 建，0600；两个窗口同时启动只会有一个赢，输的那个读赢家的）。密文加 `loc1:` 前缀，与保管库的 `vault1:`、Windows 的 DPAPI blob 区分（base64 字母表里没有 `:`，DPAPI 的密文撞不上）。`Unprotect` 从不造密钥：密钥文件没了就报错（`%s: gone, so the password it sealed cannot be read`），不静默返回空。
- **后果**：
  - 威胁模型写明白：它挡住的是「hosts.json 单独外泄」与「顺手 grep 到明文」，挡不住能读整个数据目录的人——和这份拷贝自己的 ssh 私钥同一档。想要更强的就用主密码保管库（ADR-8），两者的选择在设置 → 安全 那页的说明里分开写：`internal/ui/secretnote_windows.go`（Windows 账户）与 `secretnote_other.go`（密钥文件）。
  - 便携版把 `data/` 一起搬走时密码跟着能读，这正是便携版想要的；LCD：把 `secret.key` 与 `hosts.json` 一起发给别人等于把密码也发了。
  - 从 Windows 搬来的 `hosts.json` 里的 DPAPI 密文在 Linux 上读不出（`not a password of this machine`），`secretOf` 记一行 `vault: …` 并回空，连接改问密码——与之前的行为一致，不静默失败。
  - 测试：`internal/store/store_test.go` 的 `TestSecret` 现在三平台都要求「封装成功、不等于明文、两次封装字节不同、往返对、密钥文件没了读不出、0600」；`internal/app/secret_test.go` 的 `TestASavedPasswordComesBack` 走一遍 `KeepPassword` → `saveHosts` → `store.LoadHosts` → `secretOf`。
  - 没做：不接 keyring（Secret Service / KWallet 要引 DBus 依赖，等有需求再单开一条 ADR），不做密钥轮换（删 `secret.key` 等于丢掉已存的密码）。

## ADR-66 隧道缺凭据单成一码，按 Start 就地问 password

- **状态**：采纳（2026-11-30）。
- **背景**：隧道改成借自己的链接以后（ADR-34、ADR-49），链接拨不上时行上只有一句 `E_NO_LINK`「连不上这台主机」，真原因只在 tooltip 与 stderr 里；而最常见的真原因是本地就看不出的一点——这台主机没有能读的钥匙、也没人存过 password，`internal/app/sshauth.go` 的 `authMethods` 在拨号前就返回 `no credentials: give a key or a password`。标签页遇到这种失败会弹卡问（`internal/app/conn.go` 的 `dialAsk` → `wantsPassword`），隧道没有这条路，于是用户点 `Start` 只看到红字，把隧道当成坏的（m00209、m00255）。
- **决定**：
  - `internal/app/link.go` 的 `link` 多记一个 `code`：`linkCode` 把 `wantsPassword(err)` 认成 `codeNoCreds`（`E_NO_CREDS`），其余仍是 `codeLinkFailed`（`E_NO_LINK`）；`syncTunnels` 用它，行上分别写「这台主机没有可用的密钥或密码」与「连不上这台主机」。
  - 用户自己按的 `Start`（`tunnelAsk{asked: true}`，含 `SetTunnelAuto` 打开的那次）失败在 `E_NO_CREDS` 时，`askTunnelPassword` 把 `ui.Ask` 立起来；`Ask.TunnelListen` 说明这条问题来自哪条隧道，卡片多写一行「隧道要它才打得开：<地址>」，按钮是「启动隧道」。
  - 答完走 `ui.Actions.StartTunnelWith(host, listen, password)` → `startTunnelOn(..., tunnelAsk{asked: true, secret: password})` → `borrowLinkWith`，`link.secret` 只喂这一次拨号（`dialLink` 用完即清，之后照旧问保管库）；卡片按 `Ask.Busy` 留在上面直到这条链接有结果，`answeredTunnel` 收掉它。
  - 表单上「状态行」下面再画一行 `Tunnel.Err`（截 72 字，全文仍在 tooltip 里）：按钮就在旁边，失败原因不该只在悬停里。
  - 窗口关着时 `syncTunnels` 先把每条链接的 `why`/`code` 抹掉：红字只属于打开着的那扇窗，不跨窗口留到下次。
  - 启动时自动开的隧道（`openAutoTunnels`，`asked: false`）不弹卡：开机就顶一张问密码的卡比一句红字更烦。
- **后果**：
  - 隧道与标签页在「没有凭据」这条路上终于一致：问一次、能记住（ADR-65 之后非 Windows 上真的记得住）、记住了就不必再问。
  - 一条隧道问出来的 password 默认只活这一次；要留住靠卡片上那个「记住密码」勾，它写的仍是主机上的 `secret`，所以之后标签页也用得上。
  - `borrowLinkWith` 让链接可能带着别人的 password 拨号：只在 UI 线程写入、拨号一开始就清空，`link` 的字段仍只被窗口线程与 `Do` 串行访问（ADR-36）。
  - 施工时踩到的一处：清理 `l.why` 放在 `syncTunnels` 末尾没用，列表已经拍好了快照——必须放在开头。
  - `forwards.start` 这条控制接口走的是不弹卡的 `startTunnelOn(host, *want, tunnelAsk{})`：脚本给不了卡片的答案，卡片只会挡住窗口；它照旧回 `state: dialing`，失败在 `forwards.list` 里以 `E_NO_CREDS` 显形。
  - 实拍（`tmp_verify/`，`-mcp` 驱动真窗口）：`forwards.start` 之后 `ui.state` 的 `dialog` 是 `ask`，隧道行写「这台主机没有可用的密钥或…」，`forwards.list` 里那条 `running: []` 且 `auto: true`。

## ADR-67 四处界面各开一扇窗：关于、隧道、设置、新建连接不再共用一张卡

- **状态**：采纳（2026-12-01，分四段落地：关于 → 隧道 → 设置 → 新建连接）。
- **背景**：同一个程序的四处「页面」长得像四个程序——新建连接是**独立系统窗口**（`internal/app/app.go:192` 的 `mygo.NewWindow`，`Content: ui.DialogView`），设置是**主窗口里的标签页**（`internal/ui/settings.go:146` 的 `settingsTab`，`tabs.go:54/215/307` 还把它当伪标签算焦点），隧道与关于是**主窗口上的模态卡片**（`internal/ui/tunnelsdialog.go:49`、`internal/ui/about.go:47` 的 `myui.Modal`）。导航行写了三套（26 高圆角 5、36 高 `listRow` 圆角 6、220 宽列表），底部按钮四种措辞（`Save`／`Apply`+`OK`／`OK`／`Done`），Esc 只有卡片能关，间距还有 14/18/16/24 四种。用户的原话是「四处逻辑不合理…没有统一」。
- **决定**：
  - 四处**各开一扇独立系统窗口**：`internal/app/forms.go` 是唯一的开窗处，`form`（`formConnect`/`formSettings`/`formTunnels`/`formAbout`）对应 `ui.Surface` 的同名值；每扇窗的标题、尺寸、最小尺寸、`StateKey`（记住位置）、内容、关闭时该抹掉的 flag 都写在 `formSpec` 一张表里。
  - **都不是模态**：`Parent` 指向主窗口（跟着它关闭、压在它上面），但不设 `Modal`，所以设置开着也能点终端、两扇窗可以同时开。
  - 每扇窗自己画标题条：`ui.windowBar`（40 高、`DragWindow`、右侧 ✕），✕ 与 Esc 都走 `Actions.CloseSurface(ui.Surface)`，窗口只关自己，不再有「关掉连接窗把别的卡一起收掉」的 `dropDialogs`。
  - **窗口在 = 开着**：状态只剩一个来源。`formSpec.closed` 在窗口关闭时把对应状态（`About`、`TunnelsOpen`、`SettingsOpen`、`Adding`/`Edit`）还原。
  - 一次问答的临时卡片（密码/主机键 `askDialog`、保管库 `vaultDialog`、重命名、结束进程、命令面板）**仍然**是主窗口上的模态卡：它们是问一句就走，不是可以拖到另一个显示器的页面。
- **后果**：
  - 新窗口必须第一句 `st.paint(c)`（ADR-32 的教训），否则就是一整片没画背景的空白；`StateKey` 决定它开在哪；关窗只关自己。
  - `a.dialog`（连接窗）与 `openDialog`/`closeDialog`/`dropDialogs` 随第四段删掉（`Do`/`Invalidate` 遍历 `a.forms` 逐个 `Invalidate`）；`ui.state` 多一个 `windows`（开着的窗的名字，固定顺序），`dialog.open`/`dialog.close` 的答复也带上它——`dialog` 仍是老口径的「一个名字」，脚本不用改。。
  - 设置不再是标签页：`tabs.go` 里 `SettingsOpen` 的伪标签分支、`workarea.go:31/39` 的绕行都要删，`Ctrl+,` 只开窗。
  - 关于卡不再由主窗口 `view.go` 画（`aboutDialog` → `aboutCard`，只画内容），`AboutView` 画 bar+内容；`Done` 与 ✕ 都是 `CloseSurface(SurfaceAbout)`。
  - 已落地第一段：`internal/app/forms.go`（新）、`internal/ui/surface.go`（新）、`ui.windowBar`（`dialogs.go` 由 `dialogBar` 抽出）、`ui.AboutView`/`aboutCard`、`Actions.CloseSurface`；`internal/app/about.go` 的 `OpenAbout` 改为 `openForm(formAbout)`；`docs/` 三处同步。`go build`/`go vet`/`go test ./...` 全绿，新增 `TestTheCardHasABarOfItsOwn`。
  - 已落地第二段（隧道）：`internal/ui/tunnelsdialog.go` 的 `tunnelsDialog` → `TunnelsView`（`st.paint(c)` + `windowBar` + 左 `tunnelPicker` + 1px 分隔 + 右 `tunnelFields` + 底部提示与三颗按钮），`TunnelsOpen` 不在这条路上写；标题条的 ✕ 与 `Esc` 都 `Act.CancelTunnel`（表单是缓冲区，不写就关，ADR-62），`chrome.go` 的隧道按钮与 `view.go` 的空态按钮都改为请 app 开窗（`Act.OpenTunnelForm`）；`showTunnels`/`hideTunnels`/`dropTunnels` 在 `internal/app/forms.go`，`SurfaceTunnels` 走 `hideTunnels`；`tunnelFieldsRoom(c)`/`tunnelPickRoom(c)` 改取这扇窗自己的高度（原来读 `State.WindowH`，在 940×720 的独立窗里只剩 120，表单只画出前三行）；`takeKeys()` 改看 `overlayDialog()`（`Ask`/`Adding`/`SettingsOpen`），窗口不再抢键盘。新增 `TestTheTunnelWindowHasABarOfItsOwn`、`TestAWindowOfItsOwnLeavesTheKeyboard`，`TestTheFormHasRoomInATightWindow` 改成断言最后几个字段都在屏上。
  - 已落地第三段（设置）：`internal/ui/settings.go` 的 `settingsTab` 与 `settingsHead` 删掉（导航栏那行 15pt 的「设置」也删了：标题条已经写着），新增 `SettingsView`（`st.paint` + `windowBar(T("Settings"), CloseSettings(false))` + `settingsPage`，`Esc` 同 ✕）；`CloseSettings(keep)` 先写盘或还原，再 `Act.Do(CloseSurface(SurfaceSettings))`，窗口由 `formSpec.closed` 抹掉 `SettingsOpen`/`ResetAsk`/`ProbeNote`；`internal/app/forms.go` 加 `formSettings`（900×680、最小 780×560、`StateKey: "form-settings"`）；`OpenSettings` 改为 `openForm(formSettings)`；`tabs.go`/`workarea.go`/`ui.go` 的 `SettingsOpen` 分支删掉（`overlayDialog()` 只剩 `Ask`/`Adding`）；`closeFormWindow` 在没有窗口时也调用 `spec.closed`（测试里 `Win` 为 nil，否则 flag 会留在真）。测试：`TestTheSettingsAreATabOfTheStrip` → `TestTheSettingsAreAWindowOfTheirOwn`，新增 `TestTheSettingsWindowClosesItself`；`TestOpeningASessionLeavesThePage` 仍绿（`leavePage` → `CloseSettings(true)` → `CloseSurface`）。截图核过 900×680 的设置窗。
  - 已落地第四段（新建连接，ADR-67 收尾）：`internal/ui/dialogs.go` 的 `DialogView` → `ConnectView`（`st.paint` + `windowBar(T("New session"), Act.CloseForm)` + `dialogBody` + `dialogFooter`，`Esc` 与 ✕ 都是取消），卡片不再由主窗口画；`internal/app/forms.go` 加 `formConnect`（720×660、最小 660×560、`StateKey: "form-connect"`、`closed` 抹 `Adding`/`Edit`），`a.dialog`/`openDialog` 与 `closeDialog` 删掉（`actions_form.go` 的两处改调 `closeFormWindow(formConnect)`），`dropDialogs` 去掉 `a.About = nil`（那已由 `formSpec.closed` 管）；`App.Windows()` + `formNames` 报开着的窗，`ui.state`、`dialog.open`、`dialog.close` 都带上；新增 `internal/app/forms_test.go`（2 个）。

  - 第五扇窗（会话设置）与关于窗的高度由 ADR-68 定：`formSession` 620×440，`formAbout` 460×430。
  - 五扇窗共用一个骨架：`internal/ui/dialogs.go` 的 `formWindow(c, title, close, body)`（`paint` + `Column(Fill)` + `windowBar` + `Esc` 同 ✕），`dialogBar` 随之删掉；`新建连接` 因此补上 `Esc`（ADR-68 之后补的）。
## ADR-68 会话设置也独立成窗，窗的大小按内容定

- **状态**：采纳（2026-12-01）。
- **背景**：ADR-67 把四处界面搬成独立窗，剩下的第五处——会话 → 首选项 → 会话设置——还在标签条里当一张卡（`internal/ui/session.go` 的 `sessionTab`，`workarea.go:40` 用 `tabStrip(c, i, extra...)` 把它塞在会话标签后面）。用户的原话是「会话设置也是标签页」。这是一页设置站在会话的位置上：它的 ✕ 与关掉一个会话的手势一样，`!st.SessionOpen` 三分支（`tabs.go:54/55/215`）要专门让最后一个会话失掉 accent，而标签条本来就只是会话的标签条。同一次里还有一处尺寸问题：关于窗按 620 高开（`internal/app/forms.go` 的 `formAbout`），卡片内容只占约 370，下面是整片背景，用户说「关于界面上下太高了」。
- **决定**：
  - 会话设置是**第五扇窗**：`ui.SurfaceSession`、`app.formSession`（620×440、最小 520×380、`StateKey: "form-session"`、内容 `ui.SessionView`、`closed` 抹 `SessionOpen`），和另外四扇同一套 `formSpec`、同一条 `windowBar` + `CloseSurface` 门。
  - **标签条只说会话**：`sessionTab` 删掉，`tabStrip` 的 `extra ...func()` 参数删掉，`tabs.go` 三处 `!st.SessionOpen` 一起删；`SessionOpen` 从此只是「窗开着」的镜像（`closed` 抹，`leavePage()` 关）。
  - 窗的默认高度**按内容定**：关于 460×430（最小 420×340），会话设置 620×440。尺寸表写在 `formSpec` 里，改内容时一起改。
- **后果**：
  - `Cancel`/✕/`Esc`/`session.settings open:false` 都只关窗不写盘（表单仍是副本，ADR-62 的规矩），`OK` 先 `Act.SaveSession(s)` 再关；`SaveSession` 里 `SessionOpen` 不再被写，关窗由 `formSpec.closed` 负责。
  - `OpenSessionSettings` 已开着就不再重置副本（`hasForm(formSession)` 挡住），`openForm` 只把窗拿到前面。
  - `leavePage()`（开新标签页前）关这扇窗而不写盘，和它的 ✕ 一样；`Show()` 不变。
  - `session.settings` 的 `open` 改成读 `hasForm(formSession)`，与 `settings.open` 的口径一致；`ui.state` 的 `windows` 会多一个 `session`。
  - 代价：一处判断变成两处（`SessionOpen` 与窗口），所以只由 `formSpec.closed` 一处写 false，别处只读。
  - 测试：`TestTheSessionDialogShowsTheFourFields` 改画 `SessionView`、`OK` 断言的是「关 `SurfaceSession`」；`TestTheSessionSettingsAreATabToo` → `TestTheSessionSettingsHaveAWindowOfTheirOwn`（有标题条、✕ 只发 `SurfaceSession`、主窗标签条里没有它）；`TestPickingATabLeavesTheSessionForm` → `TestPickingATabLeavesASessionWindowAlone`（点会话标签不再关它、也不写盘）。截图核过两扇窗：关于 460×430、会话设置 620×440。

## ADR-69 广播输入删掉：暂时用不到，relay 只留触发器与历史

- **状态**：采纳并已落地（2026-12-01）。
- **背景**：用户 2026-12-01 的原话是「去除广播输入功能，暂时用不到」。它当时占四条界面入口（标签页右键菜单的复选框、命令面板 Window 组的「Toggle broadcast」、状态栏右半的「广播输入」字样、`ui.state` 的 `broadcast` 键）与三个工具面的口（`sessions.broadcast`、`snippets.run` 的广播分支），核心是 `relayConn.Write` 里的 `relay()` 与 `App.raw`/`rawMu`（让广播只写一次、不从 relay 绕回来）。
- **决定**：整条删掉，不留「关着」的开关：`ui.State.Broadcast`、`internal/app/relay.go` 的 `relay`、`App.raw`/`rawMu`、`Act.SetBroadcast`/`Act.ToggleBroadcast`、`tabMenu` 与 `commands()` 里那两条、`statusFacts` 里那一段、`store`/`app` 两处镜像、`sessions.broadcast` 工具、`snippets.run` 的广播分支、i18n 的「广播输入」。触发器回写的路径因此从 `a.raw[s]` 换成直接写 `s.Conn`（当成 `io.Writer`）。
- **后果**：
  - `relayConn` 只剩两件事：`Read` 先 `feedTriggers` 再返回，`Write` 先写下去再 `recordInput`。`internal/app/relay.go` 77 → 44 行。
  - 触发器**行为不变**（仍直接落在服务器上，不进历史、不进日志文件），只是那条路径不再借 `App.raw` 表：`s.Conn` 为 nil 时什么都不写。`internal/app/triggers_test.go` 的 `TestATriggeredLineIsTypedAtTheServer` 看的是 `bufferConn` 收到的字节。
  - 工具表 69 → 68（`go run ./cmd/toolsmd -write docs/api-tools.md`），`ui.state` 少一个顶层键 `broadcast`；`snippets.run` 只说「打进前台会话」。
  - 测试：删 `internal/ui/statusbar_test.go` 的 `TestTheStatusBarShoutsWhenTheReadingGoesEverywhere`（1 条），加 `internal/app/triggers_test.go` 的 1 条，`menu_test.go`/`focus_test.go` 的三处字符串清单各少一项；`statusbar_test.go` 现 3 条。
  - 要做回来得从头改：`ui.State` 一个字段、`relay` 一段、`App.raw` 一张表、四处入口。广播本来就是照 WindTerm 加的（`9fc3cb2`），`docs/roadmap.md` 的清单里留着它的来历。

## ADR-70 会话菜单照着菜单栏补：加速键只显示真绑上的那几个

- **状态**：采纳并已落地第一部分（2026-12-01）；第二部分见 ADR-71。
- **背景**：用户贴了一张 WindTerm 系的「会话」菜单截图（新建会话 / 新建窗口 / 导入 SSH 配置 / 断开会话 / 重新连接会话 / 打开会话 / 最近打开 / 保存会话 / 将选择另存为 / 日志 / 首选项 / 关闭视图 / 关闭所有视图 / 关闭窗口 / 退出，右列是 `Alt+N`、`Ctrl+Shift+S` 这类加速键），要求「添加这些选项」。我们的菜单条是照 WindTerm 建的七条（ADR-45），菜单是自绘的（`internal/ui/menu_draw.go`），所以那一列灰字**画得出来**——问题是要不要画不绑定的键。
- **决定**：
  - 会话菜单按 WindTerm 的次序补齐**真能跑**的项：新建连接 / 本地终端 / 导入 SSH 配置 → 重新连接 / 关闭标签页 / 关闭所有标签页 → 将选择另存为…（永久灰） → 首选项 → 退出。
  - 右侧的键只在**确实绑了**的时候显示（`menuItem.hint`），现在是 `Ctrl+Shift+W`（关标签页）与 `Ctrl+Shift+Q`（退出）。`Alt+字母` 一族**不显示也不绑**：终端里 `Alt+N` 是 `ESC N`（readline 的 `M-n`），菜单要了它 shell 就收不到。用户答「走你的建议」即此。
  - 「关闭窗口」不单独出现：单窗口、且第二份进程被单实例锁挡住（`internal/app/run.go:74`），它和「退出」是同一件事，菜单里放两条同义项是噪音。
  - 「将选择另存为…」留着并**永久灰**（`off: true`）：mygo 的 `plugins/terminal` 只有 `Terminal.Text()`，没有选区读出（同 ADR-44 记的光标行列），这一项是菜单该有的位置，能力还没有。
- **后果**：
  - `internal/ui/menu.go` 的 `menuItem` 多一个 `hint` 字段；`menuRow`/`besideRow` 的标签 `Grow(1)` 之后画 `menuHint`（11px、`TextMuted`），子菜单的箭头在它右边。
  - `internal/ui/view.go` 多两个 `shortcutDef`：`scCloseTab`（`Ctrl+Shift+W`）、`scQuit`（`Ctrl+Shift+Q`），在 `view()` 里 `c.OnShortcut` 绑定，与命令面板的 `Ctrl+Shift+P` 同一条路（终端抢不到）。两个键都先 `CloseMenu()` 再做，跟点菜单项一样。
  - 测试：`internal/ui/menu_test.go` 的 `TestTheSessionMenuShowsTheKeysItBinds`（灰项不 `run`、`hint` 只能是真绑的两个键、有会话时「关闭所有标签页」能跑）与 `TestTheKeysTheMenuShowsDoWhatTheRowsDo`（`myui.NewTester` 跑真 `view()`，按 `scCloseTab`/`scQuit` 两个键看动作有没有到）。358 条测试、68 个文件。
  - 第二部分在 ADR-71 里落地：断开会话、保存会话、日志放到会话上（开始/停止记录、打开日志文件夹）；「打开会话…」「最近打开」与顶层 编辑 / 选择 / 模式 仍未做（前两条见 ADR-71 为什么不做），见 `docs/todo.md`。

## ADR-71 会话菜单第二部分：断开会话、保存会话、日志放到会话上

- **状态**：采纳并已落地（2026-12-01），「最近打开」明确不做。
- **背景**：ADR-70 落完第一部分后，会话菜单离 WindTerm 还差断开会话 / 打开会话 / 最近打开 / 保存会话 / 日志几项。其中只有「断开会话」缺能力，「日志 ▸」缺的是**会话级**开关（`Settings.Log` 是全局的、只在开终端时读一次，运行中的会话没法开/关自己的日志），其余是「怎么摆」的问题。子菜单本身是能画的（`menuItem.sub`，`Preferences`/`Panel` /`Theme` 都在用），所以「日志 ▸」不做是选择不是限制。
- **决定**：
  - **断开会话**（`internal/app/disconnect.go`，34 行）：`App.Disconnect` 先 `s.SetDetached(true)`、`s.EndWith(i18n.T("Disconnected"))`，再 `s.Conn.Close()`；标签、终端与回滚都留着，顶上那条提示说「已断开」。`Session` 多一个 `detached` 标记（`SetDetached`/`Detached`，`Revive` 清掉），`watchSSH` 的编译结束分支先看它：**人关的线不是要重拨的断线**，不写第二条 ending、不自动重拨。本地 shell 没有可关的连接，直接返回；已结束的会话再点一次不动。
  - **日志放哪儿**：照 WindTerm 放一层 `日志 ▸` 子菜单（`menuItem.sub`，和 `Preferences` 同一种画法）：`开始记录`（在记、没有连接、没有会话时灰着）/ `停止记录`（没在记时灰着）/ 分隔线 / `打开日志文件夹`（`logFolder` 建好后 `mygo.Shell.OpenPath`，永远可点）。
  - **日志改成会话的**：`internal/session/log.go`（71 行）的 `Log{Keep(f, path), Stop(), Writing(), Path(), Write(p)}` 挂在 `Session.Log` 上，`internal/app/log.go` 的 `logConn` 从「自己握着文件」改成「往 `*session.Log` 写」，`startLog(s)` 开文件、`App.StartLog`/`App.StopLog` 是菜单的入口，两者都走 `s.Log`。这样运行中的会话能开关日志，`Stop` 之后字节照样被读（`Write` 在没文件时丢弃），终端不用知道。`s.Close()` 时 `Log.Stop()`，`logConn.Close()` 也 `Stop()`。
  - **保存会话：做；打开会话…：不做**：WindTerm 的「打开会话」是列出已存连接、「保存会话」是把当前会话存成一条。连接本来就在左面板随时点，列一张卡只是「少点一次指针」，所以不做；「保存会话」正是「拿当前会话预填新建连接窗」，所以做——`App.SaveSessionAs`（`internal/app/forms.go`）→ `OpenForm` + `importHost` 预填协议/地址/程序/直接开始，名字加「 - 副本」，凭据不拷。菜单上它排在「关闭所有标签页」之后、灰项之前。
  - **最近打开：不做**。要新文件 `recent.json`（最多 10 条，连上时写）与一条新菜单，而它和 `history.json`（输入历史）不是一回事，收益是「刚才连过谁」的清单；连接本来就在左面板，用户也没提过，留给需要的时候再说。
- **后果**：
  - 测试：370 条、69 个测试文件。新增 `internal/app/disconnect_test.go`（3 条：关线留标签与提示、本地 shell 与二次点击不动、重新连接把标记收回）、`TestTheSessionThatIsSavedKeepsHostPortAndCommand`（保存会话预填 SSH 地址与端口、不带凭据；本地 shell 的 `Command` 整行预填）、`TestTheLogStartsAndStopsOnASessionThatIsRunning`（`startLog` 开文件、写入落到盘上、`Stop` 后再写不报错且盘上不再长）、`TestNoLogWithoutAConnectionIsNone`（没连接与开关关着都不建文件）；`menu_test.go` 的会话条目清单与 `TestTheSessionMenuShowsTheKeysItBinds` 跟着改。
  - 工具表不变（68）：三条新动作直接落在 `Actions` 上，没加控制接口。
  - 会话菜单里那条「导入 SSH 配置」随后删掉（同日，用户「只删会话菜单里的那一行」）：`internal/ui/menu.go` 少一行、`internal/i18n/zh.go` 少一条 `Import SSH config`。**功能还在**——面板空白处右键的 `Import from ~/.ssh/config`（`internal/ui/panel.go`）与工具 `hosts.import` 是它本来的位置，`App.ImportSSH`/`addSSHHosts`/`sshImport` 一个都没动。
  - 用户答「不装 ydotool」：`Ctrl+Shift+W`/`Ctrl+Shift+Q` 仍只有 `myui.NewTester` 跑真 `view()` 的那条测试，真键盘未验；收尾时构建并覆盖安装到 `~/.local/opt/sshterm/sshterm` 交给用户手测。

## ADR-72 窄窗口给工作区保留宽度

- **状态**：采纳。
- **背景**：侧坞按保存宽度绘制。800 × 520 的窗口同时打开左右坞时，首页卡片的操作标题被截断。
- **决定**：侧坞实际宽度为工作区留出 240 DIP。空间不足时先按比例缩减超过各自拖动下限的部分，再按比例缩减下限。底坞与工作区使用同一套宽度计算。首页卡片根据实际可用宽度换行，超出高度时可以滚动。
- **后果**：缩放窗口只改变绘制尺寸，窗口放宽后恢复已保存的宽度。极窄时两侧的面板标题与内容会被截断，仍可通过「窗格」收起停靠区。

## ADR-74 导入 `~/.ssh/config` 只剩工具菜单，导入了什么都进一扇自己的窗说

- **状态**：采纳（2026-11-24）。
- **背景**：同一条导入原先有三个入口（首页空窗格上的按钮、面板列表下方空白的右键菜单、控制工具 `hosts.import`），而前两个入口**什么都不说**：`App.ImportSSH` 只调 `addSSHHosts`，加了几台、叫什么、文件根本没读到（`sshAliases` 打不开文件时静默返回 nil），用户按下去看不出来（用户：「点击了都不知道导入了什么」）。首页那颗按钮还藏着一个条件——只有面板里一台可显示的连接都没有时才出现（`internal/ui/launchpad.go` 先收最多 6 台非 Shell 主机，`len(hosts) == 0` 才走那一支），于是它恰恰在一台连接都没有的时候最难被找到，有一台之后又永远不出现。
- **决定**：入口只留**工具菜单**一条（「导入 SSH 配置…」，顺序在「重新探测本机终端」之后、分隔线之前）；首页空窗格的按钮与面板空白的右键菜单里那条**删掉**（面板空白只剩「新建会话 (N)」）。导入不再原地静默完成：`App.ImportSSH` 改成开一扇自己的窗（`internal/ui/importwindow.go` 的 `ImportView`，`ui.State.Import` 是 `*ImportReport`，`SurfaceImport` 走 ADR-67 那套开窗与关窗），窗里写三样东西——读的是哪个文件（`File`）、补进来几台与每台的**名字和地址**（就是面板上会写成的那两样，地址与 `hostRow` 同一套回退）、以及没有新的 / 文件读不到时的原因（`Note`，读不到时红字）。`sshAliases` 把「没有家目录」「打不开」「解析失败」三种情形当 `error` 返回，`sshImport` 原样上抛，`App.ImportSSH` 写进 `Note`，不再只剩一句 `log.Printf`。控制工具 `hosts.import` **不开窗**（它本来就把结果当返回值给脚本，`added`/`names`），共用同一份 `sshImport`。
- **后果**：导入只有一个入口，且在任何视图、任何有连接的状态下都找得到（菜单条 → 工具）；按下之后用户第一次看见「导入了什么」——以前只有 `hosts.import` 的调用者看得见。代价是导入多开一扇窗（`ui.state` 的 `windows` 会多报一个 `import`），且 ADR-70/71 里「会话菜单照 WindTerm 补齐」留下的首页入口没有了：一台连接都没有的新用户要靠菜单条，因此 `docs/usage.md` 的首次连接一节写明这条路。消息与窗的文案跟着进 `i18n`（`Import SSH config…`/`Import from ~/.ssh/config`/`Imported from %s`/`No new hosts…`），首页那颗按钮用的两条旧文案（`Import SSH config`/`Import from ~/.ssh/config`）随之消失。

## ADR-75 默认主题跟随系统：WindTerm 那套补上浅色半边

- **状态**：采纳（2026-12-05）。
- **背景**：2026-12-05 用户说「修改默认配置，主题默认跟随系统」。ADR-21 把 `palette` 为空定为「就是 WindTerm 深色，系统是浅色也一样」，于是新装、或在浅色桌面上用了一台深色机器的人都得先去菜单里挑一家族的 `-auto` 才不刺眼；而这个应用的其余部分早就在问系统（`store.SystemDarkMode()`、`-auto` 家族、标题栏与弹窗菜单的明暗），只有默认那一套例外。
- **决定**：`internal/ui/themes.go` 在 `defaultInk` 之外加 `defaultLightInk`（背景与表面同为 `#ffffff`、线 `#d9d9d9`、正文 `#1f1f1f`、次文 `#6f6f6f`、强调仍是 `#0078d4`，与深色那半同一套色序），`defaultLook(dark bool)` 一次 `sync.Once` 建好两半（`recolor(myui.DarkTheme(), defaultInk)` / `recolor(myui.LightTheme(), defaultLightInk)`），`windowTheme(dark)` 的空名与未知名都返回 `defaultLook(dark)`；`WindowTheme()` 仍是 `windowTheme(SystemDark())`，调用点一处不用改。终端同源：`DefaultTerminalTheme(dark bool)` 亮色那半用 VS Code 浅色终端的 16 色（`defaultLightANSI`：绿 `#00bc00`、黄 `#949800`、蓝 `#0451a5`、白 `#555555` 与它们的亮色），`internal/app/term.go` 的 `termLook()` 传 `ui.SystemDark()`，浅色窗口不再配一块深色终端。菜单文案不动（仍是「默认」）；`PaletteNames()` 首项仍是空串，控制接口不变。
- **后果**：新装与 `palette: ""` 的旧配置跟着系统明暗走：系统深色起来就是原来那套 WindTerm 深色，系统浅色起来是它的白底双胞胎，托盘/时钟切换后重开窗口即换。代价是「默认」这一行**不再是固定的深色**，要钉死一种就得挑某个家族的 `-dark`/`-light`；`defaultInk` 不再唯一（`surface` 与 `background` 同色这个 WindTerm 特征在浅色半边照抄，白卡片仍靠 1px 线分开）。`ui.state` 的 `dark` 不再恒为真（随 `c.Theme().Dark`），`a.Dark` 与 `syncMenus` 因此会在浅色系统下发 `mygo.ThemeLight`，桌面弹窗菜单跟着变浅而不是深（ADR-24 的意图不变，方向随系统）。测试跟着改：`themes_test.go` 的空名两处改 `defaultLook(true)`，新增 `TestTheDefaultLookFollowsTheSystem`（两半的 `Dark` 标志、空名在浅色系统落浅色半边、`WindowTheme()` 经可替换的 `systemDark` 一致）；`dialogs_ui_test.go` 与 `menu_test.go` 取 `defaultLook(true)`（它们量的是深色那半的像素与对比色），`caption_test.go` 的空主题期望改按 `ui.SystemDark()` 算，并多一条 `nord-dark` → `mygo.ThemeDark`。
