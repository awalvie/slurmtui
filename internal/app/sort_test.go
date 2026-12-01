package app_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/awalvie/slurmtui/internal/fakeslurm"
)

// pickerEntries gives the entries of the open sort picker and the index of
// the entry under the cursor.
func pickerEntries(r *run, title string) ([]string, int) {
	r.t.Helper()
	cursor := -1
	var entries []string
	for _, row := range r.dialogRows(r.dialogBox(title)) {
		if strings.TrimSpace(row) == "" {
			continue
		}
		if strings.Contains(row, "▌") {
			cursor = len(entries)
		}
		entries = append(entries, strings.TrimSpace(strings.TrimLeft(row, " ▌")))
	}
	return entries, cursor
}

// sortBy opens the sort picker, moves the cursor to the entry and pushes
// enter.
func sortBy(r *run, title, entry string) {
	r.t.Helper()
	r.send("S")
	r.waitFor("┌ " + title + " ")
	entries, cursor := pickerEntries(r, title)
	at := slices.IndexFunc(entries, func(e string) bool { return strings.TrimSuffix(strings.TrimSuffix(e, " ↑"), " ↓") == entry })
	if at < 0 {
		r.t.Fatalf("sort picker has no entry %q: %q", entry, entries)
	}
	move := "j"
	if at < cursor {
		move = "k"
	}
	r.send(strings.Repeat(move, max(at-cursor, cursor-at)) + "\r")
	r.waitGone("┌ " + title + " ")
}

func withAllocCPUs(name string, cpus int) fakeslurm.Node {
	n := idle(name)
	n.AllocCPUs = cpus
	return n
}

func TestSortPickerListsDefaultThenEveryColumnWithTheCursorOnTheActiveSort(t *testing.T) {
	t.Parallel()
	cluster := fakeslurm.Start(t, fakeslurm.Cluster{Name: "lamp", Nodes: []fakeslurm.Node{withAllocCPUs("n1", 8), withAllocCPUs("n2", 10)}})
	r := startSizedOn(t, cluster, 80, 24)
	r.waitFor("┌ Nodes 2 ")
	if names := r.columnNamesIn("Nodes"); strings.Contains(names, "BY") {
		t.Fatalf("at 80 columns the Nodes pane must drop BY for this test, got %q", names)
	}

	r.send("S")
	r.waitFor("┌ Sort Nodes by ")
	entries, cursor := pickerEntries(r, "Sort Nodes by")
	want := []string{"default ↑", "NAME", "STATE", "CPU ALLOC", "CPU TOTAL", "MEM ALLOC", "MEM TOTAL", "GRES ALLOC", "GRES TOTAL", "BY", "AGE", "REASON"}
	if !slices.Equal(entries, want) || cursor != 0 {
		t.Fatalf("picker entries %q with the cursor on %d, want %q with the cursor on 0\n%s", entries, cursor, want, r.screen())
	}
	r.send(escKey)
	r.waitGone("┌ Sort Nodes by ")

	sortBy(r, "Sort Nodes by", "CPU ALLOC")
	r.send("S")
	r.waitFor("┌ Sort Nodes by ")
	entries, cursor = pickerEntries(r, "Sort Nodes by")
	if cursor < 0 || entries[cursor] != "CPU ALLOC ↑" || entries[0] != "default" {
		t.Fatalf("picker entries %q with the cursor on %d, want the cursor on CPU ALLOC ↑\n%s", entries, cursor, r.screen())
	}
}

func TestSortPickerTitleNamesTheJobsPane(t *testing.T) {
	t.Parallel()
	r, _ := startOnJobs(t, []fakeslurm.Job{runningJob(1)})

	r.send("S")
	r.waitFor("┌ Sort Jobs by ")
	entries, _ := pickerEntries(r, "Sort Jobs by")
	want := []string{"default ↑", "ID", "PARTITION", "NAME", "USER", "STATE", "TIME", "TIME_LEFT", "NODES", "NODELIST(REASON)"}
	if !slices.Equal(entries, want) {
		t.Fatalf("picker entries %q, want %q", entries, want)
	}
	r.send("q")
	r.waitGone("┌ Sort Jobs by ")
}

