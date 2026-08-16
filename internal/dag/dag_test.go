package dag

import (
	"testing"

	"pipeline-dag/internal/dsl"
)

func mustParse(t *testing.T, s string) *dsl.Pipeline {
	t.Helper()
	p, err := dsl.ParseString(s)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	return p
}

func TestTopoSort(t *testing.T) {
	p := mustParse(t, "job a\njob b needs a\njob c needs a b\n")
	d := New(p)
	order, err := d.TopoSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order) != 3 {
		t.Fatalf("expected 3 in order, got %v", order)
	}
	pos := make(map[string]int)
	for i, n := range order {
		pos[n] = i
	}
	if !(pos["a"] < pos["b"] && pos["b"] < pos["c"]) {
		t.Fatalf("order violates dependencies: %v", order)
	}
}

func TestCycleDetection(t *testing.T) {
	p := mustParse(t, "job a needs b\njob b needs a\n")
	d := New(p)
	if !d.HasCycle() {
		t.Fatal("expected HasCycle true")
	}
	if _, err := d.TopoSort(); err == nil {
		t.Fatal("expected TopoSort to error on cycle")
	}
}

func TestLevels(t *testing.T) {
	p := mustParse(t, "job compile\njob lint needs compile\njob test needs compile\njob build needs lint test\njob deploy needs build\n")
	d := New(p)
	levels, err := d.Levels()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// wave0: compile; wave1: lint,test; wave2: build; wave3: deploy
	if len(levels) != 4 {
		t.Fatalf("expected 4 levels, got %d: %v", len(levels), levels)
	}
	if len(levels[0]) != 1 || levels[0][0] != "compile" {
		t.Fatalf("wave0 should be [compile], got %v", levels[0])
	}
	if len(levels[3]) != 1 || levels[3][0] != "deploy" {
		t.Fatalf("wave3 should be [deploy], got %v", levels[3])
	}
}
