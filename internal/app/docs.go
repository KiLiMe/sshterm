package app

import (
	"fmt"
	"strings"
)

// The tool table of docs/api-tools.md is generated from the registry: a
// hand-kept table shows tools the window does not answer, and the count
// drifts every time one is added. The generator is
// `go run ./cmd/toolsmd -write docs/api-tools.md`; docs_test.go fails when
// the file has not been regenerated.
const (
	// DocToolsStart and DocToolsEnd fence the generated part of the file.
	DocToolsStart = "<!-- tools:start -->"
	DocToolsEnd   = "<!-- tools:end -->"
)

// ToolsMarkdown is what sits between the markers in docs/api-tools.md: how
// many tools there are, which of them run off the window's thread, and the
// table itself.
func ToolsMarkdown() string {
	var off []string
	for _, t := range tools {
		if t.offThread {
			off = append(off, "`"+t.name+"`")
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "共 %d 个工具；`offThread: true` 的 %d 个：%s——它们要等窗口线程，所以跑在窗口线程外（`a.Do` 把请求交过去再等）。\n\n",
		len(tools), len(off), strings.Join(off, "、"))
	b.WriteString("| 工具 | 线程 | 做什么 |\n| --- | --- | --- |\n")
	for _, t := range tools {
		thread := "ui"
		if t.offThread {
			thread = "off"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", t.name, thread, strings.ReplaceAll(t.desc, "|", "\\|"))
	}
	return b.String()
}
