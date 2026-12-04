package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	actionErrorTitle  = "Error"
	refreshErrorTitle = "Refresh failed"
	okButton          = "OK"
)

// alert is the error pop-up. Its text is never cut: it wraps, and when it
// is taller than the body it scrolls like help (docs/ux.md, Error pop-up).
type alert struct {
	title   string
	subject string
	message string
	// top is the first message row that shows.
	top int
}

// alertRows are the rows around the message: a blank row under the
// subject, then a blank row, the button and a blank row.
const alertRows = 4

func (a alert) place() place { return alertKeys }

func (a alert) key(m Model, _ tea.KeyPressMsg) (Model, layer, tea.Cmd) { return m, a, nil }

func (a alert) paste(m Model, _ string) (Model, layer) { return m, a }

func (a alert) takesText() bool { return false }

// pausesRefresh is false: refresh continues under an error pop-up, so the
// freshness shows when the cluster answers again.
func (a alert) pausesRefresh() bool { return false }

func wrapped(text string, style func(...string) string, width int) []string {
	lines := strings.Split(ansi.Wrap(text, width, ""), "\n")
	for i, l := range lines {
		lines[i] = dialogBodyInset + style(l)
	}
	return lines
}

func (a alert) head(width int) []string {
	room := dialogWidth(width) - boxBorders - 2*len(dialogBodyInset)
	return append([]string{""}, wrapped(a.subject, textStyle.Bold(true).Render, room)...)
}

// page gives the message rows and how many show in a frame of the given
// size.
func (a alert) page(width, height int) page {
	room := dialogWidth(width) - boxBorders - 2*len(dialogBodyInset)
	lines := wrapped(a.message, textStyle.Render, room)
	rows := height - boxBorders - len(a.head(width)) - alertRows
	return page{lines: lines, room: min(len(lines), max(rows, 1)), hasMarkers: true}
}

func (a alert) view(_ Model, width, height int) ([]string, string) {
	w := dialogWidth(width)
	p := a.page(width, height)
	lines := append(a.head(width), "")
	lines = append(lines, p.marked(p.clamp(a.top))...)
	lines = append(lines, "", centred(buttons([]string{okButton}, 0), w-boxBorders), "")
	return box{
		title:  badStyle.Bold(true).Render(a.title),
		width:  w,
		height: len(lines) + boxBorders,
		colour: &badStyle,
		lines:  lines,
	}.render(), ""
}

func (a alert) scroll(m Model, s step) (Model, layer, tea.Cmd) {
	width, height := m.popupSize()
	a.top = a.page(width, height).scrolled(a.top, s)
	return m, a, nil
}

// alertScrollHint shows only when the message does not fit.
func alertScrollHint(m Model) string {
	width, height := m.popupSize()
	if p := layerOf[alert](m).page(width, height); p.room < len(p.lines) {
		return "scroll"
	}
	return ""
}

// openAlert puts an error pop-up on top of all layers. A new refresh error
// replaces an open refresh error pop-up, so that a cluster whose error
// changes on each refresh does not stack pop-ups.
func (m Model) openAlert(a alert) Model {
	if top, ok := m.topLayer(); ok {
		if old, ok := top.(alert); ok && old.title == refreshErrorTitle && a.title == refreshErrorTitle {
			m.layers = slices.Clone(m.layers[:len(m.layers)-1])
		}
	}
	return m.pushLayer(a)
}

func (m Model) refreshFailed(err error) Model {
	if m.err == nil || m.err.Error() != err.Error() {
		m = m.openAlert(alert{title: refreshErrorTitle, subject: m.session.URL, message: err.Error()})
	}
	m.err = err
	return m
}
