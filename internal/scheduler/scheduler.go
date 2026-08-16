// Package scheduler turns a DAG into an execution plan (parallel levels) and
// validates that each level is internally dependency-free.
package scheduler

import (
	"fmt"

	"pipeline-dag/internal/dag"
	"pipeline-dag/internal/dsl"
)

// Plan is an ordered set of parallel execution waves plus the source pipeline
// used for dependency lookups.
type Plan struct {
	Levels [][]string
	p      *dsl.Pipeline
}

// Schedule computes the parallel execution plan for a pipeline. It returns an
// error if the pipeline contains a dependency cycle.
func Schedule(p *dsl.Pipeline) (*Plan, error) {
	d := dag.New(p)
	levels, err := d.Levels()
	if err != nil {
		return nil, err
	}
	return &Plan{Levels: levels, p: p}, nil
}

// TotalJobs returns the number of jobs across all levels.
func (pl *Plan) TotalJobs() int {
	n := 0
	for _, lvl := range pl.Levels {
		n += len(lvl)
	}
	return n
}

// Verify ensures no job in a level depends on another job in the same level.
// A valid plan always satisfies this; it is a defensive sanity check.
func (pl *Plan) Verify() error {
	for i, lvl := range pl.Levels {
		inLevel := make(map[string]bool, len(lvl))
		for _, name := range lvl {
			inLevel[name] = true
		}
		for _, name := range lvl {
			job, ok := pl.p.Get(name)
			if !ok {
				continue
			}
			for _, need := range job.Needs {
				if inLevel[need] {
					return fmt.Errorf("level %d: %q depends on sibling %q", i, name, need)
				}
			}
		}
	}
	return nil
}
