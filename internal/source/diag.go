package source

import (
	"fmt"
	"io"
	"sort"

	"github.com/rm4n0s/errors"
)

// MaxPrinted is the number of diagnostics that Print writes before it stops
// with "too many errors".
const MaxPrinted = 50

// Diagnostic is one mistake in a Varemara program.
type Diagnostic struct {
	Pos Pos
	Msg string

	// File is printed as the file of Pos when it is not "": a rule of the
	// safety profile names a file of the library so, std:sort/sort.vare (SPEC
	// §22.8).
	File string
}

// Diagnostics collects the mistakes that the stages of the compiler find.
// The zero value is ready to use.
type Diagnostics struct {
	list []Diagnostic
}

// Add records a mistake at pos. The message follows fmt.Sprintf.
func (d *Diagnostics) Add(pos Pos, format string, args ...any) {
	d.list = append(d.list, Diagnostic{Pos: pos, Msg: fmt.Sprintf(format, args...)})
}

// AddIn is Add for a diagnostic that prints file in place of the name of the file of pos
// when it is not "".
func (d *Diagnostics) AddIn(file string, pos Pos, format string, args ...any) {
	d.list = append(d.list, Diagnostic{Pos: pos, Msg: fmt.Sprintf(format, args...), File: file})
}

// Append adds the mistakes of other behind those of d.
func (d *Diagnostics) Append(other *Diagnostics) { d.list = append(d.list, other.list...) }

// Len returns the number of diagnostics.
func (d *Diagnostics) Len() int { return len(d.list) }

// List returns the diagnostics in their current order.
func (d *Diagnostics) List() []Diagnostic { return d.list }

// Sort orders the diagnostics by file, line, column and then message, and
// removes those that are equal to the one before.
func (d *Diagnostics) Sort(set *Set) {
	type keyed struct {
		pos  Position
		diag Diagnostic
	}
	keys := make([]keyed, len(d.list))
	for i, diag := range d.list {
		keys[i] = keyed{set.Position(diag.Pos), diag}
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.pos.File != b.pos.File {
			return a.pos.File < b.pos.File
		}
		if a.pos.Line != b.pos.Line {
			return a.pos.Line < b.pos.Line
		}
		if a.pos.Col != b.pos.Col {
			return a.pos.Col < b.pos.Col
		}
		return a.diag.Msg < b.diag.Msg
	})
	d.list = d.list[:0]
	for i, k := range keys {
		if i > 0 && keys[i-1].pos == k.pos && keys[i-1].diag.Msg == k.diag.Msg {
			continue
		}
		d.list = append(d.list, k.diag)
	}
}

// Print writes the diagnostics to w, one a line as "file:line:col: message",
// in their current order. After MaxPrinted of them it writes "too many
// errors" and stops. It fails with the tag DiagnosticsWriteFailed when w
// does.
func (d *Diagnostics) Print(w io.Writer, set *Set) error {
	for i, diag := range d.list {
		if i == MaxPrinted {
			if _, err := fmt.Fprintln(w, "too many errors"); err != nil {
				return errors.NewErr(TagDiagnosticsWriteFailed, err)
			}
			return nil
		}
		at := set.Position(diag.Pos)
		if diag.File != "" {
			at.File = diag.File
		}
		if _, err := fmt.Fprintf(w, "%s: %s\n", at, diag.Msg); err != nil {
			return errors.NewErr(TagDiagnosticsWriteFailed, err)
		}
	}
	return nil
}

// TagDiagnosticsWriteFailed is the tag of the error that Print returns when
// its writer fails.
const TagDiagnosticsWriteFailed = "DiagnosticsWriteFailed"
