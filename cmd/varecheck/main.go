// Command varecheck compares what a backend wrote in the checked mode with the
// lowered form that it was written from (SPEC §22.5). It shares no code with the
// compiler.
//
//	varecheck -lowered file        read the lowered form, and count what it has
//	varecheck -version             print the version
//
// The exit code is 0 for a file that was read, and 2 for one that cannot be read
// and for a wrong command line. 1 is for what was not shown.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rm4n0s/varemara/check/lowered"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// The exit codes. 1 is what the validator could not show (step 30.4).
const (
	exitGood   = 0
	exitFailed = 2
)

// run does what the arguments say and returns the exit code.
func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("varecheck", flag.ContinueOnError)
	flags.SetOutput(errOut)
	low := flags.String("lowered", "", "the `file` with the lowered form of the program")
	version := flags.Bool("version", false, "print the version")
	if err := flags.Parse(args); err != nil {
		return exitFailed
	}
	switch {
	case *version && flags.NFlag() == 1 && flags.NArg() == 0:
		return say(out, exitGood, "varecheck "+Version)
	case *low == "" || *version || flags.NArg() != 0:
		return say(errOut, exitFailed, "varecheck: give -lowered <file>, or -version alone")
	}
	p, err := lowered.ReadFile(*low)
	if err != nil {
		return say(errOut, exitFailed, "varecheck: "+*low+": "+message(err))
	}
	return say(out, exitGood, counts(p))
}

// say writes a line and returns the exit code, or the one of a failure when the
// line cannot be written.
func say(w io.Writer, code int, line string) int {
	if _, err := fmt.Fprintln(w, line); err != nil {
		return exitFailed
	}
	return code
}
