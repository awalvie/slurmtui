// Package keymap holds the actions that keys do, the places where each
// action applies, and the keymaps: the keys of each action. It has no UI
// code. internal/ui gives each action its function and Help text, and
// internal/config gives the overrides of the user.
package keymap

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// Action is a named thing that a key does. The name is the name in config,
// so do not rename an action.
type Action string

// The actions, in the order of the catalogue.
const (
	Down       Action = "down"
	Up         Action = "up"
	Top        Action = "top"
	Bottom     Action = "bottom"
	PageDown   Action = "page-down"
	PageUp     Action = "page-up"
	Open       Action = "open"
	Describe   Action = "describe"
	RawJSON    Action = "raw-json"
	Sort       Action = "sort"
	Filter     Action = "filter"
	OtherPane  Action = "other-pane"
	NodeDrain  Action = "node-drain"
	NodeResume Action = "node-resume"
	JobCancel  Action = "job-cancel"
	JobNodes   Action = "job-nodes"
	Back       Action = "back"
	Confirm    Action = "confirm"
	Next       Action = "next"
	Prev       Action = "prev"
	Left       Action = "left"
	Right      Action = "right"
	Quit       Action = "quit"
	Help       Action = "help"
	Refresh    Action = "refresh"
	Command    Action = "command"
)

// Place is where an action can apply. The Nodes pane and the Jobs pane are
// both InPanes.
type Place int

// The places.
const (
	InPanes Place = iota
	InDetail
	InDialogs
	InAlert
	InHelp
	InSort
	InFilter
	InCommand
)

var placeNames = []string{"panes", "detail", "dialogs", "alert", "help", "sort", "filter", "command"}

// String gives the name of the place in error text, for example "panes".
func (p Place) String() string {
	return placeNames[p]
}

var (
	moves     = []Place{InPanes, InDetail, InAlert, InHelp, InSort}
	panes     = []Place{InPanes}
	all       = []Place{InPanes, InDetail, InDialogs, InAlert, InHelp, InSort, InFilter, InCommand}
	confirms  = []Place{InDialogs, InAlert, InSort, InFilter, InCommand}
	dialogs   = []Place{InDialogs}
	quits     = []Place{InPanes, InDetail, InHelp, InSort}
	everyView = []Place{InPanes, InDetail, InHelp}
	commands  = []Place{InPanes, InDetail}
)

// catalogue gives the places of each action, in the order of Actions. The
// code sets them; config cannot change them.
var catalogue = []struct {
	action Action
	places []Place
}{
	{Down, moves}, {Up, moves}, {Top, moves}, {Bottom, moves},
	{PageDown, everyView}, {PageUp, everyView},
	{Open, panes}, {Describe, panes}, {RawJSON, panes}, {Sort, panes}, {Filter, panes}, {OtherPane, panes},
	{NodeDrain, panes}, {NodeResume, panes}, {JobCancel, panes}, {JobNodes, panes},
	{Back, all}, {Confirm, confirms},
	{Next, dialogs}, {Prev, dialogs}, {Left, dialogs}, {Right, dialogs},
	{Quit, quits}, {Help, everyView}, {Refresh, everyView}, {Command, commands},
}

// Actions gives all actions, in the order of the catalogue.
func Actions() []Action {
	out := make([]Action, len(catalogue))
	for i, c := range catalogue {
		out[i] = c.action
	}
	return out
}

func (a Action) places() []Place {
	for _, c := range catalogue {
		if c.action == a {
			return c.places
		}
	}
	return nil
}

func (a Action) known() bool {
	return a.places() != nil
}

// In tells if the action applies in p.
func (a Action) In(p Place) bool {
	return slices.Contains(a.places(), p)
}

// sharedPlace gives a place where both actions apply.
func sharedPlace(a, b Action) (Place, bool) {
	for _, p := range a.places() {
		if b.In(p) {
			return p, true
		}
	}
	return 0, false
}

// Key is a key name as the UI shows it: "j", "G", "ctrl-d", "shift-tab",
// "alt-<", "enter", "pgdown". Modifiers come in the order ctrl, alt, shift.
type Key string

// quitKey always quits. No keymap can have it.
const quitKey Key = "ctrl-c"

var modifiers = []string{"ctrl-", "alt-", "shift-"}

