# go-tools

Small, focused [Go tool](https://go.dev/doc/modules/managing-dependencies#tool) utilities that keep Go codebases readable. Each tool does one job, works on plain `go/ast`, and slots into existing workflows via the `go tool` command — no config files, no daemon.

## Tools

| Tool | Purpose |
|------|---------|
| [`longcond`](cmd/longcond) | Flags conditions with too many logical terms |
| [`longfunc`](cmd/longfunc) | Flags functions with too many parameters |
| [`structfmt`](cmd/structfmt) | Formats Go literals, struct fields and statement blocks |

All tools parse Go syntax without loading type information. `longcond` and `longfunc` walk directories and skip hidden directories, `vendor`, and `testdata`. `structfmt` takes file paths.

## Requirements

- Go 1.24 or later (for the `go tool` directive)

## Installation

Add the tools you need to your project as tool dependencies:

```sh
go get -tool github.com/woxQAQ/tools/cmd/longcond@latest
go get -tool github.com/woxQAQ/tools/cmd/longfunc@latest
go get -tool github.com/woxQAQ/go-tools/cmd/structfmt@latest
```

Then run them from your module root:

```sh
go tool longcond .
go tool longfunc .
go tool structfmt -w main.go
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

Applies layout rules to Go source, then runs gofmt.

- Struct and map literals use one keyed entry per line, with a trailing comma.
- Flat array and slice literals with explicit types use one line when the literal and its indentation fit within 100 columns. Long arrays of numeric literals pack several values per line. Other long arrays, indexed arrays, and arrays containing nested composite or function literals use one element per line.
- Struct types use one field declaration per line. `-split-fields` also splits grouped declarations such as `X, Y int`, preserving tags.
- Function bodies and control-flow blocks use one statement per line.

```sh
# Print formatted result to stdout
go tool structfmt main.go

# Format in place with field splitting
go tool structfmt -split-fields -w main.go
```

> [!NOTE]
> Array reflow keeps comments and blank lines. Empty constructs and positional literals without an explicit array or slice type use standard gofmt layout. Run structfmt before `gofumpt` or `golangci-lint fmt` to apply their additional formatting rules.
