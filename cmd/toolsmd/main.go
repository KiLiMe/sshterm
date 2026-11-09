// Command toolsmd writes the generated part of docs/api-tools.md from the
// tool registry, so the table cannot show a tool the window does not answer.
//
//	go run ./cmd/toolsmd -write docs/api-tools.md
//	go run ./cmd/toolsmd            # the table alone, on stdout
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"sshterm/internal/app"
)

func main() {
	write := flag.String("write", "", "rewrite this doc between its markers; empty prints the table")
	flag.Parse()

	body := app.ToolsMarkdown()
	if *write == "" {
		fmt.Print(body)
		return
	}

	b, err := os.ReadFile(*write)
	if err != nil {
		fail(err)
	}
	s := string(b)
	i := strings.Index(s, app.DocToolsStart)
	j := strings.Index(s, app.DocToolsEnd)
	if i < 0 || j < i {
		fail(fmt.Errorf("%s has no %s … %s", *write, app.DocToolsStart, app.DocToolsEnd))
	}
	s = s[:i+len(app.DocToolsStart)] + "\n" + body + s[j:]
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if err := os.WriteFile(*write, []byte(s), 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("%s: %d tools\n", *write, strings.Count(body, "\n| `"))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "toolsmd:", err)
	os.Exit(1)
}
