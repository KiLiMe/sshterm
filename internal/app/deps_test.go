package app

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// rules is the dependency direction docs/architecture.md draws: each package
// may import the internal packages listed, and no other. A new import is a
// decision about the shape of the program, so the table is where it is made.
var rules = map[string][]string{
	"sshterm/cmd/sshterm":      {"sshterm/internal/app"},
	"sshterm/cmd/toolsmd":      {"sshterm/internal/app"},
	"sshterm/internal/app":     {"sshterm/internal/i18n", "sshterm/internal/layout", "sshterm/internal/session", "sshterm/internal/store", "sshterm/internal/ui"},
	"sshterm/internal/ui":      {"sshterm/internal/i18n", "sshterm/internal/layout", "sshterm/internal/session", "sshterm/internal/store"},
	"sshterm/internal/session": {"sshterm/internal/i18n", "sshterm/internal/layout", "sshterm/internal/store"},
	"sshterm/internal/store":   {"sshterm/internal/layout"},
	"sshterm/internal/layout":  {},
	"sshterm/internal/i18n":    {},
}

// TestDeps covers the direction: a package imports the internal packages the
// graph allows, and no other. It is the test that makes the rule in
// docs/architecture.md a fact rather than a promise.
func TestDeps(t *testing.T) {
	for pkg, allowed := range rules {
		for _, imp := range imports(t, pkg, "") {
			if strings.HasPrefix(imp, "sshterm/") && !slices.Contains(allowed, imp) {
				t.Errorf("%s imports %s, which the graph does not allow", pkg, imp)
			}
		}
	}
}

// pure are the packages that parse and draw rather than load: the pane tree,
// the session model and the frame. They reach no file and start no process;
// the app reads and the window acts. i18n is not here: off Windows it reads
// the locale out of the environment (`lang_other.go`), which is a way of
// touching the machine, harmless or not.
var pure = []string{
	"sshterm/internal/layout",
	"sshterm/internal/session",
	"sshterm/internal/ui",
}

// TestPure covers the pure packages: none of them imports a way to touch the
// machine. The rule holds for the test files too, since a pure package whose
// tests load and write files could do so itself without anyone noticing.
func TestPure(t *testing.T) {
	impure := []string{"os", "os/exec", "path/filepath", "golang.org/x/sys/windows/registry"}
	for _, pkg := range pure {
		for _, imp := range imports(t, pkg, "") {
			if slices.Contains(impure, imp) {
				t.Errorf("%s imports %s, and it is a pure package", pkg, imp)
			}
		}
	}
	// i18n is out of the list above, so its test's walk of the repository
	// never comes up here.
	for _, pkg := range []string{"sshterm/internal/layout", "sshterm/internal/session", "sshterm/internal/ui"} {
		for _, imp := range imports(t, pkg, "-test") {
			if slices.Contains(impure, imp) {
				t.Errorf("%s's tests import %s, and it is a pure package", pkg, imp)
			}
		}
	}
}

// imports are the packages pkg imports, with -test the ones its tests add.
func imports(t *testing.T, pkg, mode string) []string {
	t.Helper()
	format := "{{join .Imports \"\\n\"}}"
	args := []string{"list", "-f", format, pkg}
	if mode == "-test" {
		format = "{{join .TestImports \"\\n\"}}"
		args = []string{"list", "-test", "-f", format, pkg}
	}
	out, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go %s: %v", strings.Join(args, " "), err)
	}
	var imports []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			imports = append(imports, line)
		}
	}
	return imports
}
