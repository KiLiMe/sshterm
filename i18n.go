package main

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
	"Pick a host on the left, or add one with ＋ New.": "在左侧选一个主机，或用 ＋ 新建添加。",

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

	"Settings":           "设置",
	"Language":           "语言",
	"Passwords":          "密码",
	"Remember passwords": "记住密码",
	"Saved passwords are encrypted with your Windows account, and only for it.": "保存的密码用你的 Windows 账户加密，也只有该账户能解开。",
	"Done":   "完成",
	"Saved.": "已保存。",

	"Connected": "已连接", "Disconnected": "已断开",
	"Closed":     "已关闭",
	"No session": "没有会话",

	"Session": "会话",
	"View":    "视图",
	"Quit":    "退出",
}

// lang is the language of the interface, "en" or "zh".
var lang = "en"

// T is the text of the interface in that language.
func T(s string) string {
	if lang == "zh" {
		if v, ok := zh[s]; ok && v != "" {
			return v
		}
	}
	return s
}
