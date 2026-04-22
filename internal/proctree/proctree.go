package proctree

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Process is one row read from a procfs stat file.
type Process struct {
	PID   int    `json:"pid"`
	PPID  int    `json:"ppid"`
	Name  string `json:"name"`
	State string `json:"state"`
}

// Node is a process with its direct children.
type Node struct {
	Process
	Children []*Node `json:"children,omitempty"`
}

// Read scans root for numeric PID directories and parses their stat files.
func Read(root string) ([]Process, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read proc root: %w", err)
	}
	procs := make([]Process, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		proc, err := readOne(filepath.Join(root, entry.Name()), pid)
		if err != nil {
			continue
		}
		procs = append(procs, proc)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func readOne(dir string, pid int) (Process, error) {
	data, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return Process{}, err
	}
	return ParseStat(pid, string(data))
}

// ParseStat parses one procfs stat line. The comm field may contain spaces
// and parentheses, so the closing parenthesis is located from the right.
func ParseStat(pid int, line string) (Process, error) {
	open := strings.IndexByte(line, '(')
	close := strings.LastIndexByte(line, ')')
	if open < 0 || close <= open {
		return Process{}, fmt.Errorf("malformed stat for %d", pid)
	}
	rest := strings.Fields(line[close+1:])
	if len(rest) < 2 {
		return Process{}, fmt.Errorf("short stat for %d", pid)
	}
	ppid, err := strconv.Atoi(rest[1])
	if err != nil {
		return Process{}, fmt.Errorf("ppid for %d: %w", pid, err)
	}
	return Process{PID: pid, PPID: ppid, Name: line[open+1 : close], State: rest[0]}, nil
}

// BuildForest links processes by PPID and sorts siblings by PID.
func BuildForest(procs []Process) []*Node {
	nodes := make(map[int]*Node, len(procs))
	for _, proc := range procs {
		nodes[proc.PID] = &Node{Process: proc}
	}
	roots := make([]*Node, 0)
	for _, proc := range procs {
		node := nodes[proc.PID]
		parent, ok := nodes[proc.PPID]
		if !ok || proc.PPID == 0 || proc.PPID == proc.PID {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	sortTree(roots)
	return roots
}

func sortTree(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].PID < nodes[j].PID })
	for _, node := range nodes {
		sortTree(node.Children)
	}
}

// Filter keeps nodes whose name contains match and any ancestors needed to
// reach them. maxDepth is inclusive; zero disables the depth limit.
func Filter(roots []*Node, match string, maxDepth int) []*Node {
	needle := strings.ToLower(match)
	out := make([]*Node, 0, len(roots))
	for _, root := range roots {
		if kept := filterNode(root, needle, 0, maxDepth); kept != nil {
			out = append(out, kept)
		}
	}
	return out
}

func filterNode(node *Node, needle string, depth, maxDepth int) *Node {
	if maxDepth > 0 && depth > maxDepth {
		return nil
	}
	children := make([]*Node, 0, len(node.Children))
	for _, child := range node.Children {
		if kept := filterNode(child, needle, depth+1, maxDepth); kept != nil {
			children = append(children, kept)
		}
	}
	matches := needle == "" || strings.Contains(strings.ToLower(node.Name), needle)
	if !matches && len(children) == 0 {
		return nil
	}
	copyNode := *node
	copyNode.Children = children
	return &copyNode
}
