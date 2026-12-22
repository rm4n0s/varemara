// Command varesmith writes a random Varemara program (SPEC §22.7).
//
//	varesmith -seed N [-size S] [-pure]
//
// The program is valid, it ends, and it prints the same every time. The same
// seed and size give the same bytes on every machine. The size is the number of
// statements. With -pure the program means the same in Go.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	seed := flag.Uint64("seed", 1, "the number that the program is made from")
	size := flag.Int("size", 100, "how many statements the program has")
	pure := flag.Bool("pure", false, "write a program that means the same in Go")
	flag.Parse()
	if flag.NArg() > 0 || *size < 1 {
		flag.Usage()
		os.Exit(2)
	}
	if _, err := os.Stdout.WriteString(generate(*seed, *size, *pure)); err != nil {
		fmt.Fprintln(os.Stderr, "varesmith:", err)
		os.Exit(1)
	}
}
