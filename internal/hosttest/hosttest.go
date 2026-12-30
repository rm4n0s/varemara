// Package hosttest says what the machine that runs the tests can do, for the
// tests of the packages that internal/testutil itself stands on, which cannot
// import that package. Each function skips the test with the reason when the
// machine lacks what it needs.
package hosttest

import (
	"context"
	"debug/macho"
	stderrors "errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/std"
)

// assemblers are the names of GNU as for x86-64: the one of the system, and
// those of the cross tools of Linux and of Homebrew.
var assemblers = []string{"as", "x86_64-linux-gnu-as", "x86_64-elf-as"}

// GNUAs returns the path of a GNU as that assembles for x86-64 with the flag
// --64, and skips the test when there is none. The as of macOS is clang: it
// has other flags, and it chooses another of two encodings that mean the same,
// so nothing can be compared with it.
func GNUAs(t testing.TB) string {
	t.Helper()
	path, refused := findGNUAs(assemblers)
	if path == "" {
		reason := "none of " + strings.Join(assemblers, ", ") + " is installed"
		if len(refused) > 0 {
			reason = strings.Join(refused, ", ") + " is another assembler"
		}
		t.Skip("the test compares with GNU as for x86-64, which is not here: " + reason)
	}
	return path
}

// X86As returns the command of an assembler for x86-64 that reads the syntax of
// GNU as and writes an object file for Linux, with its flags: GNU as, or clang
// where there is none, as on a Mac. Of two encodings that mean the same clang
// chooses another one here and there, which a test that compares bytes has to know.
// Without either the test is skipped.
func X86As(t testing.TB) (command []string, isClang bool) {
	t.Helper()
	if path, _ := findGNUAs(assemblers); path != "" {
		return []string{path, "--64"}, false
	}
	path, err := exec.LookPath("clang")
	if err != nil {
		GNUAs(t) // which says what is missing
	}
	return []string{path, "--target=x86_64-unknown-linux-gnu", "-c", "-x", "assembler"}, true
}

// findGNUAs returns the path of the first of the names that is a GNU as for
// x86-64, or "" with the paths of the programs that are something else.
func findGNUAs(names []string) (string, []string) {
	var refused []string
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		// One for another processor does not know --64.
		out, err := exec.Command(path, "--64", "--version").Output()
		if err == nil && strings.Contains(string(out), "GNU assembler") {
			return path, nil
		}
		refused = append(refused, path)
	}
	return "", refused
}

// Timed returns the command that runs the program with the arguments and ends it
// after so many seconds: under timeout, which ends what the program started too
// and gives the exit code 124, or, on a machine without that tool, as a Mac before
// macOS 27, with a signal to the program alone.
func Timed(t testing.TB, seconds int, program string, args ...string) *exec.Cmd {
	t.Helper()
	return timed(t.Context(), "timeout", seconds, program, args)
}

