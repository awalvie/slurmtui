package ui

import "github.com/awalvie/slurmtui/internal/keymap"

const (
	nodesShareOfBody = 2
	bodyShares       = 5
	minNodesPane     = 5
	paneChrome       = 3
)

func (m Model) scopeJobs() Model {
	r, ok := m.selectedRow()
	if !ok {
		return m
	}
	m.jobPane.scope = jobsOnNode{node: r.key}
	m.focus = jobsView
	m = m.withCursor(m.jobPane, m.table(m.jobPane).rows, 0)
	return m.say(flashInfo, "Jobs shows "+r.key+" only"+m.pressFor(keymap.Back, " · %s shows all jobs"))
}

func nodesPaneHeight(rows, body int) int {
	return min(max(rows, 1)+paneChrome, max(body*nodesShareOfBody/bodyShares, minNodesPane))
}

// overviewHeights gives the heights of the Nodes pane and the Jobs pane in a
// body of the given height.
func (m Model) overviewHeights(nodes table, height int) (int, int) {
	nodesHeight := nodesPaneHeight(len(nodes.rows), height)
	return nodesHeight, height - nodesHeight - m.blankUnderHeader()
}

// paneRows gives how many table rows the focused pane shows: one page.
func (m Model) paneRows() int {
	height := m.bodyHeight()
	if m.top().kind == overviewView {
		nodesHeight, jobsHeight := m.overviewHeights(m.table(m.nodePane), height)
		height = nodesHeight
		if m.focus == jobsView {
			height = jobsHeight
		}
	}
	return max(height-paneChrome, 1)
}

func (m Model) overview(width, height int) ([]string, error) {
	nodes, jobs := m.table(m.nodePane), m.table(m.jobPane)
	nodesHeight, jobsHeight := m.overviewHeights(nodes, height)
	gap := m.blankUnderHeader()
	top := m.paneOf(m.nodePane, nodes, m.focus == nodesView)
	if s, ok := m.jobPane.scope.(jobsOnNode); ok {
		top.mark = s.node
	}
	lines := top.render(width, nodesHeight)
	for range gap {
		lines = append(lines, "")
	}
	lines = append(lines, m.paneOf(m.jobPane, jobs, m.focus == jobsView).render(width, jobsHeight)...)
	if nodes.err != nil {
		return lines, nodes.err
	}
	return lines, jobs.err
}
