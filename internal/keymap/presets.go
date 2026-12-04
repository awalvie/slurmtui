package keymap

import (
	"maps"
	"slices"
)

// DefaultPreset is the name of the keymap that slurmtui uses when config
// names none.
const DefaultPreset = "default"

// emacsPreset follows the read-only list modes of emacs: dired, magit and
// proced. proced gives k (send a signal), s (sort) and g (refresh). Where
// emacs has no clear model, the preset keeps the default letters. It has
// no j, k as up, h or l.
const emacsPreset = "emacs"

// PresetNames gives the names of all presets, in sorted order.
func PresetNames() []string {
	return slices.Sorted(maps.Keys(presets))
}

// row is the curated key text of one display row.
type row struct {
	actions []Action
	text    Text
}

type preset struct {
	keys map[Action][]Key
	// rows give the key text of each display row that internal/ui shows.
	rows []row
}

// same is the text of a row whose Help and hint show the same keys.
func same(keys string) Text {
	return Text{Help: keys, Hint: keys}
}

var presets = map[string]preset{
	DefaultPreset: {
		keys: map[Action][]Key{
			Down:       {"j", "down"},
			Up:         {"k", "up"},
			Top:        {"g"},
			Bottom:     {"G"},
			PageDown:   {"pgdown", "ctrl-f"},
			PageUp:     {"pgup", "ctrl-b"},
			Open:       {"enter"},
			Describe:   {"d"},
			RawJSON:    {"y"},
			Sort:       {"S", "shift-s"},
			Filter:     {"/"},
			OtherPane:  {"tab", "shift-tab"},
			NodeDrain:  {"D"},
			NodeResume: {"U"},
			JobCancel:  {"ctrl-d"},
			JobNodes:   {"o"},
			Back:       {"esc"},
			Confirm:    {"enter"},
			Next:       {"tab"},
			Prev:       {"shift-tab"},
			Left:       {"left", "h"},
			Right:      {"right", "l"},
			Quit:       {"q"},
			Help:       {"?"},
			Refresh:    {"ctrl-r"},
			Command:    {":"},
		},
		rows: []row{
			{[]Action{Down, Up}, Text{Help: "j/k ↑/↓", Hint: "j/k"}},
			{[]Action{Top, Bottom}, same("g/G")},
			{[]Action{Down, Up, Top, Bottom}, Text{Help: "j/k g/G", Hint: "j/k"}},
			{[]Action{PageDown, PageUp}, same("pgdown/pgup")},
			{[]Action{Open}, same("enter")},
			{[]Action{Describe}, same("d")},
			{[]Action{RawJSON}, same("y")},
			{[]Action{Sort}, same("shift-s")},
			{[]Action{Filter}, same("/")},
			{[]Action{OtherPane}, same("tab")},
			{[]Action{NodeDrain}, same("D")},
			{[]Action{NodeResume}, same("U")},
			{[]Action{JobCancel}, same("ctrl-d")},
			{[]Action{JobNodes}, same("o")},
			{[]Action{Back}, same("esc")},
			{[]Action{Back, Quit}, same("esc")},
			{[]Action{Back, Quit, Help}, same("esc")},
			{[]Action{Confirm}, same("enter")},
			{[]Action{Next, Prev, Left, Right}, Text{Help: "tab ←/→", Hint: "tab"}},
			{[]Action{Quit}, same("q")},
			{[]Action{Help}, same("?")},
			{[]Action{Refresh}, same("ctrl-r")},
		},
	},
	emacsPreset: {
		keys: map[Action][]Key{
			Down:       {"n", "ctrl-n", "down"},
			Up:         {"p", "ctrl-p", "up"},
			Top:        {"alt-<", "home"},
			Bottom:     {"alt->", "end"},
			PageDown:   {"ctrl-v", "pgdown"},
			PageUp:     {"alt-v", "pgup"},
			Open:       {"enter"},
			Describe:   {"d"},
			RawJSON:    {"y"},
			Sort:       {"s"},
			Filter:     {"ctrl-s", "/"},
			OtherPane:  {"tab", "shift-tab"},
			NodeDrain:  {"D"},
			NodeResume: {"U"},
			JobCancel:  {"k"},
			JobNodes:   {"o"},
			Back:       {"ctrl-g", "esc"},
			Confirm:    {"enter"},
			Next:       {"tab"},
			Prev:       {"shift-tab"},
			Left:       {"left"},
			Right:      {"right"},
			Quit:       {"q"},
			Help:       {"?"},
			Refresh:    {"g"},
			Command:    {":", "alt-x"},
		},
		rows: []row{
			{[]Action{Down, Up}, Text{Help: "n/p ↑/↓", Hint: "n/p"}},
			{[]Action{Top, Bottom}, same("alt-</alt->")},
			{[]Action{Down, Up, Top, Bottom}, Text{Help: "n/p alt-</alt->", Hint: "n/p"}},
			{[]Action{PageDown, PageUp}, same("ctrl-v/alt-v")},
			{[]Action{Open}, same("enter")},
			{[]Action{Describe}, same("d")},
			{[]Action{RawJSON}, same("y")},
			{[]Action{Sort}, same("s")},
			{[]Action{Filter}, same("ctrl-s")},
			{[]Action{OtherPane}, same("tab")},
			{[]Action{NodeDrain}, same("D")},
			{[]Action{NodeResume}, same("U")},
			{[]Action{JobCancel}, same("k")},
			{[]Action{JobNodes}, same("o")},
			{[]Action{Back}, same("ctrl-g")},
			{[]Action{Back, Quit}, same("ctrl-g")},
			{[]Action{Back, Quit, Help}, same("ctrl-g")},
			{[]Action{Confirm}, same("enter")},
			{[]Action{Next, Prev, Left, Right}, Text{Help: "tab ←/→", Hint: "tab"}},
			{[]Action{Quit}, same("q")},
			{[]Action{Help}, same("?")},
			{[]Action{Refresh}, same("g")},
		},
	},
}
