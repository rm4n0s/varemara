package e2e

import (
	"bytes"
	"debug/elf"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// debugDir holds the programs and the commands of the tests of the debug
// information (SPEC §25.5): a directory for each program, with its
// main.vare, the commands for gdb in gdb.txt and what gdb says in want.txt.
const debugDir = "../../testdata/debug"

// needTool skips the test when the tool is not installed, with a message that
// names it.
func needTool(t *testing.T, tool string) string {
	t.Helper()
	path, err := exec.LookPath(tool)
	if err != nil {
		t.Skipf("%s is not installed: the debug information is not checked with it", tool)
	}
	return path
}

// needDwarfdump returns the dwarfdump of LLVM, and skips the test when there is
// none. The tools of Apple have it under the name dwarfdump; on another system
// the command of that name is the one of libdwarf, which has other flags.
func needDwarfdump(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("llvm-dwarfdump"); err != nil && runtime.GOOS == "darwin" {
		return needTool(t, "dwarfdump")
	}
	return needTool(t, "llvm-dwarfdump")
}

// nativePrograms returns the directories of the programs of testdata/run and of
// the examples that the native backend builds, by their names in a test.
func nativePrograms(t *testing.T) map[string]string {
	t.Helper()
	dirs := map[string]string{}
	for root, prefix := range map[string]string{runDir: "", examplesDir: "examples/"} {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			// The programs that have a script of their own are for another
			// machine (kernel_test.go), and those with a file skip-native are
			// not built natively yet.
			dir := filepath.Join(root, entry.Name())
			if _, err := os.Stat(filepath.Join(dir, "run.sh")); entry.IsDir() && err != nil && testutil.NativeFor(dir) && testutil.IsProgram(t, dir) {
				dirs[prefix+entry.Name()] = dir
			}
		}
	}
	if len(dirs) == 0 {
		t.Fatal("no program found")
	}
	return dirs
}

// TestDebugVerify builds every program of testdata/run and every example with
// debug information, natively, and asks llvm-dwarfdump to check what was
// written: it finds no error. For arm64 it does so for the programs with vectors, whose
// functions have both kinds of frame, the examples and the programs of the debugger tests.
func TestDebugVerify(t *testing.T) {
	verifyPrograms(t, testutil.BuildLinuxCompiler(t), "")
}

// TestDebugVerifyWindows does it with the programs for Windows. None of them runs, so
// it needs no Wine; without the gcc of MinGW the ones with C are skipped.
// covers native-windows: VR-3456
func TestDebugVerifyWindows(t *testing.T) {
	verifyPrograms(t, testutil.BuildCompiler(t), windowsTarget)
}

// TestDebugVerifyMac asks Apple's dwarfdump to check the native executable
// or the symbols that dsymutil collected for an external link.
func TestDebugVerifyMac(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("checking Apple silicon debug information needs a Mac with arm64")
	}
	verifyPrograms(t, testutil.BuildCompiler(t), "darwin/arm64")
}

func verifyPrograms(t *testing.T, compiler, target string) {
	t.Helper()
	dwarfdump := needDwarfdump(t)
	dirs := nativePrograms(t)
	type build struct {
		dir   string
		flags []string // of another target than linux/amd64
	}
	builds := map[string]build{}
	var others []testutil.Variant
	if target == "" {
		for _, target := range []string{arm64Target, riscv64Target} {
			if list := testutil.NativeCrossVariants(t, target); len(list) > 0 {
				others = append(others, list[0])
			}
		}
	}
	entries, err := os.ReadDir(debugDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		dirs["debug/"+entry.Name()] = filepath.Join(debugDir, entry.Name())
	}
	for name, dir := range dirs {
		if target == windowsTarget && testutil.SkippedOn(t, target, dir) != "" {
			continue
		}
		builds[name] = build{dir: dir}
		switch target {
		case "darwin/arm64":
			// A host build uses the host CPU and assembly checks. An
			// explicit cross target would also apply emulator exclusions.
			builds[name] = build{dir, []string{"-backend", "native"}}
		case windowsTarget:
			builds[name] = build{dir, []string{"-backend", "native", "-target", target}}
		}
		_, err := os.Stat(filepath.Join(dir, "simd"))
		for _, v := range others {
			if (err == nil || strings.Contains(name, "/")) && testutil.LeftOut(t, v, dir) == "" {
				builds[name+strings.TrimPrefix(v.Name, "native")] = build{dir, v.Flags}
			}
		}
	}
	t.Run("programs", func(t *testing.T) {
		for _, name := range slices.Sorted(maps.Keys(builds)) {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				b := builds[name]
				if b.flags == nil {
					verifyDebug(t, dwarfdump, testutil.BuildLinuxProgram(t, compiler, b.dir, "-debug"))
					return
				}
				if target == "darwin/arm64" {
					needLinuxC(t, b.dir)
				}
				program := testutil.BuildProgram(t, compiler, b.dir, append([]string{"-debug"}, b.flags...)...)
				if target == "darwin/arm64" && hasFile(t, program+".dSYM", "Contents/Info.plist") {
					program += ".dSYM"
				}
				verifyDebug(t, dwarfdump, program)
			})
		}
	})
}

