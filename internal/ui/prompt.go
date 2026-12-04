package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// filterPrompt is the `/` prompt on the bottom line. The pane filters while
// the user types.
type filterPrompt struct {
	input textInput
	// before is the filter from before the prompt opened. esc puts it back.
	before string
}

func (m Model) startFilter() Model {
	f := m.current()
	m = m.pushLayer(filterPrompt{before: f.filter})
	f.filter = ""
	return m.withCurrent(f)
}

func (p filterPrompt) place() place { return filterKeys }

func (p filterPrompt) takesText() bool { return true }

func (p filterPrompt) pausesRefresh() bool { return false }

func (p filterPrompt) applied(m Model) (Model, layer) {
	f := m.current()
	f.filter = string(p.input)
	return m.withCurrent(f), p
}

func (p filterPrompt) key(m Model, msg tea.KeyPressMsg) (Model, layer, tea.Cmd) {
	p.input = p.input.edit(msg)
	m, next := p.applied(m)
	return m, next, nil
}

func (p filterPrompt) paste(m Model, text string) (Model, layer) {
	p.input = p.input.paste(text)
	return p.applied(m)
}

func (p filterPrompt) undo(m Model, _ string) (Model, layer, tea.Cmd) {
	f := m.current()
	f.filter = p.before
	return m.withCurrent(f), nil, nil
}

func (p filterPrompt) view(m Model, _, _ int) ([]string, string) {
	return nil, m.promptLine("/", p.input, filterKeys) + dimStyle.Render(factSeparator+"filtering "+specOf(m.current().kind).name)
}

// commandPrompt is the `:` prompt on the bottom line.
type commandPrompt struct {
	input textInput
}

func (m Model) startCommand() Model {
	return m.pushLayer(commandPrompt{})
}

func (p commandPrompt) place() place { return commandKeys }

func (p commandPrompt) takesText() bool { return true }

func (p commandPrompt) pausesRefresh() bool { return false }

func (p commandPrompt) key(m Model, msg tea.KeyPressMsg) (Model, layer, tea.Cmd) {
	p.input = p.input.edit(msg)
	return m, p, nil
}

func (p commandPrompt) paste(m Model, text string) (Model, layer) {
	p.input = p.input.paste(text)
	return m, p
}

func (p commandPrompt) run(m Model, _ string) (Model, layer, tea.Cmd) {
	m, cmd := runCommand(m, string(p.input))
	return m, nil, cmd
}

func (p commandPrompt) view(m Model, _, _ int) ([]string, string) {
	return nil, m.promptLine(":", p.input, commandKeys)
}

// promptLine is the mark, the text, the cursor and the keys of the prompt,
// in dim (docs/ux.md, Bottom line).
func (m Model) promptLine(mark string, text textInput, keys place) string {
	hints := m.hintsIn(keys)
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = h.key + " " + h.label
	}
	return frameMargin + accentStyle.Bold(true).Render(mark) + textStyle.Render(string(text)) + accentStyle.Render("█") + bottomGap + dimStyle.Render(strings.Join(parts, factSeparator))
}
