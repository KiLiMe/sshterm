# mygo 踩过的坑（上游 v0.8.3 → KiLiMe fork，ADR-32）

都是真踩的。mygo 自己的源码行号按 v0.8.3 标注（版本固定）；本仓的行号不写，只写文件与符号。

1. **Element 是 pass 作用域句柄**。跨帧保存会 panic：`ui: element from pass %d used in pass %d; keep a ui.Handle instead`（`mygo/ui/frame.go:106`）。要跨 pass，用 `ui.Handle`：`State.SearchField` 原先存 `myui.Element`，查找框一聚焦、下一帧 `view()` 末尾问 `FocusWithin()` 就整窗崩溃（`internal/ui/view.go`），改成 `myui.Handle` + `box.Bind(&st.SearchField)` + `FocusWithin(c)`；`internal/ui/find_test.go` 连续画三帧盯着这件事。
2. `Element.Focused()`（`mygo/ui/api_gen.go:5185`）**含 windowFocus**，窗口没焦点时永远 false；`Element.FocusWithin()`（`mygo/ui/api_gen.go:5162`）沿父链、不含 windowFocus。字段焦点在 `afterInput` 里设置，**同一 pass 内查会滞后一帧**，所以只在 `view()` 末尾查（`internal/ui/view.go`）。
3. **拖动窗口只认命中的 target 自己**带 `flagDragWindow`，不往父级找：`mygo/ui/input.go:481` 判 `target.flags&flagDragWindow != 0 && target.flags&(interactive&^flagDragWindow) == 0`。想让整条标题栏能拖，就让栏自己可拖，并别让子元素先吃掉按下事件。
4. `Scroll` **必须有界高度**（`Grow(1).FillHeight()`，见 `internal/ui/dialogs.go`），否则内容会把卡片撑出窗口——修过一次的回归点。
5. 模态卡片**不能用 `c.Size()` 量自己**（那是 modal 自身尺寸），用 `State.WindowW/H`（`internal/ui/view.go` 存）。
6. `Window.Update(fn)` 在窗口线程执行并重绘；goroutine 里改状态必须走 `App.Do`（`internal/app/app.go`）或 `App.Invalidate`（`internal/app/app.go`），直接改只会等下一次意外重绘。
7. `App.Do` 顺手 invalidate 了 `a.dialog`（`internal/app/app.go`），对话框里的点击不需要额外刷新。
8. `ui.Icon(c, s *myui.SVG)` 只吃 `.svg`；图标在 `internal/ui/icons.go`。`myui.RGBA(r, g, b uint8, alpha float32)`。
9. 第一次 `NewWindow` 在返回**之前**就构了第一帧——`SyncTitle` 里 `a.Win == nil` 的分支就是为这个（`internal/app/app.go`）。
10. **`ContextMenu` 才是右键菜单，`Menu` 是"菜单按钮"**：`Element.Menu(fn)`（`mygo/ui/api_gen.go:6239`，`flagMenuButton` 在 `ui/menu.go`）把元素变成菜单按钮，**左键按下**就在元素下面弹出菜单；右键对它毫无作用（`buildMenu` 里 `mr.asked == e.id && mr.button == button`，右键的 `mr.button` 是 false）。要右键弹菜单必须用 `Element.ContextMenu(fn)`（`mygo/ui/api_gen.go:4395`，`flagContextMenu`）。
  面板行、标签页行、文件/片段/触发器/历史行全踩过这一条：写成 `Menu` 时右键没反应、左键反而弹菜单。面板右上角的 `+`/`排序`/`…` 是菜单按钮，那里该用 `Menu`。
11. **`Clicked` 和 `DoubleClicked` 不在同一帧**。双击计数在按下时加（`target.doubleClicks++`，`ui/input.go`），`Clicked` 在松开时加，所以双击的第二下按下先触发 `DoubleClicked`（开新 tab），随后松开又触发一次 `Clicked`。面板的单击只选中、不做事，所以不再需要 noteDouble/tookDouble 去“吃掉”松开；但别把打开动作写回 `Clicked`，否则双击会多开一个 tab。
12. **升级到 v0.8.3 是零改动**：只改 `go.mod` 的 `require github.com/egoist/mygo v0.8.3`，`go mod tidy` 后 172 个测试与 `go vet` 全绿，源码一处没动；坑位行号见上（`ContextMenu`/`Menu` 搬去了 `ui/api_gen.go`）。
  顺带评估过 onevra（`D:\Sou\mygo参考\onevra`）：**不整体引入**——它 100 627 行、要求 mygo v0.8.3，只取 `components/command` 也会拉进 `components`（62 文件 11 175 行）+ `icons/lucide`（17 053 行）+ `internal/l10n`；它的 `Group`/虚拟列表/跳过 disabled 已在 `internal/ui/palette.go` 里自写。