var namedKeys = []string{
	"enter", "tab", "backspace", "esc", "space", "up", "down", "left", "right",
	"home", "end", "pgup", "pgdown", "insert", "delete",
	"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",
}

// parts splits a key into its modifiers and its base key.
func (k Key) parts() (mods []string, base string) {
	rest := string(k)
	for _, m := range modifiers {
		if len(rest) > len(m) && strings.HasPrefix(rest, m) {
			mods = append(mods, m)
			rest = rest[len(m):]
		}
	}
	return mods, rest
}

func (k Key) valid() bool {
	_, base := k.parts()
	if slices.Contains(namedKeys, base) {
		return true
	}
	r, size := utf8.DecodeRuneInString(base)
	return size == len(base) && r != utf8.RuneError && r > ' ' && r != 0x7f
}

// printable tells if the key types a character in a text field.
func (k Key) printable() bool {
	mods, base := k.parts()
	for _, m := range mods {
		if m != "shift-" {
			return false
		}
	}
	return base == "space" || !slices.Contains(namedKeys, base)
}

// editKeys edit the text of a text field. They are fixed: no keymap can
// take them from the filter or the command prompt, and a dialog gives them to
// its field while the field has the focus.
var editKeys = []Key{"backspace", "ctrl-u"}

// EditsText tells if the key edits the text of a text field.
func (k Key) EditsText() bool {
	return slices.Contains(editKeys, k)
}

var arrows = map[Key]string{"up": "↑", "down": "↓", "left": "←", "right": "→"}

// Shown gives the key as Help shows it: arrow keys are ↑ ↓ ← →, other keys
// are their name.
func (k Key) Shown() string {
	if a, ok := arrows[k]; ok {
		return a
	}
	return string(k)
}

// Text is the key text of one display row: one Help row or hint. A row
// covers one or more actions, for example Down and Up.
type Text struct {
	Help string
	Hint string
}

// Keymap gives the keys of each action. It is a value: no method changes
// it.
type Keymap struct {
	keys map[Action][]Key
	// curated is the text of the display rows that the preset gives, by
	// rowName.
	curated map[string]Text
	// changed holds the actions that an override changed. Their rows get
	// generated text.
	changed map[Action]bool
}

func rowName(actions []Action) string {
	names := make([]string, len(actions))
	for i, a := range actions {
		names[i] = string(a)
	}
	return strings.Join(names, " ")
}

// Default gives the default preset.
func Default() Keymap {
	k, err := Preset(DefaultPreset)
	if err != nil {
		panic(err)
	}
	return k
}

// Preset gives the keymap of a preset by name.
func Preset(name string) (Keymap, error) {
	p, ok := presets[name]
	if !ok {
		return Keymap{}, fmt.Errorf("unknown keymap %q, want one of %s", name, strings.Join(PresetNames(), ", "))
	}
	k := Keymap{keys: map[Action][]Key{}, curated: map[string]Text{}}
	for _, a := range Actions() {
		k.keys[a] = p.keys[a]
	}
	for _, r := range p.rows {
		k.curated[rowName(r.actions)] = r.text
	}
	if err := k.check(nil); err != nil {
		return Keymap{}, fmt.Errorf("keymap %s: %w", name, err)
	}
	return k, nil
}

// Keys gives the keys of an action, in order. The first key is the one
// that flash text names. It is nil if the action has no key.
func (k Keymap) Keys(a Action) []Key {
	return slices.Clone(k.keys[a])
}

// Action finds the action of a key in a place. The checks make sure that at
// most one action has the key there.
func (k Keymap) Action(key Key, p Place) (Action, bool) {
	for _, a := range Actions() {
		if a.In(p) && slices.Contains(k.keys[a], key) {
			return a, true
		}
	}
	return "", false
}

// Text gives the key text of the display row of the actions: the text that
// the preset curates, or generated text if an override changed one of the
// actions. It panics if the preset curates no text for the row, because that
// is a bug in the table of rows.
func (k Keymap) Text(actions ...Action) Text {
	if slices.ContainsFunc(actions, func(a Action) bool { return k.changed[a] }) {
		lists := make([][]Key, len(actions))
		for i, a := range actions {
			lists[i] = k.keys[a]
		}
		return generated(lists)
	}
	t, ok := k.curated[rowName(actions)]
	if !ok {
		panic(fmt.Sprintf("keymap: the preset has no text for the row %q", rowName(actions)))
	}
	return t
}