// verifyDebug asks dwarfdump to check the debug information of the program.
func verifyDebug(t *testing.T, dwarfdump, program string) {
	t.Helper()
	out, err := testutil.Timed(t, 600, dwarfdump, "--verify", program).CombinedOutput()
	if err != nil && !onlyOfMinGW(string(out)) {
		t.Errorf("dwarfdump --verify: %v\n%s", err, tail(out))
	}
	// Apple's dwarfdump accepts an executable without any debug information.
	if bytes.Contains(out, []byte("file format Mach-O arm64")) && !bytes.Contains(out, []byte(".vare")) {
		t.Errorf("no Varemara compilation unit in %s:\n%s", program, tail(out))
	}
	// A warning is a finding too: an entry that says that it has children and
	// has none, and the like. In a program that has the unit of the compiler
	// alone: the unit that gcc writes for a file of C has warnings of its own.
	if bytes.Contains(out, []byte("unit: 1 / 1,")) && bytes.Contains(out, []byte("warning:")) {
		t.Errorf("dwarfdump --verify has warnings:\n%s", tail(out))
	}
}

// TestDebugKernel is TestDebugVerify and TestDebugFrames for the kernel, which
// the compiler builds on any machine without being told that it is another.
func TestDebugKernel(t *testing.T) {
	dwarfdump := needDwarfdump(t)
	kernel := buildKernel(t, testutil.BuildCompiler(t), "-debug")
	f, err := elf.Open(kernel)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if f.Section(".debug_info") == nil {
		t.Fatal("the kernel has no debug information")
	}
	verifyDebug(t, dwarfdump, kernel)
	checkFrames(t, dwarfdump, kernel)
}

// onlyOfMinGW says whether every error that llvm-dwarfdump reports stands under a unit that
// the gcc of MinGW wrote and not this compiler: one of its start code or its library
// ("../crt/pesect.c"), which its linker puts into a program that uses C, or one of a C file
// of the program ("./other.c", where llvm-dwarfdump 23 cannot read DW_OP_const_type). The
// one unit of this compiler has the name of a file in Varemara.
func onlyOfMinGW(report string) bool {
	units, _, _ := strings.Cut(report, "Verifying dwo Units...")
	parts := strings.Split(units, "Verifying unit: ")
	theirs := 0
	for _, part := range parts {
		n := strings.Count(part, "error:")
		_, name, _ := strings.Cut(part, ", \"")
		if name, _, _ = strings.Cut(name, "\""); n > 0 && !strings.HasSuffix(name, ".c") && !strings.HasSuffix(name, ".S") {
			return false
		}
		theirs += n
	}
	// The end of the report counts the errors by their kinds, in lines that start with "error: ".
	rest := report[len(units):]
	for line := range strings.Lines(rest) {
		if strings.HasPrefix(line, "error: ") && !strings.Contains(line, " occurred ") && !strings.HasPrefix(line, "error: Aggregated error counts") {
			return false
		}
	}
	return theirs > 0
}

