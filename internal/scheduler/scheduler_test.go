package scheduler

import (
	"testing"

	"pipeline-dag/internal/dsl"
)

func TestScheduleValid(t *testing.T) {
	p, err := dsl.ParseString("job a\njob b needs a\njob c needs a b\n")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	plan, err := Schedule(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if plan.TotalJobs() != 3 {
		t.Fatalf("expected 3 jobs, got %d", plan.TotalJobs())
	}
	if err := plan.Verify(); err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
}

func TestScheduleCycle(t *testing.T) {
	p, err := dsl.ParseString("job a needs b\njob b needs a\n")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if _, err := Schedule(p); err == nil {
		t.Fatal("expected Schedule to error on cycle")
	}
}
