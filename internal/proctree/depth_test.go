package proctree

import "testing"

func TestFilterDepthZeroIsUnlimited(t *testing.T) {
	procs := []Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "node child"},
	}
	roots := Filter(BuildForest(procs), "node", 0)
	if len(roots) != 1 || len(roots[0].Children) != 1 {
		t.Fatalf("expected full matching branch, got %+v", roots)
	}
	if len(roots[0].Children[0].Children) != 1 {
		t.Fatalf("depth zero should include grandchild")
	}
}
