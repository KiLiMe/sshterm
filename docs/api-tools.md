# 控制接口（自检主力）

验证流程与五层验证法在 `docs/testing.md`；工具表在文末（由程序生成，别手改）。

`-mcp 127.0.0.1:7337` 起 HTTP：`GET /health`、`GET /tools`、`POST /call`、`POST /mcp`（JSON-RPC 2.0，protocolVersion `2025-06-18`）；`-mcp-stdio` 是行分隔 JSON-RPC。

- 工具表：`internal/app/api.go` 的 `var tools []tool`；每个 tool 有 `name/desc/schema/offThread/fn`（`internal/app/api.go` 的 `type tool`）。
- 其余经 `a.onUI`（`internal/app/api.go`）在 UI 线程执行并**等界面追上**才返回，所以 `ui.state` 一定看得见上一次调用的效果；5 秒不答报 `the window did not answer in five seconds`。
- `ui.state` 顶层还有 `layout`、`files`、`transfers`（队列，最老在前，最多 20 条）、`transfer`（最后一条，旧脚本仍能用）、`snippets`、`triggers`、`history`、`dialog_tab`。
- `dialog` 是「一个名字」的旧口径（问一句的卡优先，顺序 `ask`→`connection`→`settings`→`about`→`tunnels`）；ADR-67 起四扇窗能同时开着，所以 `windows` 报全部（`["connection","about"]` 这种，顺序固定）。`dialog.open`/`dialog.close` 的答复也带 `windows`。
- `ui.state` 的 `panes[]` 带 `id`（`p1`…），顶层 `layout` 是整棵树；`layout.split` 的 `pane` 认 id 或下标，缺省是聚焦窗格；多于两个窗格时 `split` 答 `custom`。
- `sessions.list` 的 `id` 是 tab 的 key，`profile` 是面板入口；`sessions.open` 带 `"new": true` 再开一个；`close/focus/input/read/clear` 认 key，也认入口（落到它的第一个 tab）。
- 无鉴权，只听 loopback；flag 一开，本机任何程序都能驱动窗口。

## 工具表（按注册顺序）

> 注册表是 `internal/app/api.go` 的 `var tools = joinTools(…)`，按域拆成 11 个 `api_*.go`。
> 本表由 `go run ./cmd/toolsmd -write docs/api-tools.md` 生成，改了工具就重跑一次，别手改；
> `internal/app/docs_test.go` 会对不上就失败。

<!-- tools:start -->
共 69 个工具；`offThread: true` 的 6 个：`ui.capture`、`files.open`、`files.search`、`files.grep`、`files.download`、`files.upload`——它们要等窗口线程，所以跑在窗口线程外（`a.Do` 把请求交过去再等）。

