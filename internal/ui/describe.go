package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/awalvie/slurmtui/internal/auth"
	"github.com/awalvie/slurmtui/internal/slurm"
)

func isDetail(v view) bool {
	return v == describeView || v == jsonView
}

func (m Model) openDetail(kind view) Model {
	of := m.current().kind
	return m.pushSelected(func(key string) frame { return frame{kind: kind, target: target{of: of, key: key}} })
}

// page is the text of a describe, JSON, help or error frame and the count
// of rows that it shows at a time.
type page struct {
	lines []string
	room  int
	// hasMarkers is true for a pop-up page, whose first and last rows can be
	// a "more" marker.
	hasMarkers bool
}

func (m Model) pageOf(f frame) page {
	return page{lines: m.detailLines(f), room: m.detailRoom()}
}

func (p page) clamp(top int) int {
	return max(min(top, len(p.lines)-p.room), 0)
}

// scrolled gives the first row that the frame shows. The cursor of the frame
// keeps it.
func (m Model) scrolled(f frame, p page) int {
	return p.clamp(m.cursors[f.id()].index)
}

func (p page) shown(top int) []string {
	return slices.Clone(p.lines[top:min(top+p.room, len(p.lines))])
}

const (
	moreBelowMarker = "↓ more"
	moreAboveMarker = "↑ more"
)

// marked gives the rows from top, as shown in a pop-up. When more rows are
// above or below, the first or last row is a marker instead (docs/ux.md,
// Describe, raw JSON and help).
func (p page) marked(top int) []string {
	shown := p.shown(top)
	if top > 0 {
		shown[0] = dialogBodyInset + accentStyle.Render(moreAboveMarker)
	}
	if top+p.room < len(p.lines) {
		shown[p.room-1] = dialogBodyInset + accentStyle.Render(moreBelowMarker)
	}
	return shown
}

// scrolled applies a move to the first row that shows.
func (p page) scrolled(top int, s step) int {
	return p.clamp(s.from(p.clamp(top), len(p.lines), p.step()))
}

// step is the rows of one page. On a pop-up, the markers cover two rows. So
// that a page down shows the row that the "↓ more" marker hid, it moves two
// rows less.
func (p page) step() int {
	if p.hasMarkers {
		return max(p.room-2, 1)
	}
	return p.room
}

func (m Model) scroll(s step) (Model, tea.Cmd) {
	f := m.top()
	p := m.pageOf(f)
	return m.setCursor(f, cursorAt{index: p.scrolled(m.scrolled(f, p), s)}), nil
}

const boxBorders = 2

func (m Model) detailRoom() int {
	return max(m.bodyHeight()-boxBorders, 1)
}

func absolute(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(auth.ExpiryLayout)
}

func (m Model) detailLines(f frame) []string {
	t := f.target
	if t.of == jobsView {
		j, ok := m.snapshot.Job(t.key)
		switch {
		case !ok:
			return []string{dimStyle.Render(fmt.Sprintf("job %s is no longer in the reply from slurmrestd", t.key))}
		case f.kind == jsonView:
			return rawLines(j.Raw)
		}
		return describeJob(j, m.timeLeftText(j, m.clock.Now()), m.clock.Now())
	}
	n, ok := m.snapshot.Node(t.key)
	switch {
	case !ok:
		return []string{dimStyle.Render(fmt.Sprintf("node %s is no longer in the reply from slurmrestd", t.key))}
	case f.kind == jsonView:
		return rawLines(n.Raw)
	}
	return describeNode(n)
}

func rawLines(raw json.RawMessage) []string {
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", "  "); err != nil {
		return []string{badStyle.Render(fmt.Sprintf("format the raw JSON: %s", err))}
	}
	lines := strings.Split(out.String(), "\n")
	for i, l := range lines {
		lines[i] = colourJSON(l)
	}
	return lines
}

type field struct {
	label string
	value string
	style lipgloss.Style
	group bool
}

func value(label, v string) field {
	return field{label: label, value: v, style: textStyle}
}

func group(name string) field {
	return field{label: name, group: true}
}

const describeKeyWidth = 16

