package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/awalvie/slurmtui/internal/auth"
	"github.com/awalvie/slurmtui/internal/clock"
	"github.com/awalvie/slurmtui/internal/keymap"
	"github.com/awalvie/slurmtui/internal/slurm"
)

type Source interface {
	slurm.SnapshotReader
	UpdateNode(ctx context.Context, name string, update slurm.NodeUpdate) error
	CancelJob(ctx context.Context, id string) error
}

type view string

const (
	overviewView view = "overview"
	nodesView    view = "nodes"
	jobsView     view = "jobs"
	describeView view = "describe"
	jsonView     view = "json"
)

type Session struct {
	Context  string
	URL      string
	User     string
	Expires  time.Time
	ReadOnly bool
}

type Model struct {
	source   Source
	session  Session
	halted   bool
	clock    clock.Clock
	interval time.Duration
	snapshot slurm.Snapshot
	stack    []frame
	nodePane frame
	jobPane  frame
	focus    view
	err      error
	width    int
	height   int
	fetching bool
	lastOK   time.Time
	cursors  map[frameID]cursorAt
	// snapshotGen counts the snapshots, so the table cache knows when the
	// data changed.
	snapshotGen int
	tables      *tableCache
	keymap      keymap.Keymap

	// layers are the pop-ups and prompts on top of the panes, the top last.
	layers        []layer
	flash         *flash
	refreshQueued bool
}

func New(source Source, session Session, keys keymap.Keymap, clk clock.Clock, interval time.Duration) Model {
	return Model{source: source, session: session, clock: clk, interval: interval, tables: &tableCache{}, keymap: keys, fetching: true, stack: []frame{{kind: overviewView}}, nodePane: frame{kind: nodesView}, jobPane: frame{kind: jobsView}, focus: nodesView}
}

type refreshTickMsg struct{}

type footerTickMsg struct{}

func (m Model) after(d time.Duration, msg tea.Msg) tea.Cmd {
	ch := m.clock.After(d)
	return func() tea.Msg {
		<-ch
		return msg
	}
}

func (m Model) refresh() (Model, tea.Cmd) {
	if m.fetching || m.halted {
		return m, nil
	}
	m.fetching = true
	return m, fetch(m.source)
}

type snapshotMsg struct {
	snapshot slurm.Snapshot
	err      error
}

func fetch(source Source) tea.Cmd {
	return func() tea.Msg {
		s, err := slurm.ReadSnapshot(context.Background(), source)
		return snapshotMsg{snapshot: s, err: err}
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(fetch(m.source), m.after(m.interval, refreshTickMsg{}), m.after(time.Second, footerTickMsg{}))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case refreshTickMsg:
		next := m.after(m.interval, refreshTickMsg{})
		if m.refreshPaused() {
			return m, next
		}
		m, cmd := m.refresh()
		return m, tea.Batch(next, cmd)
	case footerTickMsg:
		return m.expireFlash(), m.after(time.Second, footerTickMsg{})
	case actionDoneMsg:
		return m.actionDone(msg)
	case snapshotMsg:
		m.fetching = false
		if m.refreshQueued {
			m.refreshQueued = false
			return m.refresh()
		}
		var expired auth.ExpiredError
		if errors.As(msg.err, &expired) {
			m.halted = true
			return m.refreshFailed(expired), nil
		}
		if msg.err != nil {
			return m.refreshFailed(msg.err), nil
		}
		m.err = nil
		m.lastOK = m.clock.Now()
		m.snapshot = msg.snapshot
		m.snapshotGen++
		m = m.anchorCursors()
	case tea.PasteMsg:
		if _, open := m.topLayer(); open {
			return m.layerPaste(msg.Content), nil
		}
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := keyOf(msg)
	if b, ok := fixedRow(always, key); ok {
		return b.do(m, key)
	}
	if _, open := m.topLayer(); open {
		return m.layerKey(msg, key)
	}
	return m.paneKey(key)
}

const (
	minWidth         = 80
	minHeight        = 24
	airyHeight       = 30
	minBodyHeight    = 7
	bottomLineHeight = 1
)

func (m Model) size() (int, int) {
	return screenSize(m.width, m.height)
}

func screenSize(width, height int) (int, int) {
	if width == 0 || height == 0 {
		return minWidth, minHeight
	}
	return width, height
}

func altView(screen string) tea.View {
	v := tea.NewView(screen)
	v.AltScreen = true
	// With the kitty keyboard protocol, alt-< comes as alt and shift and `,`.
	// The terminal gives the shifted key `<` only when asked (keyOf).
	v.KeyboardEnhancements.ReportAlternateKeys = true
	return v
}

func (m Model) bodyHeight() int {
	_, height := m.size()
	return max(height-headerRows-m.blankUnderHeader()-bottomLineHeight, minBodyHeight)
}

func (m Model) blankUnderHeader() int {
	if _, height := m.size(); height >= airyHeight {
		return 1
	}
	return 0
}

const tooSmallText = "terminal too small (80x24 minimum)"

func (m Model) View() tea.View {
	width, height := m.size()
	if width < minWidth || height < minHeight {
		return altView(outlineEdge + badStyle.Render(tooSmallText))
	}
	lines := m.header(width)
	for range m.blankUnderHeader() {
		lines = append(lines, "")
	}
	body, problem := m.body(width-2, m.bodyHeight())
	for _, l := range body {
		lines = append(lines, frameMargin+l)
	}
	for len(lines) < height-bottomLineHeight {
		lines = append(lines, "")
	}
	var box []string
	prompt := ""
	if l, open := m.topLayer(); open {
		boxWidth, boxHeight := m.popupSize()
		box, prompt = l.view(m, boxWidth, boxHeight)
	}
	lines = append(lines[:height-bottomLineHeight], m.bottomLine(width, problem, prompt))
	if box == nil {
		return altView(strings.Join(lines, "\n"))
	}
	return altView(overlaid(lines, box, width, headerRows+m.blankUnderHeader(), m.bodyHeight()))
}

func (m Model) body(width, height int) ([]string, error) {
	f := m.top()
	if isDetail(f.kind) {
		return m.detailPane(f, width, height), nil
	}
	if f.kind == overviewView {
		return m.overview(width, height)
	}
	t := m.table(f)
	return m.paneOf(f, t, true).render(width, height), t.err
}