// TestOnlyOfMinGW has reports with errors in different places.
func TestOnlyOfMinGW(t *testing.T) {
	const ours, theirs = "Verifying unit: 1 / 2, \"main.vare\"\n", "Verifying unit: 2 / 2, \"../math/copysign.c\"\n"
	const wrong, end = "error: DIE contains invalid DWARF expression:\n", "Verifying dwo Units...\nVerifying .debug_line...\n"
	const counts = "error: Aggregated error counts:\nerror: Invalid DWARF expressions occurred 1 time(s).\nErrors detected.\n"
	for _, tt := range []struct {
		report string
		want   bool
	}{
		{ours + theirs + wrong + end + counts, true},
		{ours + "Verifying unit: 2 / 2, \"./other.c\"\n" + wrong + end + counts, true},
		{ours + wrong + theirs + end + counts, false},
		{ours + wrong + theirs + wrong + end + counts, false},
		{ours + theirs + end + "error: .debug_line[0x00000000].row[1] decreases in address\n" + counts, false},
		{ours + theirs + wrong + end + "error: .debug_line[0x00000000].row[1] decreases in address\n" + counts, false},
		{wrong + ours + theirs + end, false},
		{ours + theirs + end, false},
		{"the tool did not start", false},
	} {
		if got := onlyOfMinGW(tt.report); got != tt.want {
			t.Errorf("%v, want %v, for\n%s", got, tt.want, tt.report)
		}
	}
}

// tail returns the end of what a tool said, so that a long report does not
// hide the test.
func tail(out []byte) string {
	const keep = 4000
	if len(out) > keep {
		return "[cut]\n" + string(out[len(out)-keep:])
	}
	return string(out)
}

// TestDebugFrames asks llvm-dwarfdump for the frames of the programs of the
// debugger tests: every function has an entry of the table of frames that
// covers it, and the entries are as the native backend writes its frames.
func TestDebugFrames(t *testing.T) {
	dwarfdump := needDwarfdump(t)
	compiler := testutil.BuildLinuxCompiler(t)
	program := testutil.BuildLinuxProgram(t, compiler, filepath.Join(debugDir, "lines"), "-debug")
	checkFrames(t, dwarfdump, program)
}

// checkFrames asks dwarfdump for the table of frames of the program: it has the
// entries of a function with a frame of the native backend.
func checkFrames(t *testing.T, dwarfdump, program string) {
	t.Helper()
	out, err := testutil.Timed(t, 60, dwarfdump, "--debug-frame", program).CombinedOutput()
	if err != nil {
		t.Fatalf("dwarfdump --debug-frame: %v\n%s", err, tail(out))
	}
	text := string(out)
	for _, want := range []string{
		"DW_CFA_def_cfa: RSP +8",
		"DW_CFA_def_cfa_offset: +16",
		"DW_CFA_offset: RBP -16",
		"DW_CFA_def_cfa_register: RBP",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the table of frames has no %q", want)
		}
	}
}

// gdbNoise is what gdb says that depends on the run: addresses, the number of
// the process.
var (
	gdbAddress = regexp.MustCompile(`0x[0-9a-f]+`)
	gdbProcess = regexp.MustCompile(`process \d+`)
)

// startLine is a line of the file of the library that starts every program: it is in
// each backtrace, and moves with every change of that file.
var startLine = regexp.MustCompile(`(\bstart_hosted\.vare):\d+`)

// TestDebugGDB runs gdb on the programs of testdata/debug with the commands of
// their gdb.txt: break, run, backtrace and the like. What gdb says is the
// golden file, after the addresses are taken out. It is what the gdb of the machine says: another version may word a line differently.
// covers: VR-2363
func TestDebugGDB(t *testing.T) {
	testutil.NeedNative(t) // no gdb helps a machine that cannot run the program
	eachDebugged(t, func(t *testing.T, compiler, dir string) {
		program := testutil.BuildProgram(t, compiler, dir, "-debug", "-backend", "native")
		compareGolden(t, filepath.Join(dir, "want.txt"), askGDB(t, dir, filepath.Join(dir, "gdb.txt"), program))
	})
}

// TestDebugGDBARM64 is TestDebugGDB for arm64: the emulator runs the program and does what
// gdb asks for (its flag -g), so gdb joins a program that has started in the place of
// starting it. The golden files are want-arm64.txt.
// covers native-arm64: VR-2354 VR-2357 VR-2360 VR-3351
func TestDebugGDBARM64(t *testing.T) { debugInEmulator(t, arm64Target, "want-arm64.txt") }

// TestDebugGDBRISCV64 is TestDebugGDBARM64 for RISC-V, with want-riscv64.txt.
// covers native-riscv64: VR-2355 VR-2357 VR-2360 VR-2368 VR-3420
func TestDebugGDBRISCV64(t *testing.T) { debugInEmulator(t, riscv64Target, "want-riscv64.txt") }

