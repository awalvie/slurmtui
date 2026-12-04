package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/awalvie/slurmtui/internal/keymap"
	"github.com/awalvie/slurmtui/internal/slurm"
	"github.com/charmbracelet/x/ansi"
)

type legendEntry struct {
	glyph string
	style lipgloss.Style
	word  string
}

type legendGroup struct {
	name    string
	entries []legendEntry
}

func stateEntry(c stateClass, word string) legendEntry {
	return legendEntry{glyph: c.glyph, style: c.style, word: word}
}

func suffixEntries() []legendEntry {
	entries := make([]legendEntry, len(slurm.NodeSuffixes))
	for i, x := range slurm.NodeSuffixes {
		entries[i] = legendEntry{glyph: x.Glyph, style: keyStyle, word: x.Meaning}
	}
	return entries
}

var legendGroups = []legendGroup{
	{"States", []legendEntry{
		stateEntry(nodeClasses[slurm.NodeDown], "down or failed"),
		stateEntry(nodeClasses[slurm.NodeDrain], "drain"),
		stateEntry(nodeClasses[slurm.NodeMixed], "mixed"),
		stateEntry(nodeClasses[slurm.NodeAllocated], "allocated"),
		stateEntry(nodeClasses[slurm.NodeIdle], "idle"),
		stateEntry(nodeClasses[slurm.NodeOther], "other"),
		stateEntry(jobClasses[slurm.JobPending], "pending"),
		stateEntry(jobClasses[slurm.JobRunning], "running"),
		stateEntry(jobClasses[slurm.JobCompleting], "completing"),
		stateEntry(jobClasses[slurm.JobCompleted], "completed"),
	}},
	{"Node suffixes", suffixEntries()},
}

const (
	helpKeyGap     = 2
	helpGroupInset = dialogBodyInset
	helpRowInset   = dialogBodyInset + dialogBodyInset
	helpRightInset = 2
	helpColumnGap  = 4
	helpMaxColumns = 3
	helpPaneTitle  = "Help"
)

func groupBlocks(k keymap.Keymap, readOnly bool) [][]string {
	groups := helpGroups(k)
	keyWidth := 0
	for _, g := range groups {
		for _, r := range g.rows {
			keyWidth = max(keyWidth, ansi.StringWidth(r.keys)+helpKeyGap)
		}
	}
	var blocks [][]string
	for _, g := range groups {
		block := []string{helpGroupInset + keyStyle.Render(g.name)}
		for _, r := range g.rows {
			if r.writes && readOnly {
				continue
			}
			block = append(block, helpRowInset+keyStyle.Render(fitLeft(r.keys, keyWidth))+textStyle.Render(r.help))
		}
		blocks = append(blocks, append(block, ""))
	}
	for _, g := range legendGroups {
		block := []string{helpGroupInset + keyStyle.Render(g.name)}
		for _, e := range g.entries {
			block = append(block, helpRowInset+e.style.Render(e.glyph)+fitLeft("", keyWidth-ansi.StringWidth(e.glyph))+textStyle.Render(e.word))
		}
		blocks = append(blocks, append(block, ""))
	}
	return blocks
}

func columnsOf(blocks [][]string, count int) [][]string {
	total := 0
	for _, b := range blocks {
		total += len(b)
	}
	for limit := (total + count - 1) / count; ; limit++ {
		columns := [][]string{nil}
		for _, b := range blocks {
			last := len(columns) - 1
			if len(columns[last]) > 0 && len(columns[last])+len(b) > limit {
				columns = append(columns, nil)
				last++
			}
			columns[last] = append(columns[last], b...)
		}
		if len(columns) <= count {
			return columns
		}
	}
}

func helpLines(k keymap.Keymap, readOnly bool, room int) []string {
	blocks := groupBlocks(k, readOnly)
	columnWidth := 0
	for _, b := range blocks {
		columnWidth = max(columnWidth, widest(b)+helpColumnGap)
	}
	count := max(min((room+helpColumnGap)/columnWidth, helpMaxColumns), 1)
	columns := columnsOf(blocks, count)
	rows := 0
	for _, c := range columns {
		rows = max(rows, len(c))
	}
	var lines []string
	for r := range rows {
		line := ""
		for i, c := range columns {
			cell := ""
			if r < len(c) {
				cell = c[r]
			}
			if i < len(columns)-1 {
				cell = fitLeft(cell, columnWidth)
			}
			line += cell
		}
		lines = append(lines, line)
	}
	for len(lines) > 1 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// helpPopup is the help pop-up. It is a layer, not a frame, so that it
// covers the view under it as the other pop-ups do and leaves the stack of
// frames as it was (docs/ux.md, Describe, raw JSON and help).
type helpPopup struct {
	// top is the first row that shows.
	top int
}

func (m Model) openHelp() Model {
	return m.pushLayer(helpPopup{})
}

func (h helpPopup) place() place { return helpKeys }

func (h helpPopup) key(m Model, _ tea.KeyPressMsg) (Model, layer, tea.Cmd) { return m, h, nil }

func (h helpPopup) paste(m Model, _ string) (Model, layer) { return m, h }

func (h helpPopup) takesText() bool { return false }

func (h helpPopup) pausesRefresh() bool { return false }

func (h helpPopup) page(m Model, width, height int) page {
	lines := helpLines(m.keymap, m.session.ReadOnly, width-boxBorders-helpRightInset)
	rows := max(height-boxBorders-1, 1)
	return page{lines: lines, room: min(rows, len(lines)), hasMarkers: true}
}

func (h helpPopup) view(m Model, width, height int) ([]string, string) {
	p := h.page(m, width, height)
	shown := append(p.marked(p.clamp(h.top)), "")
	return box{
		title:   titleStyle.Render(helpPaneTitle),
		width:   min(widest(p.lines)+helpRightInset+boxBorders, width),
		height:  len(shown) + boxBorders,
		focused: true,
		lines:   shown,
	}.render(), ""
}

func (h helpPopup) scroll(m Model, s step) (Model, layer, tea.Cmd) {
	width, height := m.popupSize()
	h.top = h.page(m, width, height).scrolled(h.top, s)
	return m, h, nil
}
