// Package plandocs provides utilities for validating plan document naming conventions.
package plandocs

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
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
// Non-.md files are ignored. Plan numbers are compared as integers so that
// zero-padded variants (e.g. "0055-x.md" and "055-y.md") are detected as
// duplicates. The canonical map key is the number formatted with a minimum of
// three decimal digits and no excess leading zeros (e.g. "055", not "0055").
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
		n, err := strconv.Atoi(m[1])
		if err != nil {
			unnumbered = append(unnumbered, name)
			continue
		}
		// Normalize to minimum 3-digit decimal so "0055" and "055" share key "055".
		key := fmt.Sprintf("%03d", n)
		seen[key] = append(seen[key], name)
		if n > maxNum {
			maxNum = n
		}
	}

	dups := map[string][]string{}
	for key, files := range seen {
		if len(files) > 1 {
			dups[key] = files
		}
	}

	return Result{
		Duplicates: dups,
		Unnumbered: unnumbered,
		NextFree:   maxNum + 1,
	}
}

// Violations returns a stable, human-readable list of issues. Empty slice means clean.
// Duplicate entries are sorted by plan number (ascending), then by filename within each
// group. Unnumbered-file entries follow all duplicate entries.
func Violations(r Result) []string {
	type dupEntry struct {
		num   int
		key   string
		files []string
	}

	var dups []dupEntry
	for key, files := range r.Duplicates {
		n, _ := strconv.Atoi(key)
		sorted := make([]string, len(files))
		copy(sorted, files)
		sort.Strings(sorted)
		dups = append(dups, dupEntry{num: n, key: key, files: sorted})
	}
	sort.Slice(dups, func(i, j int) bool { return dups[i].num < dups[j].num })

	var out []string
	for _, d := range dups {
		out = append(out, fmt.Sprintf("duplicate plan number %s: %s", d.key, strings.Join(d.files, ", ")))
	}
	for _, f := range r.Unnumbered {
		out = append(out, fmt.Sprintf("plan file lacks NNN- prefix: %s", f))
	}
	return out
}
