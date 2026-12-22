package main

import (
	"fmt"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/lowered"
)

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
		for _, key := range []string{"name", "found", "type", "field"} {
			if v, ok := e.Metadata[key]; ok {
				text += fmt.Sprintf(": %s %v", key, v)
			}
		}
	}
	return text
}
