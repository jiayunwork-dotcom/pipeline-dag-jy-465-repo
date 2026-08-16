// Command pipeline-dag parses a CI pipeline DSL and prints an execution plan
// (topological order plus parallel levels). See README.md for usage.
package main

import (
	"fmt"
	"os"

	"pipeline-dag/internal/dag"
	"pipeline-dag/internal/dsl"
	"pipeline-dag/internal/scheduler"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: pipeline-dag <pipeline.txt>")
	fmt.Fprintln(os.Stderr, "  prints the topological order and parallel execution levels")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	p, err := dsl.ParseString(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	d := dag.New(p)
	order, err := d.TopoSort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	plan, err := scheduler.Schedule(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if err := plan.Verify(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("jobs: %d\n", plan.TotalJobs())
	fmt.Println("linear order:")
	for i, name := range order {
		fmt.Printf("  %d. %s\n", i+1, name)
	}
	fmt.Println("execution levels:")
	for i, lvl := range plan.Levels {
		fmt.Printf("  wave %d: %v\n", i, lvl)
	}
}
