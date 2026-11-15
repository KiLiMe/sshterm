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
| ADR-10 | 窗口壳重做成「活动栏 + 两侧坞」，参照 NyaTerm | 采纳 |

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
- **后果**：换主密码必须先用旧密码把密码全读进内存，再整体重写（见 `docs/architecture.md` 的「落盘与保管库」）；保管库文件丢了或主密码忘了，密码就没了，没有后门。

## ADR-9 发行产物只经 `mygo build` 出，许可证是 MIT

- **状态**：采纳（2026-11）。
- **背景**：图标、manifest、版本资源、`-H windowsgui` 与 native 库，`go build` 一样都不带；自己拼这些等于重写打包器。而在此之前仓库根没有许可证，按法律等于「保留所有权利」，别人连用都不许。
- **决定**：发行产物一律 `go tool mygo build`（入口是 `scripts/build.ps1`），图标由 `tools/genicon` 画进 `resources/icon.png`；项目本身 MIT（`LICENSE`），第三方许可见 `README.md` 的 License 节。
- **后果**：`go build` 只用来快速验证编译；改图标要改 `tools/genicon/main.go` 再重跑（图标是代码画的，不是二进制）；`mygo.json` 的 `resources` 决定哪些文件被拷到 exe 旁边（`LICENSE` 与 `icon.png` 都在里面）。

## ADR-10 窗口壳重做成「活动栏 + 两侧坞」，参照 NyaTerm

- **状态**：采纳（2026-11）。
- **背景**：原来的壳把面板摊在四个角（`left-top`/`left-bottom`/`right-top`/`right-bottom`），每个角一个视图：设置按角存、右键菜单要在四个方向里选、控制工具要传角名；可真实用起来左右各一条就够，而「同一侧同时看两个视图」反而得占掉两个角、每个角只剩半屏。`refs/nyaterm`（Rust + GPUI，只读参考）的壳是一条 48px 活动栏 + 一个能竖向堆叠多个面板的侧坞，坞宽可拖、点图标收展。
- **决定**：面板模型从「四角各一个视图」改成「左右各一条坞，坞里是按顺序堆叠的视图列表」：`ui.State.DockLeft`/`DockRight` 是 `[]int`（视图，自上而下）；`RailSide` 只剩 `left`/`right`；坞宽左右各记一份（默认 240/320，夹 160–720、200–720，照 NyaTerm）。rail 保留「写不写图标名」两种宽度（NyaTerm 也有），面板统一「标题行 + 内容 + 统计尾行」。
- **后果**：`settings.json` 里 `ui.panels`（按角）读进来时只保留视图在哪一侧，角信息丢弃；`panel.dock` 工具的参数从角名改成 `left`/`right`；同一坞内多个视图之间**不能拖比例**（等分），与其它未做的部分一起记在 `docs/ui-shell.md`。
