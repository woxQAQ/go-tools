package check

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// Location identifies a physical source position in a scanned file.
type Location struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Before orders locations by path, line, and column.
func (loc Location) Before(other Location) bool {
	if loc.Path != other.Path {
		return loc.Path < other.Path
	}
	if loc.Line != other.Line {
		return loc.Line < other.Line
	}
	return loc.Column < other.Column
}

// TextFinding pairs a source location with a rendered diagnostic message.
type TextFinding struct {
	Location
	Message string
}

// WriteText writes findings grouped by directory prefix up to depth segments.
// A depth of 0 writes flat lines without group headers.
func WriteText(out io.Writer, items []TextFinding, depth int) error {
	groups := make(map[string][]TextFinding)
	for _, item := range items {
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
		group := groups[prefix]
		indent := ""
		if depth > 0 {
			if index > 0 {
				if _, err := fmt.Fprintln(out); err != nil {
					return err
				}
			}
			label := "findings"
			if len(group) == 1 {
				label = "finding"
			}
			if _, err := fmt.Fprintf(out, "%s (%d %s)\n", prefix, len(group), label); err != nil {
				return err
			}
			indent = "  "
		}
		for _, item := range group {
			if _, err := fmt.Fprintf(out, "%s%s:%d:%d: %s\n", indent, item.Path, item.Line, item.Column, item.Message); err != nil {
				return err
			}
		}
	}
	return nil
}
