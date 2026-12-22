package lower

import (
	"slices"
	"strconv"
	"strings"
)

// significant is how many characters of a name that the linker sees C11
// promises to tell apart (5.2.4.1).
const significant = 31

// A Renamed is a symbol of the program that Options.ShortNames changed.
type Renamed struct {
	Symbol string // what it is in the program now: v12_encoding__json_decodeState_literalStore
	Was    string // the symbol without the option
}

// shorten gives every function, variable and constant with a symbol of more
// characters than significant a number in front of it: v<n>_<symbol>, where n
// is its place among them in the order of their names (Options.ShortNames).
func (l *lowerer) shorten() {
	var long []*string
	add := func(symbol *string) {
		if len(*symbol) > significant {
			long = append(long, symbol)
		}
	}
	for _, f := range l.prog.Funcs {
		add(&f.Symbol)
	}
	for _, g := range l.prog.Globals {
		add(&g.Symbol)
	}
	for _, d := range l.prog.Data {
		add(&d.Symbol)
	}
	slices.SortFunc(long, func(a, b *string) int { return strings.Compare(*a, *b) })
	for i, symbol := range long {
		was := *symbol
		*symbol = "v" + strconv.Itoa(i+1) + "_" + was
		l.prog.Renamed = append(l.prog.Renamed, Renamed{Symbol: *symbol, Was: was})
	}
	// The names of the steps are in the program too (site.go).
	for _, fn := range l.prog.Funcs {
		if entry := l.stepNames[fn]; entry != nil && len(fn.Symbol) > significant {
			entry.Elems[0] = l.stringStatic(fn.Symbol)
		}
	}
}
