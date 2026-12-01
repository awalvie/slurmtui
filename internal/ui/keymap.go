package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type hint struct {
	key   string
	label string
}

type place int

const (
	nodesPane place = iota
	jobsPane
	bothPanes
	anywhere
	detailPanes
	// commandLine holds the commands of the `:` prompt. Its keys are names.
	commandLine
	// The places of the layers (layer.go): each layer type has one.
	dialogs
	alertKeys
	helpKeys
	sortKeys
	filterKeys
	commandKeys
)

var paneTitles = map[place]string{nodesPane: "Nodes", jobsPane: "Jobs"}

// binding is one row of the key table. Dispatch, the hints and Help read it.
// The do of a row in a layer place uses on, so that it also gives the next
// state of the layer.
type binding struct {
	keys      []string
	shown     string
	hintKey   string
	place     place
	help      string
	otherPane string
	writes    bool
	hint      func(m Model) string
	do        func(m Model, key string) (Model, tea.Cmd)
}

func (b binding) in(kind view) bool {
	switch b.place {
	case anywhere:
		return true
	case bothPanes:
		return kind == nodesView || kind == jobsView
	case nodesPane:
		return kind == nodesView
	case jobsPane:
		return kind == jobsView
	case detailPanes:
		return isDetail(kind)
	}
	return false
}

func (b binding) hintKeyText() string {
	if b.hintKey != "" {
		return b.hintKey
	}
	return b.shown
}

func just(f func(Model) Model) func(Model, string) (Model, tea.Cmd) {
	return func(m Model, _ string) (Model, tea.Cmd) { return f(m), nil }
}

func label(text string) func(Model) string {
	return func(Model) string { return text }
}

func showView(v view) func(Model, string) (Model, tea.Cmd) {
	return just(func(m Model) Model { return m.show(v) })
}

func quit(m Model, _ string) (Model, tea.Cmd) {
	return m, tea.Quit
}

var bindings []binding

