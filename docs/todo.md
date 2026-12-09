# 待办与已知问题

`docs/roadmap.md` 说「要做什么」，这里说「现在哪里疼」：能立刻动手的、已经知道原因的、以及原则上不做的。路径与数字按 2026-12-09 的树写，改了就顺手改这一处。

## 一、立刻能做的（按价值）

### 1. Tab 补全：拦截点还没选对

这一版曾写在 `internal/app/complete.go`（历史里唯一整行前缀匹配 → 补剩余字符），逻辑可用但位置不对，**文件已删**；`rg complete\.go` 查不到它不是丢了一半活。

- 症状：在 `relayConn.Write` 里拦 `0x09` 不生效——`sessions.input "\t"` 之后输入行凭空多出几个字符，`log.Printf` 一次都没打印。
- 已知事实：`sessions.input` 走 `s.Term.Send([]byte(text))`（`internal/app/api_sessions.go`）；`Terminal.Send` 把字节推进输入队列，队列线程写 `t.src`，而 `t.src = opts.Conn`（理论上是我们的 `relayConn`，实测没走到）；真实键盘的 Tab 走 `Options.OnKey`，签名 `func(mods ui.Modifiers, key ui.Key) bool`，返回 true 就不再往下传。
- 下一步：先查清 `Send` 的字节在哪一层被改写（在 `relayConn` 的 `Read`/`Write` 各加一行日志，同时打印 `t.src` 的类型），**再**决定是走 `OnKey`（真实键盘可用，但 MCP 测不到）还是继续在 relay 层（两者都能测）。别在没搞清路径前继续往上叠代码。

### 2. 标签还没有地方用

`Host.Tags` 只参与面板筛选（`internal/ui/ui_hosts.go` 的 `HostsIn`）：没有按标签分组、没有标签栏、没有补全。下一步：管对话框里列出全部标签（点一下即筛选）→ 面板加一行「活跃的标签」→ 再想「会话组」。

### 3. 文件视图不跟外部变化

目录只在 `files.open` / 刷新时读一次：远端别人加了文件、本地 `git checkout` 换了树都看不见。可在 `loadDir` 成功后起 5 秒轮询（只在面板可见且 `ViewFiles` 时），或在 `Transfer` 结束时刷新。

### 4. 传输条只在文件视图里看得见

队列本身做了（`State.Transfers` 留 20 条、在飞每行一个 ✕、`files.cancel`，见 `internal/app/transfer.go` 的 `addTransfer`/`stopOn`），但画在 `filesView` 顶部：别的视图、没开面板时都看不到，也没有总进度与并发上限。下一步：摆到窗口底部（全视图可见）＋并发上限。

### 5. 搜索结果点不进去

`files.search` 给的是相对路径（`walk` 拼的 `rel + "/" + name`），双击只 `OpenPath(join(...))`：对文件应当「定位到父目录并选中」，现在点文件会报错。

### 6. 重构时查出来的几处真问题（要改行为，先记着）

- **`files.download`/`files.upload` 读未声明的 `id` 参数**：`internal/app/api_files.go` 两处 `argStr(args, "id")`，而各自 schema 只有 `path`/`to`。
- **改已有片段不重画**：`internal/app/snippets.go` 的同名更新分支保存后漏 `a.Invalidate()`（新增分支有）。
- **`ResizeDock` 里两次 `ClampDockWidth` 不是冗余**：`w <= 0` 时它答该侧默认宽度，单次夹取在「设置被手改成 0/负数/超上限」时结果不同。
- **`internal/app/ssh.go` 的 `dial` 里第二遍 `sshConfig` 不是纯重复**：它按 `Host` 当别名再查一次（`Host 1.2.3.4` 这类配置会再改名）。要删先统一 `.ssh/config` 的语义。

### 7. 会话菜单剩下的（ADR-70/71 之后）

- **打开会话…**：明确不做（ADR-71）——连接本来就在左面板随时点。真要做就是给面板搜索框加个 `Ctrl+Shift+O` 聚焦。
- **最近打开 ▸**：要新文件（`recent.json`，与 `history.json` 同级，最多 10 条，连上时写），命名别和输入历史混。
- **新建窗口**：被单实例锁挡住（ADR-13）。两个进程同写 `hosts.json`/`settings.json` 会互相覆盖，要先解决「一份文件多进程」，是独立一轮。
- **顶层补 编辑 / 选择 / 模式**：条目都落在 mygo 的终端选区/只读 API 上，得先有那些能力。

