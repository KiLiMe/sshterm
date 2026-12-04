//go:build windows

package app

import (
	"os"
	"path/filepath"
	"testing"
)

// TestNoConsoleIsBundledWhereTheTestsRun：`go test` 的二进制旁边没有 conpty\，
// 所以这里什么都不该改——环境变量留空，mygo 照旧找它自己的路。
func TestNoConsoleIsBundledWhereTheTestsRun(t *testing.T) {
	t.Setenv("MYGO_CONPTY", "")
	if _, err := os.Stat(filepath.Join(filepath.Dir(os.Args[0]), "conpty")); err == nil {
		t.Skip("这个目录里真的有一个 conpty\\，测不了「没有」的情形")
	}
	useBundledConPTY()
	if got := os.Getenv("MYGO_CONPTY"); got != "" {
		t.Fatalf("MYGO_CONPTY 被改成了 %q", got)
	}
}

// TestAPersonWhoNamedTheirOwnConsoleKeepsIt：环境里已经有值（用户自己指定
// 的目录，或 system）时不许覆盖——那是他明确的选择。
func TestAPersonWhoNamedTheirOwnConsoleKeepsIt(t *testing.T) {
	t.Setenv("MYGO_CONPTY", "D:/一些/别处")
	useBundledConPTY()
	if got := os.Getenv("MYGO_CONPTY"); got != "D:/一些/别处" {
		t.Fatalf("MYGO_CONPTY 从 D:/一些/别处 变成了 %q", got)
	}
}
