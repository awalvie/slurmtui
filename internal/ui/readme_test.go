package ui

import (
	"slices"
	"testing"

	"github.com/awalvie/slurmtui/internal/keymap"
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

// keysIn gives the keys of a row in a keymap, as the README writes them.
func keysIn(b binding, k keymap.Keymap) []string {
	keys := b.keys
	if !b.fixed() {
		keys = nil
		for _, key := range k.Keys(b.action) {
			keys = append(keys, string(key))
		}
	}
	names := make([]string, len(keys))
	for i, key := range keys {
		names[i] = readmeKey(b, key)
	}
	return names
}

// The Keys tables have one key column for each preset, then the Does
// column. Each column must list only keys of its preset, and a key of each
// Help row.
func TestReadmeKeysMatchEachPreset(t *testing.T) {
	section := readme.Section(t, "Keys")
	headers := readme.Headers(section)
	if len(headers) == 0 {
		t.Fatal("README.md: the Keys section has no key tables")
	}
	want := append(keymap.PresetNames(), "Does")
	for _, h := range headers {
		if !slices.Equal(h, want) {
			t.Fatalf("README.md Keys: table header %v, want %v", h, want)
		}
	}
	for i, name := range keymap.PresetNames() {
		k, err := keymap.Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		listed := readme.Column(t, section, i)
		known := map[string]bool{}
		for _, b := range bindings {
			for _, key := range keysIn(b, k) {
				known[key] = true
			}
		}
		for _, key := range listed {
			if !known[key] {
				t.Errorf("README.md Keys, %s column: lists key %q, but the %s keymap has no such key", name, key, name)
			}
		}
		for _, b := range bindings {
			names := keysIn(b, k)
			if len(names) == 0 || b.help == "" || b.place == dialogs {
				continue
			}
			if !slices.ContainsFunc(names, func(n string) bool { return slices.Contains(listed, n) }) {
				t.Errorf("README.md Keys, %s column: no row for %q (%s), add one of %v", name, b.keyText(k).Help, b.help, names)
			}
		}
	}
}
