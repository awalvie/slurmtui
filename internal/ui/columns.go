package ui

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"slices"
	"strings"
)

type cell struct {
	text  string
	style lipgloss.Style
	order sortValue
}

type columnKind int

const (
	fitColumn columnKind = iota
	flexColumn
)

type column struct {
	name  string
	arrow string
	kind  columnKind
	size  int
	right bool
}

// Columns are 2 cells apart when a column must be cut or dropped. When every
// column fits at its full width, the spare width makes all gaps wider by the
// same amount, so the table fills the frame (k9s).
const narrowGap = 2

func (c column) header() string {
	return c.name + c.arrow
}

func (c column) headerWidth() int {
	return ansi.StringWidth(c.header())
}

func naturalWidths(cols []column, rows [][]cell) []int {
	out := make([]int, len(cols))
	for i, c := range cols {
		out[i] = c.headerWidth()
		for _, r := range rows {
			out[i] = max(out[i], ansi.StringWidth(r[i].text))
		}
	}
	return out
}

func columnWidths(cols []column, natural []int, budget int) []int {
	widths := make([]int, len(cols))
	var flex []int
	for i, c := range cols {
		switch c.kind {
		case fitColumn:
			widths[i] = natural[i]
			if c.size > 0 {
				widths[i] = min(widths[i], max(c.size, c.headerWidth()))
			}
		case flexColumn:
			flex = append(flex, i)
			continue
		}
		budget -= widths[i]
	}
	return shareFlex(cols, natural, widths, flex, budget)
}

func weightOf(cols []column, among []int) int {
	total := 0
	for _, i := range among {
		total += cols[i].size
	}
	return total
}

func shareFlex(cols []column, natural, widths, flex []int, budget int) []int {
	active := flex
	for len(active) > 0 {
		weight := weightOf(cols, active)
		full := -1
		for _, i := range active {
			if budget*cols[i].size/weight >= natural[i] {
				full = i
				break
			}
		}
		if full < 0 {
			left := budget
			for _, i := range active {
				widths[i] = max(budget*cols[i].size/weight, cols[i].headerWidth())
				left -= widths[i]
			}
			widths[active[len(active)-1]] += max(left, 0)
			return widths
		}
		widths[full] = natural[full]
		budget -= natural[full]
		rest := make([]int, 0, len(active)-1)
		for _, i := range active {
			if i != full {
				rest = append(rest, i)
			}
		}
		active = rest
	}
	if budget <= 0 || len(flex) == 0 {
		return widths
	}
	weight, left := weightOf(cols, flex), budget
	for k, i := range flex {
		add := budget * cols[i].size / weight
		if k == len(flex)-1 {
			add = left
		}
		widths[i] += add
		left -= add
	}
	return widths
}

func tableBudget(inner, columns, gap int) int {
	const lead, margin = 1, 1
	return inner - lead - margin - gap*(columns-1)
}

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}

func project(cols []column, rows [][]cell, keep []int) ([]column, [][]cell) {
	outCols := make([]column, 0, len(keep))
	for _, i := range keep {
		outCols = append(outCols, cols[i])
	}
	outRows := make([][]cell, 0, len(rows))
	for _, r := range rows {
		kept := make([]cell, 0, len(keep))
		for _, i := range keep {
			kept = append(kept, r[i])
		}
		outRows = append(outRows, kept)
	}
	return outCols, outRows
}

type layout struct {
	columns []column
	widths  []int
	keep    []int
	gap     int
}

func (l layout) join(parts []string) string {
	return strings.Join(parts, strings.Repeat(" ", l.gap))
}

func layoutColumns(cols []column, dropOrder [][]string, rows [][]cell, inner int) layout {
	gap := narrowGap
	if len(cols) > 1 {
		spare := tableBudget(inner, len(cols), narrowGap) - sum(naturalWidths(cols, rows))
		gap += max(spare/(len(cols)-1), 0)
	}
	keep := make([]int, len(cols))
	for i := range keep {
		keep[i] = i
	}
	measure := func() layout {
		c, r := project(cols, rows, keep)
		return layout{columns: c, widths: columnWidths(c, naturalWidths(c, r), tableBudget(inner, len(c), gap)), keep: keep, gap: gap}
	}
	l := measure()
	for _, names := range dropOrder {
		if sum(l.widths) <= tableBudget(inner, len(l.columns), gap) {
			break
		}
		keep = slices.DeleteFunc(slices.Clone(keep), func(i int) bool { return slices.Contains(names, cols[i].name) })
		l = measure()
	}
	return l
}
