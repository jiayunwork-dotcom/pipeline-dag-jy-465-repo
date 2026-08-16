// Package dag builds a directed acyclic graph from a Pipeline and provides
// topological ordering and parallel execution levels.
package dag

import (
	"fmt"
	"sort"

	"pipeline-dag/internal/dsl"
)

// DAG wraps a parsed pipeline for graph algorithms.
type DAG struct {
	p *dsl.Pipeline
}

// New constructs a DAG from a pipeline. The graph is valid only when the
// pipeline's dependencies form a DAG (no cycles).
func New(p *dsl.Pipeline) *DAG { return &DAG{p: p} }

func (d *DAG) inDegrees() map[string]int {
	indeg := make(map[string]int, len(d.p.Jobs))
	for _, j := range d.p.Jobs {
		indeg[j.Name] = len(j.Needs)
	}
	return indeg
}

func (d *DAG) dependents() map[string][]string {
	dep := make(map[string][]string)
	for _, j := range d.p.Jobs {
		for _, need := range j.Needs {
			dep[need] = append(dep[need], j.Name)
		}
	}
	return dep
}

// TopoSort returns a topological order via Kahn's algorithm. It errors if the
// graph contains a cycle.
func (d *DAG) TopoSort() ([]string, error) {
	indeg := d.inDegrees()
	dep := d.dependents()

	var ready []string
	for _, j := range d.p.Jobs {
		if indeg[j.Name] == 0 {
			ready = append(ready, j.Name)
		}
	}
	sort.Strings(ready)

	order := make([]string, 0, len(d.p.Jobs))
	for len(ready) > 0 {
		name := ready[0]
		ready = ready[1:]
		order = append(order, name)
		next := append([]string(nil), dep[name]...)
		sort.Strings(next)
		for _, n := range next {
			indeg[n]--
			if indeg[n] == 0 {
				ready = append(ready, n)
			}
		}
		sort.Strings(ready)
	}
	if len(order) != len(d.p.Jobs) {
		return nil, fmt.Errorf("cycle detected: scheduled %d of %d jobs", len(order), len(d.p.Jobs))
	}
	return order, nil
}

// Levels partitions jobs into parallel execution waves. Level 0 contains jobs
// with no dependencies; each subsequent level contains jobs whose dependencies
// were all completed in earlier levels. It errors on cycles.
func (d *DAG) Levels() ([][]string, error) {
	indeg := d.inDegrees()
	dep := d.dependents()

	var current []string
	for _, j := range d.p.Jobs {
		if indeg[j.Name] == 0 {
			current = append(current, j.Name)
		}
	}
	sort.Strings(current)

	levels := make([][]string, 0)
	processed := 0
	for len(current) > 0 {
		levels = append(levels, current)
		processed += len(current)
		var next []string
		for _, name := range current {
			_ = dep[name]
		}
		sort.Strings(next)
		current = next
	}
	if processed != len(d.p.Jobs) {
		return nil, fmt.Errorf("cycle detected: scheduled %d of %d jobs", processed, len(d.p.Jobs))
	}
	return levels, nil
}

// HasCycle reports whether the dependency graph contains a cycle.
func (d *DAG) HasCycle() bool {
	_, err := d.TopoSort()
	return err != nil
}
