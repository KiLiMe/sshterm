# 交接与踩坑（2026-11-23）

写给下一个接手的 AI，也写给三天后的自己。这里只写**这一轮做了什么、坑在哪、怎么验**；架构与不变量在 `docs/architecture.md`，别重复读。上一轮的快照在 `docs/handover-2026-11-08.md`（历史，许多地方已过时：那时还有图标栏、面板按停靠位一份、mygo 还是上游 v0.8.3）。

---

## 0. 三十秒上手

```pwsh
go test ./...                                   # 266 个测试 / 54 个文件，全绿是底线
go vet ./...
gofmt -l ./internal ./cmd                       # 必须空
go run ./cmd/sshterm -mcp 127.0.0.1:7337        # 开发：带 console，看 log
scripts/build.ps1                               # 本地构建（exe 旁建空 data\ = 便携版）
```

不要拿真 `%AppData%` 做实验：`$env:APPDATA = "D:\Sou\go\sshterm\tmp_shot\appdata"`（每次 `pwsh` 调用都是新 shell，环境变量不保留）。

---

## 1. 这一轮（2026-11-22 ~ 11-23）做完了什么

| 能力 | 入口 | 关键文件 / ADR |
| --- | --- | --- |
| 主题重做：九个家族 × 深/浅/跟随系统，窗口与终端可各挑一套 | 视图 → 主题 / 终端主题 | `internal/ui/themes.go`、`Act.Palette`（ADR-24 一带） |
| 国际化：所有文案过 `i18n.T`，中文表在 `internal/i18n/i18n.go` 的 `zh` map | 设置 → 通用 → 语言 | `internal/i18n/i18n.go`；漏翻会回落英文，截图里一眼能看见 |
| 面板 = 坞里的格，格 = 若干标签；格可拆、标签可拖动换位、权重落盘 | 面板头齿轮 | `internal/ui/panels.go`、`internal/ui/panel.go`（ADR-19、ADR-28） |
| 没有图标栏：视图开关只剩菜单条「视图 → 面板」+ 面板头齿轮 | — | `internal/ui/rail.go` 已删（ADR-20） |
| 「窗格」按钮：三条坞各自收起/放回 | 标题栏右侧 `iconSplitSide` | `internal/ui/chrome.go:32`、`panels.go` 的 `toggleDock`（ADR-35） |
| **第三条坞（页面下方）**：默认 220 高、夹 120–720、格子横排可拆、拖上缘改高 | 同上，「底部窗格」 | `internal/ui/view.go` 的 `pageAndBottom`/`dockStack`/`dockHandle`（ADR-35） |
| mygo 换成 KiLiMe fork：终端跑 Windows Terminal 的 ConPTY，发行包带 `conpty/` | — | `go.mod` 的 `replace`、`internal/app/console_windows.go`（ADR-32） |
| 便携版：exe 旁有 `data\` 就是便携，日志跟着走 | `scripts/build.ps1` | `internal/store/file.go` 的 `DataDir`/`portableDir`（ADR-33） |
| 隧道与会话解耦：每条主机一条独立 SSH，入口是标题栏 `iconRoute` 卡片 | 标题栏「隧道」 | `internal/app/link.go`、`internal/ui/tunnelsdialog.go`（ADR-34） |
| 设置卡、会话设置卡都是标签条里的卡；「关于」只留在帮助里 | 会话 → 首选项 / 帮助 → 关于 | `internal/ui/settings.go`、`internal/ui/session.go`、`internal/ui/about.go` |
| 控制接口 68 个工具，`docs/api-tools.md` 由 `cmd/toolsmd` 生成 | `-mcp` | `internal/app/api_*.go` |

最近提交：`8868163..12f65ac`（隧道自己的链接 + ADR-34）。本轮底部坞的改动在那之后，见 `git log`。

---

## 2. 代码地图（2026-11-23 实测的行数；完整表看 `docs/code-map.md`，那份可能落后一两个提交）

```
internal/ui/view.go           710   一帧布局：docksAndBody / pageAndBottom / dockColumn / dockStack / dockSplitter / dockHandle / work / findBar
internal/ui/panel.go          673   面板外壳、标签条、齿轮菜单、会话树、空格的「添加面板」
internal/ui/ui.go             623   State/Actions/Form；DockLeft/DockRight/DockBottom、DockLWidth/DockRWidth/DockBHeight、panesPutAway
internal/ui/panels.go         574   坞的模型：dockSides、dockPanes/setDockPanes、dockKey/paneKeys、splitPane/movePane/closePane、toggleDock、RestoreDocks、尺寸夹取
internal/ui/chrome.go          96   菜单行 + 右侧两颗窗级按钮（窗格、隧道）+ TitleText
```

全仓 Go **27109 行、172 个文件**（含测试与 `cmd/`、`tools/`，不含 `tmp_*`）；测试 **266 个、54 个文件**；控制工具 **68 个**。

---

## 3. 踩过的坑（只写这一轮新踩的；老的在 `docs/handover-2026-11-08.md` 第 3 节，仍然有效）

### 3.1 mygo 元素与 key

1. **元素在创建时就挂到父上**，之后 `.Key(...)` 只是给它改名。所以「先建一个、换分支再建一个、只留一个」的写法会让同一个父下出现两条同 key 的兄弟，panic 原文：
   `ui: two elements under one parent have the key "dock-handle-bottom", and share one state: give each a key of its own (D:/Sou/go/sshterm/internal/ui/view.go:390)`
   正确写法（`dockHandle`/`dockSplitter` 现在都是）：
   ```go
   var h myui.Element
   if across { h = myui.Row(c)… } else { h = myui.Column(c)… }
   h = h.Key("dock-splitter-" + side + "-" + strconv.Itoa(at))
   ```
   `dockStack` 里每格也是这个写法（`var box myui.Element`）。
2. **`Element` 仍不能跨帧存**（老坑，`internal/ui/find_test.go` 守着），存 `ui.Handle`。

### 3.2 坞的模型

1. **`DockSide(name)` 必须认三值**（`internal/ui/ui_names.go:6`）：先 `right`、再 `bottom`、否则 `left`。它原来只认 right/left，`"bottom"` 落回 `left` —— `dockPanes("bottom")` 于是返回 `DockLeft`，底部坞的面板被画进左坞再被收起，触发上面那条重复 key 的 panic。任何「新加一个坞/新加一个位置」的改动，第一步都来改这里。
2. **`dockRoom(side)` 对底部坞是宽度**：`dockRoom("bottom")` = `WindowW - Σ(开着侧坞宽 + 5)`；`dockHeights(keys, room)` 拿到的 `room` 也就是宽度，名字没改（历史包袱）。`dockRoom` 从无参改成带参时 `internal/ui/dock_test.go` 的调用点要一起改。
3. **`RestoreDocks(left, right, bottom [][]string)` 三个参数**，`internal/app/run.go:124` 传 `u.DockLeft, u.DockRight, u.DockBottom`；设置里对应 `ui.dockLeft`/`ui.dockRight`/`ui.dockBottom` 与 `ui.dockBottomHeight`（`internal/store/settings.go:72-88`）。
4. **底部坞的格子横排**：`across := side == "bottom"` 之后，`dockStack` 用 `Row`+`MinWidth(dockMinPane)`、`dockSplitter` 用 5px 的 `Row`+`CursorResizeEW`、拖动 `moved = dx`；把其中任何一处漏掉，底部坞要么竖着排、要么光标是 `↕`、要么拖动方向反。
5. 高度拖动方向：页面与底坞之间的拖柄**往上拖是变高**，所以 `dockHandle` 里 bottom 的 `moved = -dy`。

### 3.3 测试

1. **Tester 里的坐标从 helper 算，别手猜**：拖分隔条的用例先 `widths := st.dockHeights(st.paneKeys("bottom"), st.dockRoom("bottom"))`，再 `x = widths[0]+2`（2 是分隔条的 padding）、`y = 高 - st.dockHeight() + 40`。手算 `(900-5)/2` 会因为夹取/取整差半像素，按不到命中区。
2. 拖拽三步都要 `tt.Frame()`：`Press` → `Move` → `Frame` → `Release` → `Frame`。
3. `idle`（`internal/ui/menu_test.go`）是 UI 测试的假 `Actions`：新加的 `Actions` 方法（这次是 `ResizeDock`/`ResetDock`）必须在它上面补一个记录字段，否则整个 `internal/ui` 编不过。
4. 改了测试文件也跑 `gofmt -l`：`go vet` 不管格式，`gofmt -d` 会指出 `idle` 那几行单行方法的对齐。

### 3.4 工具链

1. `rg` 拿 `"$d"` 展开含 `!` 的模块路径（`github.com\!ki\!li!me\…`）有时报 `IO error … (os error 3)`：改用 `Get-ChildItem` 取目录全名后再正常引用，或直接读文件。
2. **不要用 `internal/ui/*.go` 这种 glob 传给 `rg`**：Windows 下 pwsh 不展开，`rg` 报 `文件名、目录名或卷标语法不正确 (os error 123)`；用 `rg pattern internal/ui --glob "*.go"`。

---

## 4. 怎么验（四层，缺一层就会漏 bug）

| 层 | 工具 | 适合什么 |
| --- | --- | --- |
| 单测 | `go test ./...`（266 个） | 纯数据：layout 树、session 模型、store 往返、坞的权重/夹取/`dockRoom`、`toggleDock` |
| UI 单测 | `myui.NewTester(func(c){…}, w, h)` + `Press/Move/Release/Click/ClickAt/ChooseMenuItem/HasText/Find` | 菜单、可点的行、拖拽（`internal/ui/menu_test.go` 是模板，`internal/ui/dockbottom_test.go` 是拖拽的例子） |
| 结构 + 像素 | `-mcp 127.0.0.1:7337`：`ui.state` 看结构、`ui.capture` 看像素 | 布局、停靠、空态、翻译漏翻 |
| 真窗口 | `SetProcessDPIAware` + `SetCursorPos`/`mouse_event` + 全屏抓图 | 原生弹出菜单、原生文件对话框 |

**这台机子上合成鼠标不生效**（老的 `mouse_event`/`PostMessage` 都不触发点击），所以第 4 层基本只能截屏核对，交互一律用 Tester。

---

## 5. 接下来（按 roadmap 的顺序，细节在 `docs/roadmap.md`）

1. **底部那条「常驻命令带」**（ADR-35 之后唯一剩下的壳层缺口）：NyaTerm 的 quick commands，默认 120/180、夹 36–520，一排命令按钮按键一次就发。第三条坞已经有了，缺的是坞里再长出一层「命令按钮」内容（可能是一个新视图，不是新坞）。
2. **窄窗口抽屉**（1024 / 768 断点）：两侧坞在窄窗变抽屉，要遮罩层与新状态。
3. **快捷切换**（NyaTerm 的 `quick_switch_runtime`，`ctrl+shift+s`）：搜已开会话、标签、保存的连接，AND 分词、上限 50；现在只有命令面板。
4. **Zmodem**（在 `relayConn.Read` 嗅探 `**\x18B00`，先做 sz 接收）、远程→本地拖拽、上传并发上限。
5. **Tab 补全**：试过一次、完整回退，排查事实在 `docs/todo.md` 第一节，别从零再猜一遍。
6. 技术债（`docs/todo.md`）：UI 没有布局单测、i18n 手工 map、`App` 与 `State` 双份状态、剩下的长函数。

---

## 6. 给下一个 AI 的十条

1. 先读 `docs/architecture.md` 的「核心不变量」，再读这份第 3 节与 `docs/handover-2026-11-08.md` 第 3 节。**很多「怪现象」是已记录的坑**。
2. 改坞/面板的模型，先看 `dockSides`、`dockPanes`/`setDockPanes`、`DockSide`、`RestoreDocks` 这四处是不是都认了新位置。
3. 加一个分支到「同一个父下画不同元素」时，先想到 mygo 的重复 key panic（3.1）。
4. 加功能先加**纯函数**（`dockHeights`、`splitArgs`、`humanSize`、`dockPanesOf`），纯函数好测，测试是唯一的护栏。
5. 加控制工具顺手加 `ui.state` 的字段——**没有结构的截图等于没验**。
6. 每加一条文案就进 `internal/i18n/i18n.go` 的 `zh` map。
7. 写文件/删除/批量改动前先给路径与摘要，等用户确认。
8. 提交信息用 Conventional Commits（`type(scope): 中文摘要`，摘要 ≤40 字，正文只列可核查的事实），一条提交一件事。
9. 收工前：`go test ./...`、`go vet ./...`、`gofmt -l`、杀干净残留 `sshterm.exe`、删 `tmp_*`。
10. 用户的界面反馈默认是对的——先去验证，别先辩解。

---

## 7. 当前基线

```
提交     12f65ac（隧道）之后的底部坞改动见 git log
测试     266（ui 最多，app 次之，session 31、store 24、layout 9、i18n 1）
工具     68（internal/app/api_*.go 十一个文件，docs/api-tools.md 由 cmd/toolsmd 生成）
规格     go 1.27.3；mygo = KiLiMe fork（replace 到 v0.9.1-0.20261120123916-d61500dac222，报 0.10.0）；无 cgo、无 webview
发行件   scripts/build.ps1 → build\windows-amd64\sshterm.exe（exe 旁有 data\ = 便携版），包里带 conpty\
```
