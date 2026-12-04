# 五种协议：ssh / telnet / 串口 / TCP / 本地 shell

协议由 `store.Host.Protocol` 决定（空 = ssh）。差异一次看全，细节在下面的两节与 `docs/architecture.md` 的「连接与协议」。

| | ssh（空 / `ssh`） | telnet | 串口 `serial` | TCP `tcp` | 本地 shell `shell` |
| --- | --- | --- | --- | --- | --- |
| `Host.ID()` | `user@host:port`（无 user 则 `host:port`） | 同 ssh | `"serial:" + Host.Serial` | `"tcp:" + Host + ":" + 端口` | `"shell:" + Host.Label()` |
| `Host.Label()` | 名字，否则地址 | 同 ssh | 名字，否则设备名 | 同 ssh | 名字，否则程序名 |
| 缺省端口 | 22 | 23（`DialPort()`） | 不适用 | `DialPort()` 缺省 22（表单占位 4444） | 不适用 |
| `session.IsLocal()` | false | false | **false**（设备名给 id） | false | **false**（程序名给 id） |
| 拨号 | `internal/app/ssh.go` | `internal/app/telnet.go` | `internal/app/serial.go` | `internal/app/tcp.go` | `internal/app/conn.go` 的 `localOptions()` |
| 断线重连 | 三次退避 2s/5s/10s | 不进重连 | 不进重连 | 不进重连 | 不进重连 |
| SFTP / 文件面板 | 有 | 没有（`files.open` 答 `A telnet session has no files.`） | 没有 | 没有 | 没有 |
| 端口转发 | 本地 `-L` + 动态 `-D` | 无 | 无 | 无 | 无 |

## 串口（`protocol: "serial"`）

`Host.Protocol == "serial"` 的会话没有地址：`Host.Serial` 是设备（`COM3`、`/dev/ttyUSB0`），`Host.Baud` 是速率（缺省 115200，见 `store.Host.BaudRate()`），`Host.SerialBits`/`SerialParity`/`SerialStop` 是帧格式（字符串，读的时候走 `SerialDataBits()`/`SerialParityName()`/`SerialStopName()`，缺省 8/None/1），`Host.Host`/`Port`/`User` 都空。**`go.bug.st/serial` 的 `Mode` 没有流控字段**（v1.8.0），所以只做数据位 5–8、校验 None/Even/Odd/Mark/Space、停止位 1/1.5/2。因此：

- `store.Host.ID()` 对串口返回 `"serial:" + Serial`，`Label()` 返回 `Serial`；
- **`session.Session.IsLocal()` 必须是 `Host.Host == "" && Host.Protocol != "serial" && Host.Protocol != "shell"`** —— 否则串口/shell tab 的 key、标题、面板行都会退化成"本地终端"（两个都踩过）；
- `internal/ui/chrome.go` 的 `TitleText` 同样要看 `Protocol`；
- 串口不重连（`internal/app/redial.go` 的 `dropped`）、没有文件（`internal/app/files.go` 的 `OpenPath` 报 "This session has no files."）、没有隧道（`startForwards` 断言 `*sshConn` 自然失败）；
- 表单的 Serial 页在 `internal/ui/dialogs_pages.go` 的 `serialPage`：名称/设备/速率（`myui.Select`，115200 起）/数据位/校验/停止位（后三个也是 `myui.Select`；选项是英文原串，因为 `myui.Select` 直接显示 list，翻译表里加了也是死键）/标签/分组/描述，`Form.Serial`/`Form.Baud`/`Form.DataBits`/`Form.Parity`/`Form.StopBits` 都是字符串，`Submit` 里 `strconv.Atoi` 速率、`unless(v, def)` 把缺省值存成空串；`openForm` 默认 `Baud: "115200"`、`DataBits: "8"`、`Parity: "None"`、`StopBits: "1"`。
- `internal/app/serial.go` 两件事：`dialSerial(h host)`（`go.bug.st/serial`，`parityOf`/`stopBitsOf` 把名字换成库常量）和 `connectSerial`（失败时 `errorConn(err)`，屏幕上就是 "Serial port not found"）。

