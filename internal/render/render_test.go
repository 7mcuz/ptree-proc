package render

import (
	"strings"
	"testing"

	"github.com/7mcuz/ptree-proc/internal/proctree"
)

func TestLinesIndentChildren(t *testing.T) {
	root := &proctree.Node{Process: proctree.Process{PID: 1, Name: "init", State: "S"}}
	child := &proctree.Node{Process: proctree.Process{PID: 2, Name: "node", State: "R"}}
	root.Children = []*proctree.Node{child}
	lines := Lines([]*proctree.Node{root}, Options{Depth: 3})
	if len(lines) != 2 {
		t.Fatalf("expected two lines, got %d", len(lines))
	}
	if lines[0] != "1 init [S]" {
		t.Fatalf("unexpected root line: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  2 node [R]") {
		t.Fatalf("unexpected child line: %q", lines[1])
	}
}

func TestLinesHonoursDepth(t *testing.T) {
	root := &proctree.Node{Process: proctree.Process{PID: 1, Name: "init", State: "S"}}
	child := &proctree.Node{Process: proctree.Process{PID: 2, Name: "node", State: "S"}}
	root.Children = []*proctree.Node{child}
	lines := Lines([]*proctree.Node{root}, Options{Depth: 0})
	if len(lines) != 2 {
		t.Fatalf("unlimited depth should include child, got %d lines", len(lines))
	}
}
