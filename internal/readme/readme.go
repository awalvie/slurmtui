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
	for _, cells := range rows(section) {
		tokens = append(tokens, codeTokens(cells[0])...)
	}
	return tokens
}

// Column returns each `code` token in cell i (from 0) of each table row of
// a section, in order. It fails the test on a row with no cell i, so that a
// broken row cannot hide a key.
func Column(t *testing.T, section string, i int) []string {
	t.Helper()
	var tokens []string
	for _, cells := range rows(section) {
		if i >= len(cells) {
			t.Fatalf("README.md: table row %q has %d cells, want at least %d", strings.Join(cells, " | "), len(cells), i+1)
		}
		tokens = append(tokens, codeTokens(cells[i])...)
	}
	return tokens
}

func codeTokens(cell string) []string {
	var tokens []string
	for _, m := range code.FindAllStringSubmatch(cell, -1) {
		tokens = append(tokens, m[1])
	}
	return tokens
}

// Headers returns the cells of the header row of each table of a section.
func Headers(section string) [][]string {
	var headers [][]string
	all := rows(section)
	for i := 0; i+1 < len(all); i++ {
		if strings.HasPrefix(strings.TrimSpace(all[i+1][0]), "---") {
			headers = append(headers, all[i])
		}
	}
	return headers
}

// rows returns the trimmed cells of each table row of a section.
func rows(section string) [][]string {
	var out [][]string
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			continue
		}
		cells = cells[1 : len(cells)-1]
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		out = append(out, cells)
	}
	return out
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
