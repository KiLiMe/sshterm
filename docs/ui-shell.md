# 窗口壳：活动栏 + 两侧坞

参照 `refs/nyaterm`（Rust + GPUI，**只读参考**；结构可借，代码一行不抄，Apache-2.0 也一样）。
这份讲壳长什么样、为什么这么长、哪些还没做。为什么这么定看 ADR-10。数字都标了 NyaTerm 的出处，改之前先去看一眼原件。

## 结构

```
+-----------------------------------------------------------------------+
| 菜单条 File View Terminal Help | 标题（状态点）| 主题                  | 40
+------+---------------------+-----------------------------------+------+
| rail | 左坞（竖着堆）      | 工作区                            | rail |
| 40   |  ┌ 面板 A 标题行 36 |  ┌ 标签条 36（每窗格一条）       | 40   |
|      |  │ 内容             |  │ 窗格（可折分）                |      |
|      |  └ 统计尾行 26      |  └                                 |      |
|      |  ┌ 面板 B           |                                   |      |
+------+---------------------+-----------------------------------+------+
```

- `internal/ui/view.go` 的 `railAndBody`：`Row{ rail("left"), dock("left"), work, dock("right"), rail("right") }`，坞与工作区之间各一条 5px 拖柄。
- 一条坞是 `DockLeft`/`DockRight`（`[]int`，视图 id，自上而下）。坞里每个视图等分高度，之间一条 1px 分隔线（NyaTerm 的 `PANEL_STACK_MIN_HEIGHT = 48` 是每格下限，见 `desktop/src/features/shell/state.rs:25`）。
- 坞为空就整条不画（1px 内边框也不画）；rail 上没有按钮时也不画。
- **没有全局底部状态栏**：NyaTerm 也没有（`root.rs` 只有 `title_bar` + `workspace_surface` 两层），状态字进终端空态头行、面板头部胶囊与面板尾行统计。

## 尺寸

| 件 | sshterm | NyaTerm 出处 |
| --- | --- | --- |
| 标题栏高 | 40 | `title_bar/bar.rs` `h=40` |
| 活动栏宽 | 40（写出图标名时 92） | `ActivityBarWidth = 40`，`panel_stack_runtime.rs` |
| 活动栏条目 | 36 高、图标 18、上下区间距 2、内边距 4、选中 2px 竖条 + accent 图标 | `activity_bar.rs:590-660` |
| 坞默认宽 | 左 240、右 320 | `shell/state.rs:1450-1451` |
| 坞宽夹取 | 左 160–720、右 200–720 | `state.rs:1070,1171-1173` |
| 拖柄 | 5px 命中区、1px 线、拖时 3px accent | `nyaterm-ui/src/resize_handle.rs:6-60` |
| 面板标题行 | 36 高、上下 3、左右 12、标题 11px 粗体大写 muted、右侧动作 gap 6 | `nyaterm-ui/src/presentation.rs:208-289` |
| 面板尾行 | 26 高、11px 计数/大小 | 各面板自己的统计条（文件浏览器「共 33 项 53.2 MB」） |
| 标签条 | 36 高 | `pages/workspace/mod.rs` `h(px(36.))` |

## 交互

- 点 rail 图标：视图不在坞里 → 追加到坞尾并显示；已在 → 从坞里拿掉（NyaTerm 的 `open_panel` 就是「再点一次收起」）。
- 右键 rail 图标：`Move to Left` / `Move to Right`、`Hide "X"`（整条按钮从 rail 消失，`ui.rail` 记住）、`Show tool names`。
- 拖坞边：改宽度，落盘到 `ui.dockLeftWidth`/`ui.dockRightWidth`，双击回到默认。
- 拖坞里两条面板之间的分隔条（`SplitVerticalPercent`，起点 50/50）：只在这一次运行里记着（`State.DockLSplit`/`DockRSplit`），不进 settings——坞里放哪几个视图才是要存的东西。
- `Ctrl+B` 收展左坞（把左坞整条拿掉再放回）。
- 面板尾行：计数与体量（文件视图给条数与总大小；传输视图把在跑的速率加起来）。
- 传输视图（`ViewTransfers`）：第一笔拷贝开始时自动摆进左坞，行内进度条 + 速度 + ETA，⏸/▶ 与 ✕ 各一个；没有拷贝时 rail 上不画这颗按钮，坞里空着就写「还没有传输」。

## 与 NyaTerm 的差异（有意）

| NyaTerm | sshterm | 为什么 |
| --- | --- | --- |
| 活动栏 20 个图标（AI、RDP、VNC、插件、资源监控…） | 只画 sshterm 真有的视图 | 没有的功能不画按钮 |
| 点图标默认替换当前面板（单开模式） | 追加到坞尾（多开） | 没有「当前面板」这层状态，多开是最小模型；替换模式等有需要再说 |
| `<1024` 左坞变抽屉、`<768` 右坞变抽屉 | 只夹宽度，不做抽屉 | 抽屉要遮罩层与新状态，记在「还没做」 |
| 侧栏内每个面板按权重分高、可拖 | 拖是拖得动，但起点一律 50/50、比例不进 settings | 比例为 0 的一半面板没有意义，先给个中性起点 |

## 落地情况

- 已做：rail 两值化（left/right）、坞 = 视图列表、坞宽可拖 + 落盘、同坞多视图可按比例拖、面板标题行/尾行统一、`panel.*` 控制工具跟着改、传输有了自己的坞视图与暂停/继续（`files.pause`/`files.resume`）。
- 还没做（要接手的先看这里）：
  2. **工作区底部面板带**（NyaTerm 的 quick commands / command send，默认 120/180，夹 36–520，见 `shell/state.rs:1439-1440`）：sshterm 暂时没有常驻底栏，传输现在占一条坞（`ViewTransfers`），摆到底栏还要这层壳。
  3. **窄窗口抽屉**（1024 / 768 断点）。
  4. **快捷切换**（NyaTerm 的 `quick_switch_runtime`，`ctrl+shift+s`）：搜已开会话、工作区 tab、保存的连接，AND 分词、上限 50，见 `quick_switch_search.rs:11-116`。sshterm 只有命令面板（`Ctrl+Shift+P`），没有这个。
  5. rail 图标集：现在用 `internal/ui/icons.go` 手画图标；NyaTerm 用 SVG 预设，换图标集得先有图标来源。