func TestSortByCPUAllocIsNumericAndAgainReverses(t *testing.T) {
	t.Parallel()
	r := startOnNodes(t, withAllocCPUs("n1", 10), withAllocCPUs("n2", 8), withAllocCPUs("n3", 9))
	waitNames(r, "n1 n2 n3")

	sortBy(r, "Sort Nodes by", "CPU ALLOC")
	waitNames(r, "n2 n3 n1")
	r.waitFor("CPU ALLOC ↑")

	sortBy(r, "Sort Nodes by", "CPU ALLOC")
	waitNames(r, "n1 n3 n2")
	r.waitFor("CPU ALLOC ↓")
}

func TestSortPickerEscAndQChangeNothing(t *testing.T) {
	t.Parallel()
	r := startOnNodes(t, nodeIn("a1", "IDLE"), nodeIn("b1", "DOWN"))
	waitNames(r, "b1 a1")

	r.send("S")
	r.waitFor("┌ Sort Nodes by ")
	r.send("jj")
	r.send(escKey)
	r.waitGone("┌ Sort Nodes by ")
	r.send("S")
	r.waitFor("┌ Sort Nodes by ")
	r.send("jq")
	r.waitGone("┌ Sort Nodes by ")

	waitNames(r, "b1 a1")
	r.waitFor("STATE ↑")
}

func TestSortByTimeLeftPutsUnlimitedAfterFiniteTimesAndBlanksLast(t *testing.T) {
	t.Parallel()
	withLimit := func(j fakeslurm.Job, limit fakeslurm.NoVal) fakeslurm.Job {
		j.TimeLimit = limit
		return j
	}
	long := withLimit(runningJob(1), fakeslurm.Number(240))
	short := withLimit(runningJob(2), fakeslurm.Number(30))
	short.StartTime = fakeslurm.Time(startTime.Add(-20 * time.Minute))
	unlimited := withLimit(runningJob(3), fakeslurm.NoVal{Infinite: true})
	pending := withLimit(pendingJob(4, "Priority"), fakeslurm.Number(240))
	ended := withLimit(endedJob(5, "COMPLETED"), fakeslurm.Number(240))
	r, _ := startOnJobs(t, []fakeslurm.Job{long, short, unlimited, pending, ended})
	waitNames(r, "4 3 2 1 5")

	sortBy(r, "Sort Jobs by", "TIME_LEFT")
	waitNames(r, "2 1 3 4 5")
	r.waitFor("TIME_LEFT ↑")

	sortBy(r, "Sort Jobs by", "TIME_LEFT")
	waitNames(r, "3 1 2 4 5")
	r.waitFor("TIME_LEFT ↓")
}

func TestSortByIDIsNumericWithArrayTasks(t *testing.T) {
	t.Parallel()
	task := func(id int32, array, index int64) fakeslurm.Job {
		j := runningJob(id)
		j.ArrayJobID = fakeslurm.Number(array)
		j.ArrayTaskID = fakeslurm.Number(index)
		return j
	}
	r, _ := startOnJobs(t, []fakeslurm.Job{runningJob(9), runningJob(10), runningJob(100), task(20, 5, 10), task(21, 5, 2)})

	sortBy(r, "Sort Jobs by", "ID")
	waitNames(r, "5_2 5_10 9 10 100")
}

func TestSortByNameIsNaturalAndTiesKeepTheDefaultOrder(t *testing.T) {
	t.Parallel()
	named := func(id int32, name string) fakeslurm.Job {
		j := runningJob(id)
		j.Name = name
		return j
	}
	r, _ := startOnJobs(t, []fakeslurm.Job{named(1, "run10"), named(2, "run2"), named(3, "run3"), named(4, "run2")})
	waitNames(r, "4 3 2 1")

	sortBy(r, "Sort Jobs by", "NAME")
	waitNames(r, "4 2 3 1")
	sortBy(r, "Sort Jobs by", "NAME")
	waitNames(r, "1 3 4 2")
}

func TestSortPickerDefaultRestoresTheDefaultOrder(t *testing.T) {
	t.Parallel()
	r := startOnNodes(t, withAllocCPUs("a1", 1), nodeIn("b1", "DOWN"), withAllocCPUs("c1", 2))
	waitNames(r, "b1 a1 c1")

	sortBy(r, "Sort Nodes by", "CPU ALLOC")
	waitNames(r, "b1 a1 c1")
	sortBy(r, "Sort Nodes by", "CPU ALLOC")
	waitNames(r, "c1 a1 b1")

	sortBy(r, "Sort Nodes by", "default")
	waitNames(r, "b1 a1 c1")
	r.waitFor("STATE ↑")
	sortBy(r, "Sort Nodes by", "default")
	waitNames(r, "c1 a1 b1")
	r.waitFor("STATE ↓")
}
