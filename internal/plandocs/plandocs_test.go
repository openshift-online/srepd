package plandocs_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openshift-online/srepd/internal/plandocs"
)

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name           string
		filenames      []string
		wantDupNums    []string
		wantUnnumbered []string
		wantNextFree   int
	}{
		{
			name:         "no duplicates",
			filenames:    []string{"001-foo.md", "002-bar.md", "003-baz.md"},
			wantNextFree: 4,
		},
		{
			name:         "one duplicate pair",
			filenames:    []string{"001-foo.md", "001-bar.md", "002-baz.md"},
			wantDupNums:  []string{"001"},
			wantNextFree: 3,
		},
		{
			name:         "three-way duplicate",
			filenames:    []string{"055-a.md", "055-b.md", "055-c.md"},
			wantDupNums:  []string{"055"},
			wantNextFree: 56,
		},
		{
			name:           "unnumbered file",
			filenames:      []string{"001-foo.md", "add-colors-docs.md"},
			wantUnnumbered: []string{"add-colors-docs.md"},
			wantNextFree:   2,
		},
		{
			name:         "non-.md files ignored",
			filenames:    []string{"001-foo.md", "README.txt", "script.sh", "002-bar.go"},
			wantNextFree: 2,
		},
		{
			name:         "empty list",
			filenames:    []string{},
			wantNextFree: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := plandocs.Analyze(tc.filenames)

			if len(tc.wantDupNums) == 0 {
				if len(result.Duplicates) != 0 {
					t.Errorf("expected no duplicates, got %v", result.Duplicates)
				}
			} else {
				for _, num := range tc.wantDupNums {
					files, ok := result.Duplicates[num]
					if !ok {
						t.Errorf("expected duplicate for number %q, not found", num)
					} else if len(files) < 2 {
						t.Errorf("expected ≥2 files for duplicate %q, got %d", num, len(files))
					}
				}
			}

			if len(tc.wantUnnumbered) == 0 {
				if len(result.Unnumbered) != 0 {
					t.Errorf("expected no unnumbered files, got %v", result.Unnumbered)
				}
			} else {
				if len(result.Unnumbered) != len(tc.wantUnnumbered) {
					t.Errorf("unnumbered: got %v, want %v", result.Unnumbered, tc.wantUnnumbered)
				} else {
					for i, want := range tc.wantUnnumbered {
						if result.Unnumbered[i] != want {
							t.Errorf("unnumbered[%d]: got %q, want %q", i, result.Unnumbered[i], want)
						}
					}
				}
			}

			if result.NextFree != tc.wantNextFree {
				t.Errorf("NextFree: got %d, want %d", result.NextFree, tc.wantNextFree)
			}
		})
	}
}

func TestPlanDocsInvariant(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "plans")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read %s: %v", dir, err)
	}

	var filenames []string
	for _, e := range entries {
		if !e.IsDir() {
			filenames = append(filenames, e.Name())
		}
	}

	result := plandocs.Analyze(filenames)
	violations := plandocs.Violations(result)

	if len(violations) > 0 {
		t.Fatalf("docs/plans/ has uniqueness violations (next free number: %d):\n  - %s",
			result.NextFree,
			strings.Join(violations, "\n  - "))
	}
}
