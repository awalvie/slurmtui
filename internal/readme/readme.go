// Package readme reads sections of README.md, so tests can check the README
// against the code. The README is a copy of the flags, keys and config fields,
// and a copy goes stale when nothing compares it.
package readme

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Section returns the text under the "## <heading>" line, up to the next
// "## " heading. It fails the test if the heading is not there.
func Section(t *testing.T, heading string) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("readme: cannot find the source path")
	}
	path := filepath.Join(filepath.Dir(here), "..", "..", "README.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	start := strings.Index(text, "\n## "+heading+"\n")
	if start < 0 {
		t.Fatalf("README.md: no %q section", "## "+heading)
	}
	body := text[start+len("\n## "+heading+"\n"):]
	if end := strings.Index(body, "\n## "); end >= 0 {
		body = body[:end]
	}
	return body
}

var code = regexp.MustCompile("`([^`]+)`")

// FirstColumn returns each `code` token in the first cell of each table row
// of a section, in order.
func FirstColumn(section string) []string {
	var tokens []string
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		for _, m := range code.FindAllStringSubmatch(cells[1], -1) {
			tokens = append(tokens, m[1])
		}
	}
	return tokens
}

// CodeBlock returns the body of the first fenced block with the given
// language in a section. It fails the test if there is none.
func CodeBlock(t *testing.T, section, lang string) string {
	t.Helper()
	open := "```" + lang + "\n"
	start := strings.Index(section, open)
	if start < 0 {
		t.Fatalf("README.md: no %q block", open)
	}
	body := section[start+len(open):]
	end := strings.Index(body, "```")
	if end < 0 {
		t.Fatalf("README.md: %q block has no end", open)
	}
	return body[:end]
}
