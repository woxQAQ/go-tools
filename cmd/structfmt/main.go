// structfmt applies layout rules to Go literals, struct fields and statement blocks, then runs gofmt.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"sort"
)

type edit struct {
	end  int
	text string
}

// Layout edits use offsets in the original source and are applied in one pass.
type layout struct {
	source []byte
	file   *token.File
	edits  map[int]edit
}

func (layout *layout) replace(start, end int, text string) {
	if string(layout.source[start:end]) != text {
		layout.edits[start] = edit{end: end, text: text}
	}
}

func (layout *layout) insert(offset int, text string) {
	layout.replace(offset, offset, layout.edits[offset].text+text)
}

func (layout *layout) lineStart(position token.Pos) int {
	return layout.file.Offset(layout.file.LineStart(layout.file.Line(position)))
}

func (layout *layout) newLine(position token.Pos) {
	offset := layout.file.Offset(position)
	if len(bytes.TrimSpace(layout.source[layout.lineStart(position):offset])) != 0 {
		layout.insert(offset, "\n")
	}
}

func (layout *layout) splitFields(fields []*ast.Field) {
	for _, field := range fields {
		if len(field.Names) < 2 {
			continue
		}
		end := field.Type.End()
		if field.Tag != nil {
			end = field.Tag.End()
		}
		declaration := " " + string(layout.source[layout.file.Offset(field.Type.Pos()):layout.file.Offset(end)])
		for index, name := range field.Names[1:] {
			start := layout.file.Offset(field.Names[index].End())
			gap := layout.source[start:layout.file.Offset(name.Pos())]
			var scan scanner.Scanner
			file := token.NewFileSet().AddFile("", -1, len(gap))
			scan.Init(file, gap, nil, 0)
			position, _, _ := scan.Scan()
			comma := file.Offset(position)
			text := declaration
			if bytes.IndexByte(gap[comma+1:], '\n') == -1 {
				text += "\n"
			}
			layout.replace(start+comma, start+comma+1, text)
		}
	}
}

func (layout *layout) apply() []byte {
	if len(layout.edits) == 0 {
		return layout.source
	}
	offsets := make([]int, 0, len(layout.edits))
	size := len(layout.source)
	for start, edit := range layout.edits {
		offsets = append(offsets, start)
		size += len(edit.text) - (edit.end - start)
	}
	sort.Ints(offsets)
	result := make([]byte, 0, size)
	end := 0
	for _, start := range offsets {
		edit := layout.edits[start]
		result = append(result, layout.source[end:start]...)
		result = append(result, edit.text...)
		end = edit.end
	}
	return append(result, layout.source[end:]...)
}

func expand[T ast.Node](layout *layout, items []T, closing token.Pos, comma bool) {
	if len(items) == 0 {
		return
	}
	for _, item := range items {
		layout.newLine(item.Pos())
	}
	if comma {
		end := layout.file.Offset(items[len(items)-1].End())
		tail := layout.source[end:layout.file.Offset(closing)]
		var scan scanner.Scanner
		scan.Init(token.NewFileSet().AddFile("", -1, len(tail)), tail, nil, 0)
		_, next, _ := scan.Scan()
		if next != token.COMMA {
			layout.insert(end, ",")
		}
	}
	layout.newLine(closing)
}

func parseLayout(name string, source []byte) (*ast.File, *layout, error) {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, name, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, nil, err
	}
	return file, &layout{
		source: source,
		file:   positions.File(file.Package),
		edits:  make(map[int]edit),
	}, nil
}

func formatFile(name string, source []byte, splitFields bool) ([]byte, error) {
	for {
		file, layout, err := parseLayout(name, source)
		if err != nil {
			return nil, err
		}
		if splitFields {
			ast.Inspect(file, func(node ast.Node) bool {
				if structure, ok := node.(*ast.StructType); ok {
					layout.splitFields(structure.Fields.List)
				}
				return true
			})
			if len(layout.edits) != 0 {
				// Copied anonymous types may contain grouped fields. Finish
				// splitting those before expanding the final source layout.
				source = layout.apply()
				continue
			}
		}
		var hasFlatArrays bool
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CompositeLit:
				if _, array := node.Type.(*ast.ArrayType); array {
					if flatArray(node) {
						hasFlatArrays = hasFlatArrays || len(node.Elts) != 0
						return true
					}
				} else {
					for _, item := range node.Elts {
						if _, keyed := item.(*ast.KeyValueExpr); !keyed {
							return true
						}
					}
				}
				expand(layout, node.Elts, node.Rbrace, true)
			case *ast.StructType:
				expand(layout, node.Fields.List, node.Fields.Closing, false)
			case *ast.BlockStmt:
				expand(layout, node.List, node.Rbrace, false)
			}
			return true
		})
		// Measure arrays after gofmt has normalized element spacing and the
		// enclosing blocks have reached their final indentation.
		formatted, err := format.Source(layout.apply())
		if err == nil && hasFlatArrays {
			formatted, err = formatArrays(name, formatted)
		}
		if err != nil {
			return nil, fmt.Errorf("format %s: %w", name, err)
		}
		return formatted, nil
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	write := flag.Bool("w", false, "write formatted files in place")
	splitFields := flag.Bool("split-fields", false, "expand grouped struct fields into one declaration per field")
	flag.Parse()
	if flag.NArg() == 0 {
		return fmt.Errorf("usage: go tool structfmt [-w] [-split-fields] FILE [FILE ...]")
	}
	for _, name := range flag.Args() {
		source, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		formatted, err := formatFile(name, source, *splitFields)
		if err != nil {
			return err
		}
		if *write {
			if err = os.WriteFile(name, formatted, 0o600); err != nil {
				return err
			}
		} else if _, err = os.Stdout.Write(formatted); err != nil {
			return err
		}
	}
	return nil
}
