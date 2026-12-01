package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const bottomGap = "  "

type flashLevel int

const (
	flashInfo flashLevel = iota
	flashWarning
	flashError
)

func (l flashLevel) style() lipgloss.Style {
	switch l {
	case flashWarning:
		return warnStyle
	case flashError:
		return badStyle
	}
	return okStyle
}

func (m Model) freshness() string {
	if m.lastOK.IsZero() {
		return dimStyle.Render("○ no data")
	}
	since := age(m.clock.Now().Sub(m.lastOK))
	if m.err != nil {
		return warnStyle.Render("○") + dimStyle.Render(" stale "+since)
	}
	return okStyle.Render("●") + dimStyle.Render(" "+since)
}

func (m Model) flashLine(problem error) (string, flashLevel) {
	switch {
	case m.flash != nil:
		return m.flash.text, m.flash.level
	case m.err != nil:
		return m.err.Error(), flashError
	case problem != nil:
		return problem.Error(), flashError
	}
	return "", flashInfo
}

// bottomLine shows the prompt or the hints of the top layer, else the
// flash. The freshness is always at the right.
func (m Model) bottomLine(width int, problem error, prompt string) string {
	right := m.freshness() + outlineEdge
	room := max(width-ansi.StringWidth(right), 0)
	if l, open := m.topLayer(); open {
		if prompt == "" {
			prompt = hintLine(m.hintsIn(l.place()), room)
		}
		return fitLeft(prompt, room) + right
	}
	text, level := m.flashLine(problem)
	text = singleLine(text)
	if text != "" {
		room := max(width-ansi.StringWidth(right)-len(bottomGap)-len(outlineEdge), 0)
		right = level.style().Render(ansi.Truncate(text, room, "…")) + bottomGap + right
	}
	return fitRight(right, width)
}

func singleLine(s string) string {
	return strings.ReplaceAll(s, "\n", " ")
}
