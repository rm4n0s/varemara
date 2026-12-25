package native

import (
	"runtime"
	"slices"
	"sync"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/meaning"
)

// Report is what the validator says of a program.
type Report struct {
	Functions []Verdict // in the order of the lowered form
	Tables    []Table   // constant bytes, then variables, each in that order

	// Where the program starts: 1, or 0 for an object file that is entered
	// through its exported functions.
	Entries, EntriesShown int

	// What is wrong with the layouts and the file as a whole.
	Problems []string

	outside []string // names of the file that the lowered form does not have, and values of C
}

// Shown says whether everything is.
func (r *Report) Shown() bool {
	all, shown, _ := r.Count()
	tables, tablesShown := r.CountTables()
	return all == shown && tables == tablesShown && r.Entries == r.EntriesShown && len(r.Problems) == 0
}

// Options is what the validator has to know of the build besides the two files.
type Options struct {
	Entry string // the name of -entry: where an executable of a freestanding program starts
	Base  uint64 // the address of -base, or 0
}

// Check compares a program with its lowered form: every function, every table,
// and the file. The functions do not depend on each other and are compared side
// by side.
func Check(low *lowered.Program, img *Image, o Options) *Report {
	file, entries, right := checkFile(low, img, o)
	if low.Word != 8 {
		file.problems = append(file.problems, "the lowered form is that of a processor whose word has 32 bits, and the code is for x86-64")
	}
	r := &Report{
		Functions: make([]Verdict, len(low.Functions)), Tables: tables(low, img), Entries: entries, EntriesShown: right,
		Problems: slices.Concat(wrongLayouts(low), file.problems, wrongFeatures(img)),
		outside:  slices.DeleteFunc(file.taken, func(name string) bool { return name == featuresName }),
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				r.Functions[i] = Function(low, img, low.Functions[i])
			}
		})
	}
	for i := range low.Functions {
		next <- i
	}
	close(next)
	wg.Wait()
	return r
}

// Count says how many functions there are, how many of them are shown, and the
// names that are taken as written, which count as neither: the functions that
// the lowered form has without a body, the values of C, and what the file has
// besides.
func (r *Report) Count() (all, shown int, taken []string) {
	exported := map[string]bool{}
	for i := range r.Functions {
		exported[r.Functions[i].Function.Export] = true
	}
	for i := range r.Functions {
		switch v := &r.Functions[i]; {
		case v.Taken && v.Function.Extern != "" && exported[v.Function.Extern]:
			// The program has its body, under another name.
		case v.Taken:
			taken = append(taken, meaning.Symbol(v.Function))
		case v.Shown:
			all, shown = all+1, shown+1
		default:
			all++
		}
	}
	taken = append(taken, r.outside...)
	slices.Sort(taken)
	return all, shown, slices.Compact(taken)
}

// CountTables says how many tables there are, and how many of them are shown.
func (r *Report) CountTables() (all, shown int) {
	for _, t := range r.Tables {
		if all++; t.Shown {
			shown++
		}
	}
	return all, shown
}
