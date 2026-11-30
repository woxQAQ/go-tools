package main_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type cliFixture struct {
	binary string
	root   string
}

func buildCLI(t *testing.T) cliFixture {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "loong")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
	return cliFixture{binary: binary, root: t.TempDir()}
}

func (cli cliFixture) run(t *testing.T, wantCode int, args ...string) (string, string) {
	t.Helper()
	cmd := exec.Command(cli.binary, args...)
	cmd.Dir = cli.root
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatal(err)
		}
		code = exit.ExitCode()
	}
	if code != wantCode {
		t.Fatalf("args %v: exit = %d, want %d; stderr: %s", args, code, wantCode, &stderr)
	}
	return stdout.String(), stderr.String()
}

func TestCLIOutputFormats(t *testing.T) {
	cli := buildCLI(t)
	files := map[string]string{
		"a,quoted.go": "package sample\nfunc First(a, b, c, d int, rest ...string) {}\n",
		"z.go":        "package sample\ntype Service struct{}\nfunc (*Service) Update(a, b, c, d, e int) {}\nvar callback = func(a, b, c, d, e bool) {\n\tif a || b || c || d || e {}\n}\n",
		"empty.go":    "package sample\nfunc Small(a int) {}\n",
		"broken.go":   "package sample\nfunc Broken(\n",
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(cli.root, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := cli.run
	wantJSON := `[
		{"path":"a,quoted.go","line":2,"column":1,"kind":"parameters","count":5,"max":4,"name":"First","params":"(a, b, c, d int, rest ...string)"},
		{"path":"z.go","line":3,"column":1,"kind":"parameters","count":5,"max":4,"name":"(*Service).Update","params":"(a, b, c, d, e int)"},
		{"path":"z.go","line":4,"column":16,"kind":"parameters","count":5,"max":4,"name":"<anonymous>","params":"(a, b, c, d, e bool)"},
		{"path":"z.go","line":5,"column":5,"kind":"condition","count":5,"max":4}
	]`
	t.Run("json sorted flat records", func(t *testing.T) {
		out, stderr := run(t, 1, "-output", "json", "-group-depth", "3", "z.go", "a,quoted.go", "z.go")
		if stderr != "" {
			t.Fatalf("unexpected stderr: %s", stderr)
		}
		var got, want any
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, out)
		}
		if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("JSON = %s, want %s", out, wantJSON)
		}
	})
	t.Run("csv escaping and record order", func(t *testing.T) {
		out, stderr := run(t, 1, "-output", "csv", "z.go", "a,quoted.go")
		if stderr != "" {
			t.Fatalf("unexpected stderr: %s", stderr)
		}
		rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
		if err != nil {
			t.Fatalf("invalid CSV: %v\n%s", err, out)
		}
		want := [][]string{
			{"path", "line", "column", "kind", "count", "max", "name", "params"},
			{"a,quoted.go", "2", "1", "parameters", "5", "4", "First", "(a, b, c, d int, rest ...string)"},
			{"z.go", "3", "1", "parameters", "5", "4", "(*Service).Update", "(a, b, c, d, e int)"},
			{"z.go", "4", "16", "parameters", "5", "4", "<anonymous>", "(a, b, c, d, e bool)"},
			{"z.go", "5", "5", "condition", "5", "4", "", ""},
		}
		if !reflect.DeepEqual(rows, want) {
			t.Fatalf("CSV records = %#v, want %#v", rows, want)
		}
	})
	for _, format := range []string{
		"json",
		"csv",
	} {
		t.Run(format+" empty results", func(t *testing.T) {
			out, stderr := run(t, 0, "-output", format, "empty.go")
			want := "[]\n"
			if format == "csv" {
				want = "path,line,column,kind,count,max,name,params\n"
			}
			if out != want || stderr != "" {
				t.Fatalf("stdout = %q, stderr = %q; want %q and empty stderr", out, stderr, want)
			}
		})
		t.Run(format+" scan errors preserve valid output", func(t *testing.T) {
			out, stderr := run(t, 2, "-output", format, "broken.go", "a,quoted.go")
			if !strings.Contains(stderr, "broken.go") {
				t.Fatalf("missing syntax error: %s", stderr)
			}
			if format == "json" {
				var records []json.RawMessage
				if err := json.Unmarshal([]byte(out), &records); err != nil || len(records) != 1 {
					t.Fatalf("expected one valid JSON record: %v\n%s", err, out)
				}
			} else {
				rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
				if err != nil || len(rows) != 2 {
					t.Fatalf("expected CSV header and one record: %v\n%s", err, out)
				}
			}
		})
	}
	t.Run("text remains default", func(t *testing.T) {
		out, stderr := run(t, 1, "a,quoted.go")
		want := ". (1 finding)\n  a,quoted.go:2:1: First(a, b, c, d int, rest ...string) has 5 parameters (max 4)\n"
		if out != want || stderr != "" {
			t.Fatalf("stdout = %q, stderr = %q; want %q and empty stderr", out, stderr, want)
		}
		explicit, _ := run(t, 1, "-output", "text", "a,quoted.go")
		if explicit != want {
			t.Fatalf("explicit text = %q, want %q", explicit, want)
		}
	})
	t.Run("reject invalid format before scanning", func(t *testing.T) {
		out, stderr := run(t, 2, "-output", "xml", "missing.go")
		if out != "" || !strings.Contains(stderr, "-output") || strings.Contains(stderr, "missing.go") {
			t.Fatalf("stdout = %q, stderr = %q", out, stderr)
		}
	})
	for _, format := range []string{
		"text",
		"json",
		"csv",
	} {
		t.Run(format+" output failure", func(t *testing.T) {
			full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
			if err != nil {
				t.Skip("/dev/full unavailable")
			}
			defer full.Close()
			cmd := exec.Command(cli.binary, "-output", format, "a,quoted.go")
			cmd.Dir = cli.root
			cmd.Stdout = full
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err = cmd.Run()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 2 || !strings.Contains(stderr.String(), "write output") {
				t.Fatalf("expected output error and exit 2; got %v, stderr: %s", err, &stderr)
			}
		})
	}
}
