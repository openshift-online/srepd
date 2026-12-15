// Package plandocs provides utilities for validating plan document naming conventions.
package plandocs

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// planNumRe matches the NNN- prefix (3 or more digits).
var planNumRe = regexp.MustCompile(`^(\d{3,})-`)

// Result holds the analysis of a set of plan filenames.
type Result struct {
	Duplicates map[string][]string // number → filenames
	Unnumbered []string            // filenames lacking NNN-slug.md prefix
	NextFree   int                 // next available number (max+1)
}

// Analyze takes bare filenames (no directory) and returns a Result.
// Non-.md files are ignored.
func Analyze(filenames []string) Result {
	seen := map[string][]string{}
	var unnumbered []string
	maxNum := 0

	for _, name := range filenames {
		if filepath.Ext(name) != ".md" {
			continue
		}
		m := planNumRe.FindStringSubmatch(name)
		if m == nil {
			unnumbered = append(unnumbered, name)
			continue
		}
		num := m[1]
		seen[num] = append(seen[num], name)
		if n, err := strconv.Atoi(num); err == nil && n > maxNum {
			maxNum = n
		}
	}

	dups := map[string][]string{}
	for num, files := range seen {
		if len(files) > 1 {
			dups[num] = files
		}
	}

	return Result{
		Duplicates: dups,
		Unnumbered: unnumbered,
		NextFree:   maxNum + 1,
	}
}

// Violations returns a human-readable list of issues. Empty slice means clean.
func Violations(r Result) []string {
	var out []string
	for num, files := range r.Duplicates {
		out = append(out, fmt.Sprintf("duplicate plan number %s: %s", num, strings.Join(files, ", ")))
	}
	for _, f := range r.Unnumbered {
		out = append(out, fmt.Sprintf("plan file lacks NNN- prefix: %s", f))
	}
	return out
}
