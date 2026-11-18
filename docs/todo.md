# 待办与已知问题

`docs/roadmap.md` 说「要做什么」，这里说「现在哪里疼」：能立刻动手的、
已经知道原因的、以及原则上不做的。行号按保存的 shell host（m02 那轮）之后的树写。

---

## 一、立刻能做的（按价值）

### 1. Tab 补全：拦截点选错了

- 已完成的部分：`internal/app/complete.go` 曾写过一版（历史里唯一的整行
  前缀匹配 → 打剩余字符），逻辑本身可用，但**位置不对**，已回退。
- 症状：在 `relayConn.Write` 里拦 `0x09` 不生效——`sessions.input "\t"`
  之后输入行凭空多出几个字符（`uname` → `ere`，`echo comp` →
  `n-hello`），`log.Printf` 一次都没打印。
- 已知事实（下面 mygo 的行号是 v0.7.4 时记的，升到 v0.8.3 后行号变了、符号没变）：
  - `sessions.input` 走 `s.Term.Send([]byte(text))`（`internal/app/api_sessions.go` 的 `sessions.input`）
  - `Terminal.Send` 是 `t.in.push(...)`（`mygo@v0.7.4/plugins/terminal/terminal.go:1062`），
    队列线程 `inputQueue.run` 把每项写进 `t.src`
  - `t.src = opts.Conn`（同文件 `terminal.go:654`），理论上是我们的
    `relayConn`，但实测没有走到
  - 终端有一张 keybind 表（`plugins/terminal/keys.go:17` 有
    `ui.KeyTab: {vt.KeyTab, '\t'}`），真实键盘的 Tab 走
    `Options.OnKey`（`terminal.go:258`：`OnKey func(mods ui.Modifiers, key ui.Key) bool`），
    返回 true 就不再往下传
- 下一步：先查清 `Send` 的字节到底在哪一层被改写（在 `relayConn` 的
  `Read`/`Write` 各加一行日志，同时打印 `t.src` 的类型），**再**决定是
  在 `OnKey` 里补全（真实键盘可用，但 MCP 测不到）还是继续在 relay 层
  （两者都能测）。别在没搞清路径的情况下继续往 relay 上叠代码。

### 2. 标签还没有地方用

`Host.Tags` 现在只参与面板的筛选（`internal/ui/ui_hosts.go` 的 `HostsIn`），
没有按标签分组、没有标签栏、没有自动补全。下一步：管理对话框里列出全部
标签（点击即筛选）、面板加一行"活跃的标签"，再考虑保存成"会话组"。

### 3. 左轨 `</>` 与保存的壳主机是两套

面板里的 `Local shell`/`cmd.exe`/`powershell.exe` 已是普通 host（`seedShellHosts`
落进 hosts.json 的 `Shell` 组，可改名/移动/删除）；只有左轨 `</>`
（`Act.OpenLocal`，host 只有 `Shell` 字段、id 是 `local`）仍是"临时开一个"、不进 hosts.json，
参数走 `a.localOptions()`。要不要把左轨那个也改成"复制 `Local shell`"是待定项——
现在两套并存，用户看不出区别，但删掉 `Local shell` 之后左轨还能开。

### 4. 文件视图不跟外部变化

面板列出的目录只在 `files.open` / 刷新时读一次：远端别人加了文件、本地
`git checkout` 换了树，都看不见。可在 `loadDir` 成功后起一个 5 秒的
轮询（只在面板可见且 `ViewFiles` 时），或在 `Transfer` 结束时自动刷新。

### 5. 传输条只在文件视图里看得见

队列已经做了（`State.Transfers` 留 20 条、在飞的每行一个 ✕、`files.cancel`，
`internal/app/transfer.go` 的 `addTransfer`/`stopOn`），但它画在 `filesView`
的顶部，别的面板视图与没开面板时看不到；也没有总进度与上传并发上限。
下一步：把队列摆到窗口底部（全视图可见），并给在飞的多份文件一个并发上限。

### 6. 搜索结果点不进去

`files.search` 的结果是相对路径（`walk` 里拼的 `rel + "/" + name`），
双击只 `OpenPath(join(...))`，对文件应当「定位到父目录并选中」而不是
当作目录打开。现在点文件会报错。

---

### 7. 重构时查出来的几处真问题（等确认后修）

已在 ADR-14 修掉的：「非 SSH 会话调 `files.open` 白等十秒」。剩下这几条要改行为，先记着：

- **换「显示工具名称」或把按钮「移动至」不落盘**：`internal/app/actions_config.go` 的
  `sameChrome` 只比 `PanelView`/`PanelOpen`/两个宽度/两条坞/`Rail`，漏了
  `store.UI.Labels`（`internal/store/settings.go:89`）与 `RailSides`（同文件 :92），
  `RememberUI` 于是判「没变」直接返回，重启后回退。
- **`files.download`/`files.upload` 读未声明的 `id` 参数**：`internal/app/api_files.go` 的
  两处 `argStr(args, "id")`，而各自 schema 只有 `path`/`to`。
- **改已有片段不重画**：`internal/app/snippets.go` 的同名更新分支保存后漏
  `a.Invalidate()`（新增分支有）。
- **`ResizeDock` 里两次 `ClampDockWidth` 是有用的**：`w <= 0` 时它答该侧默认宽度，
  单次夹取在「settings 被手改成 0/负数/超上限」时结果不同，别当冗余删。
