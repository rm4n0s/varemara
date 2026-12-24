// Command varereduce makes a Varemara program small while a command says that it
// still shows what is looked for (SPEC §22.7).
//
//	varereduce -keep '<command>' file.vare > small.vare
//
// The command is run by "sh -c", with the path of a file behind it as its last
// argument. It ends with 0 while the program in that file shows what is looked
// for, and with another code when it does not:
//
//	varereduce -keep 'scripts/smith-differs.sh native gcc-release' main.vare
//
// It gets valid programs only. The directory of the file is one of its own, where
// the command may write. The program that is left is printed; how many programs
// were tried stands on the standard error output. The exit code is 1 when the
// command does not say yes to the program as it is, and 2 when varereduce cannot do
// its work.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/rm4n0s/errors"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run does the work of the command and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("varereduce", flag.ContinueOnError)
	flags.SetOutput(stderr)
	keep := flags.String("keep", "", "the command that ends with 0 while a program shows what is looked for")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 || *keep == "" {
		_, _ = fmt.Fprintln(stderr, "usage: varereduce -keep '<command>' file.vare")
		return 2
	}
	small, tried, err := reduceFile(flags.Arg(0), *keep)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "varereduce:", err)
		if e, ok := errors.FromError(err); ok && e.Tag == tagNotKept {
			return 1
		}
		return 2
	}
	if _, err := io.WriteString(stdout, small); err != nil {
		_, _ = fmt.Fprintln(stderr, "varereduce:", err)
		return 2
	}
	_, _ = fmt.Fprintf(stderr, "varereduce: %d programs tried\n", tried)
	return 0
}

// reduceFile makes the program in a file small, and says how many programs the
// command was asked about.
func reduceFile(name, command string) (string, int, error) {
	text, err := os.ReadFile(name)
	if err != nil {
		return "", 0, errors.NewErr(tagReadFailed, err).SetMetadata("file", name)
	}
	dir, err := os.MkdirTemp("", "varereduce")
	if err != nil {
		return "", 0, errors.NewErr(tagTempFailed, err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	r := &reducer{file: filepath.Join(dir, "main.vare")}
	r.keep = func() (bool, error) { return ask(command, r.file) }
	err = r.reduce(string(text))
	return r.text, r.asked, err
}

// ask runs the command for a file and reports whether it says yes.
func ask(command, file string) (bool, error) {
	cmd := exec.Command("sh", "-c", command+" '"+strings.ReplaceAll(file, "'", `'\''`)+"'")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	// 126 and 127 are the shell's: it cannot run the command.
	if code := cmd.ProcessState.ExitCode(); cmd.ProcessState != nil && code != 126 && code != 127 {
		return false, nil
	}
	return false, errors.NewErr(tagCommandFailed, err).SetMetadata("command", command, "output", strings.TrimSpace(out.String()))
}

// The tags of the errors of varereduce.
const (
	tagReadFailed    = "ReadFailed"
	tagTempFailed    = "TempFailed"
	tagCommandFailed = "CommandFailed"
)
