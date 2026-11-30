package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"strings"
	"unicode/utf8"
)

const (
	arrayWidth = 100
	tabWidth   = 8 // gofmt's tab width
)

// Flat arrays have no indexed entries or compound literals inside their elements.
// The surrounding structural pass lays out compound arrays before their inner arrays.
func flatArray(array *ast.CompositeLit) bool {
	for _, item := range array.Elts {
		flat := true
		ast.Inspect(item, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.KeyValueExpr, *ast.CompositeLit, *ast.FuncLit:
				flat = false
			}
			return flat
		})
		if !flat {
			return false
		}
	}
	return true
}

func formatArrays(name string, source []byte) ([]byte, error) {
	file, layout, err := parseLayout(name, source)
	if err != nil {
		return nil, err
	}
	ast.Inspect(file, func(node ast.Node) bool {
		if array, ok := node.(*ast.CompositeLit); ok {
			if _, explicit := array.Type.(*ast.ArrayType); explicit && len(array.Elts) != 0 && flatArray(array) {
				layout.formatArray(array)
			}
		}
		return true
	})
	if len(layout.edits) == 0 {
		return source, nil
	}
	return format.Source(layout.apply())
}

func numericLiteral(item ast.Expr) bool {
	if unary, ok := item.(*ast.UnaryExpr); ok && (unary.Op == token.ADD || unary.Op == token.SUB) {
		item = unary.X
	}
	value, ok := item.(*ast.BasicLit)
	return ok && (value.Kind == token.INT || value.Kind == token.FLOAT || value.Kind == token.IMAG)
}

// An array can be reflowed by replacing just whitespace and commas at its
// boundaries. Other text and blank lines carry comment or grouping information.
func arrayGap(gap []byte) bool {
	trimmed := bytes.TrimSpace(gap)
	return (len(trimmed) == 0 || (len(trimmed) == 1 && trimmed[0] == ',')) && bytes.Count(gap, []byte("\n")) <= 1
}

func (layout *layout) formatArray(array *ast.CompositeLit) {
	opening := layout.file.Offset(array.Lbrace) + 1
	closing := layout.file.Offset(array.Rbrace)
	lineStart := layout.lineStart(array.Lbrace)
	indent := 0
	for _, ch := range layout.source[lineStart:opening] {
		if ch == '\t' {
			indent += tabWidth - indent%tabWidth
		} else if ch == ' ' {
			indent++
		} else {
			break
		}
	}
	// The budget covers the literal and its indentation. Using the literal's
	// own width keeps its layout stable when another expression on the line wraps.
	prefix := indent + utf8.RuneCount(layout.source[max(lineStart, layout.file.Offset(array.Pos())):opening])
	width := prefix + 1 // closing brace
	end := opening
	packNumbers := true
	for index, item := range array.Elts {
		start := layout.file.Offset(item.Pos())
		if !arrayGap(layout.source[end:start]) || layout.file.Line(item.Pos()) != layout.file.Line(item.End()) {
			layout.expandArrayIfNeeded(array, opening, closing, prefix)
			return
		}
		end = layout.file.Offset(item.End())
		width += utf8.RuneCount(layout.source[start:end])
		if index > 0 {
			width += len(", ")
		}
		packNumbers = packNumbers && numericLiteral(item)
	}
	if !arrayGap(layout.source[end:closing]) {
		layout.expandArrayIfNeeded(array, opening, closing, prefix)
		return
	}

	inline := width <= arrayWidth
	end = opening
	rowIndent := indent + tabWidth
	rowWidth := rowIndent
	for index, item := range array.Elts {
		start := layout.file.Offset(item.Pos())
		itemEnd := layout.file.Offset(item.End())
		itemWidth := utf8.RuneCount(layout.source[start:itemEnd])
		separator := ", "
		if index == 0 {
			separator = ""
		}
		if !inline {
			if index == 0 || !packNumbers || rowWidth+len(separator)+itemWidth+1 > arrayWidth {
				separator = ",\n"
				if index == 0 {
					separator = "\n"
				}
				rowWidth = rowIndent + itemWidth
			} else {
				rowWidth += len(separator) + itemWidth
			}
		}
		layout.arraySeparator(end, start, separator)
		end = itemEnd
	}
	if inline {
		layout.replace(end, closing, "")
	} else {
		layout.arraySeparator(end, closing, ",\n")
	}
}

func (layout *layout) expandArrayIfNeeded(array *ast.CompositeLit, opening, closing, prefix int) {
	body := layout.source[opening:closing]
	if bytes.IndexByte(body, '\n') >= 0 || prefix+utf8.RuneCount(body)+1 > arrayWidth {
		expand(layout, array.Elts, array.Rbrace, true)
	}
}

func (layout *layout) arraySeparator(start, end int, separator string) {
	// gofmt has already supplied indentation wherever a line break is present.
	if strings.HasSuffix(separator, "\n") && bytes.IndexByte(layout.source[start:end], '\n') >= 0 {
		return
	}
	layout.replace(start, end, separator)
}
