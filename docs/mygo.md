# mygo v0.8.3 踩过的坑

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
