package slurm

import (
	"context"
	"fmt"
	"slices"

	"github.com/awalvie/slurmtui/internal/hostlist"
)

// SnapshotReader gives the three replies that make a Snapshot.
type SnapshotReader interface {
	Nodes(ctx context.Context) (Nodes, error)
	Jobs(ctx context.Context) (Jobs, error)
	Partitions(ctx context.Context) ([]Partition, error)
}

// Snapshot is the cluster as one refresh read it. The zero Snapshot is an
// empty cluster.
type Snapshot struct {
	Meta       Meta
	Nodes      []Node
	Jobs       []Job
	partitions map[string]Partition
	hosts      map[string]jobHosts
}

// jobHosts keeps the expanded hostlist of a job, or the error that stopped
// the expansion, so each refresh expands each hostlist only once.
type jobHosts struct {
	hosts []string
	err   error
}

// ReadSnapshot reads nodes, jobs and partitions, in that order, and stops at
// the first error.
func ReadSnapshot(ctx context.Context, r SnapshotReader) (Snapshot, error) {
	nodes, err := r.Nodes(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	jobs, err := r.Jobs(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	partitions, err := r.Partitions(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	return NewSnapshot(nodes, jobs, partitions), nil
}

// NewSnapshot makes a Snapshot from the three replies. A bad hostlist does
// not stop it: the methods that need that hostlist return its error.
func NewSnapshot(nodes Nodes, jobs Jobs, partitions []Partition) Snapshot {
	s := Snapshot{
		Meta:       nodes.Meta,
		Nodes:      nodes.Nodes,
		Jobs:       jobs.Jobs,
		partitions: make(map[string]Partition, len(partitions)),
		hosts:      make(map[string]jobHosts, len(jobs.Jobs)),
	}
	for _, p := range partitions {
		s.partitions[p.Name] = p
	}
	for _, j := range jobs.Jobs {
		hosts, err := hostlist.Expand(j.Nodes)
		if err != nil {
			err = fmt.Errorf("job %s: nodes %q: %w", j.ID(), j.Nodes, err)
		}
		s.hosts[j.ID()] = jobHosts{hosts: hosts, err: err}
	}
	return s
}

// Node gives the node with this name.
func (s Snapshot) Node(name string) (Node, bool) {
	at := slices.IndexFunc(s.Nodes, func(n Node) bool { return n.Name == name })
	if at < 0 {
		return Node{}, false
	}
	return s.Nodes[at], true
}

// Job gives the job with this ID, in the form of Job.ID.
func (s Snapshot) Job(id string) (Job, bool) {
	at := slices.IndexFunc(s.Jobs, func(j Job) bool { return j.ID() == id })
	if at < 0 {
		return Job{}, false
	}
	return s.Jobs[at], true
}

// NodesOf gives the nodes in the hostlist of a job, in node order. A host
// that is not in the node list is not given.
func (s Snapshot) NodesOf(jobID string) ([]Node, error) {
	h, ok := s.hosts[jobID]
	if !ok {
		return nil, fmt.Errorf("job %s: not in the job list", jobID)
	}
	if h.err != nil {
		return nil, h.err
	}
	var out []Node
	for _, n := range s.Nodes {
		if slices.Contains(h.hosts, n.Name) {
			out = append(out, n)
		}
	}
	return out, nil
}

// JobsOn gives the jobs whose hostlist holds the node, in all states, ended
// jobs included: the rule of a Scope. Each job with a bad hostlist gives one
// error and is not in the list.
func (s Snapshot) JobsOn(node string) ([]Job, []error) {
	return s.jobsOn(node, func(Job) bool { return true })
}

// RunningOn gives the running or completing jobs whose hostlist holds the
// node: the jobs that a Drain lets finish. Each of these jobs with a bad
// hostlist gives one error and is not in the list.
func (s Snapshot) RunningOn(node string) ([]Job, []error) {
	return s.jobsOn(node, func(j Job) bool {
		c := j.State.Class()
		return c == JobRunning || c == JobCompleting
	})
}

func (s Snapshot) jobsOn(node string, keep func(Job) bool) ([]Job, []error) {
	var on []Job
	var problems []error
	for _, j := range s.Jobs {
		if !keep(j) {
			continue
		}
		h := s.hosts[j.ID()]
		if h.err != nil {
			problems = append(problems, h.err)
			continue
		}
		if slices.Contains(h.hosts, node) {
			on = append(on, j)
		}
	}
	return on, problems
}

// TimeLimitOf gives the time limit that applies to a job. A job with no limit
// of its own that can still run out gets the limit of its partition.
func (s Snapshot) TimeLimitOf(j Job) (TimeLimit, error) {
	if j.HasOwnTimeLimit() || !j.State.CanRunOut() {
		return j.TimeLimit, nil
	}
	p, ok := s.partitions[j.Partition]
	if !ok {
		return TimeLimit{}, fmt.Errorf("job %s: partition %q is not in the partition list", j.ID(), j.Partition)
	}
	return p.JobTimeLimit(), nil
}
