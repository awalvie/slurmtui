package keymap_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/awalvie/slurmtui/internal/keymap"
)

var places = []keymap.Place{keymap.InPanes, keymap.InDetail, keymap.InDialogs, keymap.InAlert, keymap.InHelp, keymap.InSort, keymap.InFilter, keymap.InCommand}

// eachPreset calls f with each preset.
func eachPreset(t *testing.T, f func(name string, k keymap.Keymap)) {
	t.Helper()
	for _, name := range keymap.PresetNames() {
		k, err := keymap.Preset(name)
		if err != nil {
			t.Fatalf("Preset(%s): %v", name, err)
		}
		f(name, k)
	}
}

func TestEachActionOfThePresetHasAKeyInEachOfItsPlaces(t *testing.T) {
	eachPreset(t, func(name string, k keymap.Keymap) {
		for _, a := range keymap.Actions() {
			for _, p := range places {
				if !a.In(p) {
					continue
				}
				found := false
				for _, key := range k.Keys(a) {
					if got, ok := k.Action(key, p); ok && got == a {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: %s has no key that finds it in %s (keys %v)", name, a, p, k.Keys(a))
				}
			}
		}
	})
}

func TestNoKeyOfThePresetIsOnTwoActionsInOnePlace(t *testing.T) {
	eachPreset(t, func(name string, k keymap.Keymap) {
		for _, p := range places {
			owner := map[keymap.Key]keymap.Action{}
			for _, a := range keymap.Actions() {
				if !a.In(p) {
					continue
				}
				for _, key := range k.Keys(a) {
					if other, ok := owner[key]; ok {
						t.Errorf("%s: key %s is on %s and on %s, which both apply in %s", name, key, other, a, p)
					}
					owner[key] = a
				}
			}
		}
	})
}

func TestThePresetsAreDefaultAndEmacs(t *testing.T) {
	if got := keymap.PresetNames(); !slices.Equal(got, []string{"default", "emacs"}) {
		t.Fatalf("presets = %v, want default and emacs", got)
	}
}

func TestUnknownPresetNamesTheKnownOnes(t *testing.T) {
	_, err := keymap.Preset("vi")
	if err == nil || err.Error() != `unknown keymap "vi", want one of default, emacs` {
		t.Fatalf("Preset(vi) error = %v", err)
	}
}

func TestCuratedTextOfThePreset(t *testing.T) {
	k := keymap.Default()
	for _, c := range []struct {
		actions []keymap.Action
		want    keymap.Text
	}{
		{[]keymap.Action{keymap.Down, keymap.Up}, keymap.Text{Help: "j/k ↑/↓", Hint: "j/k"}},
		{[]keymap.Action{keymap.Sort}, keymap.Text{Help: "shift-s", Hint: "shift-s"}},
		{[]keymap.Action{keymap.Next, keymap.Prev, keymap.Left, keymap.Right}, keymap.Text{Help: "tab ←/→", Hint: "tab"}},
	} {
		if got := k.Text(c.actions...); got != c.want {
			t.Errorf("Text(%v) = %+v, want %+v", c.actions, got, c.want)
		}
	}
}

func TestTextPanicsOnARowThatThePresetDoesNotCurate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Text(up, down) did not panic")
		}
	}()
	keymap.Default().Text(keymap.Up, keymap.Down)
}

func overridden(t *testing.T, overrides ...keymap.Override) keymap.Keymap {
	t.Helper()
	k, err := keymap.Default().Override(overrides)
	if err != nil {
		t.Fatalf("Override(%+v): %v", overrides, err)
	}
	return k
}

func TestOverrideGivesGeneratedTextToEachRowOfTheAction(t *testing.T) {
	k := overridden(t, keymap.Override{Action: "down", Keys: []string{"n", "down", "ctrl-n"}})
	for _, c := range []struct {
		name    string
		actions []keymap.Action
		want    keymap.Text
	}{
		{"pairs by position, arrows as glyphs, extra keys alone", []keymap.Action{keymap.Down, keymap.Up}, keymap.Text{Help: "n/k ↓/↑ ctrl-n", Hint: "n/k"}},
		{"four actions", []keymap.Action{keymap.Down, keymap.Up, keymap.Top, keymap.Bottom}, keymap.Text{Help: "n/k/g/G ↓/↑ ctrl-n", Hint: "n/k/g/G"}},
		{"a row without the action keeps its curated text", []keymap.Action{keymap.Top, keymap.Bottom}, keymap.Text{Help: "g/G", Hint: "g/G"}},
	} {
		if got := k.Text(c.actions...); got != c.want {
			t.Errorf("%s: Text(%v) = %+v, want %+v", c.name, c.actions, got, c.want)
		}
	}
}

func TestGeneratedTextSkipsAnUnboundAction(t *testing.T) {
	k := overridden(t, keymap.Override{Action: "up", Keys: []string{}})
	if got, want := k.Text(keymap.Down, keymap.Up), (keymap.Text{Help: "j ↓", Hint: "j"}); got != want {
		t.Errorf("Text(down, up) = %+v, want %+v", got, want)
	}
	k = overridden(t, keymap.Override{Action: "describe", Keys: []string{}})
	if got := k.Text(keymap.Describe); got != (keymap.Text{}) {
		t.Errorf("Text(describe) = %+v, want no text", got)
	}
	if keys := k.Keys(keymap.Describe); len(keys) != 0 {
		t.Errorf("Keys(describe) = %v, want none", keys)
	}
}

