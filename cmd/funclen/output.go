package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"

	"github.com/woxQAQ/go-tools/internal/check"
)

type finding struct {
	check.Location
	EndLine int    `json:"end_line"`
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Max     int    `json:"max"`
}

func writeFindings(out io.Writer, findings []finding, depth int, output string) error {
	sort.SliceStable(findings, func(i, j int) bool {
		return findings[i].Before(findings[j].Location)
	})
	switch output {
	case "json":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(findings)
	case "csv":
		writer := csv.NewWriter(out)
		if err := writer.Write([]string{"path", "line", "column", "end_line", "name", "lines", "max"}); err != nil {
			return err
		}
		for _, item := range findings {
			if err := writer.Write([]string{
				item.Path,
				strconv.Itoa(item.Line),
				strconv.Itoa(item.Column),
				strconv.Itoa(item.EndLine),
				item.Name,
				strconv.Itoa(item.Lines),
				strconv.Itoa(item.Max),
			}); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	default:
		items := make([]check.TextFinding, len(findings))
		for i, item := range findings {
			items[i] = check.TextFinding{
				Location: item.Location,
				Message:  fmt.Sprintf("%s has %d lines (max %d)", item.Name, item.Lines, item.Max),
			}
		}
		return check.WriteText(out, items, depth)
	}
}
