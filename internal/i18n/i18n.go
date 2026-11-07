// Package i18n is the text of the interface: English as written in the
// code, Chinese where the map has it. It knows nothing about the window,
// so anything that shows text can ask it.
package i18n

// zh maps the English text of the interface to Chinese. A string not in
// here stays English, so a missed one shows up instead of vanishing.
var zh = map[string]string{
	"Terminals":       "终端",
	"Local shell":     "本地终端",
	"Hosts":           "主机",
	"More":            "更多",
	"New connection…": "新建连接…",
	"Edit hosts…":     "编辑主机…",
	"Settings…":       "设置…",
	"＋ New":           "＋ 新建",
	"Close":           "关闭",
	"No session open": "没有打开的会话",
	"Pick a host in the panel, or add one with +.": "在右侧面板选一个主机，或用 + 添加。",

	"Saved hosts": "已保存的主机",
	"None yet.":   "还没有。",
	"Edit":        "编辑",
	"Delete":      "删除",
	"New":         "新建",

	"New connection":  "新建连接",
	"Edit connection": "编辑连接",
	"Name":            "名称",
	"Host":            "主机",
	"Port":            "端口",
	"User":            "用户",
	"Key":             "密钥",
	"Password":        "密码",
	"Optional":        "可留空",
	"me":              "当前用户",
	"Empty tries ~/.ssh/id_ed25519, then id_rsa, id_ecdsa": "留空则依次尝试 ~/.ssh/id_ed25519、id_rsa、id_ecdsa",
	"Only when no key works. Never saved.":                 "仅在密钥不可用时使用；不会保存。",
	"Only when no key works. Saved encrypted.":             "仅在密钥不可用时使用；加密保存。",
	"Cancel":  "取消",
	"Connect": "连接",

	"Unknown host key":       "未知的主机密钥",
	"is not in known_hosts.": "不在 known_hosts 中。",
	"Trust it and connect? Compare it with the server if you can.": "信任并连接？方便的话和服务器核对一下。",
	"Trust and connect":                      "信任并连接",
	"The server turned that password down.":  "服务器拒绝了这个密码。",
	"The password is empty.":                 "密码为空。",
	"Could not write known_hosts: ":          "无法写入 known_hosts：",
	"Host is required.":                      "主机不能为空。",
	"Port must be a number from 1 to 65535.": "端口必须是 1 到 65535 之间的数字。",

	"Settings":         "设置",
	"Startup":          "启动",
	"No session":       "无会话",
	"Last session":     "上次会话",
	"Default terminal": "默认终端",
	"What the window opens with: nothing, the tabs it had when it last closed, or a local shell.": "窗口打开时做什么：什么都不开、恢复上次关闭时的标签页，或开一个本地终端。",
	"Language":           "语言",
	"Passwords":          "密码",
	"Remember passwords": "记住密码",
	"Saved passwords are encrypted with your Windows account, and only for it.": "保存的密码用你的 Windows 账户加密，也只有该账户能解开。",
	"Done":   "完成",
	"Saved.": "已保存。",

	"Connected": "已连接", "Disconnected": "已断开",
	"Closed": "已关闭",

	"Session": "会话",
	"View":    "视图",
	"Quit":    "退出",
	"File":    "文件",
	"Help":    "帮助",

	"About sshterm":                          "关于 sshterm",
	"A terminal and an SSH client, on mygo.": "终端与 SSH 客户端，基于 mygo。",

	"Saved connections":         "已保存的连接",
	"Sessions":                  "会话",
	"Files":                     "文件",
	"Search in this directory…": "在此目录内搜索…",
	"Nothing matches.":          "没有匹配项。",
	"Forwards":                  "转发",
	"+ Add tunnel":              "+ 添加隧道",
	"A port on this machine that reaches an address through the server.": "本机端口，经服务器访问对端地址。",
	"Triggers": "触发器",
	"Telnet sends what you type in the clear.":                                         "Telnet 以明文发送你输入的内容。",
	"A plain socket: no protocol, no files, nothing in the clear but what runs there.": "普通套接字：没有协议、没有文件，明文就是那边程序说的话。",
	"Device":                              "设备",
	"Speed":                               "速率",
	"A device name is required, as COM3.": "需要设备名，例如 COM3。",
	"Vault":                               "保管库",
	"Saved passwords are sealed with the master password, which is never written to the disk.": "保存的密码用主密码封装，主密码从不写到磁盘。",
	"Unlock the vault": "解锁保管库",
	"Later":            "稍后",
	"Protect passwords with a master password": "用主密码保护密码",
	"The master password":                      "主密码",
	"Unlock":                                   "解锁",
	"A password of its own seals the saved ones, so that another account cannot read them; it is asked for once a run, and never saved.": "用一个自己的密码封装已保存的密码，别的账户读不到；每次启动问一次，从不落盘。",
	"History":                        "历史",
	"Search the history…":            "搜索历史…",
	"History belongs to a session.":  "历史属于某个会话。",
	"Nothing typed yet.":             "还没有输入过。",
	"A telnet session has no files.": "Telnet 会话没有文件。",
	"This session has no files.":     "这个会话没有文件。",
	"No triggers yet.":               "还没有触发器。",
	"Snippets":                       "片段",
	"No snippets yet.":               "还没有片段。",
	"Run":                            "运行",
	"Up":                             "上一级",
	"Refresh":                        "刷新",
	"Loading…":                       "正在读取…",
	"This directory is empty.":       "这个目录是空的。",
	"Download…":                      "下载…",
	"Upload…":                        "上传…",
	"Upload here…":                   "上传到此目录…",
	"done":                           "完成",
	"Filter…":                        "筛选…",
	"Sort":                           "排序",
	"By name":                        "按名称",
	"By address":                     "按地址",
	"Close all tabs":                 "关闭所有标签页",
	"Split down":                     "上下分屏",
	"Split right":                    "左右分屏",
	"Unsplit":                        "取消分屏",
	"Reconnect":                      "重新连接",
	"Reconnect automatically":        "自动重连",
	"A session whose connection drops dials again, three times, before it stays dead.": "连接意外断开时会自动重拨，最多三次。",
	"Clear screen":                      "清屏",
	"Close tab":                         "关闭标签页",
	"Group":                             "分组",
	"Label":                             "标签",
	"Terminal":                          "终端",
	"System":                            "系统",
	"Charset":                           "字符集",
	"Description":                       "描述",
	"SFTP":                              "SFTP",
	"[nested] a>b>c":                    "[嵌套组] a>b>c",
	"Show a file browser for this host": "给这个主机显示文件浏览器",
	"Remembered; the browser is not written yet.": "会记住，浏览器还没做。",
	"Ungrouped": "未分组",
	"Open":      "打开",
	"Edit…":     "编辑…",

	"No hosts yet. Add one with +.": "还没有主机，用 + 添加。",
	"No sessions open.":             "没有打开的会话。",

	"Shell sessions": "Shell 会话",
	"Shell":          "Shell",
	"Telnet":         "Telnet",
	"Tcp":            "Tcp",
	"Serial":         "Serial",
	"Window":         "窗口",
	"Bell":           "Bell",
	"Mode":           "模式",
	"Keyboard":       "键盘",
	"Security":       "安全",
	"Log":            "日志",
	"Selection":      "选择",
	"Connection":     "连接",
	"Proxy":          "代理",
	"Authentication": "验证",
	"Agent":          "代理人",
	"Key exchange":   "密钥交换",
	"MAC hash":       "MAC 哈希",
	"Public key":     "公钥",
	"X/Y/Z Modem":    "X/Y/Z Modem",

	"New session":                            "新建会话",
	"New session (N)":                        "新建会话(N)",
	"Import (I)":                             "导入(I)",
	"From ~/.ssh/config":                     "从 ~/.ssh/config",
	"From PuTTY":                             "从 PuTTY",
	"Not built yet.":                         "还没做。",
	"Save":                                   "保存",
	"Edit default settings… (E)":             "编辑默认设置…(E)",
	"Runs elevated, which is not built yet.": "以管理员权限运行，还没做。",
	"[user@]host":                            "[用户@]主机地址",
}

// lang is the language of the interface, "en" or "zh".
var lang = "en"

// Set is the language the interface speaks from now on.
func Set(l string) {
	lang = l
}

// Lang is the language the interface speaks, "en" or "zh".
func Lang() string {
	return lang
}

// T is the text of the interface in that language.
func T(s string) string {
	if lang == "zh" {
		if v, ok := zh[s]; ok && v != "" {
			return v
		}
	}
	return s
}
