// Command loong reports Go conditions and parameter lists that exceed length limits.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/woxQAQ/go-tools/internal/check"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("loong", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var limits limits
	flags.IntVar(&limits.terms, "max-terms", 4, "maximum logical terms per condition")
	flags.IntVar(&limits.params, "max-params", 4, "maximum parameters per function")
	depth := flags.Int("group-depth", 1, "path prefix depth for text output (0 for flat output)")
	output := flags.String("output", "text", "output format: text, json, or csv")
	var ignored check.IgnoreRules
	flags.Func("ignore", "ignore a path or glob relative to the working directory (repeatable)", ignored.Add)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: loong [flags] [FILE_OR_DIR ...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if limits.terms < 1 {
		fmt.Fprintln(stderr, "loong: -max-terms must be at least 1")
		return 2
	}
	if limits.params < 0 {
		fmt.Fprintln(stderr, "loong: -max-params must be at least 0")
		return 2
	}
	if *depth < 0 {
		fmt.Fprintln(stderr, "loong: -group-depth must be at least 0")
		return 2
	}
	if *output != "text" && *output != "json" && *output != "csv" {
		fmt.Fprintln(stderr, "loong: -output must be text, json, or csv")
		return 2
	}
	paths := flags.Args()
	if len(paths) == 0 {
		paths = []string{"."}
	}

	failed := false
	reportError := func(err error) {
		fmt.Fprintf(stderr, "loong: %v\n", err)
		failed = true
	}
	findings := make([]finding, 0)
	check.Walk(paths, ignored, func(path, displayPath string) {
		findings = append(findings, checkFile(path, displayPath, limits, reportError)...)
	}, reportError)
	if err := writeFindings(stdout, findings, *depth, *output); err != nil {
		reportError(fmt.Errorf("write output: %w", err))
	}
	if failed {
		return 2
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}
