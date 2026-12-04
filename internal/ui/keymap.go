package ui

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/awalvie/slurmtui/internal/keymap"
)

type hint struct {
	key   string
	label string
	// keep is true for the hints that a narrow line keeps: confirm and back.
	keep bool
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
	// always holds ctrl-c, which quits in every place, also in the setup
	// form.
	always
	// tokenSource is the Token source field of the setup form.
	tokenSource
)

var paneTitles = map[place]string{nodesPane: "Nodes", jobsPane: "Jobs"}

// layerPlaces give the keymap place of each layer place.
var layerPlaces = map[place]keymap.Place{
	dialogs:     keymap.InDialogs,
	alertKeys:   keymap.InAlert,
	helpKeys:    keymap.InHelp,
	sortKeys:    keymap.InSort,
	filterKeys:  keymap.InFilter,
	commandKeys: keymap.InCommand,
}

// binding is one row of the key table. Dispatch, the hints and Help read it.
// The do of a row in a layer place uses on, so that it also gives the next
// state of the layer.
//
// Most rows do an action of the keymap: the keymap of the Model gives the
// keys and the key text. Fixed rows have no action. They give their own
// keys: the `:` commands, ctrl-c and the setup form.
type binding struct {
	action keymap.Action
	// keys are the keys of a fixed row. An action row has none: the keymap of
	// the Model gives them.
	keys []string
	// shows are the actions whose keys the Help row and the hint of the row
	// show, when they are more than the action of the row.
	shows []keymap.Action
	// shown and hintKey are the key text of a fixed row in Help and in the
	// hints.
	shown     string
	hintKey   string
	place     place
	help      string
	otherPane string
	writes    bool
	hint      func(m Model) string
	do        func(m Model, key string) (Model, tea.Cmd)
	// form is the do of a row of the setup form.
	form func(s Setup) (Setup, tea.Cmd)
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

// fixed tells if the row has fixed keys instead of an action of the keymap.
func (b binding) fixed() bool {
	return b.action == ""
}

// keyText gives the key text of the row in Help and in the hints.
func (b binding) keyText(k keymap.Keymap) keymap.Text {
	if b.fixed() {
		return keymap.Text{Help: b.shown, Hint: b.hintKey}
	}
	if b.shows != nil {
		return k.Text(b.shows...)
	}
	return k.Text(b.action)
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

func refresh(m Model, _ string) (Model, tea.Cmd) {
	return m.refresh()
}

// step is where a move action goes.
type step int

const (
	oneDown step = iota
	oneUp
	toFirst
	toLast
	pageDown
	pageUp
)

// from gives the index that the step goes to from at. last is the index of
// toLast, and page is the rows of one page. The caller clamps the result to
// its rows.
func (s step) from(at, last, page int) int {
	switch s {
	case oneDown:
		return at + 1
	case oneUp:
		return at - 1
	case toFirst:
		return 0
	case toLast:
		return last
	case pageDown:
		return at + page
	case pageUp:
		return at - page
	}
	panic(fmt.Sprintf("unknown step %d", s))
}

// moveRows are the rows of the four move actions in a place. The row of
// Down holds the Help row and the hint of all four.
func moveRows(p place, help string, hint func(Model) string, do func(step) func(Model, string) (Model, tea.Cmd)) []binding {
	return []binding{
		{action: keymap.Down, shows: []keymap.Action{keymap.Down, keymap.Up, keymap.Top, keymap.Bottom}, place: p, help: help, hint: hint, do: do(oneDown)},
		{action: keymap.Up, place: p, do: do(oneUp)},
		{action: keymap.Top, place: p, do: do(toFirst)},
		{action: keymap.Bottom, place: p, do: do(toLast)},
	}
}

// pageRows are the rows of the two page actions in a place. The row of
// PageDown holds the Help row of both.
func pageRows(p place, help string, do func(step) func(Model, string) (Model, tea.Cmd)) []binding {
	return []binding{
		{action: keymap.PageDown, shows: []keymap.Action{keymap.PageDown, keymap.PageUp}, place: p, help: help, do: do(pageDown)},
		{action: keymap.PageUp, place: p, do: do(pageUp)},
	}
}

// onStep makes the do functions of the move rows of a layer.
func onStep[L layer](f func(l L, m Model, s step) (Model, layer, tea.Cmd)) func(step) func(Model, string) (Model, tea.Cmd) {
	return func(s step) func(Model, string) (Model, tea.Cmd) {
		return on(func(l L, m Model, _ string) (Model, layer, tea.Cmd) { return f(l, m, s) })
	}
}

func cursorStep(s step) func(Model, string) (Model, tea.Cmd) {
	return just(func(m Model) Model {
		f := m.current()
		rows := m.table(f).rows
		return m.withCursor(f, rows, s.from(m.cursorIn(f, rows), len(rows)-1, m.paneRows()))
	})
}

func scrollStep(s step) func(Model, string) (Model, tea.Cmd) {
	return func(m Model, _ string) (Model, tea.Cmd) { return m.scroll(s) }
}

var bindings []binding

func init() {
	bindings = slices.Concat([]binding{
		{action: keymap.Down, shows: []keymap.Action{keymap.Down, keymap.Up}, place: bothPanes, help: "Move the cursor", hint: label("move"), do: cursorStep(oneDown)},
		{action: keymap.Up, place: bothPanes, do: cursorStep(oneUp)},
		{action: keymap.Open, place: nodesPane, help: "Show the jobs on the node", hint: label("jobs"), do: just(Model.enterOnNode)},
		{action: keymap.Open, place: jobsPane, help: "Describe the job", do: just(Model.describe)},
		{action: keymap.Describe, place: bothPanes, help: "Describe the node or job", hint: label("describe"), do: just(Model.describe)},
		{action: keymap.NodeDrain, place: nodesPane, help: "Drain, or edit the reason of a drained node", otherPane: "works on a node", writes: true, hint: Model.drainHint, do: just(Model.openDrain)},
		{action: keymap.NodeResume, place: nodesPane, help: "Resume the node", otherPane: "works on a node", writes: true, hint: Model.resumeHint, do: just(Model.openResume)},
		{action: keymap.JobCancel, place: jobsPane, help: "Cancel the job", otherPane: "cancels a job", writes: true, hint: label("cancel"), do: just(Model.openCancel)},
		{action: keymap.JobNodes, place: jobsPane, help: "Show the nodes of the job", otherPane: "shows the nodes of a job", do: just(Model.nodesOfJob)},
		{action: keymap.Top, shows: []keymap.Action{keymap.Top, keymap.Bottom}, place: bothPanes, help: "First or last row", do: cursorStep(toFirst)},
		{action: keymap.Bottom, place: bothPanes, do: cursorStep(toLast)},
	},
		pageRows(bothPanes, "One page down or up", cursorStep),
		[]binding{
			{action: keymap.Sort, place: bothPanes, help: "Sort by a column", do: just(Model.openSortPicker)},
			{action: keymap.RawJSON, place: bothPanes, help: "Raw JSON of the node or job", do: just(func(m Model) Model { return m.openDetail(jsonView) })},
			{action: keymap.Filter, place: bothPanes, help: "Filter (regex, ! inverts)", hint: Model.filterHint, do: just(Model.startFilter)},
			{action: keymap.Back, place: bothPanes, help: "Clear the filter, then the scope, then back", hint: Model.escHint, do: just(Model.back)},
			{action: keymap.OtherPane, place: bothPanes, help: "Other pane", hint: Model.tabHint, do: Model.tab},
			{action: keymap.Refresh, place: anywhere, help: "Refresh now", do: refresh},
			{action: keymap.Quit, place: anywhere, help: "Quit; in describe, JSON and help, back", hint: Model.quitHint, do: Model.quitOrBack},
		},
		moveRows(detailPanes, "Scroll", label("scroll"), scrollStep),
		pageRows(detailPanes, "", scrollStep),
		[]binding{
			{action: keymap.Back, place: detailPanes, help: "Back", hint: Model.escHint, do: just(Model.back)},
			{action: keymap.Help, place: anywhere, hint: label("more"), do: just(Model.openHelp)},
			{action: keymap.Command, place: anywhere, do: just(Model.startCommand)},
			{hintKey: "type", place: dialogs, hint: typeHint},
			{action: keymap.Next, shows: []keymap.Action{keymap.Next, keymap.Prev, keymap.Left, keymap.Right}, place: dialogs, help: "Next field or button", hint: label("next button"), do: on(confirm.next)},
			{action: keymap.Prev, place: dialogs, do: on(confirm.prev)},
			{action: keymap.Left, place: dialogs, do: on(confirm.left)},
			{action: keymap.Right, place: dialogs, do: on(confirm.right)},
			{action: keymap.Confirm, place: dialogs, help: "Push the focused button", hint: label("confirm"), do: on(confirm.push)},
			{action: keymap.Back, place: dialogs, help: "Keep, change nothing", hint: label("keep"), do: on(confirm.keep)},
		},
		moveRows(alertKeys, "", alertScrollHint, onStep(alert.scroll)),
		[]binding{
			{action: keymap.Confirm, place: alertKeys, hint: label("ok"), do: on(closes[alert])},
			{action: keymap.Back, place: alertKeys, hint: label("close"), do: on(closes[alert])},
		},
		moveRows(helpKeys, "", label("scroll"), onStep(helpPopup.scroll)),
		pageRows(helpKeys, "", onStep(helpPopup.scroll)),
		[]binding{
			{action: keymap.Back, shows: []keymap.Action{keymap.Back, keymap.Quit, keymap.Help}, place: helpKeys, hint: label("back"), do: on(closes[helpPopup])},
			{action: keymap.Quit, place: helpKeys, do: on(closes[helpPopup])},
			{action: keymap.Help, place: helpKeys, do: on(closes[helpPopup])},
			{action: keymap.Refresh, place: helpKeys, do: refresh},
		},
		moveRows(sortKeys, "", label("move"), onStep(sortPicker.move)),
		[]binding{
			{action: keymap.Confirm, place: sortKeys, hint: label("sort"), do: on(sortPicker.pick)},
			{action: keymap.Back, shows: []keymap.Action{keymap.Back, keymap.Quit}, place: sortKeys, hint: label("close"), do: on(closes[sortPicker])},
			{action: keymap.Quit, place: sortKeys, do: on(closes[sortPicker])},
			{action: keymap.Confirm, place: filterKeys, hint: label("keep"), do: on(closes[filterPrompt])},
			{action: keymap.Back, place: filterKeys, hint: label("undo"), do: on(filterPrompt.undo)},
			{action: keymap.Confirm, place: commandKeys, hint: label("run"), do: on(commandPrompt.run)},
			{action: keymap.Back, place: commandKeys, hint: label("cancel"), do: on(closes[commandPrompt])},
			{keys: []string{"ov", "overview"}, shown: ":ov", place: commandLine, help: "Overview (:overview)", do: showView(overviewView)},
			{keys: []string{"no", "nodes"}, shown: ":no", place: commandLine, help: "Nodes view (:nodes)", do: showView(nodesView)},
			{keys: []string{"j", "jobs"}, shown: ":j", place: commandLine, help: "Jobs view (:jobs)", do: showView(jobsView)},
			{keys: []string{"q", "quit"}, shown: ":q", place: commandLine, help: "Quit (:quit, ctrl-c)", do: quit},
			{keys: []string{"ctrl-c"}, place: always, do: quit, form: Setup.quit},
			{keys: []string{"left", "h"}, place: tokenSource, form: Setup.previousKind},
			{keys: []string{"right", "l", "space"}, place: tokenSource, form: Setup.nextKind},
		})
}

// keymapPlace is the keymap place of a view.
func keymapPlace(kind view) keymap.Place {
	if isDetail(kind) {
		return keymap.InDetail
	}
	return keymap.InPanes
}

// bindingFor finds the row of a key in a view.
func (m Model) bindingFor(key string, kind view) (binding, bool) {
	return m.actionRow(key, keymapPlace(kind), func(b binding) bool { return b.in(kind) })
}

// actionRow finds the row of the action that the keymap gives a key in p.
// keep picks the row of the view or layer, because one action has a row in
// each place where it works.
func (m Model) actionRow(key string, p keymap.Place, keep func(binding) bool) (binding, bool) {
	a, ok := m.keymap.Action(keymap.Key(key), p)
	if !ok {
		return binding{}, false
	}
	for _, b := range bindings {
		if b.action == a && keep(b) {
			return b, true
		}
	}
	return binding{}, false
}

func (m Model) otherPaneBinding(key string) (binding, bool) {
	if m.top().kind != overviewView {
		return binding{}, false
	}
	b, ok := m.bindingFor(key, otherPane(m.focus))
	if !ok || b.otherPane == "" {
		return binding{}, false
	}
	return b, true
}

func (m Model) paneKey(key string) (Model, tea.Cmd) {
	b, inPane := m.bindingFor(key, m.current().kind)
	other, inOtherPane := m.otherPaneBinding(key)
	switch {
	case m.session.ReadOnly && (inPane && b.writes || !inPane && inOtherPane && other.writes):
		return m.say(flashWarning, readOnlyFlash), nil
	case inPane:
		return b.do(m, key)
	case inOtherPane:
		return m.say(flashWarning, keyName(key)+" "+other.otherPane+m.pressFor(keymap.OtherPane, " · press %s to focus "+paneTitles[other.place])), nil
	}
	return m.unknownKey(key), nil
}

// pressFor names the first key of an action in flash text. If the action
// has no key, the text is empty.
func (m Model) pressFor(a keymap.Action, format string) string {
	keys := m.keymap.Keys(a)
	if len(keys) == 0 {
		return ""
	}
	return fmt.Sprintf(format, keys[0].Shown())
}

// rowIn finds the row of a key in a layer place.
func (m Model) rowIn(p place, key string) (binding, bool) {
	in, ok := layerPlaces[p]
	if !ok {
		panic(fmt.Sprintf("layer place %d has no keymap place in layerPlaces", p))
	}
	return m.actionRow(key, in, func(b binding) bool { return b.place == p })
}

// fixedRow finds the row of a key in a place of fixed rows.
func fixedRow(p place, key string) (binding, bool) {
	for _, b := range bindings {
		if b.place == p && b.fixed() && slices.Contains(b.keys, key) {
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
		key := b.keyText(m.keymap).Hint
		if key == "" {
			continue
		}
		if text := b.hint(m); text != "" {
			out = append(out, hint{key: key, label: text, keep: b.action == keymap.Confirm || b.action == keymap.Back})
		}
	}
	return out
}

// helpRow is one row of Help: its key text and what it does.
type helpRow struct {
	keys   string
	help   string
	writes bool
}

type helpGroup struct {
	name string
	rows []helpRow
}

func helpGroups(k keymap.Keymap) []helpGroup {
	groups := []helpGroup{{name: "Nodes pane"}, {name: "Jobs pane"}, {name: "Both panes"}, {name: "Dialogs"}, {name: "Describe, JSON"}, {name: "Commands"}}
	at := map[place]int{nodesPane: 0, jobsPane: 1, bothPanes: 2, anywhere: 2, dialogs: 3, detailPanes: 4, commandLine: 5}
	for _, b := range bindings {
		if b.help == "" {
			continue
		}
		i, ok := at[b.place]
		if !ok {
			panic(fmt.Sprintf("binding %q has help text, but its place %d has no help group", b.help, b.place))
		}
		if keys := b.keyText(k).Help; keys != "" {
			groups[i].rows = append(groups[i].rows, helpRow{keys: keys, help: b.help, writes: b.writes})
		}
	}
	return groups
}

func runCommand(m Model, name string) (Model, tea.Cmd) {
	if b, ok := fixedRow(commandLine, name); ok {
		return b.do(m, name)
	}
	return m.say(flashWarning, ":"+name+" is not a command"+m.pressFor(keymap.Help, " · %s lists the commands")), nil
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
	return m.say(flashWarning, keyName(key)+" does nothing here"+m.pressFor(keymap.Help, " · %s lists the keys"))
}

// keyOf gives the name of a key press. With the kitty keyboard protocol, a
// terminal sends a key with shift as the base key plus shift, and the shifted
// key apart (altView asks for it). Bubble Tea names alt and shift and `,` as
// "alt+shift+,", so keyOf uses the shifted key and drops shift: "alt-<", the
// same name that a legacy terminal gives.
func keyOf(msg tea.KeyPressMsg) string {
	k := msg.Key()
	if k.Mod.Contains(tea.ModShift) && k.ShiftedCode != 0 && unicode.IsPrint(k.ShiftedCode) {
		k.Mod &^= tea.ModShift
		k.Code = k.ShiftedCode
		k.BaseCode = 0
	}
	return keyName(k.String())
}

var teaModifiers = []string{"ctrl+", "alt+", "shift+", "meta+", "hyper+", "super+"}

// keyName gives a Bubble Tea key name as the UI and the keymap write it:
// "ctrl+d" is "ctrl-d". Only the "+" after a modifier changes, so the key
// "+" stays "+".
func keyName(key string) string {
	var mods strings.Builder
	for _, m := range teaModifiers {
		if len(key) > len(m) && strings.HasPrefix(key, m) {
			mods.WriteString(strings.TrimSuffix(m, "+") + "-")
			key = key[len(m):]
		}
	}
	return mods.String() + key
}