- **`internal/app/ssh.go` 的 `dial` 里第二遍 `sshConfig` 不是纯重复**：它按 `Host` 当别名
  再查一次，`Host 1.2.3.4` 这类配置会再改名。要删先统一 `.ssh/config` 的语义。

## 二、已知问题（有原因，暂时接受）

| 症状 | 原因 | 位置 |
| --- | --- | --- |
| telnet / tcp / 串口断线不重连 | 无 host key、无密码可重试，重拨没有意义 | `internal/app/redial.go` 的 `dropped` |
| SSH 算法按主机选只有 KEX/MAC/Cipher/HostKey 四项，没有压缩与公钥算法 | `ssh.ClientConfig` 还看 `HostKeyAlgorithms`，压缩由库自选 | `internal/app/ssh.go` 的 `checkAlgorithms` |
| 端口转发只能本地（`-L`）与动态（`-D`） | 远程（`-R`）与跳板机上的转发未实现 | `internal/app/forward.go` |
| 串口没有流控 | `go.bug.st/serial` v1.8.0 的 `serial.Mode` 没有流控字段（数据位/校验/停止位都有），要流控得换 `x/sys` 自己开串口 | `internal/app/serial.go` 的 `dialSerial` |
| 没开保管库时密码用 DPAPI | Windows 账户绑定，换账户读不出 | `internal/store/secret_windows.go` |
| 主密码只在内存里 | 关窗即失效，每次启动都要输 | `internal/app/vault.go` |
| 历史 500 行上限、文件搜索深度 4 / 300 命中 / 3000 次访问 | 硬编码，够用但不可调 | `internal/app/history.go` `historyMax`、`internal/app/files.go` `searchMax`/`searchDepth`/`searchVisit` |
| 中文漏翻会显示英文 | 故意的：`internal/i18n/i18n.go` 查不到就返回原文 | `internal/i18n/i18n.go` |
| 命令面板的搜索框在真窗口里要点击后才过滤（不是 bug，是输入法的合成文字） | 键盘打字时屏幕上显示的是 IME 的 marked text，绑定值要等合成提交（空格/回车）或粘贴才更新：`Set-Clipboard "设置后台"` + Ctrl+V 立刻写进 `panel.query`，打 `a`/`b` 再按空格则一次性得到「设置后台阿布」。`myui.Tester` 的 `tt.Type` 直接改绑定值，所以单测看不出这件事。结论：绑定与过滤逻辑没问题，真窗口里用粘贴或提交后的合成文字即可；写 UI 自动化时别用 `keybd_event` 打字母去断言 `query` | `internal/ui/palette.go` 的 `palette`、`internal/ui/ui.go` 的 `takeKeys` |
| 终端调色板只搬颜色的一部分 | `internal/ui/themes.go` 的 `ansi` 只按家族名给 16 色，没有把窗口主题的 `Surface`/`Border` 也搬到终端（终端只看背景/前景/光标/选择）；终端可独立选（`termPalette`）但仍是这九套 | `internal/ui/themes.go`、`internal/app/conn.go` 的 `termLook` |

---

## 三、技术债

- ~~`internal/app/api.go` 1457 行、52 个工具挤在一个 `var tools []tool`~~：已拆成 11 个 `api_*.go`（每个域一个文件），`internal/app/api.go` 只剩 370 行注册表与辅助；`internal/ui/dialogs.go` 也从 977 行减到 752 行（设置页搬去 `internal/ui/settings.go`）。
  剩的长函数：`internal/app/mcp.go` 的 `serveMCP` 76 行、`internal/ui/menu.go` 的 `menuPopup` 75 行、`internal/app/files.go` 的 `searchTree` 75 行、`internal/app/conn.go` 的 `connect` 68 行、`internal/ui/panel.go` 的 `hostRow` 67 / `panel` 64 行。
- **UI 布局没有单测**：只能 `-mcp` + `ui.capture` 截图核（四层验证法见
  `docs/testing.md`）。每次改布局都要重跑一次截图，这是当前的验收手段，别偷懒。
- `i18n` 是手工 map，漏一条不报警（规则：新增文案必须同时进 map）。
- 状态既在 `App` 又在 `ui.State`：`Reconnect`/`Complete` 这类「指针设置
  + 复选框」的双份是历史包袱，`Complete` 那条已经删掉了，剩下的
  `Reconnect` 也该找机会收成一份。

---

## 四、原则上不做

- 不做 webview：整个界面是 mygo 的原生 UI，终端是 libghostty-vt。
- 不引进 cgo：串口用 `go.bug.st/serial` 的纯 Go 实现。
- 不把会话数据放云端：全部落 `%AppData%\sshterm\`，沙箱规则见
  `docs/architecture.md` 的「落盘与保管库」。

---

## 五、基线（改动前后对照用）

```pwsh
go test ./...                    # 185 个测试，全绿
go build ./...                   # 无警告
go vet ./...                     # 干净
```

- 内部依赖方向见 `docs/architecture.md`，违反即循环导入；分层与不变量在同一份。
- 控制接口 69 个工具，`GET /tools` 列出；工具表见 `docs/api-tools.md`。
- 无桌面验证流程：`$env:APPDATA` 指到 `tmp_*` 目录 → 起
  `-mcp 127.0.0.1:7337` → `POST /call` → `ui.capture` 看像素。
