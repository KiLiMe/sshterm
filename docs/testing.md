# 测试与验证

改 UI / 改结构之后照这一份跑。测试清单不在这里维护——哪个文件守哪条规矩，`go test -list` 与测试名自己能答；这一份只留**跑法与踩过的坑**。

## 怎么验（五层，缺一层就会漏 bug）

| 层 | 工具 | 适合什么 |
| --- | --- | --- |
| 单测 | `go test ./...` | 纯数据：layout 树、session 模型、store 往返、面板过滤/分组树、传输账本、SOCKS5、`ssh_config` 解析、地址解析（`internal/app/address.go`） |
| UI 单测 | `myui.NewTester(func(c){…}, w, h)` + `Click/Move/HasText/Find/Texts/Menu/Key` | 菜单、子菜单、可点的行；`internal/ui/menu_test.go` 是模板 |
| 结构 + 像素 | `-mcp 127.0.0.1:7337`：`ui.state` 看结构、`ui.capture` 看像素 | 布局、停靠、空态、翻译漏翻 |
| 真窗口 | `SetProcessDPIAware` + `SetCursorPos`/`mouse_event` + 全屏抓图 | 原生弹出菜单（`ContextMenu`）、原生文件对话框 |
| 端到端 | `scripts/verify.ps1`：`internal/sshfixture` 起 SSH，`sshterm -capture` 截图 | 「连上了、pty 开了、字能显示」——上面几层都不经过真实网络栈 |

`internal/sshfixture` 让「真 SSH」的路径也能单测：pty 回显、SFTP、`direct-tcpip`、`tcpip-forward` 都支持。

**UI 布局没有单测**，只能靠截图 + `ui.state`；改动布局必须截图核一遍。但**可点的控件能测**（菜单、子菜单、行），`Tester` 不需要桌面。

## 写 UI 单测的模板与坑

- 替身 `idle` 嵌 `ui.Actions` 接口，只实现用到的方法；`State` 必须带 `Tabs: session.New()` 与 `MenuOpen/MenuSub: -1`；`idle.Do(fn)` 直接 `fn()`，否则走 `st.Act.Do` 的按钮会空指针。安全页会问 `VaultLocked() bool`，不实现就空指针。
- `App` 内嵌 `*ui.State`，`&App{}` 会空指针，要用 `App{State: &ui.State{}}`。
- `Tester.Texts()` 看不到 `TextInput` 的内容，只能数旁边的文本；`Description` 是 `TextInput` 的，看得见。
- `Tester.Find` 返回 `(Rect, bool)`，`Rect` 是 `struct{ X, Y, W, H float32 }`，没有 `Click`/`CenterX`，点它用 `tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)`。
- 文案断言的测试要先 `i18n.Set("en")`，`t.Cleanup` 里还原，否则翻译过的文案跟断言对不上。
- 像素级断言只能用 `tt.Image()` 取图比对（如 `TestOneRowStandsAtATime`：边走边填会留下两条都高亮的一帧，肉眼在真窗口里才看得见，`Tester` 一重建就没了）。
- 只在非 Windows 存在的名字（`secret.key`、`keyLen`）不能出现在**无 build tag** 的测试里，否则 Windows 的 `go vet` 直接不过（CI 2026-11-30 就是这么红的）。非 Windows 的测试放 `//go:build !windows` 的文件。
- 要写盘的测试必须把数据目录指到临时目录：`t.Setenv("AppData", dir)`（Windows）、`t.Setenv("XDG_CONFIG_HOME", dir)`（Linux）、`t.Setenv("HOME", dir)`（macOS）三行一起写，`dir := t.TempDir()`。漏了就直接写**真实**的 `~/.config/sshterm`：`TestEditingATunnelOpensTheBoxOnIt` 就这样 `CloseTunnelForm()` → `saveTunnel` → `saveHosts`，把一条 `box 10.0.0.2 root` 盖在用户的 `hosts.json` 上（2026-12-12 在 132 个测试里扫出来只有它）。
- 没有窗口时 `Do` 会把回调就地跑在拨号的 goroutine 上，链接字段被两个 goroutine 同时读写会让 `go test -race` 红：这类测试用 `uiThread(a)`（`internal/app/uithread_test.go`）排队，用测试自己的 goroutine 当窗口线程。
- `docs/api-tools.md` 不是手写的：`internal/app/docs_test.go` 拿它和 `app.ToolsMarkdown()` 逐字比，改了工具跑 `go run ./cmd/toolsmd -write docs/api-tools.md`。

## 改 UI 后的标准流程（无桌面也能跑）

一键：`pwsh -File scripts/smoke.ps1` —— 把 `APPDATA` 指到 `tmp_smoke/appdata`（不碰真实的 hosts/settings）、`go build` 到 `tmp_smoke/`、起窗口、等 `/health`、打 `ui.state`（打印 panes/tabs/panel）、`ui.capture` 到 `tmp_smoke/smoke.png`，最后停掉进程并删临时 APPDATA；成功是 `smoke: ok` 与退出码 0，失败退出码 1。`-Port 7444` 换端口，`-Keep` 留着临时目录看落盘文件。

动了终端、文件视图或转发再跑 `pwsh -File scripts/verify.ps1`：它起 `internal/sshfixture`，让打好的 `sshterm.exe` 真连上去、`-capture` 截一张 `tmp_verify\sshterm.png`，图小于 10 KB 算窗口是空的。它验的是 `smoke.ps1` 验不到的那一段：握手、pty、字体渲染、SFTP 连接。

手做（脚本坏了，或要看别的工具）：

1. 把 `$env:APPDATA` 指到临时目录，别动真实的 hosts/settings。
2. 后台起 `go run ./cmd/sshterm -mcp 127.0.0.1:7337`。
3. `Invoke-RestMethod http://127.0.0.1:7337/call -Method Post -ContentType application/json -Body '{"name":"ui.state","arguments":{}}'`
4. `{"name":"ui.capture","arguments":{"path":"x.png","window":"main"}}` 看像素，`ui.state` 看结构。
5. 收工 kill 掉。

也可以只跑 `-capture`：内部 sleep 1500ms 再 `CapturePage()`（`internal/app/run.go` 的 `captureTo`），截早了是空背景。