// generated joins the key lists position by position: "/" between actions
// and a space between positions. The hint shows position 0 only.
func generated(lists [][]Key) Text {
	var positions []string
	for i := 0; ; i++ {
		var parts []string
		for _, l := range lists {
			if i < len(l) {
				parts = append(parts, l[i].Shown())
			}
		}
		if len(parts) == 0 {
			break
		}
		positions = append(positions, strings.Join(parts, "/"))
	}
	if len(positions) == 0 {
		return Text{}
	}
	return Text{Help: strings.Join(positions, " "), Hint: positions[0]}
}

// Override is one entry of `keys:` in config, as written: an action and its
// full key list.
type Override struct {
	Action string
	Keys   []string
}

// Error points at the bad value of an override, so that config can give its
// YAML line.
type Error struct {
	// Override is the index of the override.
	Override int
	// Key is the index in Override.Keys, or -1 for the action name.
	Key int
	Msg string
}

// Error gives the message without the position of the bad value.
func (e *Error) Error() string {
	return e.Msg
}

// Override gives the keymap with the keys of each override in place of the
// keys of its action. An empty list unbinds the action. The error is an
// *Error: an unknown action or key, ctrl-c, a printable key or an edit key on
// an action that applies in a text field, or a key on two actions whose places overlap
// (after all overrides).
func (k Keymap) Override(overrides []Override) (Keymap, error) {
	next := Keymap{keys: maps.Clone(k.keys), curated: k.curated, changed: maps.Clone(k.changed)}
	if next.changed == nil {
		next.changed = map[Action]bool{}
	}
	at := map[Action]int{}
	for i, o := range overrides {
		a := Action(o.Action)
		if !a.known() {
			return Keymap{}, &Error{Override: i, Key: -1, Msg: fmt.Sprintf("unknown action %q", o.Action)}
		}
		if _, twice := at[a]; twice {
			return Keymap{}, &Error{Override: i, Key: -1, Msg: fmt.Sprintf("action %s is set twice", a)}
		}
		at[a] = i
		keys := make([]Key, len(o.Keys))
		for j, name := range o.Keys {
			keys[j] = Key(name)
			if !keys[j].valid() {
				return Keymap{}, &Error{Override: i, Key: j, Msg: fmt.Sprintf("unknown key %q", name)}
			}
		}
		next.keys[a] = keys
		next.changed[a] = true
	}
	if err := next.check(at); err != nil {
		return Keymap{}, err
	}
	return next, nil
}

// check runs the rules of a keymap on each key. at gives the index of the
// override of an action, so that an error points at the override. For an
// action with no override, the error has Override -1.
func (k Keymap) check(at map[Action]int) error {
	failAt := func(a Action, key int, format string, args ...any) error {
		i, ok := at[a]
		if !ok {
			i = -1
		}
		return &Error{Override: i, Key: key, Msg: fmt.Sprintf(format, args...)}
	}
	// Overridden actions first, so that the error points at the value that
	// the user wrote.
	actions := Actions()
	slices.SortStableFunc(actions, func(a, b Action) int {
		_, aOver := at[a]
		_, bOver := at[b]
		switch {
		case aOver && !bOver:
			return -1
		case bOver && !aOver:
			return 1
		}
		return at[a] - at[b]
	})
	for _, a := range actions {
		for j, key := range k.keys[a] {
			switch {
			case !key.valid():
				return failAt(a, j, "unknown key %q", key)
			case key == quitKey:
				return failAt(a, j, "%s always quits; it cannot be on %s", quitKey, a)
			case key.printable() && (a.In(InFilter) || a.In(InCommand)):
				return failAt(a, j, "%s types a character in the filter and the command prompt; it cannot be on %s", key, a)
			case key.EditsText() && (a.In(InFilter) || a.In(InCommand)):
				return failAt(a, j, "%s edits the text of the filter and the command prompt; it cannot be on %s", key, a)
			case slices.Index(k.keys[a], key) < j:
				return failAt(a, j, "key %s is twice on %s", key, a)
			}
			for _, b := range Actions() {
				if b == a || !slices.Contains(k.keys[b], key) {
					continue
				}
				if p, ok := sharedPlace(a, b); ok {
					return failAt(a, j, "key %s is on %s and on %s, which both apply in %s", key, a, b, p)
				}
			}
		}
	}
	return nil
}
