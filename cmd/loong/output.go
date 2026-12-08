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

type findingKind string

const (
	condition  findingKind = "condition"
	parameters findingKind = "parameters"
)

type finding struct {
	check.Location
	Kind   findingKind `json:"kind"`
	Count  int         `json:"count"`
	Max    int         `json:"max"`
	Name   string      `json:"name,omitempty"`
	Params string      `json:"params,omitempty"`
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
		items := make([]check.TextFinding, len(findings))
		for i, item := range findings {
			items[i] = check.TextFinding{Location: item.Location, Message: item.message()}
		}
		return check.WriteText(out, items, depth)
	}
}

func (item finding) message() string {
	if item.Kind == condition {
		return fmt.Sprintf("condition has %d terms (max %d)", item.Count, item.Max)
	}
	return fmt.Sprintf("%s%s has %d parameters (max %d)", item.Name, item.Params, item.Count, item.Max)
}
