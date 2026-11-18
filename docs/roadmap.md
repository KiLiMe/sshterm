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
| 断线自动重连 | `f6b0d85` | 2s/5s/10s 三次，设置可关 |
| 广播输入 | `9fc3cb2` | 只发给每个窗格**当前**会话 |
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
- [x] 1.4 命令面板（Ctrl+Shift+P）— 把 rail 的八个视图、分割、广播、
      重连收进一个可搜列表。`internal/ui/palette.go`：Ctrl+Shift+P 与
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
- [x] **窗口主题** — 视图 → 主题 ▸ / 设置 → 常规 → 主题：九个家族（Dracula/Nord/Solarized/Gruvbox/Tokyo Night/One Dark/Rosé Pine/Catppuccin/GitHub）各深/浅两套，外加 `Default`（跟系统）；`internal/ui/themes.go` 在 mygo 的 `LightTheme()/DarkTheme()` 上重刷颜色，`view()` 开头 `c.SetTheme`，存 `settings.json` 的 `palette`，工具 `settings.set {palette}`。
  **终端默认跟着窗口主题，也可另选一套**：`ui.TerminalThemeFor(key, dark)` 给出同家族的背景/前景/光标与十六色（`ansi` 表）；`视图 → 终端主题 ▸` 与设置里的「终端配色」写 `settings.json` 的 `termPalette`（首项「跟随窗口主题」= 空），`termLook()` 的优先级是 `termPalette` → `termTheme` 三档 → 窗口的 `palette`，`Act.Palette`/`Act.TerminalPalette` 都即时 `applyLook()`
      **没做**：自定义主题（用户自备 JSON）
- [x] **界面配置保存** — 面板的位置与开关、面板的视图、轨道上关掉的按钮存进 `settings.json` 的 `ui`（`App.RememberUI()` 在每次工具调用后与关窗时写，UI 改动调 `st.rememberChrome()`），启动时 `newApp` 回灌；主题与字体本来就在 `settings.json`
- [x] **响铃开关** — `settings.json` 的 `bell`（空/`sound`，`none` 静音），`buildTerm` 的 `terminal.Options.OnBell` → `a.Do` → `ringBell()`（`user32!MessageBeep`，无 cgo）；设置 → 常规 → 终端 → 响铃
- [x] **会话日志** — `settings.json` 的 `log`/`logDir`（空则 `%AppData%\sshterm\logs`），`buildTerm` 把 `Conn` 包进 `internal/app/log.go` 的 `logConn`（在 relay 外面，广播写出去的不记），每会话一个 `名字-yyyymmdd-hhmmss.log`；本地 shell 没有可读管道，不记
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
