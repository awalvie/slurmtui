package ui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// sortValue is what a cell sorts by. It comes from the typed value in the
// Snapshot, not from the text on the screen, so 10 sorts after 8 and 1d
// after 3h. The zero value is a blank cell.
type sortValue struct {
	set     bool
	numbers []int64
	text    string
	natural bool
}

// unlimited sorts after every finite duration.
const unlimited = time.Duration(math.MaxInt64)

func byNumber(n ...int64) sortValue {
	return sortValue{set: true, numbers: n}
}

func byDuration(d time.Duration) sortValue {
	return byNumber(int64(d))
}

// byText sorts without regard to case. Empty text is a blank cell.
func byText(s string) sortValue {
	return sortValue{set: s != "", text: strings.ToLower(s)}
}

// byNatural sorts digit runs as numbers, so n2 comes before n10.
func byNatural(s string) sortValue {
	return sortValue{set: s != "", text: s, natural: true}
}

func (v sortValue) compare(w sortValue) int {
	if c := slices.Compare(v.numbers, w.numbers); c != 0 {
		return c
	}
	if v.natural {
		return naturalCompare(v.text, w.text)
	}
	return strings.Compare(v.text, w.text)
}

// defaultSort is the sortBy of a frame that has the default order of its
// pane.
const defaultSort = ""

func (s tableSpec) columnIndex(name string) int {
	i := slices.IndexFunc(s.columns, func(c column) bool { return c.name == name })
	if i < 0 {
		panic(fmt.Sprintf("%s has no column %q to sort by", s.name, name))
	}
	return i
}

// sortRows puts the rows in the order of a column. Reverse turns only the
// column order: a blank cell is last in both directions, and rows with equal
// values keep the default order of the pane.
func sortRows(spec tableSpec, rows []row, by string, reverse bool) {
	if by == defaultSort {
		slices.SortStableFunc(rows, spec.byDefault)
		if reverse {
			slices.Reverse(rows)
		}
		return
	}
	i := spec.columnIndex(by)
	slices.SortStableFunc(rows, func(a, b row) int {
		x, y := a.cells[i].order, b.cells[i].order
		if x.set != y.set {
			if x.set {
				return -1
			}
			return 1
		}
		c := x.compare(y)
		if reverse {
			c = -c
		}
		return cmp.Or(c, spec.byDefault(a, b))
	})
}

// sortedBy sorts the focused pane by a column, or by its default order. The
// sort that is active now reverses.
func (m Model) sortedBy(by string) Model {
	f := m.current()
	f.reverse = f.sortBy == by && !f.reverse
	f.sortBy = by
	return m.withCurrent(f)
}

// sortColumn is the column that shows the sort arrow. The default order is
// by state.
func (f frame) sortColumn() string {
	if f.sortBy == defaultSort {
		return "STATE"
	}
	return f.sortBy
}

func sortArrow(reverse bool) string {
	if reverse {
		return " ↓"
	}
	return " ↑"
}
