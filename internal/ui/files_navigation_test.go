package ui

import (
	myui "github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func TestFileParents(t *testing.T) {
	for dir, want := range map[string]string{"/": "/", "/home": "/", "/home/me": "/home", `C:\`: `C:\`, `C:\Users`: `C:\`, `\\host\share`: `\\host\share`, `\\host\share\dir`: `\\host\share`} {
		f := Files{Path: dir}
		if got := f.parent(); got != want {
			t.Errorf("parent(%q)=%q want %q", dir, got, want)
		}
	}
}

type fileActions struct {
	idle
	dir, name string
}

func (a *fileActions) RevealFile(dir, name string) { a.dir, a.name = dir, name }
func TestShowSearchHitInFolder(t *testing.T) {
	a := &fileActions{}
	st := &State{Act: a, Files: Files{Path: `C:\work`, Selected: -1, Results: []FileEntry{{Name: "sub/data.bin"}}}}
	if strings.Contains(st.panelStat(ViewFiles), "0/1") {
		t.Fatal("phantom selection")
	}
	tt := myui.NewTester(func(c *myui.Context) { myui.Column(c).Fill().Children(func() { st.filesBody(c) }) }, 240, 360)
	if err := tt.RightClick("sub/data.bin"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(T("Show in folder")); err != nil {
		t.Fatal(err)
	}
	if a.dir != `C:\work\sub` || a.name != "data.bin" {
		t.Fatalf("got %q %q", a.dir, a.name)
	}
}
