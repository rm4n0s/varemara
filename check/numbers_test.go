package check

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/faults"
	"github.com/rm4n0s/varemara/check/testbuild"
)

// TestNumbers reads the share of wrong code that the validator catches in
// VALIDATION.md. The table of the changed machine code has a row for every kind of
// change and one for all of them, which adds the others up, and the one of the
// changed backends has both of them. The columns behind the first number add up to
// it.
// covers: VR-1997
func TestNumbers(t *testing.T) {
	text, err := os.ReadFile(filepath.Join(testbuild.Root(t), "docs", "qualification", "VALIDATION.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		head  string
		names []string
		sum   bool // the last row adds the others up
	}{
		{"### Changed machine code", append(faults.Kinds(), "all"), true},
		{"### Changed backends", []string{"`internal/native`", "`internal/cgen`"}, false},
	} {
		_, part, ok := strings.Cut(string(text), "\n"+tt.head+"\n")
		if !ok {
			t.Errorf("VALIDATION.md has no part %q", tt.head)
			continue
		}
		part, _, _ = strings.Cut(part, "\n#")
		var names []string
		var total []int
		for line := range strings.Lines(part) {
			cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
			if len(cells) < 3 {
				continue
			}
			numbers := make([]int, 0, len(cells))
			for _, cell := range cells[1:] {
				if n, err := strconv.Atoi(strings.TrimSpace(cell)); err == nil {
					numbers = append(numbers, n)
				}
			}
			if len(numbers) != len(cells)-1 {
				continue // the head of the table
			}
			name, sum := strings.TrimSpace(cells[0]), 0
			names = append(names, name)
			for _, n := range numbers[1:] {
				sum += n
			}
			if numbers[0] == 0 || sum != numbers[0] {
				t.Errorf("%s, %s: %v do not add up to the first number", tt.head, name, numbers)
			}
			if tt.sum && len(names) == len(tt.names) && !slices.Equal(numbers, total) {
				t.Errorf("%s, %s: %v, and the rows above add up to %v", tt.head, name, numbers, total)
			}
			if total == nil {
				total = make([]int, len(numbers))
			}
			for i, n := range numbers {
				if i < len(total) {
					total[i] += n
				}
			}
		}
		if !slices.Equal(names, tt.names) {
			t.Errorf("%s: the rows are %q, want %q", tt.head, names, tt.names)
		}
	}
}
