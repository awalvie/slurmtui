package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type confirmField struct {
	label      string
	value      string
	required   bool
	mustChange bool
}

type confirmSpec struct {
	title  string
	colour lipgloss.Style
	body   []string
	jobs   jobList
	field  *confirmField
	action string
	kept   string
	submit func(input string) tea.Cmd
}

type confirmFocus int

const (
	focusField confirmFocus = iota
	focusAction
	focusKeep
)

// confirm is a dialog: it asks before slurmtui changes the cluster.
type confirm struct {
	spec    confirmSpec
	input   textInput
	focus   confirmFocus
	problem string
}

const (
	keepButton      = "Keep"
	minDialogWidth  = 64
	dialogBodyInset = "  "
	buttonGap       = "    "
)

func newConfirm(spec confirmSpec) confirm {
	c := confirm{spec: spec, focus: focusKeep}
	if spec.field != nil {
		c.focus = focusField
		c.input = textInput(spec.field.value)
	}
	return c
}

func (c confirm) place() place { return dialogs }

// pausesRefresh is true: the jobs and the node in the dialog must not change
// while the user decides.
func (c confirm) pausesRefresh() bool { return true }

func (c confirm) takesText() bool { return c.focus == focusField }

// key types into the field when it has the focus.
func (c confirm) key(m Model, msg tea.KeyPressMsg) (Model, layer, tea.Cmd) {
	if c.focus == focusField {
		c.input = c.input.edit(msg)
	}
	return m, c, nil
}

func (c confirm) paste(m Model, text string) (Model, layer) {
	if c.focus == focusField {
		c.input = c.input.paste(text)
	}
	return m, c
}

func (c confirm) focusOrder() []confirmFocus {
	if c.spec.field != nil {
		return []confirmFocus{focusField, focusAction, focusKeep}
	}
	return []confirmFocus{focusAction, focusKeep}
}

func (c confirm) moveFocus(delta int) confirm {
	order := c.focusOrder()
	at := 0
	for i, f := range order {
		if f == c.focus {
			at = i
		}
	}
	c.focus = order[(at+delta+len(order))%len(order)]
	return c
}

func (c confirm) next(m Model, _ string) (Model, layer, tea.Cmd) {
	return m, c.moveFocus(1), nil
}

func (c confirm) prev(m Model, _ string) (Model, layer, tea.Cmd) {
	return m, c.moveFocus(-1), nil
}

// left focuses the action button. On the field it does nothing: the field
// has no cursor to move.
func (c confirm) left(m Model, _ string) (Model, layer, tea.Cmd) {
	if c.focus != focusField {
		c.focus = focusAction
	}
	return m, c, nil
}

// right focuses the Keep button. On the field it does nothing.
func (c confirm) right(m Model, _ string) (Model, layer, tea.Cmd) {
	if c.focus != focusField {
		c.focus = focusKeep
	}
	return m, c, nil
}

func (c confirm) keep(m Model, _ string) (Model, layer, tea.Cmd) {
	return m.say(flashInfo, c.spec.kept), nil, nil
}

// push is enter: it pushes the focused button. Enter on the field pushes
// the action button.
func (c confirm) push(m Model, key string) (Model, layer, tea.Cmd) {
	f := c.spec.field
	switch {
	case c.focus == focusKeep:
		return c.keep(m, key)
	case f != nil && f.required && strings.TrimSpace(string(c.input)) == "":
		c.problem = f.label + " is required"
		return m, c, nil
	case f != nil && f.mustChange && string(c.input) == f.value:
		return m.say(flashInfo, strings.ToLower(f.label)+" unchanged"), nil, nil
	}
	return m, nil, c.spec.submit(string(c.input))
}

// typeHint names the field that takes typed text. A dialog with no field
// has no hint.
func typeHint(m Model) string {
	if f := layerOf[confirm](m).spec.field; f != nil {
		return strings.ToLower(f.label)
	}
	return ""
}

func buttons(labels []string, focused int) string {
	parts := make([]string, len(labels))
	for i, l := range labels {
		style := dimStyle
		if i == focused {
			style = cursorStyle
		}
		parts[i] = style.Render(" " + l + " ")
	}
	return strings.Join(parts, buttonGap)
}

func centred(s string, width int) string {
	return fitLeft(strings.Repeat(" ", max((width-ansi.StringWidth(s))/2, 0))+s, width)
}

// dialogWidth is half the screen width minus 2, but at least 64 cells, and
// never wider than the room of a pop-up (docs/ux.md, Dialogs).
func dialogWidth(room int) int {
	screen := room + 2*popupMargin
	return min(max(screen/2-2, minDialogWidth), room)
}

func (c confirm) field() string {
	f := c.spec.field
	if c.focus != focusField {
		return dialogBodyInset + "  " + f.label + "  " + textStyle.Render(string(c.input))
	}
	return dialogBodyInset + warnStyle.Render("▸ ") + f.label + "  " + textStyle.Render(string(c.input)) + warnStyle.Render("█")
}

func (c confirm) view(_ Model, room, height int) ([]string, string) {
	width := dialogWidth(room)
	jobs := c.spec.jobs
	without := c.lines(width, jobs.head, jobs.tail)
	errorRows := 0
	if c.spec.field != nil && c.problem == "" {
		errorRows = 2
	}
	rows := height - boxBorders - len(without) - errorRows
	body := append(append(slices.Clone(jobs.head), jobs.shown(rows)...), jobs.tail...)
	lines := c.lines(width, body)
	return box{
		title:  c.spec.colour.Bold(true).Render(c.spec.title),
		width:  width,
		height: len(lines) + boxBorders,
		colour: &c.spec.colour,
		lines:  lines,
	}.render(), ""
}

func (c confirm) lines(width int, jobs ...[]string) []string {
	lines := []string{""}
	for _, l := range append(slices.Clone(c.spec.body), slices.Concat(jobs...)...) {
		lines = append(lines, dialogBodyInset+l)
	}
	if c.spec.field != nil {
		lines = append(lines, "", c.field())
	}
	lines = append(lines, "", centred(buttons([]string{c.spec.action, keepButton}, slices.Index([]confirmFocus{focusAction, focusKeep}, c.focus)), width-2))
	if c.problem != "" {
		lines = append(lines, "", dialogBodyInset+badStyle.Render(c.problem))
	}
	return append(lines, "")
}