func debugInEmulator(t *testing.T, target, golden string) {
	t.Helper()
	flags := testutil.NativeCrossVariants(t, target)
	if len(flags) == 0 {
		t.Skip("there is no emulator for " + target)
	}
	runner := testutil.Runner(t, flags[0].Target)
	eachDebugged(t, func(t *testing.T, compiler, dir string) {
		program := testutil.BuildProgram(t, compiler, dir, append([]string{"-debug"}, flags[0].Flags...)...)
		// The name of a socket has room for 108 bytes.
		work, err := os.MkdirTemp("", "gdb")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(work) })
		socket, commands := filepath.Join(work, "s"), filepath.Join(work, "gdb.txt")
		text := strings.Replace(string(readFile(t, filepath.Join(dir, "gdb.txt"))), "run\n", "target remote "+socket+"\ncontinue\n", 1)
		if err := os.WriteFile(commands, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := testutil.Timed(t, 120, runner.Command[0], append(slices.Clone(runner.Command[1:]), "-g", socket, program)...)
		cmd.Env = append(os.Environ(), "VAREMARA_PRINT_FD=1")
		var out bytes.Buffer
		cmd.Stdout = &out // the emulator has words of its own for the end
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		for range 600 {
			if _, err := os.Stat(socket); err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		got := askGDB(t, dir, commands, program)
		// What the program printed stands behind it. It ends by itself, or with gdb.
		_ = cmd.Wait()
		got = append(got, out.Bytes()...)
		compareGolden(t, filepath.Join(dir, golden), bytes.ReplaceAll(got, []byte(socket), []byte("SOCKET")))
	})
}

// eachDebugged runs the test for each directory of testdata/debug.
func eachDebugged(t *testing.T, test func(t *testing.T, compiler, dir string)) {
	t.Helper()
	entries, err := os.ReadDir(debugDir)
	if err != nil {
		t.Fatal(err)
	}
	needTool(t, "gdb")
	compiler := testutil.BuildCompiler(t)
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			t.Parallel()
			dir, err := filepath.Abs(filepath.Join(debugDir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			test(t, compiler, dir)
		})
	}
}

// askGDB returns what gdb says of the program with the commands of the file, without
// what differs from run to run.
func askGDB(t *testing.T, dir, commands, program string) []byte {
	t.Helper()
	printers, err := filepath.Abs("../../scripts/gdb/varemara.py")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-q", "-batch", "-nx",
		"-ex", "set pagination off", "-ex", "set confirm off", "-ex", "set width 0", "-ex", "set height 0",
		"-ex", "set style enabled off", "-ex", "set disable-randomization on"}
	// A program with a file "printers" is read with the printers of
	// scripts/gdb/varemara.py (step 43.2).
	if _, err := os.Stat(filepath.Join(dir, "printers")); err == nil {
		args = append(args, "-ex", "source "+printers)
	}
	cmd := testutil.Timed(t, 600, "gdb", append(args, "-x", commands, program)...)
	// The files are named by their place in the module, and gdb finds
	// them from the root of it.
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DEBUGINFOD_URLS=", "LC_ALL=C")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("gdb: %v\n%s", err, out.String())
	}
	got := gdbAddress.ReplaceAll(out.Bytes(), []byte("0xADDR"))
	got = gdbProcess.ReplaceAll(got, []byte("process PID"))
	got = startLine.ReplaceAll(got, []byte("$1:LINE"))
	return bytes.ReplaceAll(got, []byte(program), []byte("PROGRAM"))
}

