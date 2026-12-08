// Package check provides shared file traversal, AST naming, and text reporting
// helpers for AST-based Go code checkers.
package check

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// IgnoreRules holds path and glob patterns excluded from scanning.
type IgnoreRules []string

// Add validates and registers an ignore pattern. Patterns containing a path
// separator or "." are resolved relative to the current working directory; bare
// names and globs match path segments at any depth.
func (rules *IgnoreRules) Add(pattern string) error {
	if pattern == "" {
		return fmt.Errorf("ignore pattern must not be empty")
	}
	pattern = filepath.Clean(pattern)
	if _, err := filepath.Match(pattern, ""); err != nil {
		return fmt.Errorf("invalid ignore pattern %q: %w", pattern, err)
	}
	if strings.ContainsRune(pattern, filepath.Separator) || pattern == "." {
		absolute, err := filepath.Abs(pattern)
		if err != nil {
			return err
		}
		pattern = absolute
	}
	*rules = append(*rules, pattern)
	return nil
}

// Matches reports whether path or any of its ancestor directories matches a rule.
func (rules IgnoreRules) Matches(path string) bool {
	if len(rules) == 0 {
		return false
	}
	// Match ancestors so explicitly specified files follow the same rules.
	for current := path; ; current = filepath.Dir(current) {
		for _, pattern := range rules {
			candidate := current
			if !filepath.IsAbs(pattern) {
				candidate = filepath.Base(current)
			}
			if matched, _ := filepath.Match(pattern, candidate); matched {
				return true
			}
		}
		if filepath.Dir(current) == current {
			return false
		}
	}
}

// Walk traverses files and directories in paths, calling visit once per unique
// regular Go source file that is not excluded by ignored or default skips
// (nested hidden directories, vendor, and testdata).
func Walk(paths []string, ignored IgnoreRules, visit func(path, displayPath string), reportError func(error)) {
	cwd, err := os.Getwd()
	if err != nil {
		reportError(err)
		return
	}
	seen := make(map[string]bool)
	scan := func(path string) {
		if seen[path] {
			return
		}
		seen[path] = true
		displayPath, err := filepath.Rel(cwd, path)
		if err != nil {
			reportError(err)
			return
		}
		visit(path, displayPath)
	}

	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if err != nil {
			reportError(err)
			continue
		}
		if ignored.Matches(absolute) {
			continue
		}
		info, err := os.Stat(absolute)
		if err != nil {
			reportError(err)
			continue
		}
		if !info.IsDir() {
			if !info.Mode().IsRegular() || filepath.Ext(path) != ".go" {
				reportError(fmt.Errorf("%s is not a Go source file", path))
				continue
			}
			scan(absolute)
			continue
		}
		err = filepath.WalkDir(absolute, func(current string, entry fs.DirEntry, walkErr error) error {
			if ignored.Matches(current) {
				if entry != nil && entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if walkErr != nil {
				reportError(walkErr)
				return nil
			}
			if entry.IsDir() {
				name := entry.Name()
				if current != absolute && (strings.HasPrefix(name, ".") || name == "vendor" || name == "testdata") {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.Type().IsRegular() && filepath.Ext(current) == ".go" {
				scan(current)
			}
			return nil
		})
		if err != nil {
			reportError(err)
		}
	}
}
