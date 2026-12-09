# 路线图

需求原文（2026-11-07，五条主线）在每阶段的引用里。这里只留「做到哪了」与「还差什么」；为什么那么做在 `docs/decisions.md`（括号里的 ADR 就是它）。

## 已做（按阶段收口）

**地基**：树状窗格（`internal/layout`）与布局随窗保存；上传下载 + 拖入上传；断线重连默认关（ADR-43）；掉线提示条 + 原地重连（ADR-29）；关于卡片（ADR-30/31/32）；片段、触发器、命令历史与搜索；telnet / 串口 / TCP / 本地 shell 五种协议；加密保管库；端口转发本地 `-L` 与远程 `-R`、动态 `-D` SOCKS5（ADR-15，错误码 `E_PORT_IN_USE`/`E_LISTEN_DENIED`/`E_FORWARD_DENIED`/`E_TARGET_UNREACHABLE`）。

**输入与搜索**：历史搜索；远程文件搜索（`files.search`，深度 4、300 命中）；终端输出内搜索（`Ctrl+F` 查找条 + `sessions.find`）；命令面板（`Ctrl+Shift+P`）。

**文件与传输**：传输队列——`State.Transfers` 留 20 条、行内进度/速度/ETA、⏸/▶ 暂停继续、✕ 取消，工具 `files.pause`/`files.resume`/`files.cancel`。**还差**：并发上限、失败重试、把队列摆成底部常驻带。

**会话组织**：标签页、可分窗格、布局保存；本地终端可存成 host（`docs/protocols.md`）；文件浏览器；会话树（`Host.Group` 用 `>` 分层，组菜单与 `hosts.move` 归类）；标签页颜色（`sessions.colour`，写回 hosts.json）与重命名（`Act.OpenRename`，名字只在内存）；设置页「高级 → 重新探测」（ADR-39/40）。

**协议与网络**：SSH 算法按主机选；串口参数含数据位/校验/停止位（**流控做不了**：`go.bug.st/serial` v1.8.0 的 `serial.Mode` 没有这个字段）；隧道整套——配置与运行时分离、`Auto` 默认不随会话开（ADR-18）、与会话解耦成独立 `link`（ADR-34）、窗口结构（ADR-52/54/61/62）、缺凭据单成一码 `E_NO_CREDS` 并就地要密码（ADR-66）、导入 `~/.ssh/config` 进自己的窗（ADR-74）。

**壳层**：删掉左右图标栏改成面板（ADR-20/22）；坞的权重与拖动（ADR-19）；第三条坞在页面下方（ADR-35）；四处界面各开一扇系统窗（ADR-67/68）；状态栏（ADR-44）；广播输入出现又删掉（ADR-69）；默认主题跟随系统（ADR-75）。

**可测性与工程习惯**：单实例锁（ADR-13）；`internal/sshfixture` + `scripts/verify.ps1` 的一次性 SSH 服务器（pty 回显、SFTP、两个方向的转发），终端/SFTP/转发都有真连接的测试；文件视图自己拨一条连接（ADR-14）。
## 还没做（按建议顺序）

1. **Tab 补全（历史）** — 卡在拦截点：`sessions.input` 到不了 `relayConn.Write`，键盘走 `terminal.Options.OnKey`。排查事实在 `docs/todo.md` 第一节，别从零再猜。
2. **Zmodem** — 实现 `ZRQINIT`/`ZFILE`/`ZDATA`/`ZEOF`，在 `relayConn.Read` 里嗅探 `**\x18B00`；先做 sz 接收，再做 rz 发送。
3. **ssh-agent 与带口令密钥** — `agent.NewClient` + `ParsePrivateKeyWithPassphrase`，拨号前试 `SSH_AUTH_SOCK`；这也是跳板机密码真正的解法（ADR-59 的已知局限）。
4. **路径补全** — SFTP 侧 `cl.ReadDir` 逐段补，本地 `os.ReadDir`；触发键 `Ctrl+Space`，避开 shell 自己的 Tab。
5. **拖拽归类** — 会话树的数据侧仍是字符串 `Host.Group`，差一个把行拖进组的手势。
6. **布局预设** — 保存若干份 `layout.Node`，在 `layout.split` 之上加 `layouts.list/save/apply`。
7. **双栏文件视图** — 左本地右远程，两列都带面包屑；远程 → 本地拖拽要 `IDataObject`，mygo 只给了「拖入」，短期自己做一个下载区当目标。
8. **标签栏与按标签分组** — `Host.Tags` 目前只参与筛选。
9. **快捷键表与自定义** — 现在散在 `internal/ui/menu.go` 与 `internal/ui/view.go`。
10. **多窗口**、**首次启动引导** — 现在单实例单窗口（ADR-13），启动直接给空窗口。
11. **`Backend` 缝隙** — sshterm 的终端接口在 `internal/session`，没有 `-demo` 这类可换后端；fixture 已能当假服务器，暂不需要。

## 顺序建议

Tab 补全 → Zmodem → ssh-agent → 其余按需。

每完成一项，同步 `docs/code-map.md`（代码地图）与 `docs/api-tools.md`（工具表由程序生成），别让它腐。
