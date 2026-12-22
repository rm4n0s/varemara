// Command varecheck compares what a backend wrote in the checked mode with the
// lowered form that it was written from (SPEC §22.5). It shares no code with the
// compiler.
//
//	varecheck -lowered file                  read the lowered form, and count what it has
//	varecheck -lowered file -native program  compare the code of an executable or an object file
//	varecheck -lowered file -native program -entry name -base address
//	                                         the same for an executable that was built with -entry and -base
//	varecheck -lowered file -c program.c     compare the C of the C backend
//	varecheck -version                       print the version
//
// The exit code is 0 when everything is shown, 1 when something is not, and 2
// for a file that cannot be read and for a wrong command line.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rm4n0s/varemara/check/lowered"
	"github.com/rm4n0s/varemara/check/native"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// The exit codes.
const (
	exitGood     = 0
	exitNotShown = 1
	exitFailed   = 2
)

// run does what the arguments say and returns the exit code.
func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("varecheck", flag.ContinueOnError)
	flags.SetOutput(errOut)
	low := flags.String("lowered", "", "the `file` with the lowered form of the program")
	program := flags.String("native", "", "the executable or the object `file` that the native backend wrote")
	source := flags.String("c", "", "the C `file` that the C backend wrote")
	entry := flags.String("entry", "", "the `name` that the build got with -entry")
	base := flags.Uint64("base", 0, "the `address` that the build got with -base")
	version := flags.Bool("version", false, "print the version")
	if err := flags.Parse(args); err != nil {
		return exitFailed
	}
	switch {
	case *version && flags.NFlag() == 1 && flags.NArg() == 0:
		return say(out, exitGood, "varecheck "+Version)
	case *low == "" || *version || flags.NArg() != 0 || *program == "" && (*entry != "" || *base != 0) || *program != "" && *source != "":
		return say(errOut, exitFailed, "varecheck: give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone")
	}
	p, err := lowered.ReadFile(*low)
	if err != nil {
		return say(errOut, exitFailed, "varecheck: "+*low+": "+message(err))
	}
	var lines []string
	var shown bool
	switch {
	case *program != "":
		lines, shown, err = compareNative(p, *program, native.Options{Entry: *entry, Base: *base})
	case *source != "":
		lines, shown, err = compareC(p, *source)
	default:
		return say(out, exitGood, counts(p))
	}
	if err != nil {
		return say(errOut, exitFailed, "varecheck: "+*program+*source+": "+message(err))
	}
	code := exitGood
	if !shown {
		code = exitNotShown
	}
	return say(out, code, strings.Join(lines, "\n"))
}

// say writes a line and returns the exit code, or the one of a failure when the
// line cannot be written.
func say(w io.Writer, code int, line string) int {
	if _, err := fmt.Fprintln(w, line); err != nil {
		return exitFailed
	}
	return code
}
