package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type findingKind string

const (
	condition  findingKind = "condition"
	parameters findingKind = "parameters"
)

type finding struct {
	Path   string      `json:"path"`
	Line   int         `json:"line"`
	Column int         `json:"column"`
	Kind   findingKind `json:"kind"`
	Count  int         `json:"count"`
	Max    int         `json:"max"`
	Name   string      `json:"name,omitempty"`
	Params string      `json:"params,omitempty"`
}

func writeFindings(out io.Writer, findings []finding, depth int, output string) error {
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Column < findings[j].Column
	})
	switch output {
	case "json":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(findings)
	case "csv":
		writer := csv.NewWriter(out)
		if err := writer.Write([]string{"path", "line", "column", "kind", "count", "max", "name", "params"}); err != nil {
			return err
		}
		for _, item := range findings {
			if err := writer.Write([]string{
				item.Path,
				strconv.Itoa(item.Line),
				strconv.Itoa(item.Column),
				string(item.Kind),
				strconv.Itoa(item.Count),
				strconv.Itoa(item.Max),
				item.Name,
				item.Params,
			}); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	default:
		return writeTextFindings(out, findings, depth)
	}
}

func writeTextFindings(out io.Writer, findings []finding, depth int) error {
	groups := make(map[string][]finding)
	for _, item := range findings {
		prefix := ""
		if depth > 0 {
			dir := filepath.ToSlash(filepath.Dir(item.Path))
			parts := strings.Split(dir, "/")
			if len(parts) > depth {
				parts = parts[:depth]
			}
			prefix = strings.Join(parts, "/")
		}
		groups[prefix] = append(groups[prefix], item)
	}
	prefixes := make([]string, 0, len(groups))
	for prefix := range groups {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)
	for index, prefix := range prefixes {
		items := groups[prefix]
		indent := ""
		if depth > 0 {
			if index > 0 {
				if _, err := fmt.Fprintln(out); err != nil {
					return err
				}
			}
			label := "findings"
			if len(items) == 1 {
				label = "finding"
			}
			if _, err := fmt.Fprintf(out, "%s (%d %s)\n", prefix, len(items), label); err != nil {
				return err
			}
			indent = "  "
		}
		for _, item := range items {
			if _, err := fmt.Fprintf(out, "%s%s:%d:%d: %s\n", indent, item.Path, item.Line, item.Column, item.message()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (item finding) message() string {
	if item.Kind == condition {
		return fmt.Sprintf("condition has %d terms (max %d)", item.Count, item.Max)
	}
	return fmt.Sprintf("%s%s has %d parameters (max %d)", item.Name, item.Params, item.Count, item.Max)
}
