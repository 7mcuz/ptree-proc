package render

import (
	"fmt"
	"strings"

	"github.com/7mcuz/ptree-proc/internal/proctree"
)

// Options controls tree rendering.
type Options struct {
	Depth int
}

// Lines returns one indented line per visible node.
func Lines(roots []*proctree.Node, opt Options) []string {
	lines := make([]string, 0)
	for _, root := range roots {
		walk(root, 0, opt, &lines)
	}
	return lines
}

func walk(node *proctree.Node, level int, opt Options, lines *[]string) {
	if opt.Depth > 0 && level > opt.Depth {
		return
	}
	*lines = append(*lines, fmt.Sprintf("%s%d %s [%s]", strings.Repeat("  ", level), node.PID, node.Name, node.State))
	for _, child := range node.Children {
		walk(child, level+1, opt, lines)
	}
}
