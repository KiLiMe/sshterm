package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The table in docs/api-tools.md is generated from the registry, and this
// test is what makes "generated" mean something: add or rename a tool without
// rerunning the generator and the doc lies about the window.
func TestTheToolTableIsTheOneTheWindowAnswers(t *testing.T) {
	path := filepath.Join("..", "..", "docs", "api-tools.md")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	doc := string(b)
	i := strings.Index(doc, DocToolsStart)
	j := strings.Index(doc, DocToolsEnd)
	if i < 0 || j < i {
		t.Fatalf("%s has no %s … %s", path, DocToolsStart, DocToolsEnd)
	}
	got := strings.TrimPrefix(doc[i+len(DocToolsStart):j], "\n")
	if want := ToolsMarkdown(); got != want {
		first := 0
		for first < len(got) && first < len(want) && got[first] == want[first] {
			first++
		}
		line := 1 + strings.Count(got[:first], "\n")
		t.Errorf("docs/api-tools.md no longer matches the registry (first difference on line %d of the block); run\n"+
			"    go run ./cmd/toolsmd -write docs/api-tools.md", line)
	}
}
