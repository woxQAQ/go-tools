package main

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/woxQAQ/go-tools/internal/check"
)

func checkFile(path, displayPath string, maxLines int, reportError func(error)) []finding {
	positions := token.NewFileSet()
	// Parse comments so ast.IsGenerated can detect generated file headers.
	file, err := parser.ParseFile(positions, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		reportError(err)
		return nil
	}
	if ast.IsGenerated(file) {
		return nil
	}

	var findings []finding
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		start := positions.PositionFor(fn.Pos(), false)
		end := positions.PositionFor(fn.Body.Rbrace, false)
		lines := end.Line - start.Line + 1
		if lines <= maxLines {
			continue
		}
		findings = append(findings, finding{
			Location: check.Location{
				Path:   displayPath,
				Line:   start.Line,
				Column: start.Column,
			},
			EndLine: end.Line,
			Name:    check.FuncName(fn),
			Lines:   lines,
			Max:     maxLines,
		})
	}
	return findings
}