| 工具 | 线程 | 做什么 |
| --- | --- | --- |
| `ui.state` | ui | What the window shows: the panes and their tabs, the panel, and the dialog open, if any. |
| `ui.capture` | off | Saves a PNG of the window, and answers where it went. |
| `hosts.list` | ui | The saved hosts, with the group each shows in and whether it is open. |
| `hosts.add` | ui | Saves a host and answers it. Nothing is dialed: sessions.open opens it. |
| `hosts.delete` | ui | Forgets a saved host, and closes its tab when it has one. |
| `hosts.move` | ui | Puts a saved host in another group, which nests with a >, or nowhere when it is empty. |
| `hosts.import` | ui | Adds the hosts ~/.ssh/config names that hosts.json does not have yet, and answers which ones came in. Opens no window: the Tools menu's import reports the same in one (ADR-74). |
| `sessions.list` | ui | The tabs open, pane by pane, with what each is doing. |
| `sessions.open` | ui | Opens a saved host, or the local shell, in the focused pane. |
| `sessions.close` | ui | Closes a tab. |
| `sessions.pin` | ui | Pin a tab to the front of its pane, or unpin it. |
| `sessions.rename` | ui | Call a tab what the name says; an empty name goes back to the program's and the host's. |
| `sessions.focus` | ui | Puts a tab in front, and its pane with it. |
| `sessions.input` | ui | Types into a terminal, as the keyboard would. |
| `sessions.read` | ui | The text on a terminal's screen, as it shows. |
| `sessions.clear` | ui | Wipes a terminal's screen. |
| `sessions.find` | ui | Finds text in a terminal's output, or walks the matches found. |
| `sessions.colour` | ui | Paints the tab of a host with a colour of the palette, empty for the colour of the theme. |
| `layout.split` | ui | Splits a pane in two, stacked or side by side; the new pane opens another tab of the same session and takes the keyboard. |
| `layout.unsplit` | ui | Closes a pane, giving its tabs to the pane that takes its place; the last pane stays. |
| `workspace.save` | ui | Saves the shape of the window and the entries of its tabs, which a workspace restore reads back. |
| `workspace.restore` | ui | Opens the panes and tabs of the saved workspace, as a new window does. |
| `panel.show` | ui | Stacks a view in a dock, on the hosts, the sessions, the files or the transfers, or takes it out of the window. |
| `panel.query` | ui | Filters the panel's hosts. |
| `panel.sort` | ui | Orders the panel's hosts. |
| `files.open` | off | Lists a directory of the session in front in the panel's file view: local disk for a local shell, SFTP for an SSH session. |
| `files.search` | off | Walks the directory the file view lists and shows what matches; an empty query lists the directory again. |
| `files.find` | ui | Opens (or closes) the card that looks inside files, with what to look for and where. |
| `files.grep` | off | Looks inside the files under a folder for the lines that hold the text. |
| `files.download` | off | Copies a file of the session in front to this machine, without asking where. |
| `files.cancel` | ui | Stops a transfer the panel shows, by the id ui.state gives it. |
| `files.pause` | ui | Holds a transfer the panel shows, keeping what it has already written; files.resume lets it go on. |
| `files.resume` | ui | Lets a held transfer go on from where it stopped. |
| `files.read` | ui | Read a file of the file view's session as text. |
| `files.edit` | ui | Open a file in the editor card. |
| `files.write` | ui | Write text to a file of the file view's session. |
| `files.upload` | off | Copies a file of this machine to the server of the session in front, without asking which. |
| `forwards.list` | ui | Answers the tunnels that run now, how each is doing, and the ones the hosts ask for. |
| `forwards.add` | ui | Saves a tunnel on a host, and opens it now only when it is one that opens by itself. |
| `forwards.delete` | ui | Forgets a host's tunnel, and closes it when it runs. |
| `forwards.stop` | ui | Closes a tunnel that runs now and keeps it on the host: starting again is forwards.start. |
| `forwards.start` | ui | Opens a tunnel the host asks for but which does not run now, on the connection it has. |
| `forwards.auto` | ui | Says whether a tunnel opens when the program starts. It does not start or stop it now. |
| `snippets.list` | ui | Answers the snippets kept, in the order the panel shows them. |
| `snippets.add` | ui | Keeps a snippet, or replaces the text of one with the same name. |
| `snippets.delete` | ui | Forgets a snippet, by name or by index. |
| `snippets.run` | ui | Types a snippet into the session in front, as a command. |
| `triggers.list` | ui | Answers the triggers kept: what the output is matched against, and what is typed when it matches. |
| `triggers.add` | ui | Keeps a trigger, or replaces one with the same name: a pattern in the output, and the line typed back when it shows. |
| `triggers.delete` | ui | Forgets a trigger, by name or by index. |
| `history.list` | ui | Answers the lines typed into the session in front, newest first, narrowed by a query. |
| `history.send` | ui | Types a line into the session in front, as if it had been typed and entered. |
| `history.clear` | ui | Forgets the lines of the session in front. |
| `vault.status` | ui | Answers whether a master password seals the saved passwords, whether this run has it, and how many passwords it protects. |
| `vault.set` | ui | Turns the master password on or off: on seals every saved password with it, off seals them with this Windows account again. |
| `vault.unlock` | ui | Gives this run the master password, checked against a password it sealed. |
| `vault.lock` | ui | Forgets the master password until it is given again. |
| `settings.get` | ui | The settings the app keeps, and where it keeps them. |
| `settings.open` | ui | Opens the settings tab, on the section named: general, panel, security or advanced. |
| `session.settings` | ui | Opens or closes the session settings window: the program, its arguments, the folder and the tags of a local shell. |
| `settings.close` | ui | Closes the settings tab, keeping what was set. |
| `settings.set` | ui | Changes a setting. |
| `menu.open` | ui | Opens a menu of the title band, as a click does, or closes the one that shows. |
| `window.focus` | ui | Turns focus mode on or off: the page alone, without the menus, the docks or the status bar. |
| `dialog.open` | ui | Opens a dialog, as its menu item does. Each is a window of its own, so more than one can be open, and one already open comes to the front. |
| `dialog.close` | ui | Closes every dialog the app has open, if any. |
| `form.fill` | ui | Fills the connection form's fields, as typing into it does. |
| `form.save` | ui | Presses Save only: keeps the connection form's host and closes it, without dialing. |
| `form.submit` | ui | Presses Save and connect: keeps the connection form's host and dials it. |
<!-- tools:end -->
