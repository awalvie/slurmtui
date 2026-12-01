package ui

import (
	"slices"
	"testing"

	"github.com/awalvie/slurmtui/internal/readme"
)

// readmeKey gives a key as the README writes it: "ctrl+d" is `ctrl-d`, and a
// command is `:nodes`.
func readmeKey(b binding, key string) string {
	if b.place == commandLine {
		return ":" + key
	}
	return keyName(key)
}

func TestReadmeKeysMatchKeymap(t *testing.T) {
	listed := readme.FirstColumn(readme.Section(t, "Keys"))
	if len(listed) == 0 {
		t.Fatal("README.md: the Keys section has no key tables")
	}
	known := map[string]bool{}
	for _, b := range bindings {
		for _, k := range b.keys {
			known[readmeKey(b, k)] = true
		}
	}
	for _, k := range listed {
		if !known[k] {
			t.Errorf("README.md lists key %q, but internal/ui/keymap.go has no such key", k)
		}
	}
	for _, b := range bindings {
		if len(b.keys) == 0 || b.help == "" || b.place == dialogs {
			continue
		}
		names := make([]string, len(b.keys))
		for i, k := range b.keys {
			names[i] = readmeKey(b, k)
		}
		if !slices.ContainsFunc(names, func(n string) bool { return slices.Contains(listed, n) }) {
			t.Errorf("README.md Keys: no row for %q (%s), add one of %v", b.shown, b.help, names)
		}
	}
}
