// Command varesmith writes a random Varemara program (SPEC §22.7).
//
//	varesmith -seed N [-size S] [-pure] [-no-<feature>]... [-only <feature>,...]
//
// The program is valid, it ends, and it prints the same every time. The same
// seed and size give the same bytes on every machine. The size is the number of
// statements. With -pure the program means the same in Go. A feature is a part of
// the language, and "varesmith -h" lists them: with -no-<feature> the program does
// without it, and with -only it has no other ones.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	seed := flag.Uint64("seed", 1, "the number that the program is made from")
	size := flag.Int("size", 100, "how many statements the program has")
	pure := flag.Bool("pure", false, "write a program that means the same in Go")
	only := flag.String("only", "", "the features that the program has, with commas between them (default: all)")
	off := map[string]*bool{}
	for _, f := range features {
		off[f.name] = flag.Bool("no-"+f.name, false, "leave out: "+f.what)
	}
	flag.Parse()
	on, unknown := chosen(*only, *pure)
	for name, isOff := range off {
		if *isOff {
			delete(on, name)
		}
	}
	if unknown != "" {
		fmt.Fprintf(os.Stderr, "varesmith: no such feature: %q\n", unknown)
		os.Exit(2)
	}
	if flag.NArg() > 0 || *size < 1 {
		flag.Usage()
		os.Exit(2)
	}
	if _, err := os.Stdout.WriteString(generate(*seed, *size, *pure, on)); err != nil {
		fmt.Fprintln(os.Stderr, "varesmith:", err)
		os.Exit(1)
	}
}

// chosen returns the features that a list names, or all of them when it is empty,
// and a name that is none. A pure program has only the ones that mean the same in
// Go.
func chosen(list string, pure bool) (on map[string]bool, unknown string) {
	on, there := map[string]bool{}, map[string]bool{}
	for _, f := range features {
		there[f.name] = f.pure || !pure
		on[f.name] = there[f.name] && list == ""
	}
	if list == "" {
		return on, ""
	}
	for name := range strings.SplitSeq(list, ",") {
		if !there[name] {
			return on, name
		}
		on[name] = true
	}
	return on, ""
}
