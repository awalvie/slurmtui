package ui

import (
	tea "charm.land/bubbletea/v2"
)

const (
	defaultSortLabel = "default"
	minPickerWidth   = 32
	// pickerInset is the room around an entry: the border, a space and the
	// lead cell at the left, a space and the border at the right.
	pickerInset = 5
)

// sortPicker is the sort pop-up of the focused pane (sofka). Its first entry
// is the default order, then each column of the pane in screen order, also
// the columns that a narrow screen drops.
type sortPicker struct {
	cursor int
}

// sortChoices are the sortBy values of the entries, in order.
func sortChoices(spec tableSpec) []string {
	choices := []string{defaultSort}
	for _, c := range spec.columns {
		choices = append(choices, c.name)
	}
	return choices
}

func (m Model) openSortPicker() Model {
	f := m.current()
	at := 0
	for i, c := range sortChoices(specOf(f.kind)) {
		if c == f.sortBy {
			at = i
		}
	}
	return m.pushLayer(sortPicker{cursor: at})
}

func (p sortPicker) place() place { return sortKeys }

func (p sortPicker) key(m Model, _ tea.KeyPressMsg) (Model, layer, tea.Cmd) { return m, p, nil }

func (p sortPicker) paste(m Model, _ string) (Model, layer) { return m, p }

func (p sortPicker) takesText() bool { return false }

func (p sortPicker) pausesRefresh() bool { return false }

func (p sortPicker) move(m Model, s step) (Model, layer, tea.Cmd) {
	last := len(sortChoices(specOf(m.current().kind))) - 1
	// The picker shows all its entries, so one page is the whole list.
	p.cursor = max(min(s.from(p.cursor, last, last+1), last), 0)
	return m, p, nil
}

// pick sorts by the entry under the cursor and closes the picker.
func (p sortPicker) pick(m Model, _ string) (Model, layer, tea.Cmd) {
	return m.sortedBy(sortChoices(specOf(m.current().kind))[p.cursor]), nil, nil
}

func (p sortPicker) labels(f frame) []string {
	choices := sortChoices(specOf(f.kind))
	labels := make([]string, len(choices))
	for i, c := range choices {
		labels[i] = c
		if c == defaultSort {
			labels[i] = defaultSortLabel
		}
		if c == f.sortBy {
			labels[i] += sortArrow(f.reverse)
		}
	}
	return labels
}

func (p sortPicker) view(m Model, width, height int) ([]string, string) {
	f := m.current()
	title := "Sort " + specOf(f.kind).name + " by"
	labels := p.labels(f)
	w := min(max(minPickerWidth, widest(labels)+pickerInset, len(title)+pickerInset), width)
	rows := max(height-boxBorders-2, 1)
	start := windowStart(p.cursor, len(labels), rows)
	lines := []string{""}
	for i := start; i < min(len(labels), start+rows); i++ {
		if i == p.cursor {
			lines = append(lines, " "+titleStyle.Render("▌")+cursorStyle.Render(fitLeft(labels[i], w-pickerInset)))
			continue
		}
		lines = append(lines, "  "+textStyle.Render(labels[i]))
	}
	lines = append(lines, "")
	return box{
		title:   titleStyle.Render(title),
		width:   w,
		height:  len(lines) + boxBorders,
		focused: true,
		lines:   lines,
	}.render(), ""
}
