// Package dsl parses a small pipeline description language into a Pipeline of
// jobs with dependencies.
//
// Grammar (one job per line, # starts a comment):
//
//	job <name> [needs <dep> <dep> ...]
//	job <name>                         # no dependencies
package dsl

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Job is a single pipeline step and its dependencies.
type Job struct {
	Name  string
	Needs []string
}

// Pipeline is a set of jobs indexed by name.
type Pipeline struct {
	Jobs    []*Job
	byName  map[string]*Job
}

// ErrDuplicateJob indicates the same job name was declared twice.
var ErrDuplicateJob = errors.New("dsl: duplicate job name")

// ErrUnknownDependency indicates a `needs` referenced an undefined job.
var ErrUnknownDependency = errors.New("dsl: unknown dependency")

// ErrSelfDependency indicates a job depends on itself.
var ErrSelfDependency = errors.New("dsl: job depends on itself")

// ParseString parses a pipeline from a string.
func ParseString(s string) (*Pipeline, error) {
	return Parse(strings.NewReader(s))
}

// Parse parses a pipeline from a reader.
func Parse(r io.Reader) (*Pipeline, error) {
	p := &Pipeline{byName: make(map[string]*Job)}
	sc := bufio.NewScanner(r)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		job, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if _, dup := p.byName[job.Name]; dup {
			return nil, fmt.Errorf("line %d: %w: %q", lineNo, ErrDuplicateJob, job.Name)
		}
		p.byName[job.Name] = job
		p.Jobs = append(p.Jobs, job)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	// second pass: validate dependencies
	for _, job := range p.Jobs {
		for _, dep := range job.Needs {
			if dep == job.Name {
				return nil, fmt.Errorf("%w: %q", ErrSelfDependency, job.Name)
			}
			if _, ok := p.byName[dep]; !ok {
				return nil, fmt.Errorf("%w: %q needs %q", ErrUnknownDependency, job.Name, dep)
			}
		}
	}
	return p, nil
}

func parseLine(line string) (*Job, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 || fields[0] != "job" {
		return nil, fmt.Errorf("expected 'job', got %q", line)
	}
	if len(fields) == 1 {
		return nil, fmt.Errorf("missing job name in %q", line)
	}
	name := fields[1]
	job := &Job{Name: name}
	if len(fields) > 2 {
		if fields[2] != "needs" {
			return nil, fmt.Errorf("unexpected token %q after job name", fields[2])
		}
		if len(fields) == 3 {
			return nil, fmt.Errorf("'needs' requires at least one dependency")
		}
		job.Needs = append(job.Needs, fields[3:]...)
	}
	return job, nil
}

// Get returns the job by name and whether it exists.
func (p *Pipeline) Get(name string) (*Job, bool) {
	j, ok := p.byName[name]
	return j, ok
}