func fieldLines(fields []field) []string {
	lines := make([]string, 0, len(fields))
	for _, f := range fields {
		switch {
		case f.group:
			lines = append(lines, "", keyStyle.Render(f.label))
		case f.value == "":
			lines = append(lines, accentStyle.Render(fitLeft(f.label, describeKeyWidth))+dimStyle.Render("—"))
		default:
			lines = append(lines, accentStyle.Render(fitLeft(f.label, describeKeyWidth))+f.style.Render(f.value))
		}
	}
	return lines
}

func describeNode(n slurm.Node) []string {
	free := ""
	if n.HasFreeMem {
		free = strconv.FormatInt(n.FreeMem, 10)
	}
	class := nodeClasses[n.State.Class()]
	return fieldLines([]field{
		value("Name", n.Name),
		{label: "State", value: class.cell(strings.Join(n.State.Raw, "+")), style: class.style},
		value("Reason", n.Reason),
		value("Reason by", n.ReasonSetBy),
		value("Reason at", absolute(n.ReasonChangedAt)),
		value("Partitions", strings.Join(n.Partitions, ",")),
		group("CPU"),
		value("Allocated", strconv.Itoa(n.AllocCPUs)),
		value("Total", strconv.Itoa(n.CPUs)),
		value("Specialized", n.SpecializedCPUs),
		value("Load", strconv.FormatFloat(float64(n.CPULoad)/100, 'f', 2, 64)),
		group("Memory"),
		value("Allocated MiB", strconv.FormatInt(n.AllocMemory, 10)),
		value("Total MiB", strconv.FormatInt(n.RealMemory, 10)),
		value("Free MiB", free),
		value("Features", strings.Join(n.Features, ",")),
		value("Gres", n.Gres),
		value("Reboot pending", strconv.FormatBool(n.State.RebootRequested())),
		group("Times"),
		value("Boot time", absolute(n.BootTime)),
		value("Last busy", absolute(n.LastBusy)),
	})
}

func ageIf(d time.Duration, ok bool) string {
	if !ok {
		return ""
	}
	return age(d)
}

func describeJob(j slurm.Job, timeLeft string, now time.Time) []string {
	class := jobClasses[j.State.Class()]
	state := strings.Join(append([]string{j.State.Base}, j.State.Flags...), "+")
	if j.StateDescription != "" {
		state += " (" + j.StateDescription + ")"
	}
	pending := j.State.Pending()
	start, expected := absolute(j.StartTime), ""
	if pending {
		start, expected = "", absolute(j.ExpectedStart)
	}
	return fieldLines([]field{
		value("ID", j.ID()),
		value("Name", j.Name),
		value("User", j.User),
		value("Account", j.Account),
		value("QOS", j.QOS),
		{label: "State", value: class.cell(state), style: class.style},
		value("Reason", j.StateReason),
		value("Priority", strconv.FormatInt(j.Priority, 10)),
		value("Dependency", j.Dependency),
		value("Partition", j.Partition),
		value("Nodes", j.Nodes),
		value("Node count", strconv.FormatInt(j.NodeCount, 10)),
		value("Requested TRES", j.TRESRequested),
		group("Times"),
		value("Submit", absolute(j.SubmitTime)),
		value("Waiting", ageIf(j.Waited(now))),
		value("Expected start", expected),
		value("Start", start),
		value("End", absolute(j.EndTime)),
		value("Elapsed", ageIf(j.Elapsed(now))),
		value("Time limit", j.TimeLimit.Label()),
		value("Time left", timeLeft),
		group("Files"),
		value("Exit code", j.ExitCode.Label()),
		value("Work dir", j.WorkingDirectory),
		value("StdOut", j.StandardOutput),
		value("Command", j.Command),
	})
}

func (m Model) detailPane(f frame, width, height int) []string {
	name := "Describe"
	if f.kind == jsonView {
		name = "JSON"
	}
	p := m.pageOf(f)
	lines := p.shown(m.scrolled(f, p))
	for i, line := range lines {
		lines[i] = " " + line
	}
	title := titleStyle.Render(name) + dimStyle.Render(factSeparator) + textStyle.Render(f.target.key)
	return box{title: title, width: width, height: height, focused: true, lines: lines}.render()
}
