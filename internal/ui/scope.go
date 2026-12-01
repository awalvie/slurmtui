package ui

// scope limits a table frame to the rows that touch one node or one job. A
// nil scope shows all rows.
type scope interface {
	// rows gives the rows of the scope, read from the Snapshot.
	rows(m Model) ([]row, error)
	// fact is the title fact, for example "on c1".
	fact() string
	// escLabel is the hint of the esc that ends the scope.
	escLabel() string
}

// jobsOnNode is the Scope of GLOSSARY.md: the jobs whose hostlist holds the
// node, ended jobs included.
type jobsOnNode struct {
	node string
}

func (s jobsOnNode) rows(m Model) ([]row, error) {
	jobs, problems := m.snapshot.JobsOn(s.node)
	rows, err := m.jobRows(jobs)
	if len(problems) > 0 {
		return rows, problems[0]
	}
	return rows, err
}

func (s jobsOnNode) fact() string { return "on " + s.node }

func (jobsOnNode) escLabel() string { return "all jobs" }

// nodesOfJob holds the nodes in the hostlist of the job (`o`).
type nodesOfJob struct {
	job string
}

func (s nodesOfJob) rows(m Model) ([]row, error) {
	nodes, err := m.snapshot.NodesOf(s.job)
	if err != nil {
		return nil, err
	}
	return m.nodeRows(nodes)
}

func (s nodesOfJob) fact() string { return "of " + s.job }

// escLabel is empty: this scope is only in a pushed frame, and esc there goes
// back with no hint (docs/ux.md, Key hints).
func (nodesOfJob) escLabel() string { return "" }