// compareGolden compares what a debugger said with the golden file, which
// -update writes again.
func compareGolden(t *testing.T, want string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(want, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	wantText, err := os.ReadFile(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, wantText) {
		t.Errorf("the debugger says\n%s\nwant\n%s", got, wantText)
	}
}

var (
	lldbProcess = regexp.MustCompile(`Process \d+`)
	lldbOffset  = regexp.MustCompile(` \+ \d+ at `)
)

// TestDebugLLDB runs lldb on the programs of testdata/debug that have a file
// lldb.txt, with its commands: it reads the same sections, and shows the
// names and the types of the variables as C structs. The golden file is
// want-lldb.txt, after the addresses and the number of the process are taken
// out.
func TestDebugLLDB(t *testing.T) {
	if !testutil.NativeHost() {
		t.Skip("lldb needs a native program for this machine")
	}
	lldb := needTool(t, "lldb")
	if runtime.GOOS == "darwin" && os.Getenv("VAREMARA_TEST_LLDB") != "1" {
		// With developer mode off, debugserver waits for an interactive
		// authorization dialog while the child is suspended. The symbol
		// and breakpoint tests below need no debugging privileges.
		mode, err := testutil.Timed(t, 10, "/usr/sbin/DevToolsSecurity", "-status").CombinedOutput()
		if err != nil {
			t.Skipf("cannot check LLDB authorization: %v: %s", err, mode)
		}
		if !bytes.Contains(mode, []byte("enabled")) {
			t.Skipf("live LLDB needs macOS debugger authorization: %s", mode)
		}
	}
	entries, err := os.ReadDir(debugDir)
	if err != nil {
		t.Fatal(err)
	}
	compiler := testutil.BuildCompiler(t)
	found := false
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(debugDir, name, "lldb.txt")); err != nil {
			continue
		}
		found = true
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir, err := filepath.Abs(filepath.Join(debugDir, name))
			if err != nil {
				t.Fatal(err)
			}
			program := testutil.BuildProgram(t, compiler, dir, "-debug", "-backend", "native")
			cmd := testutil.Timed(t, 600, lldb, "--batch", "--no-lldbinit", "-s", filepath.Join(dir, "lldb.txt"), program)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "LC_ALL=C", "NO_COLOR=1")
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			if err := cmd.Run(); err != nil {
				t.Fatalf("lldb: %v\n%s", err, out.String())
			}
			got := bytes.ReplaceAll(out.Bytes(), []byte(filepath.Join(dir, "lldb.txt")), []byte("lldb.txt"))
			want := filepath.Join(dir, "want-lldb.txt")
			got = withoutPlaces(got, program)
			if runtime.GOOS == "darwin" {
				// Apple's LLDB names a different processor and formats
				// its startup messages differently. Check every stop,
				// stack frame and variable against the same transcript.
				expected := lldbSession(t, readFile(t, want))
				if actual := lldbSession(t, got); actual != expected {
					t.Errorf("LLDB session:\n%s\nwant:\n%s", actual, expected)
				}
				return
			}
			compareGolden(t, want, got)
		})
	}
	if !found {
		t.Fatal("no program of testdata/debug has a file lldb.txt")
	}
}

// lldbSession keeps the breakpoint hits, frames, printed values and exit
// status. The command echo and process launch notices vary between LLDBs.
func lldbSession(t *testing.T, transcript []byte) string {
	t.Helper()
	var session []string
	var printing bool
	for line := range strings.Lines(string(transcript)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "(lldb)") {
			printing = strings.HasPrefix(line, "(lldb) frame variable")
			continue
		}
		switch {
		case strings.HasPrefix(line, "Process PID exited with status"):
			session = append(session, line)
		case strings.HasPrefix(line, "Process "):
			continue
		case printing && line != "", strings.Contains(line, "stop reason = breakpoint"), strings.HasPrefix(strings.TrimPrefix(line, "* "), "frame #"):
			session = append(session, line)
		}
	}
	if len(session) == 0 || !strings.HasPrefix(session[len(session)-1], "Process PID exited with status = 0 ") {
		t.Fatalf("no successful exit in LLDB transcript:\n%s", transcript)
	}
	return strings.Join(session, "\n")
}

// TestLLDBSession checks that startup text can change but the live values,
// breakpoint reasons and caller lines cannot.
func TestLLDBSession(t *testing.T) {
	transcript := readFile(t, filepath.Join(debugDir, "vars", "want-lldb.txt"))
	want := lldbSession(t, transcript)
	for _, tt := range []struct {
		from, to string
		same     bool
	}{
		{"(x86_64)", "(arm64)", true},
		{"breakpoint 3.1", "breakpoint 3.2", false},
		{"inner = 6", "inner = 7", false},
		{"main.main at main.vare:78", "main.main at main.vare:79", false},
		{"cap = 4", "cap = 2", false},
	} {
		got := bytes.ReplaceAll(transcript, []byte(tt.from), []byte(tt.to))
		if bytes.Equal(got, transcript) || (lldbSession(t, got) == want) != tt.same {
			t.Errorf("unexpected comparison after changing %q to %q", tt.from, tt.to)
		}
	}
}

// withoutPlaces returns what lldb says of the program without what another build
// or another run has in another place: the path, the addresses and the number of
// the process.
func withoutPlaces(said []byte, program string) []byte {
	said = bytes.ReplaceAll(said, []byte(program), []byte("PROGRAM"))
	said = gdbAddress.ReplaceAll(said, []byte("0xADDR"))
	said = lldbProcess.ReplaceAll(said, []byte("Process PID"))
	said = startLine.ReplaceAll(said, []byte("$1:LINE"))
	return lldbOffset.ReplaceAll(said, []byte(" + OFFSET at "))
}