func init() {
	bindings = []binding{
		{keys: []string{"j", "down", "k", "up"}, shown: "j/k ↑/↓", hintKey: "j/k", place: bothPanes, help: "Move the cursor", hint: label("move"),
			do: func(m Model, key string) (Model, tea.Cmd) {
				if key == "k" || key == "up" {
					return m.moveCursor(-1), nil
				}
				return m.moveCursor(1), nil
			}},
		{keys: []string{"enter"}, shown: "enter", place: nodesPane, help: "Show the jobs on the node", hint: label("jobs"), do: just(Model.enterOnNode)},
		{keys: []string{"enter"}, shown: "enter", place: jobsPane, help: "Describe the job", do: just(Model.describe)},
		{keys: []string{"d"}, shown: "d", place: bothPanes, help: "Describe the node or job", hint: label("describe"), do: just(Model.describe)},
		{keys: []string{"D"}, shown: "D", place: nodesPane, help: "Drain, or edit the reason of a drained node", otherPane: "works on a node", writes: true, hint: Model.drainHint, do: just(Model.openDrain)},
		{keys: []string{"U"}, shown: "U", place: nodesPane, help: "Resume the node", otherPane: "works on a node", writes: true, hint: Model.resumeHint, do: just(Model.openResume)},
		{keys: []string{"ctrl+d"}, shown: "ctrl-d", place: jobsPane, help: "Cancel the job", otherPane: "cancels a job", writes: true, hint: label("cancel"), do: just(Model.openCancel)},
		{keys: []string{"o"}, shown: "o", place: jobsPane, help: "Show the nodes of the job", otherPane: "shows the nodes of a job", do: just(Model.nodesOfJob)},
		{keys: []string{"g", "G"}, shown: "g/G", place: bothPanes, help: "First or last row",
			do: func(m Model, key string) (Model, tea.Cmd) {
				if key == "G" {
					return m.cursorTo(-1), nil
				}
				return m.cursorTo(0), nil
			}},
		{keys: []string{"S", "shift+s"}, shown: "shift-s", place: bothPanes, help: "Sort by a column", do: just(Model.openSortPicker)},
		{keys: []string{"y"}, shown: "y", place: bothPanes, help: "Raw JSON of the node or job", do: just(func(m Model) Model { return m.openDetail(jsonView) })},
		{keys: []string{"/"}, shown: "/", place: bothPanes, help: "Filter (regex, ! inverts)", hint: Model.filterHint, do: just(Model.startFilter)},
		{keys: []string{"esc"}, shown: "esc", place: bothPanes, help: "Clear the filter, then the scope, then back", hint: Model.escHint, do: just(Model.back)},
		{keys: []string{"tab", "shift+tab"}, shown: "tab", place: bothPanes, help: "Other pane", hint: Model.tabHint, do: Model.tab},
		{keys: []string{"ctrl+r"}, shown: "ctrl-r", place: anywhere, help: "Refresh now", do: func(m Model, _ string) (Model, tea.Cmd) { return m.refresh() }},
		{keys: []string{"q"}, shown: "q", place: anywhere, help: "Quit; in describe, JSON and help, back", hint: Model.quitHint, do: Model.quitOrBack},
		{keys: []string{"j", "down", "k", "up", "g", "G"}, shown: "j/k g/G", hintKey: "j/k", place: detailPanes, help: "Scroll", hint: label("scroll"), do: Model.scroll},
		{keys: []string{"esc"}, shown: "esc", place: detailPanes, help: "Back", hint: Model.escHint, do: just(Model.back)},
		{keys: []string{"?"}, shown: "?", place: anywhere, hint: label("more"), do: just(Model.openHelp)},
		{keys: []string{":"}, shown: ":", place: anywhere, do: just(Model.startCommand)},
		{hintKey: "type", place: dialogs, hint: typeHint},
		{keys: []string{"tab", "shift+tab", "left", "right", "h", "l"}, shown: "tab ←/→", hintKey: "tab", place: dialogs, help: "Next field or button", hint: label("next button"), do: on(confirm.move)},
		{keys: []string{"enter"}, shown: "enter", place: dialogs, help: "Push the focused button", hint: label("confirm"), do: on(confirm.push)},
		{keys: []string{"esc"}, shown: "esc", place: dialogs, help: "Keep, change nothing", hint: label("keep"), do: on(confirm.keep)},
		{keys: []string{"j", "down", "k", "up", "g", "G"}, hintKey: "j/k", place: alertKeys, hint: alertScrollHint, do: on(alert.scroll)},
		{keys: []string{"enter"}, shown: "enter", place: alertKeys, hint: label("ok"), do: on(closes[alert])},
		{keys: []string{"esc"}, shown: "esc", place: alertKeys, hint: label("close"), do: on(closes[alert])},
		{keys: []string{"j", "down", "k", "up", "g", "G"}, hintKey: "j/k", place: helpKeys, hint: label("scroll"), do: on(helpPopup.scroll)},
		{keys: []string{"esc", "q", "?"}, shown: "esc", place: helpKeys, hint: label("back"), do: on(closes[helpPopup])},
		{keys: []string{"ctrl+r"}, shown: "ctrl-r", place: helpKeys, do: func(m Model, _ string) (Model, tea.Cmd) { return m.refresh() }},
		{keys: []string{"j", "down", "k", "up", "g", "G"}, hintKey: "j/k", place: sortKeys, hint: label("move"), do: on(sortPicker.move)},
		{keys: []string{"enter"}, shown: "enter", place: sortKeys, hint: label("sort"), do: on(sortPicker.pick)},
		{keys: []string{"esc", "q"}, shown: "esc", place: sortKeys, hint: label("close"), do: on(closes[sortPicker])},
		{keys: []string{"enter"}, shown: "enter", place: filterKeys, hint: label("keep"), do: on(closes[filterPrompt])},
		{keys: []string{"esc"}, shown: "esc", place: filterKeys, hint: label("undo"), do: on(filterPrompt.undo)},
		{keys: []string{"enter"}, shown: "enter", place: commandKeys, hint: label("run"), do: on(commandPrompt.run)},
		{keys: []string{"esc"}, shown: "esc", place: commandKeys, hint: label("cancel"), do: on(closes[commandPrompt])},
		{keys: []string{"ov", "overview"}, shown: ":ov", place: commandLine, help: "Overview (:overview)", do: showView(overviewView)},
		{keys: []string{"no", "nodes"}, shown: ":no", place: commandLine, help: "Nodes view (:nodes)", do: showView(nodesView)},
		{keys: []string{"j", "jobs"}, shown: ":j", place: commandLine, help: "Jobs view (:jobs)", do: showView(jobsView)},
		{keys: []string{"q", "quit"}, shown: ":q", place: commandLine, help: "Quit (:quit, ctrl-c)", do: quit},
	}
}

func bindingFor(key string, kind view) (binding, bool) {
	for _, b := range bindings {
		if slices.Contains(b.keys, key) && b.in(kind) {
			return b, true
		}
	}
	return binding{}, false
}

func (m Model) otherPaneBinding(key string) (binding, bool) {
	if m.top().kind != overviewView {
		return binding{}, false
	}
	b, ok := bindingFor(key, otherPane(m.focus))
	if !ok || b.otherPane == "" {
		return binding{}, false
	}
	return b, true
}

