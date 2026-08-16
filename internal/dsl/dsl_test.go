package dsl

import (
	"errors"
	"testing"
)

func TestParse_Basic(t *testing.T) {
	p, err := ParseString("job a\njob b needs a\njob c needs a b\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.Jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(p.Jobs))
	}
	c, ok := p.Get("c")
	if !ok {
		t.Fatal("job c missing")
	}
	if len(c.Needs) != 2 || c.Needs[0] != "a" || c.Needs[1] != "b" {
		t.Fatalf("unexpected needs for c: %v", c.Needs)
	}
}

func TestParse_DuplicateJob(t *testing.T) {
	_, err := ParseString("job a\njob a needs b\n")
	if !errors.Is(err, ErrDuplicateJob) {
		t.Fatalf("expected ErrDuplicateJob, got %v", err)
	}
}

func TestParse_UnknownDependency(t *testing.T) {
	_, err := ParseString("job a needs z\n")
	if !errors.Is(err, ErrUnknownDependency) {
		t.Fatalf("expected ErrUnknownDependency, got %v", err)
	}
}

func TestParse_SelfDependency(t *testing.T) {
	_, err := ParseString("job a needs a\n")
	if !errors.Is(err, ErrSelfDependency) {
		t.Fatalf("expected ErrSelfDependency, got %v", err)
	}
}

func TestParse_Empty(t *testing.T) {
	p, err := ParseString("# only a comment\n\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p == nil || len(p.Jobs) != 0 {
		t.Fatalf("expected empty pipeline, got %+v", p)
	}
}

func TestParse_MissingName(t *testing.T) {
	_, err := ParseString("job\n")
	if err == nil {
		t.Fatal("expected error for missing job name")
	}
}

func TestParse_BadKeyword(t *testing.T) {
	_, err := ParseString("job a foo b\n")
	if err == nil {
		t.Fatal("expected error for unexpected token after job name")
	}
}