// TestDebugBreakpoints is the part of TestDebugLLDB that starts no program, on
// any machine with lldb: it reads the program for Linux, and finds the lines and
// the functions of the breakpoints of lldb.txt where want-lldb.txt has them.
func TestDebugBreakpoints(t *testing.T) {
	lldb := needTool(t, "lldb")
	lists, err := filepath.Glob(filepath.Join(debugDir, "*", "lldb.txt"))
	if err != nil || len(lists) == 0 {
		t.Fatalf("no program of testdata/debug has a file lldb.txt: %v", err)
	}
	compiler := testutil.BuildLinuxCompiler(t)
	for _, list := range lists {
		dir := filepath.Dir(list)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			program := testutil.BuildLinuxProgram(t, compiler, dir, "-debug")
			args := []string{"--batch", "--no-lldbinit"}
			for command := range strings.Lines(string(readFile(t, list))) {
				if strings.HasPrefix(command, "breakpoint set ") {
					args = append(args, "-o", strings.TrimSpace(command))
				}
			}
			cmd := testutil.Timed(t, 120, lldb, append(args, program)...)
			cmd.Env = append(os.Environ(), "LC_ALL=C", "NO_COLOR=1")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, out)
			}
			breakpoints := func(said []byte) (list []string) {
				for line := range strings.Lines(string(said)) {
					if strings.HasPrefix(line, "Breakpoint ") {
						list = append(list, line)
					}
				}
				return list
			}
			got, want := breakpoints(withoutPlaces(out, program)), breakpoints(readFile(t, filepath.Join(dir, "want-lldb.txt")))
			if len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("the breakpoints are\n%swant\n%s%s", strings.Join(got, ""), strings.Join(want, ""), out)
			}
		})
	}
}

// debugSectionsOf returns the bytes of the sections that a debugger reads, by
// name.
func debugSectionsOf(t *testing.T, program []byte) map[string][]byte {
	t.Helper()
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	sections := map[string][]byte{}
	for _, s := range f.Sections {
		if strings.HasPrefix(s.Name, ".debug_") {
			if sections[s.Name], err = s.Data(); err != nil {
				t.Fatal(err)
			}
		}
	}
	return sections
}

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestDebugSameBytes builds the same module in two directories: the program
// is the same bytes (SPEC §22.12), natively and through each C compiler.
func TestDebugSameBytes(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(debugDir, "methods", "main.vare"))
	if err != nil {
		t.Fatal(err)
	}
	// The module is at two places, one of them deeper; a build starts in the
	// directory of the module, and says "." for it. A third has another
	// name of the module: the program is not the same, since its traces name
	// the module, but what a debugger reads is, for the files are named by
	// their place in the module.
	dirs := []string{filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "x", "y", "z", "a"), filepath.Join(t.TempDir(), "b")}
	for i, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.vare"), src, 0o644); err != nil {
			t.Fatal(err)
		}
		module := []string{"example.com/a", "example.com/a", "other.org/b"}[i]
		if err := os.WriteFile(filepath.Join(dir, "vare.mod"), []byte("module "+module+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ways := map[string][]string{"native": {"-backend", "native"}}
	for _, cc := range testutil.CCs(t) {
		ways[cc] = []string{"-backend", "c", "-cc", cc}
	}
	for _, way := range slices.Sorted(maps.Keys(ways)) {
		t.Run(way, func(t *testing.T) {
			var compiler string
			if way == "native" {
				compiler = testutil.BuildLinuxCompiler(t) // no program is run
			} else {
				testutil.NeedRuntime(t)
				compiler = testutil.BuildCompiler(t)
			}
			var built [][]byte
			for _, dir := range dirs[:2] {
				out := filepath.Join(t.TempDir(), "program")
				cmd := testutil.CompilerCommand(t, compileLimit, compiler, append([]string{"build", "-no-cache", "-debug", "-o", out}, append(ways[way], ".")...)...)
				cmd.Dir = dir
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s: %v\n%s", dir, err, output)
				}
				data, err := os.ReadFile(out)
				if err != nil {
					t.Fatal(err)
				}
				built = append(built, data)
			}
			if !bytes.Equal(built[0], built[1]) {
				t.Errorf("the same module in %s and in %s gives two programs", dirs[0], dirs[1])
			}
			if way != "native" {
				return // through C the lines have the names of the C backend
			}
			out := filepath.Join(t.TempDir(), "program")
			cmd := testutil.CompilerCommand(t, compileLimit, compiler, "build", "-no-cache", "-debug", "-backend", "native", "-o", out, ".")
			cmd.Dir = dirs[2]
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", dirs[2], err, output)
			}
			a, b := debugSectionsOf(t, built[0]), debugSectionsOf(t, readFile(t, out))
			if len(a) != 4 {
				t.Errorf("%d sections", len(a))
			}
			for name, data := range a {
				if !bytes.Equal(data, b[name]) {
					t.Errorf("%s of the module named example.com/a and of the one named other.org/b differ", name)
				}
			}
		})
	}
}

