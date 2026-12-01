package ui

import (
	"maps"
	"slices"
)

type sortKey string

const (
	sortByState sortKey = ""
	sortByName  sortKey = "name"
)

// target is the row that a describe or JSON frame shows.
type target struct {
	of  view
	key string
}

// frame is one view on the stack, or one Overview pane. Only nodes and jobs
// frames have a scope, only describe and JSON frames have a target, and only
// a help frame has over.
type frame struct {
	kind   view
	scope  scope
	target target
	// over is the view under help. Help keeps one scroll offset for each.
	over    view
	filter  string
	sortBy  sortKey
	reverse bool
}

// frameID names the frames that share a cursor or a scroll offset: filter and
// sort do not change it.
type frameID struct {
	kind   view
	scope  scope
	target target
	over   view
}

func (f frame) id() frameID {
	return frameID{kind: f.kind, scope: f.scope, target: f.target, over: f.over}
}

type cursorAt struct {
	index int
	key   string
}

func (m Model) top() frame {
	return m.stack[len(m.stack)-1]
}

func (m Model) withTop(f frame) Model {
	stack := slices.Clone(m.stack)
	stack[len(stack)-1] = f
	m.stack = stack
	return m
}

func (m Model) push(f frame) Model {
	m.stack = append(slices.Clone(m.stack), f)
	return m
}

func (m Model) pop() Model {
	m.stack = slices.Clone(m.stack[:len(m.stack)-1])
	return m
}

func (m Model) current() frame {
	switch {
	case m.top().kind != overviewView:
		return m.top()
	case m.focus == jobsView:
		return m.jobPane
	}
	return m.nodePane
}

func (m Model) withCurrent(f frame) Model {
	switch {
	case m.top().kind != overviewView:
		return m.withTop(f)
	case m.focus == jobsView:
		m.jobPane = f
	default:
		m.nodePane = f
	}
	return m
}

func otherPane(v view) view {
	if v == jobsView {
		return nodesView
	}
	return jobsView
}

func (m Model) switchPane() Model {
	m.focus = otherPane(m.focus)
	return m
}

func (m Model) show(v view) Model {
	m.stack = []frame{{kind: overviewView}}
	if v != overviewView {
		m.stack = append(m.stack, frame{kind: v})
	}
	return m
}

// escStep is what esc does now, and the label of its hint. An empty label
// shows no hint.
type escStep struct {
	label string
	do    func(Model) Model
}

// esc is the one rule for esc: back and the hints both read it, so they
// cannot drift.
func (m Model) esc() escStep {
	f := m.current()
	switch {
	case f.filter != "":
		return escStep{label: "clear filter", do: func(m Model) Model {
			f.filter = ""
			return m.withCurrent(f)
		}}
	case len(m.stack) > 1:
		label := "back"
		if f.kind == nodesView || f.kind == jobsView {
			// A pushed full-screen frame with a Scope goes back one step
			// (ux.md, Navigation), so its hint says back, not "all jobs".
			if f.scope == nil {
				label = ""
			}
		}
		return escStep{label: label, do: Model.pop}
	case m.focus == jobsView && m.jobPane.scope != nil:
		return escStep{label: m.jobPane.scope.escLabel(), do: func(m Model) Model {
			m.jobPane.scope = nil
			return m.say(flashInfo, "Jobs shows all jobs")
		}}
	}
	return escStep{do: func(m Model) Model {
		return m.say(flashWarning, "esc: nothing to clear · no filter and no node scope")
	}}
}

func (m Model) back() Model {
	return m.esc().do(m)
}

func (m Model) sortedBy(key sortKey) Model {
	f := m.current()
	f.reverse = f.sortBy == key && !f.reverse
	f.sortBy = key
	return m.withCurrent(f)
}

func (m Model) cursorIn(f frame, rows []row) int {
	at := m.cursors[f.id()]
	if i := slices.IndexFunc(rows, func(r row) bool { return r.key == at.key }); i >= 0 {
		return i
	}
	return max(min(at.index, len(rows)-1), 0)
}

func (m Model) withCursor(f frame, rows []row, i int) Model {
	i = max(min(i, len(rows)-1), 0)
	at := cursorAt{index: i}
	if i < len(rows) {
		at.key = rows[i].key
	}
	return m.setCursor(f, at)
}

func (m Model) setCursor(f frame, at cursorAt) Model {
	cursors := maps.Clone(m.cursors)
	if cursors == nil {
		cursors = map[frameID]cursorAt{}
	}
	cursors[f.id()] = at
	m.cursors = cursors
	return m
}

func (m Model) moveCursor(delta int) Model {
	f := m.current()
	rows := m.table(f).rows
	return m.withCursor(f, rows, m.cursorIn(f, rows)+delta)
}

func (m Model) cursorTo(i int) Model {
	f := m.current()
	rows := m.table(f).rows
	if i < 0 {
		i = len(rows) - 1
	}
	return m.withCursor(f, rows, i)
}

func (m Model) selectedRow() (row, bool) {
	f := m.current()
	rows := m.table(f).rows
	if len(rows) == 0 {
		return row{}, false
	}
	return rows[m.cursorIn(f, rows)], true
}

func (m Model) pushSelected(next func(key string) frame) Model {
	r, ok := m.selectedRow()
	if !ok {
		return m
	}
	return m.push(next(r.key))
}

func (m Model) anchorCursors() Model {
	frames := map[frameID]frame{}
	for _, f := range append([]frame{m.nodePane, m.jobPane}, m.stack...) {
		if f.kind == nodesView || f.kind == jobsView {
			frames[f.id()] = f
		}
	}
	for _, f := range frames {
		rows := m.table(f).rows
		m = m.withCursor(f, rows, m.cursorIn(f, rows))
	}
	return m
}
