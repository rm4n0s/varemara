package main

import (
	"fmt"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/native"
)

// compareNative compares the lowered form with the file that the native backend
// wrote, and returns what there is to say: a line for each function that is not
// shown, the names of those that are taken as written, and the count.
func compareNative(p *lowered.Program, name string) (lines []string, shown bool, err error) {
	file, err := elf.ReadFile(name)
	if err != nil {
		return nil, false, err
	}
	img, err := native.NewImage(file)
	if err != nil {
		return nil, false, err
	}
	r := native.Check(p, img)
	for i := range r.Functions {
		if v := &r.Functions[i]; !v.Shown && !v.Taken {
			at := ""
			if v.Pos.File > 0 && v.Pos.File <= len(p.Files) {
				at = fmt.Sprintf(" (%s:%d:%d)", p.Files[v.Pos.File-1].Name, v.Pos.Line, v.Pos.Column)
			}
			lines = append(lines, fmt.Sprintf("%s: %s%s", v.Function.Text, v.String(), at))
		}
	}
	all, good, taken := r.Count()
	if len(taken) > 0 {
		lines = append(lines, "taken as written: "+strings.Join(taken, ", "))
	}
	return append(lines, fmt.Sprintf("%d of %s shown", good, number(all, "function", "functions"))), good == all, nil
}

// counts is the line that says what a lowered form has. A table of data is a
// constant value with an address: a variable that nothing assigns to.
func counts(p *lowered.Program) string {
	tables := 0
	for _, g := range p.Globals {
		if g.ReadOnly {
			tables++
		}
	}
	entries := 0
	if p.Start != nil {
		entries = 1
	}
	return fmt.Sprintf("%s, %s, %s", number(len(p.Functions), "function", "functions"),
		number(tables, "table of data", "tables of data"), number(entries, "entry", "entries"))
}

func number(n int, one, many string) string {
	if n == 1 {
		many = one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// message is the text of an error with the line that it is about.
func message(err error) string {
	text := err.Error()
	if e, ok := errors.FromError(err); ok {
		if line, ok := e.Metadata["line"].(int); ok {
			text = fmt.Sprintf("line %d: %s", line, text)
		}
		for _, key := range []string{"name", "found", "type", "field", "section", "symbol"} {
			if v, ok := e.Metadata[key]; ok {
				text += fmt.Sprintf(": %s %v", key, v)
			}
		}
	}
	return text
}