## 本地终端也是一种 host（`protocol: "shell"`）

`Host.Protocol == "shell"` 的会话是可保存的本地终端，和"临时开一个 shell"（`internal/app/panes.go` 的 `OpenShell*`，host 只有 `Shell` 字段、不落盘）是两件事：

- 种子的壳主机由 `discoverShells()` 给（`internal/app/shells_other.go` 读 `$SHELL` 与 `/etc/shells`，`shells_windows.go` 给 `cmd.exe`/`powershell.exe`；ADR-37），所以 Linux 上是 `zsh`/`sh`/`bash`，不是 `cmd`；种子只写这些有程序的行（ADR-42），`Command` 为空的行只可能来自旧文件或用户自己建；
- 字段：`Command`（程序，空则用 `Host.Shell` 或 `defaultShell()`）、`Args`（参数字符串，`splitArgs` 认单/双引号与反斜杠转义）、`Dir`（工作目录，交给 `terminal.Options.Dir`）、`Tags`（`[]string`，全部协议都可用，面板筛选也匹配它）；
- `ID()` 是 `"shell:" + Name`，**和临时 shell 的 `"shell:" + 程序名` 撞前缀**，所以 `internal/app/startup.go` 的三处 `Open`/`OpenNew`/`openInto` 都必须先试 `a.HostIndex(id) >= 0`、再试 shell 前缀（顺序反了会把保存的 host 当成临时 shell 开出来）；
- `session.Addr()` 对 shell 返回 `Dir` → `Command` → `Label()`（窗口标题的第二段，否则会显示 `shell:名字`）；
- 表单：`internal/ui/dialogs_pages.go` 的 `shellPage` 与 `tagsField`（chips + `Form.TagDraft` + `addTag`，回车才加，`EqualFold` 去重）；浏览按钮走 `ui.Actions.PickPath(field)`，实现在 `internal/app/actions.go`，弹的是 mygo 原生对话框（`Directory: true` 选目录）。`Field` 的标签从 "Label" 改名为 "Tab colour"，别再撞上 tags 的"标签"。

## 默认终端（会话设置）

- **会话设置**（`会话 → 首选项 → 会话设置`，`internal/ui/session.go`）：窗口默认的本地终端只由四样东西定义——`终端路径`（`Settings.Session.Program`，空 = 系统自带的 shell）、`终端参数`（`Args`，`splitArgs` 拆）、`工作目录`（`Dir`，空 = 主目录）、`标签`（`Tags`）。**故意没有 bash/pwsh/cmd 的下拉**：路径就说明了是哪一个（用户原话：默认终端是什么 bash 还是 pwsh cmd 等等不在那里选，只要 终端路径/终端参数/工作路径/标签）。
  它是窗格区里的一卡（`State.SessionOpen` + `internal/ui/session.go` 的 `sessionTab`/`sessionPage`，见 `docs/architecture.md` 的「设置与会话设置卡」；`SessionForm`/`SessionTagDraft` 是编辑副本，`Cancel` 丢弃），`确定` 走 `Act.SaveSession(s)`（全空 = 没有设置，存 `settings.json` 的 `session` 对象）。
  它管三处：`+`/`Act.OpenLocal` 与 `启动 → 默认终端` 都经 `a.localOptions()`（`internal/app/conn.go`，有 `Program` 就用它 + `splitArgs(Args)` + `Dir`，否则 `defaultShell()`）、旧文件里那个**名为 `Local shell` 的壳主机**（ADR-42 之后不再播种；没有 `Command` 时 `startShellHost` 也走 `localOptions()`）、工具 `settings.get/set` 的 `session`、`ui.state` 的 `session`/`session_open`。
