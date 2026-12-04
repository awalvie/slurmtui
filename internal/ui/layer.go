package ui

import (
	"fmt"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/awalvie/slurmtui/internal/keymap"
)

// layer is a pop-up or a prompt on top of the panes: an error pop-up, a
// dialog, help, the filter or the command prompt. Layers are on a stack. Keys,
// paste, the view, the bottom line and the refresh tick go only to the top
// layer, so one layer has the input at a time.
//
// The keys of a layer are rows of the binding table with the place of the
// layer. Their do functions use on, so that they also give the next state of
// the layer. Help and the hints read the same rows.
type layer interface {
	// place names the rows of the binding table that work in the layer.
	place() place
	// key handles a key that has no row in the table, for example a typed
	// character. It gives the next state of the layer, or nil to close it.
	key(m Model, msg tea.KeyPressMsg) (Model, layer, tea.Cmd)
	// takesText is true while a text field of the layer has the focus. Then
	// a printable key or an edit key goes to key before the table is checked,
	// so the field can take every character (docs/ux.md, Bottom line).
	takesText() bool
	// paste adds pasted text to the text field of the layer, if it has one.
	paste(m Model, text string) (Model, layer)
	// view draws the layer. A pop-up gives its frame, which is never wider
	// than width or taller than height. A prompt gives no frame, but the
	// left part of the bottom line.
	view(m Model, width, height int) (box []string, prompt string)
	// pausesRefresh stops the refresh tick while the layer is on top, so
	// that the rows under a dialog do not change while the user decides.
	pausesRefresh() bool
}

func (m Model) topLayer() (layer, bool) {
	if len(m.layers) == 0 {
		return nil, false
	}
	return m.layers[len(m.layers)-1], true
}

// layerOf gives the top layer as its type.
func layerOf[L layer](m Model) L {
	top, _ := m.topLayer()
	return as[L](top)
}

// as gives a layer as its type. Only rows and hints of the place of L call
// it, so a different type is a bug in the binding table.
func as[L layer](l layer) L {
	typed, ok := l.(L)
	if !ok {
		panic(fmt.Sprintf("top layer is %T, want %T", l, typed))
	}
	return typed
}

func (m Model) pushLayer(l layer) Model {
	m.layers = append(slices.Clone(m.layers), l)
	return m
}

// throughTop takes the top layer off the stack and gives it to f. The layer
// that f gives goes back on the stack. A nil layer closes it.
func (m Model) throughTop(f func(l layer, m Model) (Model, layer, tea.Cmd)) (Model, tea.Cmd) {
	l, _ := m.topLayer()
	m.layers = slices.Clone(m.layers[:len(m.layers)-1])
	m, next, cmd := f(l, m)
	if next != nil {
		m = m.pushLayer(next)
	}
	return m, cmd
}

// on makes the do function of a layer row from a function of the layer.
func on[L layer](f func(l L, m Model, key string) (Model, layer, tea.Cmd)) func(Model, string) (Model, tea.Cmd) {
	return func(m Model, key string) (Model, tea.Cmd) {
		return m.throughTop(func(l layer, m Model) (Model, layer, tea.Cmd) { return f(as[L](l), m, key) })
	}
}

// closes is a layer row that closes the layer and does nothing more.
func closes[L layer](_ L, m Model, _ string) (Model, layer, tea.Cmd) {
	return m, nil, nil
}

func (m Model) layerKey(msg tea.KeyPressMsg, key string) (Model, tea.Cmd) {
	l, _ := m.topLayer()
	typed := l.takesText() && (msg.Text != "" || keymap.Key(key).EditsText())
	if b, ok := m.rowIn(l.place(), key); ok && !typed {
		return b.do(m, key)
	}
	return m.throughTop(func(l layer, m Model) (Model, layer, tea.Cmd) { return l.key(m, msg) })
}

func (m Model) layerPaste(text string) Model {
	m, _ = m.throughTop(func(l layer, m Model) (Model, layer, tea.Cmd) {
		m, next := l.paste(m, text)
		return m, next, nil
	})
	return m
}

// popupSize is the room of a pop-up frame: the body without the pop-up
// margin (docs/ux.md, Dialogs).
func (m Model) popupSize() (int, int) {
	width, _ := m.size()
	return width - 2*popupMargin, m.bodyHeight() - 2*popupMargin
}

func (m Model) refreshPaused() bool {
	l, open := m.topLayer()
	return open && l.pausesRefresh()
}
