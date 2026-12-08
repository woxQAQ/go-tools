# go-tools

Small, focused [Go tool](https://go.dev/doc/modules/managing-dependencies#tool) utilities that keep Go codebases readable. Each tool does one job, works on plain `go/ast`, and slots into existing workflows via the `go tool` command — no config files, no daemon.

## Tools

| Tool | Purpose |
|------|---------|
| [`funclen`](cmd/funclen) | Flags functions and methods that exceed a physical line limit |
| [`loong`](cmd/loong) | Flags conditions with too many logical terms and functions with too many parameters |
| [`structfmt`](cmd/structfmt) | Formats Go literals, struct fields and statement blocks |

All tools parse Go syntax without loading type information. `funclen` and `loong` walk directories and skip nested hidden directories, `vendor`, `testdata`, and generated Go files. `structfmt` takes file paths.

## Requirements

- Go 1.24 or later (for the `go tool` directive)

## Installation

Add the tools you need to your project as tool dependencies:

```sh
go get -tool github.com/woxQAQ/go-tools/cmd/funclen@latest
go get -tool github.com/woxQAQ/go-tools/cmd/loong@latest
go get -tool github.com/woxQAQ/go-tools/cmd/structfmt@latest
```

Then run them from your module root:

```sh
go tool funclen .
go tool loong .
go tool structfmt -w main.go
```

> [!TIP]
> Wire the commands into a [`justfile`](https://github.com/casey/just) or Makefile target so `just check` and `just fmt` stay one keystroke away.

## Usage

### funclen

Checks named functions and methods (`FuncDecl` with a body) against a physical line limit. By default, it scans the current directory.

- `-max-lines` defaults to 80. It counts physical lines from the `func` declaration through its closing `}`, including blank lines and comments inside the function (doc comments above `func` are excluded). Anonymous function literals and bodyless declarations are not checked.

```sh
# Check files or directories with the default 80-line limit
go tool funclen .

# Allow up to 100 lines and skip test files
go tool funclen -max-lines 100 -ignore '*_test.go' ./internal

# Emit flat JSON records
go tool funclen -output json .
```

Text output groups findings by path prefix. Set `-group-depth 0` for flat text. JSON and CSV always sort records by path, line, and column. Each record carries `path`, `line`, `column`, `end_line`, `name`, `lines`, and `max`.

The command exits with `0` when there are no findings, `1` when checks report findings, and `2` for usage, scan, or output errors.

### loong

Runs both checks on each file. By default, it scans the current directory.

- `-max-terms` defaults to 4. It limits the number of logical terms in `if`, `for`, and tagless `switch` case conditions. Operands joined by `&&` or `||` count separately. Parentheses, negation, and line breaks leave the count unchanged.
- `-max-params` defaults to 4. It limits the number of parameters in function and method declarations and function literals. Grouped names count individually and a variadic parameter counts once.

```sh
# Check files or directories with the default limits
go tool loong .

# Allow up to 6 logical terms and 7 parameters
go tool loong -max-terms 6 -max-params 7 ./internal

# Emit flat JSON records and ignore matching files or directories
go tool loong -output json -ignore '*.pb.go' -ignore gen .
```

Text output groups findings by path prefix. Set `-group-depth 0` for flat text. JSON and CSV always sort records by path, line, and column. Each record carries `kind` (`condition` or `parameters`), `count`, and `max`. Parameter findings also carry `name` and `params`.

The command exits with `0` when there are no findings, `1` when checks report findings, and `2` for usage, scan, or output errors.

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