func (m Model) paneKey(key string) (Model, tea.Cmd) {
	b, inPane := bindingFor(key, m.current().kind)
	other, inOtherPane := m.otherPaneBinding(key)
	switch {
	case m.session.ReadOnly && (inPane && b.writes || !inPane && inOtherPane && other.writes):
		return m.say(flashWarning, readOnlyFlash), nil
	case inPane:
		return b.do(m, key)
	case inOtherPane:
		return m.say(flashWarning, keyName(key)+" "+other.otherPane+" · press tab to focus "+paneTitles[other.place]), nil
	}
	return m.unknownKey(key), nil
}

// rowIn finds the row of a key in a layer place.
func rowIn(p place, key string) (binding, bool) {
	for _, b := range bindings {
		if b.place == p && slices.Contains(b.keys, key) {
			return b, true
		}
	}
	return binding{}, false
}

// hints are the hints of the focused pane, for the header.
func (m Model) hints() []hint {
	kind := m.current().kind
	return m.hintsOf(func(b binding) bool { return b.in(kind) })
}

// hintsIn are the hints of a layer place.
func (m Model) hintsIn(p place) []hint {
	return m.hintsOf(func(b binding) bool { return b.place == p })
}

func (m Model) hintsOf(keep func(binding) bool) []hint {
	var out []hint
	for _, b := range bindings {
		if b.hint == nil || !keep(b) || b.writes && m.session.ReadOnly {
			continue
		}
		if text := b.hint(m); text != "" {
			out = append(out, hint{b.hintKeyText(), text})
		}
	}
	return out
}

type helpGroup struct {
	name     string
	bindings []binding
}

func helpGroups() []helpGroup {
	groups := []helpGroup{{name: "Nodes pane"}, {name: "Jobs pane"}, {name: "Both panes"}, {name: "Dialogs"}, {name: "Describe, JSON"}, {name: "Commands"}}
	at := map[place]int{nodesPane: 0, jobsPane: 1, bothPanes: 2, anywhere: 2, dialogs: 3, detailPanes: 4, commandLine: 5}
	for _, b := range bindings {
		if b.help == "" {
			continue
		}
		i, ok := at[b.place]
		if !ok {
			panic(fmt.Sprintf("binding %q has help text, but its place %d has no help group", b.shown, b.place))
		}
		groups[i].bindings = append(groups[i].bindings, b)
	}
	return groups
}

func runCommand(m Model, name string) (Model, tea.Cmd) {
	for _, b := range bindings {
		if b.place == commandLine && slices.Contains(b.keys, name) {
			return b.do(m, name)
		}
	}
	return m.say(flashWarning, ":"+name+" is not a command · ? lists the commands"), nil
}

func (m Model) drainHint() string {
	n, ok := m.selectedNode()
	if ok && n.State.InDrain() {
		return "edit reason"
	}
	return "drain"
}

func (m Model) resumeHint() string {
	n, ok := m.selectedNode()
	if ok && (n.State.Resumable()) {
		return "resume"
	}
	return ""
}

// filterHint shows `/ filter` only when esc has no hint, so the two share one
// place in the hints (docs/ux.md, Key hints).
func (m Model) filterHint() string {
	if m.esc().label != "" {
		return ""
	}
	return "filter"
}

func (m Model) escHint() string {
	return m.esc().label
}

func (m Model) quitHint() string {
	if kind := m.current().kind; kind == nodesView || kind == jobsView {
		return "quit"
	}
	return ""
}

func (m Model) quitOrBack(string) (Model, tea.Cmd) {
	if isDetail(m.top().kind) {
		return m.pop(), nil
	}
	return m, tea.Quit
}

func (m Model) tabHint() string {
	if m.top().kind != overviewView {
		return ""
	}
	if m.current().kind == jobsView {
		return "nodes pane"
	}
	return "jobs pane"
}

func (m Model) tab(key string) (Model, tea.Cmd) {
	if m.top().kind != overviewView {
		return m.unknownKey(key), nil
	}
	return m.switchPane(), nil
}

func (m Model) enterOnNode() Model {
	if m.top().kind == overviewView {
		return m.scopeJobs()
	}
	return m.pushSelected(func(node string) frame { return frame{kind: jobsView, scope: jobsOnNode{node: node}} })
}

func (m Model) describe() Model {
	return m.openDetail(describeView)
}

func (m Model) nodesOfJob() Model {
	return m.pushSelected(func(job string) frame { return frame{kind: nodesView, scope: nodesOfJob{job: job}} })
}

func (m Model) unknownKey(key string) Model {
	return m.say(flashWarning, keyName(key)+" does nothing here · ? lists the keys")
}

func keyName(key string) string {
	return strings.ReplaceAll(key, "+", "-")
}
