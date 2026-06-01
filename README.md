# ptree-proc

`ptree` is a small procfs reader and process-tree renderer. It is intended for
systems work where a filtered view of parent-child relationships is more useful
than a flat process list.

## Quick start

Install from the module path or run it directly from a checkout:

    go install github.com/7mcuz/ptree-proc@latest
    ptree --name node --depth 3

The default root is `/proc`; use `--root` to inspect a mounted procfs snapshot.
A typical filtered result looks like this:

    $ ptree --name node --depth 2
    1 systemd [S]
      812 node [S]
        1210 node [S]
        1212 node [S]

## How the tree is formed

The reader scans numeric directories under the selected procfs root and parses
each `stat` file. The command name is taken from the parenthesised `comm`
field, which may contain spaces and parentheses; parsing therefore locates the
closing parenthesis from the right. Parent PID, state, and PID are retained.

Nodes are linked by `PPID`. A process whose parent is absent from the scan, or
whose parent is itself, becomes a root. Siblings are ordered by PID so output
is stable across runs.

## Filtering semantics

Name matching is case-insensitive and substring based. A node is kept when it
matches or when any descendant matches; ancestors are preserved to show the
path from a root to each match. The depth value is inclusive, with depth zero
meaning no limit.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--name` | empty | case-insensitive substring on process name |
| `--depth` | `3` | maximum display depth; `0` is unlimited |
| `--root` | `/proc` | procfs mount point |
| `--json` | `false` | emit a nested JSON tree instead of text |

The process exits with status 1 when the procfs root cannot be read or the
arguments are invalid. An empty result is reported on standard error and is
not treated as a failure.

## JSON output

`--json` uses the standard library encoder and preserves the same filtered
forest:

    $ ptree --name node --depth 1 --json
    [
      {
        "pid": 1,
        "ppid": 0,
        "name": "systemd",
        "state": "S",
        "children": [
          {
            "pid": 812,
            "ppid": 1,
            "name": "node",
            "state": "S"
          }
        ]
      }
    ]

## Development and tests

The implementation uses only the Go standard library. Run the checks with:

    go test ./...
    go vet ./...
    gofmt -l .

Tests cover stat parsing with spaces in the command name, ancestor retention,
and inclusive depth limits.

## Limitations and license

This is a Linux procfs tool. Non-Linux hosts need a compatible mounted snapshot.
Processes that disappear between directory listing and file reading are skipped.
Released under the MIT license; see `LICENSE`.
