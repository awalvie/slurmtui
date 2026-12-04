package ui

import (
	"testing"

	"github.com/awalvie/slurmtui/internal/keymap"
)

// Text panics on a row that the preset does not curate. Without this test,
// that shows only when the row first shows on the screen.
func TestEachPresetHasKeyTextForEachRow(t *testing.T) {
	for _, name := range keymap.PresetNames() {
		k, err := keymap.Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range bindings {
			if b.fixed() || b.help == "" && b.hint == nil {
				continue
			}
			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("%s: row of %s: %v", name, b.action, p)
					}
				}()
				b.keyText(k)
			}()
		}
	}
}
