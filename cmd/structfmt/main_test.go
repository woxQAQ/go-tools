package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestSplitFieldsCommand(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("testdata", "grouped.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "grouped.go")
	if err := os.WriteFile(file, source, 0o640); err != nil {
		t.Fatal(err)
	}
	invoke := func(args ...string) []byte {
		t.Helper()
		command := exec.Command("go", append([]string{
			"run",
			".",
		}, args...)...)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("formatter: %v: %s", err, output)
		}
		return output
	}
	formatted := invoke("-split-fields", file)
	preserved, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(source, preserved) {
		t.Fatal("stdout mode changed the input", err)
	}
	positions := token.NewFileSet()
	parsed, err := parser.ParseFile(positions, file, formatted, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(parsed, func(node ast.Node) bool {
		if structure, ok := node.(*ast.StructType); ok {
			for _, field := range structure.Fields.List {
				if len(field.Names) > 1 {
					t.Errorf("grouped field remains at %s", positions.Position(field.Pos()))
				}
			}
		}
		return true
	})
	for _, expected := range []string{
		"ID        string",
		"ScopeKind string",
		"ScopeID   string",
		"Key       string",
		"Hash      string",
		"Status    string",
		"Request   []byte `json:\"payload\"`",
		"Body      []byte `json:\"payload\"` // Encoded bytes.",
		"// Identity belongs to the request.",
		"/* before comma , */",
		"/* after comma */",
		"// Right is documented separately.",
		"map[string][]byte",
		"*Embedded",
		"func grouped(a, b int) (x, y int)",
	} {
		if !bytes.Contains(formatted, []byte(expected)) {
			t.Errorf("missing %q:\n%s", expected, formatted)
		}
	}
	invoke("-split-fields", "-w", file)
	written, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(formatted, written) {
		t.Fatal("stdout and write modes differ", err)
	}
	if second := invoke("-split-fields", file); !bytes.Equal(formatted, second) {
		t.Fatalf("split fields is not idempotent:\n%s", second)
	}
	command := exec.Command("go", "test", file)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("formatted declarations do not compile: %v: %s", err, output)
	}
}

// Exercise the complete tool on real files, including nested literals, arrays,
// slices, field declarations, statement blocks and comments. Repeated invocations must be stable.
func TestFormatterCommand(t *testing.T) {
	directory := t.TempDir()
	file := filepath.Join(directory, "input.go")
	source, err := os.ReadFile(filepath.Join("testdata", "input.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, source, 0o640); err != nil {
		t.Fatal(err)
	}
	original, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	invoke := func(path string) ([]byte, error) {
		command := exec.Command("go", "run", ".", "-w", path)
		return command.CombinedOutput()
	}
	if output, err := invoke(file); err != nil {
		t.Fatalf("formatter: %v: %s", err, output)
	}
	first, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), file, first, parser.ParseComments); err != nil {
		t.Fatal(err)
	}
	for _, field := range [][]byte{
		[]byte("\n\tX: 1,"),
		[]byte("\n\tY: 2,"),
		[]byte("\n\t\tX: 3,"),
		[]byte("[]int{1, 2, 3, 4}"),
		[]byte("[]int{5, 6}"),
		[]byte("[]int{\n\t7, // keep the line comment\n\t8,\n\n\t9,\n}"),
		[]byte("[]int{\n\t100000000001, 100000000002, 100000000003, 100000000004, 100000000005, 100000000006,\n\t100000000007, 100000000008,\n}"),
		[]byte("[]string{\n\t\"first non-numeric slice element\",\n\t\"second non-numeric slice element\",\n\t\"third non-numeric slice element\",\n}"),
		[]byte("[2]int{15, 16}"),
		[]byte("[...]string{\"array\", \"literal\"}"),
		[]byte("[]int{17 /* element comment */, 18 /* final element */}"),
		[]byte("[5]int{\n\t1: 19,\n\t20,\n\t4: 21,\n}"),
		[]byte("[][]int{\n\t[]int{22, 23},\n\t[]int{24, 25},\n}"),
		[]byte("[]int{26 /* slice tail comment */}"),
		[]byte("[]int{}"),
		[]byte("[0]int{}"),
		[]byte("Point{27, 28}"),
		[]byte("/* preserve */"),
		[]byte("`X:1,Y:2`"),
		[]byte("type Point struct {\n\tX, Y int\n}"),
		[]byte("\n\tLabel string `json:\"label\"`\n\t*Point\n}"),
		[]byte("\n\t\"first\": {\n"),
		[]byte("\n\t\"second\": {\n"),
		[]byte("\n\t\tX: 11,"),
		[]byte("\n\t1: \"one\",\n\t2: \"two\",\n}"),
		[]byte("\n\t3: \"three\",\n\t4: \"four\",\n}"),
		[]byte("/* tail comment */"),
		[]byte("\n\t\treturn 13\n\t},"),
		[]byte("\n\t\treturn 14\n\t},"),
		[]byte("func settings() map[string]int {\n\treturn map[string]int{\n"),
		[]byte("func sum(a, b int) int {\n\tvalue := a + b\n\tif value > 0 {\n\t\treturn value\n\t}\n\treturn 0\n}"),
		[]byte("var callback = func() int {\n\tvalue := 1\n\tvalue++\n\treturn value\n}"),
		[]byte("for i := 0; i < 2; i++ {\n\t\t_ = i\n\t}"),
	} {
		if !bytes.Contains(first, field) {
			t.Fatalf("missing field or changed content %q:\n%s", field, first)
		}
	}
	if output, err := invoke(file); err != nil {
		t.Fatalf("second formatter: %v: %s", err, output)
	}
	second, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("formatter is not idempotent", err)
	}
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != original.Mode().Perm() {
		t.Fatal("formatter changed file permissions", err)
	}
	invalid := filepath.Join(directory, "invalid.go")
	if err = os.WriteFile(invalid, []byte("package invalid; var ="), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = invoke(invalid); err == nil {
		t.Fatal("invalid input succeeded")
	}
	preserved, err := os.ReadFile(invalid)
	if err != nil || string(preserved) != "package invalid; var =" {
		t.Fatal("invalid input was rewritten", err)
	}
}
