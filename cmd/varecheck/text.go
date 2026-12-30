package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/check/c"
	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/native"
)

// A finding is what is said of a function, a table or the file.
type finding struct {
	name, text string
	pos        lowered.Pos
}

// A result is what a comparison found: the parts that are not shown, the names
// that are taken as written, and the counts.
type result struct {
	project                   string
	shown                     bool
	findings                  []finding
	taken                     []string
	functions, functionsShown int
	tables, tablesShown       int
	entries, entriesShown     int
}

// compareNative compares the lowered form with the file that the native backend
// wrote.
func compareNative(p *lowered.Program, name string) (*result, error) {
	file, err := elf.ReadFile(name)
	if err != nil {
		return nil, err
	}
	img, err := native.NewImage(file)
	if err != nil {
		return nil, err
	}
	r := native.Check(p, img, native.Options{Entry: p.Entry, Base: p.Base})
	x := &result{shown: r.Shown(), entries: r.Entries, entriesShown: r.EntriesShown}
	for i := range r.Functions {
		if v := &r.Functions[i]; !v.Shown && !v.Taken {
			x.findings = append(x.findings, finding{v.Function.Text, v.String(), v.Pos})
		}
	}
	for _, t := range r.Tables {
		if !t.Shown {
			x.findings = append(x.findings, finding{t.Name, "not shown: " + t.Why, lowered.Pos{}})
		}
	}
	for _, problem := range r.Problems {
		x.findings = append(x.findings, finding{"the file", "not shown: " + problem, lowered.Pos{}})
	}
	x.functions, x.functionsShown, x.taken = r.Count()
	x.tables, x.tablesShown = r.CountTables()
	return x, nil
}

// compareC compares the lowered form with the file of the C backend.
func compareC(p *lowered.Program, low, name string) (*result, error) {
	var r *c.Report
	var err error
	if strings.HasSuffix(name, ".json") {
		r, err = c.ReadProject(p, low, name)
	} else {
		r, err = c.ReadFile(p, name)
	}
	if err != nil {
		return nil, err
	}
	x := &result{project: r.Project, shown: r.Shown(), entries: r.Entries, entriesShown: r.EntriesShown}
	for i := range r.Functions {
		if v := &r.Functions[i]; !v.Shown && !v.Taken {
			x.findings = append(x.findings, finding{v.Function.Text, v.String(), v.Pos})
		}
	}
	for _, t := range r.Tables {
		if !t.Shown {
			x.findings = append(x.findings, finding{t.Name, "not shown: " + t.Why, lowered.Pos{}})
		}
	}
	for _, problem := range r.Problems {
		x.findings = append(x.findings, finding{"the file", "not shown: " + problem, lowered.Pos{}})
	}
	x.functions, x.functionsShown, x.taken = r.Count()
	x.tables, x.tablesShown = r.CountTables()
	return x, nil
}

// messages has a line for each part that is not shown.
func (x *result) messages(p *lowered.Program) []string {
	var lines []string
	for _, f := range x.findings {
		at := ""
		if f.pos.File > 0 && f.pos.File <= len(p.Files) {
			at = fmt.Sprintf(" (%s:%d:%d)", p.Files[f.pos.File-1].Name, f.pos.Line, f.pos.Column)
		}
		lines = append(lines, f.name+": "+f.text+at)
	}
	return lines
}

// json is the result for the compiler, the last line with -json. The files that
// are taken as written are those that the lowered form names.
func (x *result) json(p *lowered.Program) string {
	text, _ := json.Marshal(struct { // numbers and texts, which are always written
		Version        string   `json:"version"`
		Project        string   `json:"project,omitempty"`
		Functions      int      `json:"functions"`
		FunctionsShown int      `json:"functionsShown"`
		Tables         int      `json:"tables"`
		TablesShown    int      `json:"tablesShown"`
		Entries        int      `json:"entries"`
		Taken          []string `json:"taken"`
	}{Version, x.project, x.functions, x.functionsShown, x.tables, x.tablesShown, x.entries, append([]string{}, p.Written...)})
	return string(text)
}

// lines is the result for people: a line for each part that is not shown, the
// names and the files that are taken as written, and the count.
func (x *result) lines(p *lowered.Program) []string {
	lines := x.messages(p)
	if len(x.taken) > 0 {
		lines = append(lines, "taken as written: "+strings.Join(x.taken, ", "))
	}
	if len(p.Written) > 0 {
		lines = append(lines, "files taken as written: "+strings.Join(p.Written, ", "))
	}
	entry := number(x.entries, "entry", "entries")
	if x.entriesShown != x.entries {
		entry = fmt.Sprintf("%d of %s", x.entriesShown, entry)
	}
	return append(lines, fmt.Sprintf("%d of %s shown, %d of %s, %s", x.functionsShown, number(x.functions, "function", "functions"),
		x.tablesShown, number(x.tables, "table of data", "tables of data"), entry))
}

// counts is the line that says what a lowered form has. A table of data is what
// has bytes in the file: constant bytes, and a variable with its start value.
func counts(p *lowered.Program) string {
	tables := len(p.Data)
	for _, g := range p.Globals {
		if g.Extern == "" {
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
