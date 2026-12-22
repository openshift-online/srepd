package plandocs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		{
			// Issue 3: zero-padded prefix "0055" and "055" share the same integer
			// value 55 and must be detected as duplicates.
			name:         "zero-padded duplicate caught",
			filenames:    []string{"055-a.md", "0055-b.md", "002-baz.md"},
			wantDupNums:  []string{"055"},
			wantNextFree: 56,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := plandocs.Analyze(tc.filenames)

			if len(tc.wantDupNums) == 0 {
				assert.Empty(t, result.Duplicates, "expected no duplicates")
			} else {
				for _, num := range tc.wantDupNums {
					files, ok := result.Duplicates[num]
					assert.True(t, ok, "expected duplicate for number %q, not found", num)
					assert.GreaterOrEqual(t, len(files), 2, "expected ≥2 files for duplicate %q", num)
				}
			}

			if len(tc.wantUnnumbered) == 0 {
				assert.Empty(t, result.Unnumbered, "expected no unnumbered files")
			} else {
				assert.Equal(t, tc.wantUnnumbered, result.Unnumbered)
			}

			assert.Equal(t, tc.wantNextFree, result.NextFree)
		})
	}
}

func TestViolationsOrder(t *testing.T) {
	// Violations must be deterministic: duplicates sorted by number then
	// filename, unnumbered entries appended in stable order.
	result := plandocs.Analyze([]string{
		"003-c.md",
		"003-a.md",
		"001-x.md",
		"001-y.md",
		"bad.md",
	})
	violations := plandocs.Violations(result)

	require.Len(t, violations, 3, "expected 3 violations: two duplicate groups + one unnumbered")
	assert.Equal(t, "duplicate plan number 001: 001-x.md, 001-y.md", violations[0])
	assert.Equal(t, "duplicate plan number 003: 003-a.md, 003-c.md", violations[1])
	assert.Equal(t, "plan file lacks NNN- prefix: bad.md", violations[2])
}

func TestPlanDocsInvariant(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "plans")
	entries, err := os.ReadDir(dir)
	require.NoError(t, err, "cannot read %s", dir)

	var filenames []string
	for _, e := range entries {
		if !e.IsDir() {
			filenames = append(filenames, e.Name())
		}
	}

	result := plandocs.Analyze(filenames)
	violations := plandocs.Violations(result)

	assert.Empty(t, violations, "docs/plans/ has uniqueness violations (next free number: %d)", result.NextFree)
}
