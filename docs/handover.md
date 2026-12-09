# 接手须知：仍会咬人的坑

只款仍然成立的。mygo 的 API 坑在 `docs/mygo.md`（17 条，别再抄一份进来）；怎么验在 `docs/testing.md`；结构与不变量在 `docs/architecture.md`；决策的历史在 `docs/decisions.md`。两轮旧快照（2026-11-08 / 2026-11-23）已合并压缩到这里，过期的坞/图标栏/面板停靠位模型描述已删——那些看 `docs/architecture.md`。

## 0. 三十秒

```bash
go test ./... && go vet ./... && gofmt -l ./internal ./cmd   # 全绿且 gofmt 无输出是底线
go run ./cmd/sshterm -mcp 127.0.0.1:7337                    # 开发：带 console 看 log
scripts/build.sh --install                                   # Linux 本地安装（ADR-64）
```

别拿真配置做实验：`XDG_CONFIG_HOME=$PWD/tmp_probe/config go run ./cmd/sshterm …`。每次 `bash` 调用都是新 shell，`export` 不保留。

## 1. 线程与状态（最贵的一类 bug）

1. **`App.Do` 是异步的**（只把函数排进 `Window.Update`）。从窗口线程取快照要走 channel：`ch := make(chan ui.Files, 1); a.Do(func(){ ch <- a.State.Files }); return <-ch`；写成 `a.Do(func(){ st = a.State.Files })` 拿到的是零值。
2. **带类型的 nil**：拨号失败时 `Conn` 若是 `(*sshConn)(nil)`，`Conn.(*sshConn)` 断言成功但指针是 nil，`c.mu.Lock()` 直接崩。规矩：失败**不设 `Conn`**，断言一律 `x, ok := …; ok && x != nil`。
3. **nil map 写入 panic 整个进程**：`a.lineBuf`、`a.fired`、`a.lastFire`、`a.redialing` 都踩过。第一次用先 `if m == nil { m = map[..]{} }`。
4. `Read` 跑在终端 goroutine 里，`feedTriggers` 在同一条线上；`Triggers` 要锁，视图只读 `State` 的快照（`syncTriggerView`）。
5. **换主密码必须先用旧密码把所有 secret 读进内存**（`SetVault` 的 `plain []string`），顺序反了就是静默保留旧封印。

## 2. 会话与 UI 逻辑

1. **`IsLocal()` 必须排除 serial 与 shell**（`Host == "" && Protocol != "serial" && Protocol != "shell"`）。漏一个，tab 的 `ID()` 退化成 `local`，症状是每开一次多一个「本地终端」。
2. **`Show()`/`FindProfile` 认入口，`Find`/`ShowKey` 认 tab key**；`Find` 被 key 占了，按入口查叫 `Opened`。
3. 保存的 shell host 的 id 也以 `shell:` 开头：`startup.go` 三处都必须**先试 `HostIndex(id) >= 0`，再试 shell 前缀**，否则保存的 host 被当临时 shell 打开。
4. 分屏后新窗格是「空但新」（`Pane.fresh`），关 tab 之后 `PrunePanes()` 收掉空窗格、`afterClose()` 统一刷新，否则会剩一个空白的半屏。
5. `State.Selected` 是 string，比较时必须拼同样的 key（`"history:"+i`）。
6. `App` 内嵌 `*ui.State`，`a.Hosts` 就是 `a.State.Hosts`；但 `a.Reconnect` 是**方法**（不可寻址），字段要写 `a.State.Reconnect`。
7. **面板树的根节点 host 只能画一次**：`hostTree` 先 `tree.Hosts = nil` 再 `groupRows`，否则未分组的 host 在树里画一次、又在「Ungrouped」下画一次。`TestHostRowsAreNotDoubled` 守着。
8. **`myui.Select` 直接显示选项原串**，所以 `SerialParity`/`SerialStop` 存英文（`Even`、`1.5`）不进翻译表；硬翻反而会变成死键。
9. **`ui.Modal` 写的是传进去那个变量的副本**，而且 Escape 会自己把它置假：收尾必须 `if !open { st.X = false }`，编辑态用 `before := st.X; Modal(&before, …); st.X = before`。
10. **跨帧不能存 `Element`**，存 `ui.Handle` + `Bind`（`State.SearchField` 就是这么修的，`find_test.go` 看着它）。
11. **标签的 ✕ 要 `Opacity(0)`，不能干脆不画**：不画的话指针滑过时整条标签会变宽、把后面的推开。
12. `Tester.Find` 返回 `(Rect, bool)`，点它要 `ClickAt(r.X+r.W/2, r.Y+r.H/2)`；`Texts()` 看不到 `TextInput` 的内容；同一个 `Tester` 连开两个右键菜单会拿到上一个，边界用例各开一个。
13. `idle`（`internal/ui/menu_test.go`）是 UI 测试的假 `Actions`：新加的 `Actions` 方法必须在它上面补一个记录字段，否则整个 `internal/ui` 编不过。
14. 拖拽测试三步都要 `tt.Frame()`：`Press` → `Move` → `Frame` → `Release` → `Frame`；坐标从 helper 算（如 `widths := st.dockHeights(...)`），别手猜半像素。

## 3. 工具链

1. `rg -r` 是 `--replace`，不是 recursive。
2 `POST /call` 的回包是外壳 `{"ok":true,"result":…}`，状态在 `.result` 里；按顶层读会把 `panel`/`panes` 看成全空。
3. 数行数别用会跳过空行的办法（`Get-Content | Measure-Object -Line` 少了空行），用 `wc -l` / `(Get-Content x.go).Count`。
4. **别按「命令行包含某串」杀进程**：那个字符串会匹配到自己的 shell。按监听端口找 pid，或排除 `$PID`。
5. **`net.Pipe` 是同步的**：写要等对方读。SOCKS5 的拒绝路径只写 `ver/cmd/rsv/atyp` 四个字节，否则双向死锁、`go test` 卡到超时。
6. 改测试文件也要跑 `gofmt -l`：`go vet` 不管格式。

## 4. 基线（2026-12-09 实测，变了就改这一处）

```
代码     internal/ cmd/ tools/ 229 个 .go、34314 行（含测试）
测试     389 个、72 个文件（go test ./... 全绿）
工具     docs/api-tools.md 表头那个数，由 go run ./cmd/toolsmd -write 生成
规格     go 1.27.3；mygo = KiLiMe fork（go.mod 的 replace 钉伪版本）；无 cgo、无 webview
```

## 5. 动手前

- 结构性的决定写进 `docs/decisions.md`（编号 + 状态 + 决定 + 后果），改了行为同时改 `docs/architecture.md` 与相关 ADR 的「后果」。
- 加功能先加**纯函数**（`dockHeights`、`splitArgs`、`humanSize`、`missingForward`），纯函数好测，测试是唯一的护栏。
- 加控制工具顺手加 `ui.state` 的字段——**没有结构的截图等于没验**。
- 每加一条文案就进 `internal/i18n/zh.go` 的 `zh` map，漏翻会回落英文，截图里一眼能看见。
- 收工前：`go test ./...`、`go vet ./...`、`gofmt -l`、杀干净残留进程、删 `tmp_*`。
- 用户的界面反馈默认是对的，先去验证再说话。