// debugPlace finds where a debugger of a list of commands stops: the line of
// main.vare, or the function of the package main, by its name in Varemara or in C.
var debugPlace = regexp.MustCompile(`(?m)^(?:t?break |breakpoint set )(?:main\.vare:|--file main\.vare --line )(\d+)$|^(?:t?break |breakpoint set --name )(?:\*main_|main\.)(\w+(?:\.\w+)?)$`)

// TestMacDebugScopes checks what LLDB can read even without permission to
// launch a process. Line 63 is inside the block of inner, line 73 outside.
func TestMacDebugScopes(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("this checks the native Apple silicon debugger")
	}
	dir := filepath.Join(debugDir, "vars")
	program := testutil.BuildProgram(t, testutil.BuildCompiler(t), dir, "-debug", "-backend", "native")
	lldb := needTool(t, "lldb")
	for _, tt := range []struct {
		line  string
		inner bool
	}{{"63", true}, {"73", false}} {
		t.Run(tt.line, func(t *testing.T) {
			query := "image lookup -v -f main.vare -l " + tt.line
			out, err := testutil.Timed(t, 120, lldb, "--batch", "--no-lldbinit", "-o", query, program).CombinedOutput()
			if err != nil {
				t.Fatalf("lldb: %v\n%s", err, out)
			}
			seen := func(name, typ string) bool {
				return bytes.Contains(out, fmt.Appendf(nil, "name = %q, type = %q", name, typ))
			}
			for _, v := range [][2]string{
				{"total", "int"}, {"n", "int"}, {"label", "string"}, {"p", "main.Point"},
				{"shape", "main.Shape"}, {"list", "[]int"}, {"dyn", "[dynamic]int"},
				{"ages", "map[string]int"}, {"failed", "error"}, {"z", "complex128"},
			} {
				if !seen(v[0], v[1]) {
					t.Errorf("missing %s of type %s in %s", v[0], v[1], out)
				}
			}
			if seen("inner", "int") != tt.inner {
				t.Errorf("wrong scope for inner at line %s:\n%s", tt.line, out)
			}
		})
	}
}

// TestDebugMac checks embedded debug information and the PROGRAM.dSYM
// bundle of an external link (SPEC §25.5). dwarfdump finds nothing wrong
// in it, and lldb, without starting the program, finds the places of gdb.txt and lldb.txt at the lines of the Varemara
// source: a line at itself, and a function between its head and its last line.
func TestDebugMac(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the debug information of a program for macOS is read on a Mac, and this machine is %s", runtime.GOOS)
	}
	testutil.NeedRuntime(t)
	lldb, dwarfdump := needTool(t, "lldb"), needDwarfdump(t)
	sources, err := filepath.Glob(filepath.Join(debugDir, "*", "main.vare"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no program in %s: %v", debugDir, err)
	}
	compiler := testutil.BuildCompiler(t)
	for _, variant := range []struct {
		name               string
		flags              []string
		throughC, external bool
	}{
		{"clang", []string{"-backend", "c", "-cc", "clang"}, true, true},
		{"native", []string{"-backend", "native"}, false, false},
		{"native-libc", []string{"-backend", "native", "-layer", "libc"}, false, true},
	} {
		t.Run(variant.name, func(t *testing.T) {
			if !variant.throughC && !testutil.NativeHost() {
				t.Skip("the native backend for macOS needs arm64")
			}
			if variant.external {
				testutil.NeedCC(t, "clang")
			}
			for _, source := range sources {
				dir := filepath.Dir(source)
				t.Run(filepath.Base(dir), func(t *testing.T) {
					t.Parallel()
					program := testutil.BuildProgram(t, compiler, dir, append([]string{"-debug"}, variant.flags...)...)
					symbols := program
					if variant.external {
						symbols += ".dSYM"
					}
					debugMacBreakpoints(t, lldb, dwarfdump, source, program, symbols, variant.throughC)
				})
			}
		})
	}
}