## 二、已知问题（有原因，暂时接受）

| 症状 | 原因 | 位置 |
| --- | --- | --- |
| telnet / tcp / 串口断线不重连 | 无 host key、无密码可重试，重拨没有意义 | `internal/app/redial.go` 的 `dropped` |
| SSH 算法按主机选只有 KEX/MAC/Cipher/HostKey 四项 | 压缩由库自选 | `internal/app/ssh.go` 的 `checkAlgorithms` |
| 串口没有流控 | `go.bug.st/serial` v1.8.0 的 `serial.Mode` 没有流控字段，要流控得换 `x/sys` 自己开串口 | `internal/app/serial.go` 的 `dialSerial` |
| 没开保管库时密码按平台封装 | Windows 是 DPAPI（换账户读不出），其余是数据目录里的 `secret.key`——能读整个目录的人也能读密码（ADR-65） | `internal/store/secret_windows.go`、`internal/store/secret_other.go` |
| 主密码只在内存里 | 关窗即失效，每次启动都要输 | `internal/app/vault.go` |
| 历史 500 行、文件搜索深度 4 / 300 命中 / 3000 次访问 | 硬编码，够用但不可调 | `internal/app/history.go` 的 `historyMax`、`internal/app/files.go` 的 `searchMax`/`searchDepth`/`searchVisit` |
| 会话菜单的「将选择另存为…」永久灰 | mygo 的 `plugins/terminal` 没有选区读出，只有整屏 `Terminal.Text()` | `internal/ui/menu.go` 的 `sessionMenu`（ADR-70） |
| 中文漏翻会显示英文 | 故意的：查不到就返回原文 | `internal/i18n/i18n.go` |
| 命令面板的搜索框在真窗口里要点击后才过滤 | 不是 bug：打字时显示的是 IME 的合成文字，绑定值要等合成提交或粘贴才更新。`myui.Tester` 的 `tt.Type` 直接改绑定值，所以单测看不出；写 UI 自动化别用 `keybd_event` 打字母去断言 `query` | `internal/ui/palette.go`、`internal/ui/ui.go` 的 `takeKeys` |
| 终端调色板只搬颜色的一部分 | `internal/ui/themes.go` 的 `ansi` 只给 16 色，没有把窗口主题的 `Surface`/`Border` 搬到终端；终端可独立选（`termPalette`）但仍是那九套 | `internal/ui/themes.go`、`internal/app/conn.go` 的 `termLook` |

## 三、技术债

- 长函数（剩下的）：`internal/app/mcp.go` 的 `serveMCP`、`internal/ui/menu_draw.go` 的 `menuPopup`、`internal/app/files.go` 的 `searchTree`、`internal/ui/hosttree.go` 的 `hostRow`。
- 拆分留下的「注释压错声明」（拆分前就在）：一个注释块的首个词若是库里某个声明的名字、却不是紧跟其后的那个声明，它就是悬空的（判据见 ADR-60 最后一条）。
- 连接的四处缺口（ADR-59 结尾）：不读 `~/.ssh/config` 的 `UserKnownHostsFile`（写死 `known_hosts`）、ssh-agent 里的 key 还没试、跳板没有独立拨号超时、跳板与目标的密码不缓存要重问。
- **UI 布局没有单测**：只能 `-mcp` + `ui.capture` 截图核（五层验证法见 `docs/testing.md`），改布局必须重跑一次截图。
- `i18n` 是手工 map，漏一条不报警（规则：新增文案必须同时进 map）。
- 状态既在 `App` 又在 `ui.State`：剩下 `Reconnect` 这类双份是历史包袱，该找机会收成一份。

## 四、原则上不做

- 不做 webview：界面是 mygo 的原生 UI，终端是 libghostty-vt。
- 不引进 cgo：串口用 `go.bug.st/serial` 的纯 Go 实现。
- 不把会话数据放云端：全部落 `~/.config/sshterm/`，沙箱规则见 `docs/architecture.md` 的「落盘与保管库」。

基线数字（测试数、工具数、行数）只在 `docs/handover.md` 第 4 节写一份。
