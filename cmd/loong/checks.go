package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
)

type limits struct {
	terms  int
	params int
}

func checkFile(path, displayPath string, limits limits, reportError func(error)) []finding {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		reportError(err)
		return nil
	}
	if ast.IsGenerated(file) {
		return nil
	}

	var findings []finding
	add := func(pos token.Pos, item finding) {
		physical := positions.PositionFor(pos, false)
		item.Path, item.Line, item.Column = displayPath, physical.Line, physical.Column
		findings = append(findings, item)
	}
	checkCondition := func(expr ast.Expr) {
		if count := logicalTerms(expr); count > limits.terms {
			add(expr.Pos(), finding{Kind: condition, Count: count, Max: limits.terms})
		}
	}
	checkParams := func(name string, signature *ast.FuncType) {
		count := signature.Params.NumFields()
		if count <= limits.params {
			return
		}
		var params bytes.Buffer
		if err := format.Node(&params, token.NewFileSet(), &ast.FuncType{Params: signature.Params}); err != nil {
			reportError(fmt.Errorf("%s: format parameters for %s: %w", path, name, err))
			return
		}
		add(signature.Pos(), finding{
			Kind:   parameters,
			Count:  count,
			Max:    limits.params,
			Name:   name,
			Params: strings.TrimPrefix(params.String(), "func"),
		})
	}

	for node := range ast.Preorder(file) {
		switch node := node.(type) {
		case *ast.IfStmt:
			checkCondition(node.Cond)
		case *ast.ForStmt:
			if node.Cond != nil {
				checkCondition(node.Cond)
			}
		case *ast.SwitchStmt:
			if node.Tag == nil {
				for _, clause := range node.Body.List {
					for _, expr := range clause.(*ast.CaseClause).List {
						checkCondition(expr)
					}
				}
			}
		case *ast.FuncDecl:
			name := node.Name.Name
			if node.Recv != nil && len(node.Recv.List) > 0 {
				name = "(" + receiverName(node.Recv.List[0].Type) + ")." + name
			}
			checkParams(name, node.Type)
		case *ast.FuncLit:
			checkParams("<anonymous>", node.Type)
		}
	}
	return findings
}

func logicalTerms(expr ast.Expr) int {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.BinaryExpr:
		if expr.Op == token.LAND || expr.Op == token.LOR {
			return logicalTerms(expr.X) + logicalTerms(expr.Y)
		}
	case *ast.UnaryExpr:
		if expr.Op == token.NOT {
			return logicalTerms(expr.X)
		}
	}
	return 1
}

// Generic receivers display only the type name to keep method names concise.
func receiverName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return "*" + receiverName(expr.X)
	case *ast.IndexExpr:
		return receiverName(expr.X)
	case *ast.IndexListExpr:
		return receiverName(expr.X)
	default:
		return "?"
	}
}
