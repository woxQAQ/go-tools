# go-tools

Small, focused [Go tool](https://go.dev/doc/modules/managing-dependencies#tool) utilities that keep Go codebases readable. Each tool does one job, works on plain `go/ast`, and slots into existing workflows via the `go tool` command — no config files, no daemon.

## Tools

| Tool | Purpose |
|------|---------|
| [`longcond`](cmd/longcond) | Flags conditions with too many logical terms |
| [`longfunc`](cmd/longfunc) | Flags functions with too many parameters |
| [`structfmt`](cmd/structfmt) | Expands braced sequences, then applies gofmt |

All tools share the same philosophy: parse only, never load type information, and skip hidden directories, `vendor`, and `testdata`.

## Requirements

- Go 1.24 or later (for the `go tool` directive)

## Installation

Add the tools you need to your project as tool dependencies:

```sh
go get -tool github.com/woxQAQ/tools/cmd/longcond@latest
go get -tool github.com/woxQAQ/tools/cmd/longfunc@latest
go get -tool github.com/woxQAQ/tools/cmd/structfmt@latest
```

Then run them from your module root:

```sh
go tool longcond .
go tool longfunc .
go tool structfmt -w .
```

> [!TIP]
> Wire the commands into a [`justfile`](https://github.com/casey/just) or Makefile target so `just check` and `just fmt` stay one keystroke away.

## Usage

### longcond

Reports `if`, `for`, and unlabeled `switch` case conditions that exceed a term limit. Every operand joined by `&&` or `||` counts as one term; parentheses, negation, and line breaks don't affect the count.

```sh
# Report conditions with more than 4 terms (default)
go tool longcond .

# Allow up to 6 terms
go tool longcond -max 6 ./internal/...
```

```
pool.go:42:13: condition has 6 terms (max 4)
```

Exit codes: `0` pass, `1` long conditions found, `2` usage or scan error.

### longfunc

Reports functions and function literals whose parameter count meets or exceeds a threshold. Supports text (grouped by path prefix), JSON, and CSV output, plus repeatable `-ignore` patterns.

```sh
# Text output, functions with 5+ parameters (default)
go tool longfunc .

# Flat JSON records
go tool longfunc -output json .

# CSV with a lower threshold, ignoring generated code
go tool longfunc -min 3 -output csv -ignore "*.pb.go" -ignore gen .
```

Text output is grouped by directory prefix (`-group-depth` controls the depth); JSON and CSV emit flat records sorted by path, line, and column.

### structfmt

Expands the contents of braced sequences and hands the result to gofmt:

- Struct and map literals: one keyed entry per line, trailing comma added.
- Array/slice literals (explicit types only, indexed elements supported): one element per line.
- Struct type declarations: one field per line, tags and embedded fields preserved. Grouped declarations like `X, Y int` are kept by default; `-split-fields` expands them.
- Function declarations, function literals, and control-flow blocks: one statement per line.

```sh
# Print formatted result to stdout
go tool structfmt main.go

# Format in place with field splitting
go tool structfmt -split-fields -w main.go
```

> [!NOTE]
> Comments, strings, and expression contents are preserved. Empty blocks and literals with positional entries (including elided-type slice literals) fall back to standard gofmt layout. Run structfmt *before* `gofumpt`/`golangci-lint fmt` so the final pass normalizes imports and formatting.