func timed(ctx context.Context, tool string, seconds int, program string, args []string) *exec.Cmd {
	if path, err := exec.LookPath(tool); err == nil {
		cmd := exec.Command(path, append([]string{"-k", "5", strconv.Itoa(seconds), program}, args...)...)
		cmd.WaitDelay = outputDelay
		return cmd
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Cancel = func() error {
		cancel()
		return cmd.Process.Kill()
	}
	cmd.WaitDelay = outputDelay
	return cmd
}

// outputDelay is how long the output of a program is read after its end: what
// it started may hold that open, and so may a program that no signal ends, which
// a Mac has when Rosetta does not answer.
const outputDelay = 5 * time.Second

// NoIntel says why this Mac runs no program for x86-64 that was just built, or
// returns "". A program of the system is no proof: Rosetta has translated it before,
// and runs it even when it does not come to an end with a new one. The machine is
// asked once, since a Mac whose Rosetta does not answer takes 15 seconds to say so.
func NoIntel(t testing.TB) string {
	t.Helper()
	why, err := noIntel()
	if err != nil {
		t.Fatal(err)
	}
	return why
}

var noIntel = sync.OnceValues(func() (why string, err error) {
	dir, err := os.MkdirTemp("", "intel")
	if err != nil {
		return "", err
	}
	defer func() { err = stderrors.Join(err, os.RemoveAll(dir)) }()
	source, program := filepath.Join(dir, "intel.c"), filepath.Join(dir, "intel")
	if err := os.WriteFile(source, []byte("int main(void) { return 42; }\n"), 0o600); err != nil {
		return "", err
	}
	if out, err := exec.Command("clang", "-arch", "x86_64", "-o", program, source).CombinedOutput(); err != nil {
		return fmt.Sprintf("clang builds no program for x86-64: %v\n%s", err, out), nil
	}
	cmd := timed(context.Background(), "timeout", 10, program, nil)
	if err := cmd.Run(); cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 42 {
		return fmt.Sprintf("this Mac runs no new program for x86-64 (Rosetta is not installed, or does not answer): %v", err), nil
	}
	return "", nil
})

// RunsLinuxAMD64 reports whether this machine runs programs for Linux on x86-64.
func RunsLinuxAMD64() bool { return runtime.GOOS == "linux" && runtime.GOARCH == "amd64" }

// LinuxAMD64 skips the test on a machine that does not run programs for Linux
// on x86-64. The word what names the thing that the test would run or link.
func LinuxAMD64(t testing.TB, what string) {
	t.Helper()
	if !RunsLinuxAMD64() {
		t.Skipf("%s is for Linux on x86-64, and this machine is %s on %s", what, runtime.GOOS, runtime.GOARCH)
	}
}

// HasRuntime reports whether a program of Varemara can be linked and run on
// this machine through C: std/runtime has the layer over the C library of its
// system. The files without a system in their names are for Linux, and another
// system has files of its own (SPEC §23.2). internal/testutil has the same
// check (NeedRuntime) for the packages that can import it.
func HasRuntime(t testing.TB) bool {
	t.Helper()
	if runtime.GOOS == "linux" {
		return true
	}
	if os.Getenv(toldLinux) != "" {
		return false // the programs are for Linux, and this machine is another one
	}
	for _, pattern := range []string{"runtime/*_libc_" + runtime.GOOS + ".vare", "runtime/*_libc_" + runtime.GOOS + "_" + runtime.GOARCH + ".vare"} {
		files, err := fs.Glob(std.FS, pattern)
		if err != nil {
			t.Fatal(err)
		}
		if len(files) > 0 {
			return true
		}
	}
	return false
}

// NeedRuntime skips the test on a system without the runtime (HasRuntime). It
// stands before the program is run, behind everything that does not need it.
func NeedRuntime(t testing.TB) {
	t.Helper()
	if os.Getenv(toldLinux) != "" && !RunsLinuxAMD64() {
		t.Skipf("the program was built for Linux, and this machine is %s on %s", runtime.GOOS, runtime.GOARCH)
	}
	if !HasRuntime(t) {
		t.Skipf("no program of Varemara runs on %s/%s yet: std/runtime has no file *_libc_%s.vare or *_libc_%s_%s.vare, the layer over the C library of this system (for macOS docs/IMPLEMENTATION.md, step 50.2)", runtime.GOOS, runtime.GOARCH, runtime.GOOS, runtime.GOOS, runtime.GOARCH)
	}
}

// OpenCC returns the C compiler cc for a test that builds a program and reads
// the C, the flags or the diagnostics of the build. Where programs run it is cc
// itself. On a Mac without the runtime it is a script that runs cc and lets the
// linker leave the names of the missing layer open: the C is compiled with
// every flag and warning, and the program that comes out must not be run
// (NeedRuntime).
func OpenCC(t testing.TB, cc string) string {
	t.Helper()
	if runtime.GOOS != "darwin" || HasRuntime(t) {
		return cc
	}
	return openCC(t, cc, os.Getenv(toldLinux) != "")
}

// openCC writes the script of OpenCC and returns its path. For the tests of
// ToldLinux the C is compiled for x86-64, whose flags a build for linux/amd64 has.
func openCC(t testing.TB, cc string, told bool) string {
	t.Helper()
	path, err := exec.LookPath(cc)
	if err != nil {
		t.Skipf("the C compiler %s is not installed", cc)
	}
	script := filepath.Join(t.TempDir(), filepath.Base(cc))
	text := "#!/bin/sh\ncc='" + path + "'\n"
	if told {
		text += "set -- -arch x86_64 \"$@\"\n"
	}
	text += openLinker
	if err := os.WriteFile(script, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

// openLinker is the C compiler of OpenCC behind the line that names the one of the
// Mac. With -c nothing is linked, and a flag for the linker is a warning. The flags
// that only the linker of Linux knows, which a build for Linux has, are left out, and
// the same C gives the same program, as there.
const openLinker = `for a; do [ "$a" = -c ] && exec "$cc" "$@"; done
held=
for a; do
	shift
	case $held$a in
	-no-pie | -Xlinker--version-script=* | -Wl,-z,*) held= ;;
	-Xlinker) held=$a ;;
	*)
		set -- "$@" ${held:+"$held"} "$a"
		held=
		;;
	esac
done
exec "$cc" "$@" -Wl,-undefined,dynamic_lookup -Wl,-reproducible
`

// SetOpenCC makes the C compiler that a build finds by itself (the variable CC)
// the one of OpenCC, for a test that builds programs and does not run them.
// Where programs run nothing changes.
func SetOpenCC(t testing.TB) {
	t.Helper()
	if runtime.GOOS != "darwin" || HasRuntime(t) {
		return
	}
	t.Setenv("CC", OpenCC(t, "clang"))
}

// ObjectCC returns the C compiler cc for a test that builds a freestanding
// program into an object file for x86-64 and need not run it. On another
// machine than Linux on x86-64 clang is told the target, since it writes
// objects for every one; gcc writes them for one, so the test is skipped.
func ObjectCC(t testing.TB, cc string) string {
	t.Helper()
	if RunsLinuxAMD64() {
		return cc
	}
	if why := MissingCC(cc); why != "" {
		t.Skip(why)
	}
	if cc != "clang" {
		t.Skipf("the %s of this machine writes object files for %s on %s, and the program is for x86-64", cc, runtime.GOOS, runtime.GOARCH)
	}
	path, err := exec.LookPath(cc)
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(t.TempDir(), cc)
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec '"+path+"' --target=x86_64-unknown-linux-gnu \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

// TwinCC returns the C compiler cc for a test that builds a freestanding program
// through C and runs it, and the path of the object file to link and run: with a
// path of "" that is the one of the build. A freestanding program has no system of
// its own, so a Mac runs it too, on arm64 with Rosetta: there cc is clang as
// ObjectCC gives it, which compiles each file a second time with the same flags,
// for macOS on x86-64, into the object file at the path. When the build joins
// object files, their twins are joined into that file before the linker of the Mac
// refuses the ones for Linux; there is no file at the path when one of them has no
// twin, as the ones that the assembler of Varemara wrote. The path is "" as well
// where neither can run; LinuxAMD64 says so.
func TwinCC(t testing.TB, cc string) (compiler, twin string) {
	t.Helper()
	compiler = ObjectCC(t, cc)
	if runtime.GOOS != "darwin" {
		return compiler, ""
	}
	if why := NoIntel(t); why != "" {
		t.Log(why)
		return compiler, ""
	}
	dir := t.TempDir()
	script := filepath.Join(dir, cc)
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncompiler='"+compiler+"' cc='"+cc+"' dir='"+dir+"'\n"+twinScript), 0o755); err != nil {
		t.Fatal(err)
	}
	return script, filepath.Join(dir, "twin.o")
}

// twinScript is the C compiler of TwinCC behind the line that names the compiler
// for Linux, the one of the Mac and the directory of the twins. Mirror the relative paths of the
// objects so concurrent C jobs with identical basenames have separate twins.
const twinScript = `kind= out= last=
for a; do
	case $a in -c | -r) kind=$a ;; esac
	[ "$last" = -o ] && out=$a
	last=$a
done
case $kind in
-c)
	"$compiler" "$@" || exit
	case "$last" in *.s|*.S) exit 0 ;; esac
	part=$dir/part-${out#/}
	mkdir -p "$(dirname "$part")" || exit
	"$cc" -arch x86_64 "$@" -o "$part" || exit
	case "$out" in */objects/*) ;; *) cp "$part" "$dir/twin.o" ;; esac
	;;
-r)
	rm -f "$dir/twin.o"
	(
		last=
		for a; do
			shift
			case $last$a in -o*) ;; *.o) set -- "$@" "$dir/part-${a#/}" ;; esac
			last=$a
		done
		for a; do [ -f "$a" ] || exit 0; done
		"$cc" -arch x86_64 -nostdlib -r -o "$dir/twin.o" "$@"
	) || exit
	exec "$compiler" "$@"
	;;
*) exec "$compiler" "$@" ;;
esac
`

// TwinFlags returns the flags of clang that link a C program with the object file
// twin of TwinCC. The C of a freestanding program names what it exports and what
// it needs by their names in an object file, and the C compiler of a Mac puts a _
// in front of every name: the linker is told that the two are one function.
func TwinFlags(t testing.TB, twin string) []string {
	t.Helper()
	file, err := macho.Open(twin)
	if err != nil {
		t.Fatal(err)
	}
	const external, kind, undefined = 0x01, 0x0e, 0 // N_EXT, N_TYPE, N_UNDF of the format
	flags := []string{"-arch", "x86_64"}
	for _, s := range file.Symtab.Syms {
		switch {
		case s.Type&external == 0 || strings.HasPrefix(s.Name, "_"):
		case s.Type&kind == undefined:
			flags = append(flags, "-Wl,-alias,_"+s.Name+","+s.Name)
		default:
			flags = append(flags, "-Wl,-alias,"+s.Name+",_"+s.Name)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return flags
}

// objectLinker is a C compiler that compiles and links nothing: what it is asked
// to link is the object file of the native backend, which it copies in the place
// of the program, and what it is asked to compile is a file that says so.
const objectLinker = `#!/bin/sh
out= last= object=
for a in "$@"; do
	case $last in -o) out=$a ;; esac
	case $a in */program.o) object=$a ;; esac
	last=$a
done
[ -n "$out" ] || exit 0
if [ -n "$object" ]; then cp "$object" "$out"; else echo 'nothing was compiled' > "$out"; fi
chmod +x "$out"
`

// LinkCC returns the C compiler cc for a test that links a native program for
// Linux on x86-64 with C and does not run it. A machine of another kind has no C
// library for that system: there it is a script, and the program is the object
// file that the native backend wrote for the linker.
func LinkCC(t testing.TB, cc string) string {
	t.Helper()
	if RunsLinuxAMD64() {
		return cc
	}
	script := filepath.Join(t.TempDir(), "cc")
	if err := os.WriteFile(script, []byte(objectLinker), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

// MissingCC says why the C compiler cc cannot be used under that name, or
// returns "": it is not installed, or it is a gcc that is clang, as on a Mac.
func MissingCC(cc string) string {
	if _, err := exec.LookPath(cc); err != nil {
		return "the C compiler " + cc + " is not installed"
	}
	if cc == "gcc" {
		if out, err := exec.Command(cc, "--version").Output(); err == nil && strings.Contains(string(out), "clang version ") {
			return "the command gcc of this machine is clang, and gcc itself is not installed"
		}
	}
	return ""
}
