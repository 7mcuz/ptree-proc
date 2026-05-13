package proctree

import "testing"

func TestParseStatHandlesSpaces(t *testing.T) {
	line := "42 (node worker) S 7 42 42 0 -1 4194560 100 0 0 0 1 2 0 0 20 0 1 0 123 456 789\n"
	proc, err := ParseStat(42, line)
	if err != nil {
		t.Fatalf("ParseStat: %v", err)
	}
	if proc.Name != "node worker" || proc.PPID != 7 || proc.State != "S" {
		t.Fatalf("unexpected process: %+v", proc)
	}
}

func TestFilterKeepsAncestors(t *testing.T) {
	procs := []Process{
		{PID: 1, PPID: 0, Name: "init", State: "S"},
		{PID: 2, PPID: 1, Name: "node", State: "S"},
		{PID: 3, PPID: 2, Name: "node child", State: "R"},
		{PID: 4, PPID: 1, Name: "shell", State: "S"},
	}
	roots := Filter(BuildForest(procs), "node", 3)
	if len(roots) != 1 || roots[0].PID != 1 {
		t.Fatalf("expected init root, got %+v", roots)
	}
	if len(roots[0].Children) != 1 || roots[0].Children[0].PID != 2 {
		t.Fatalf("expected node child branch, got %+v", roots[0].Children)
	}
	if len(roots[0].Children[0].Children) != 1 || roots[0].Children[0].Children[0].PID != 3 {
		t.Fatalf("expected descendant match, got %+v", roots[0].Children[0].Children)
	}
}

func TestFilterRespectsDepth(t *testing.T) {
	procs := []Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "node child"},
	}
	roots := Filter(BuildForest(procs), "node", 1)
	if len(roots) != 1 || len(roots[0].Children) != 1 {
		t.Fatalf("expected match at depth one, got %+v", roots)
	}
	if len(roots[0].Children[0].Children) != 0 {
		t.Fatalf("depth limit was not applied")
	}
}