13. **元素一创建就挂在父上，`.Key()` 只是改名**：同一帧、同一个父下两条同 key 的节点会 panic —— `ui: two elements under one parent have the key "dock-handle-bottom", and share one state: give each a key of its own (D:/Sou/go/sshterm/internal/ui/view.go:390)`（`ui/diagnostics.go:25` 的 `duplicateKey`，由 `ui/context.go:289` 的 `rekey` 调）。所以「先建一个、看分支再整个换成另一个」的写法必炸：被丢掉那个元素已经在父的子列表里了。一个分支只建一个：
```go
var h myui.Element
if across { h = myui.Row(c)… } else { h = myui.Column(c)… }
h = h.Key("dock-splitter-" + side + "-" + strconv.Itoa(at))
```
  冒出的地方是第三条坞的拖柄（`dockHandle`/`dockSplitter`，ADR-35），但任何「同一父下按条件画不同容器」的代码都会中招。
14. **钉子跟 fork 走，不跟上游 tag 走**：`go.mod` 的 `replace` 钉的是 fork 的提交，2026-12-12 从 `v0.9.1-0.20261123021119-82236d8a91f1`（2026-11-23）换到 `v0.9.1-0.20261204082120-680cb128acef`（`my-go-custom-gtk3` 与 `my-go-custom` 指向同一提交，`git describe` 是 `v0.9.0-683-g680cb128`，merge 了上游 `egoist:main`；`mygo.Version` 从 `0.10.0` 变成 `0.11.1`，所以构建输出与「关于」卡片跟着变）。旧钉子 `82236d8` 已从 fork 的提交历史里消失（12-04 的 sync onto upstream main 重写过），只有模块代理的缓存还能取。换版本前先看会不会删导出符号——把两个版本的 `root`/`ui`/`plugins/terminal` 的 `^func|type|var|const [A-Z]` 拉出来比，这次只有新增（`ui.SplitLimits`、`ui.AlertDialogWith`、`ui.TextStroke`、`terminal.LinkKinds` 等），导出的 API 一个没删（少的只是改名后的 `Test*`）；再 `go vet ./...`、`go test -race ./...`、`scripts/build.sh`、`-capture` 截图（同一 `data` 下与升级前逐字节相同，md5 `d9e6d4191d5c95aa9b018039b42bd8fd`；直接在工作区 `build/` 里截会因 `data/window-state.json` 的窗口尺寸不同而不同）。查最新提交：`go list -m github.com/KiLiMe/mygo@my-go-custom-gtk3` 拿伪版本号，改 `replace` 后 `go mod tidy`；fork 自 `v0.9.0` 之后没有 tag，所以钉的是伪版本，它对上游 `main` 的每一次 merge 都会变。1.0 试过又回退：12-10 的 `1.0.0-beta.10` 提交只剩 tag `backup/my-go-custom-1.0-20261211`（`4db6a2e`），上游 1.0 没有 `MYGO_CONPTY`，ADR-32 的自带 ConPTY 还得靠 fork。
15. **`Row` 竖向居中、子元素按内容宽**：`Row(c)` 的注释就是「lays its children out from left to right, centered vertically」（`ui/widgets.go:20-22`），子元素不带 `FillHeight()` 就只按内容高画、并在父的竖向居中；同理 Row 里的一格不会自己撑满宽度。`Column(c)` 不一样：它「stretched to its width」，子元素横向自动拉满。所以同一个组件放进「横着排」的容器要显式补尺寸，三条坞里只有底部坞（`dockStack` 的 `across`）是这样，坑就出在它身上：格子没 `FillHeight()` 时标签行、正文、尾行整块飘在坞中间（620 高窗口里坞从 400 起、标签行却在 464.5，上面一条空 surface）；`pane()` 的根 `Column` 没 `FillWidth()` 时标签行与尾行只有正文那么宽（空态 145px，齿轮与 ✕ 挤到左边）。两处都是 2026-11-23 修的，ADR-35 的「后果」有前后数字。
16. **`Fill()` 的容器不会因为 `Grow/Shrink` 而变矮**：页面那一格（`work` 画出来的容器）是 `Fill()`，高度取内容的自然高度；`Column` 里给它 `Grow(1).Shrink(1)` 也没用，它照样按内容撑开，把兄弟（底部坞）顶出窗口——620 高的窗口、内容 385 的起始页，坞从 420 开始就要画到 640，尾行被切在窗口外。要给兄弟腾地方只能**显式给高度**：`Height(窗高−菜单行−拖柄−坞高).Clip()`（`internal/ui/view.go` 的 `pageAndBottom`）。判断「谁让谁」的口诀：横向是页面让宽度（Row 里页面 `Grow`），纵向同理，但页面不能自己算，得由外面算好塞进去。
17. **开网页用 `Shell.OpenExternal`，`Shell.OpenPath` 只吃文件**：Linux 上 `OpenPath(path)` 是 `launch(fileURI(path))`（`internal/linux/system.go:206`，`launch` 走 `g_app_info_launch_default_for_uri`），把 URL 递进去会变成 `file:///…/https:/github.com/KiLiMe/sshterm`，桌面回 `Error when getting information for file …: No such file or directory`（中文「获取文件"…"的信息时出错：没有那个文件或目录」）；`OpenExternal(url)` 才是 `launch(url)`（`internal/linux/system.go:205`）。「关于」卡的「打开项目主页」踩过：`internal/app/about.go` 的 `openPage` 原来钉的是 `mygo.Shell.OpenPath`。两个都在主线程上跑（`modules.go:33-43` 的 `onMainValue` + `needsApp`），没有窗口时调用会 panic，所以 `app` 里的测试用 `openPage` 换成替身、不真开浏览器。
