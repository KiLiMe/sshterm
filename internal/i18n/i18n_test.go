package i18n

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The interface writes its text in English in the code and asks the map for
// the Chinese; a string the map has never heard of stays English, which is
// meant to be visible but is easy to forget on a busy day. This walks the
// sources and says which strings would show up English.
func TestEveryLabelHasAChinese(t *testing.T) {
	// These are English on purpose: a protocol name and the word a shell
	// prints about itself.
	english := map[string]bool{"Disconnected": true, "SOCKS5": true, "host": true}
	call := regexp.MustCompile(`\bT\("((?:[^"\\]|\\.)*)"\)`)
	root := filepath.Join("..", "..")
	missing := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "tmp_analysis" || name == ".git" || name == "build" || strings.HasPrefix(name, "tmp_") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range call.FindAllStringSubmatch(string(body), -1) {
			s := m[1]
			if english[s] {
				continue
			}
			if _, ok := zh[s]; !ok {
				missing[s] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		var out []string
		for s := range missing {
			out = append(out, s)
		}
		sort.Strings(out)
		t.Fatalf("%d strings have no Chinese: %q", len(out), out)
	}
	// The map may also hold strings nothing names literally, because T is
	// handed a variable (a label from a table); those cannot be checked here.
}