func debugMacBreakpoints(t *testing.T, lldb, dwarfdump, source, program, symbols string, throughC bool) {
	t.Helper()
	dir := filepath.Dir(source)
	if out, err := testutil.Timed(t, 120, dwarfdump, "--verify", "--quiet", symbols).CombinedOutput(); err != nil {
		t.Errorf("dwarfdump: %v\n%s", err, out)
	}
	heads := functionLines(readFile(t, source))
	var commands string
	for _, list := range []string{"gdb.txt", "lldb.txt"} {
		if hasFile(t, dir, list) {
			commands += string(readFile(t, filepath.Join(dir, list)))
		}
	}
	places := debugPlace.FindAllStringSubmatch(commands, -1)
	if len(places) == 0 {
		t.Fatal("gdb.txt and lldb.txt name no line and no function")
	}
	args, wants := []string{"--batch", "--no-lldbinit"}, []functionLine(nil)
	for _, place := range places {
		ask, want := "--file main.vare --line "+place[1], functionLine{name: "line " + place[1]}
		if name := place[2]; name != "" {
			ask = "--name main." + name
			if throughC {
				ask = "--name main_" + strings.ReplaceAll(name, ".", "_")
			}
			i := slices.IndexFunc(heads, func(h functionLine) bool { return h.name == name })
			if i < 0 { // the function literal f.func1 is in f
				outer, _, _ := strings.Cut(name, ".")
				i = slices.IndexFunc(heads, func(h functionLine) bool { return h.name == outer })
			}
			if i < 0 {
				t.Fatalf("main.vare has no function %s", name)
			}
			want = heads[i]
		} else {
			line, err := strconv.Atoi(place[1])
			if err != nil {
				t.Fatal(err)
			}
			want.first, want.last = line, line
		}
		args, wants = append(args, "-o", "breakpoint set "+ask), append(wants, want)
	}
	out, err := testutil.Timed(t, 120, lldb, append(args, "-o", "breakpoint list", program)...).CombinedOutput()
	if err != nil {
		t.Fatalf("lldb: %v\n%s", err, out)
	}
	for i, want := range wants {
		found := regexp.MustCompile(fmt.Sprintf("(?m)^  %d\\.\\d+: where = .*`.* at main\\.vare:(\\d+)", i+1)).FindAllSubmatch(out, -1)
		if len(found) == 0 {
			t.Errorf("breakpoint %d, %s: no place in main.vare\n%s", i+1, want.name, out)
		}
		for _, at := range found {
			if line, err := strconv.Atoi(string(at[1])); err != nil || line < want.first || line > want.last {
				t.Errorf("breakpoint %d, %s: at the line %s, want %d to %d\n%s", i+1, want.name, at[1], want.first, want.last, out)
			}
		}
	}
}

// A functionLine is a function of a source with its first and its last line.
type functionLine struct {
	name        string
	first, last int
}

// functionLines returns the functions of a formatted Varemara source, a method as
// Type.Method: each ends at the first line that is a brace alone.
func functionLines(source []byte) []functionLine {
	var list []functionLine
	open, number := false, 0
	for line := range strings.Lines(string(source)) {
		number++
		if head := functionHead.FindStringSubmatch(line); head != nil {
			list, open = append(list, functionLine{strings.TrimPrefix(head[1]+"."+head[2], "."), number, number}), true
		}
		if open {
			list[len(list)-1].last = number
			open = line != "}\n"
		}
	}
	return list
}

var functionHead = regexp.MustCompile(`^func (?:\(\w+ \*?(\w+)\) )?(\w+)\(`)

// TestFunctionLines: a function has the lines up to its brace, and a method has the
// name of its type in front.
func TestFunctionLines(t *testing.T) {
	got := functionLines([]byte("package main\n\nfunc a() {\n\tif x {\n\t}\n}\n\nfunc (t *T) b() {\n}\n\nfunc c(n int) int {\n\treturn n\n}\n"))
	if want := []functionLine{{"a", 3, 6}, {"T.b", 8, 9}, {"c", 11, 13}}; !slices.Equal(got, want) {
		t.Errorf("the functions are %v, want %v", got, want)
	}
}