func TestOverrideReplacesTheKeysOfTheAction(t *testing.T) {
	k := overridden(t,
		keymap.Override{Action: "top", Keys: []string{"home"}},
		keymap.Override{Action: "refresh", Keys: []string{"g", "ctrl-r"}},
	)
	if a, ok := k.Action("g", keymap.InPanes); !ok || a != keymap.Refresh {
		t.Errorf("Action(g, panes) = %s, %v; want refresh", a, ok)
	}
	if a, ok := k.Action("home", keymap.InHelp); !ok || a != keymap.Top {
		t.Errorf("Action(home, help) = %s, %v; want top", a, ok)
	}
	if !slices.Equal(keymap.Default().Keys(keymap.Top), []keymap.Key{"g"}) {
		t.Errorf("Override changed the keymap it was called on")
	}
}

func TestOverrideErrorsPointAtTheBadValue(t *testing.T) {
	for _, c := range []struct {
		name      string
		overrides []keymap.Override
		want      keymap.Error
	}{
		{"unknown action", []keymap.Override{{Action: "refresh", Keys: []string{"ctrl-r"}}, {Action: "cancel", Keys: []string{"x"}}},
			keymap.Error{Override: 1, Key: -1, Msg: `unknown action "cancel"`}},
		{"key sequence", []keymap.Override{{Action: "other-pane", Keys: []string{"tab", "ctrl-x o"}}},
			keymap.Error{Override: 0, Key: 1, Msg: `unknown key "ctrl-x o"`}},
		{"emacs notation", []keymap.Override{{Action: "down", Keys: []string{"C-n"}}},
			keymap.Error{Override: 0, Key: 0, Msg: `unknown key "C-n"`}},
		{"ctrl-c", []keymap.Override{{Action: "quit", Keys: []string{"q", "ctrl-c"}}},
			keymap.Error{Override: 0, Key: 1, Msg: "ctrl-c always quits; it cannot be on quit"}},
		{"printable key in a text field", []keymap.Override{{Action: "back", Keys: []string{"esc", "x"}}},
			keymap.Error{Override: 0, Key: 1, Msg: "x types a character in the filter and the command prompt; it cannot be on back"}},
		{"key on a preset action", []keymap.Override{{Action: "refresh", Keys: []string{"g", "ctrl-r"}}},
			keymap.Error{Override: 0, Key: 0, Msg: "key g is on refresh and on top, which both apply in panes"}},
		{"key on two overrides", []keymap.Override{{Action: "top", Keys: []string{"home"}}, {Action: "describe", Keys: []string{"x"}}, {Action: "raw-json", Keys: []string{"x"}}},
			keymap.Error{Override: 1, Key: 0, Msg: "key x is on describe and on raw-json, which both apply in panes"}},
		{"twice in a list", []keymap.Override{{Action: "describe", Keys: []string{"d", "d"}}},
			keymap.Error{Override: 0, Key: 1, Msg: "key d is twice on describe"}},
	} {
		_, err := keymap.Default().Override(c.overrides)
		var got *keymap.Error
		if !errors.As(err, &got) || *got != c.want {
			t.Errorf("%s: error = %#v, want %#v", c.name, err, c.want)
		}
	}
}

func TestSameKeyInPlacesThatDoNotOverlapIsFine(t *testing.T) {
	k := overridden(t, keymap.Override{Action: "describe", Keys: []string{"h"}})
	if a, _ := k.Action("h", keymap.InPanes); a != keymap.Describe {
		t.Errorf("Action(h, panes) = %s, want describe", a)
	}
	if a, _ := k.Action("h", keymap.InDialogs); a != keymap.Left {
		t.Errorf("Action(h, dialogs) = %s, want left", a)
	}
}

func TestEditKeysCannotLeaveTheTextFields(t *testing.T) {
	for _, c := range []struct {
		overrides []keymap.Override
		want      keymap.Error
	}{
		{[]keymap.Override{{Action: "back", Keys: []string{"esc", "backspace"}}},
			keymap.Error{Override: 0, Key: 1, Msg: "backspace edits the text of the filter and the command prompt; it cannot be on back"}},
		{[]keymap.Override{{Action: "confirm", Keys: []string{"ctrl-u", "enter"}}},
			keymap.Error{Override: 0, Key: 0, Msg: "ctrl-u edits the text of the filter and the command prompt; it cannot be on confirm"}},
	} {
		_, err := keymap.Default().Override(c.overrides)
		var got *keymap.Error
		if !errors.As(err, &got) || *got != c.want {
			t.Errorf("Override(%+v): error = %#v, want %#v", c.overrides, err, c.want)
		}
	}
	k := overridden(t, keymap.Override{Action: "describe", Keys: []string{"backspace"}})
	if a, _ := k.Action("backspace", keymap.InPanes); a != keymap.Describe {
		t.Errorf("Action(backspace, panes) = %s, want describe", a)
	}
}

// readlineKeys stay free in the text-field places for a later readline
// change for all users, so no preset may bind them there (ADR 0005).
var readlineKeys = []keymap.Key{"ctrl-a", "ctrl-e", "ctrl-b", "ctrl-f", "ctrl-k", "ctrl-w", "alt-b", "alt-f"}

func TestEachPresetLeavesTheReadlineKeysToTheTextFields(t *testing.T) {
	for _, name := range keymap.PresetNames() {
		k, err := keymap.Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range []keymap.Place{keymap.InFilter, keymap.InCommand, keymap.InDialogs} {
			for _, key := range readlineKeys {
				if a, ok := k.Action(key, p); ok {
					t.Errorf("%s: %s is on %s, which applies in %s", name, key, a, p)
				}
			}
		}
	}
}
