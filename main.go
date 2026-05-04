package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/7mcuz/ptree-proc/internal/proctree"
	"github.com/7mcuz/ptree-proc/internal/render"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ptree:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("ptree", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	name := fs.String("name", "", "case-insensitive substring match on process name")
	depth := fs.Int("depth", 3, "maximum display depth; 0 means unlimited")
	root := fs.String("root", "/proc", "procfs mount point")
	asJSON := fs.Bool("json", false, "emit a nested JSON tree")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *depth < 0 {
		return fmt.Errorf("depth must be zero or greater")
	}
	procs, err := proctree.Read(*root)
	if err != nil {
		return err
	}
	forest := proctree.Filter(proctree.BuildForest(procs), *name, *depth)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(forest)
	}
	lines := render.Lines(forest, render.Options{Depth: *depth})
	if len(lines) == 0 {
		fmt.Fprintln(os.Stderr, "no matching processes")
		return nil
	}
	fmt.Println(strings.Join(lines, "\n"))
	return nil
}
