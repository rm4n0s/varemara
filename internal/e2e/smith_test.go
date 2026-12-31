package e2e

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

const (
	smithDir    = "../../testdata/smith"
	smithScript = "../../scripts/smith.sh"
	knownIssues = "../../docs/qualification/KNOWN-ISSUES.md"
)

// smithWays returns the ways in which a random program is built and compared
// (SPEC §22.7), of the file that the script reads too, but for those that this
// machine has no compiler or no emulator for (waysOn). The first one is the reference.
func smithWays(t *testing.T) []testutil.Variant {
	t.Helper()
	data, err := os.ReadFile("../../scripts/smith-ways.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 13 {
		t.Fatalf("smith-ways.txt has %d ways, want 13", len(lines))
	}
	available := map[string]bool{}
	for _, v := range testutil.NativeCrossVariants(t) {
		available[v.Target] = true
	}
	ways, notes := waysOn(lines, testutil.NativeHost(), testutil.Native(), available, testutil.CCs(t))
	for _, note := range notes {
		t.Log(note)
	}
	return ways
}

// waysOn returns the ways of the lines of smith-ways.txt for a machine that the
// native backend writes programs for, or not, that has the emulator for another one
// or not, and that has the C compilers ccs (testutil.CCs), and a note for each line that is another way there or none. A
// way of a compiler that is not here goes to the other one, unless that one has
// the same way in a line of its own: on a Mac, where gcc is clang, gcc-strict is
// clang-strict, and gcc-release is left out beside clang-release.
func waysOn(lines []string, native, checkedNative bool, emulated map[string]bool, ccs []string) (ways []testutil.Variant, notes []string) {
	for _, line := range lines {
		name, rest, _ := strings.Cut(line, " ")
		flags := strings.Fields(rest)
		way := testutil.Variant{Name: name, Flags: flags, Native: slices.Contains(flags, "native")}
		if i := slices.Index(flags, "-target"); i >= 0 {
			if !emulated[flags[i+1]] {
				notes = append(notes, name+" is left out: no emulator for "+flags[i+1]+" is here")
				continue
			}
			way.Target = flags[i+1]
		} else if way.Native && !native {
			notes = append(notes, name+" is left out: the native backend writes no programs for this machine")
			continue
		} else if way.Native && slices.Contains(flags, "-checked") && !checkedNative {
			notes = append(notes, name+" is left out: the native validator needs linux/amd64")
			continue
		}
		if i := slices.Index(flags, "-cc") + 1; i > 0 && !slices.Contains(ccs, flags[i]) {
			if len(ccs) == 0 {
				notes = append(notes, name+" is left out: no C compiler is here")
				continue
			}
			missing := flags[i]
			flags[i] = ccs[0]
			way.Name = strings.Replace(name, missing, ccs[0], 1)
			if slices.Contains(lines, way.Name+" "+strings.Join(flags, " ")) {
				notes = append(notes, name+" is left out: "+missing+" is not here, and "+way.Name+" is a way of its own")
				continue
			}
			notes = append(notes, name+" is "+way.Name+": "+missing+" is not here")
		}
		ways = append(ways, way)
	}
	return ways, notes
}

// TestWaysOn: the ways of smith-ways.txt on a machine with everything, on a Mac
// before and after the native backend writes programs for it, and with less.
func TestWaysOn(t *testing.T) {
	data, err := os.ReadFile("../../scripts/smith-ways.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	const clangs = "clang clang-release clang-sanitize clang-no-simd clang-strict"
	for _, tt := range []struct {
		name                  string
		native, checkedNative bool
		emulated              bool
		ccs                   []string
		want                  string
		notes                 int
	}{
		{"both C compilers", true, true, true, []string{"gcc", "clang"}, "native gcc gcc-release gcc-sanitize clang clang-release clang-sanitize gcc-no-simd gcc-strict native-checked gcc-checked native-arm64 native-riscv64", 0},
		{"a Mac", false, false, false, []string{"clang"}, clangs + " clang-checked", 10},
		{"a Mac with the native backend", true, false, false, []string{"clang"}, "native " + clangs + " clang-checked", 9},
		{"gcc alone", true, true, true, []string{"gcc"}, "native gcc gcc-release gcc-sanitize gcc-no-simd gcc-strict native-checked gcc-checked native-arm64 native-riscv64", 3},
		{"no C compiler", true, true, false, nil, "native native-checked", 11},
		{"nothing", false, false, false, nil, "", 13},
	} {
		ways, notes := waysOn(lines, tt.native, tt.checkedNative, map[string]bool{arm64Target: tt.emulated, riscv64Target: tt.emulated}, tt.ccs)
		var names []string
		for _, way := range ways {
			names = append(names, way.Name)
			if cc, _, _ := strings.Cut(way.Name, "-"); cc != "native" && way.Flags[slices.Index(way.Flags, "-cc")+1] != cc {
				t.Errorf("%s: %s is built with %q", tt.name, way.Name, way.Flags)
			}
		}
		if got := strings.Join(names, " "); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
		if len(notes) != tt.notes {
			t.Errorf("%s: %d notes, want %d: %q", tt.name, len(notes), tt.notes, notes)
		}
	}
}

// smithPrograms returns the programs of testdata/smith, and fails the test when
// one is missing.
func smithPrograms(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(smithDir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 200 {
		t.Fatalf("%d programs in %s, want 200", len(files), smithDir)
	}
	return files
}

// eachSmith calls test in a subtest for each program of testdata/smith, side by
// side, with a directory that has it as main.vare. One that an open entry of
// KNOWN-ISSUES.md names is skipped.
func eachSmith(t *testing.T, test func(t *testing.T, dir string)) {
	t.Helper()
	issues, err := os.ReadFile(knownIssues)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	open := openIssues(string(issues))
	for _, file := range smithPrograms(t) {
		name := filepath.Base(file)
		t.Run(strings.TrimSuffix(name, ".vare"), func(t *testing.T) {
			t.Parallel()
			if issue := open["testdata/smith/"+name]; issue != "" {
				t.Skipf("%s of KNOWN-ISSUES.md is open", issue)
			}
			dir := t.TempDir()
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "main.vare"), text, 0o644); err != nil {
				t.Fatal(err)
			}
			test(t, dir)
		})
	}
}

// TestCompilesSmith is TestCompiles for the programs of testdata/smith, in the
// ways of TestSmith that go through C.
func TestCompilesSmith(t *testing.T) {
	cc := noLinkCC(t, "TestSmith")
	ways := smithWays(t)
	compiler := testutil.BuildCompiler(t)
	eachSmith(t, func(t *testing.T, dir string) {
		for _, way := range ways {
			if !way.Native {
				t.Run(way.Name, func(t *testing.T) { compileProgram(t, compiler, cc, dir, way.Flags...) })
			}
		}
	})
}

// TestLinuxSmith is TestLinuxPrograms for the programs of testdata/smith, in the
// two native ways of TestSmith.
func TestLinuxSmith(t *testing.T) {
	if testutil.Native() {
		t.Skip("this machine runs the programs that the native backend writes: TestSmith builds all of these")
	}
	compiler := testutil.BuildLinuxCompiler(t)
	eachSmith(t, func(t *testing.T, dir string) {
		buildLinuxTwice(t, compiler, dir)
		buildLinuxTwice(t, compiler, dir, "-checked")
	})
}

// openIssues returns the programs that the open entries of KNOWN-ISSUES.md name
// in their lines "Test:", each with the name of its entry.
func openIssues(text string) map[string]string {
	open := map[string]string{}
	entry := regexp.MustCompile(`(?m)^### (KI-\d+): `)
	starts := entry.FindAllStringSubmatchIndex(text, -1)
	for i, at := range starts {
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		body := text[at[1]:end]
		test := regexp.MustCompile("(?m)^Test: `?([^`\n]+)`?$").FindStringSubmatch(body)
		if test != nil && regexp.MustCompile(`(?m)^State: open$`).MatchString(body) {
			open[test[1]] = text[at[2]:at[3]]
		}
	}
	return open
}

// TestOpenIssues checks which programs an entry of KNOWN-ISSUES.md takes out.
func TestOpenIssues(t *testing.T) {
	const text = "# Known issues\n\n### KI-1: One\nState: open\nTest: testdata/smith/0007.vare\n\nWords.\n\n" +
		"### KI-2: Two\nState: fixed in 0.12.0\nTest: testdata/smith/0008.vare\n\n### KI-3: Three\nState: open\n\n### KI-4: Four\nState: open\nTest: `testdata/smith/0009.vare`\n"
	got := fmt.Sprint(openIssues(text))
	if want := "map[testdata/smith/0007.vare:KI-1 testdata/smith/0009.vare:KI-4]"; got != want {
		t.Errorf("open: %s, want %s", got, want)
	}
}

// TestSmith builds and runs each program of testdata/smith in the thirteen ways of
// SPEC §22.7, and compares all that it prints and its exit code with those of the
// first way.
// covers: VR-2005 VR-2007
func TestSmith(t *testing.T) {
	smithPrograms(t)
	testutil.NeedRuntime(t)
	ways := smithWays(t)
	if len(ways) < 2 {
		t.Skip("this machine has one way to build a program at most: gcc or clang is needed")
	}
	compareSmith(t, ways)
}

// TestSmithWindows compares each of the programs natively for Windows, under Wine, with
// what it does natively on this machine (SPEC §23.5).
// covers native-windows: VR-3457
func TestSmithWindows(t *testing.T) {
	if !testutil.Native() {
		t.Skip("the native backend writes no programs for this machine")
	}
	data, err := os.ReadFile("../../scripts/smith-targets.txt")
	if err != nil {
		t.Fatal(err)
	}
	way := testutil.NativeWindows(windowsVariant(t))[0]
	if line := way.Name + " " + strings.Join(way.Flags[:4], " "); !strings.Contains(string(data), line+"\n") {
		t.Errorf("smith-targets.txt has no line %q", line)
	}
	compareSmith(t, []testutil.Variant{{Name: "native", Flags: []string{"-backend", "native"}, Native: true}, way})
}

// compareSmith builds and runs the programs of testdata/smith in the ways, and compares
// what each does with what it does in the first one.
func compareSmith(t *testing.T, ways []testutil.Variant) {
	t.Helper()
	compiler := testutil.BuildCompiler(t)
	eachSmith(t, func(t *testing.T, dir string) {
		first := testutil.BuildAndRun(t, compiler, dir, ways[0])
		if first.Exit != 0 && first.Exit != 2 {
			t.Errorf("%s: the program ends with %d", ways[0].Name, first.Exit)
		}
		for _, way := range ways[1:] {
			got := testutil.BuildAndRun(t, compiler, dir, way)
			if got.Exit != first.Exit || !bytes.Equal(got.Output, first.Output) || !bytes.Equal(got.Stderr, first.Stderr) {
				t.Errorf("%s does something else than %s (exit %d and %d):\n%s", way.Name, ways[0].Name, got.Exit, first.Exit, firstDifference(got, first))
			}
		}
	})
}

// firstDifference returns the first line in which two outcomes differ.
func firstDifference(a, b testutil.Outcome) string {
	x, y := strings.Split(string(a.Output)+string(a.Stderr), "\n"), strings.Split(string(b.Output)+string(b.Stderr), "\n")
	for i := range min(len(x), len(y)) {
		if x[i] != y[i] {
			return fmt.Sprintf("line %d: %q\nand      %q", i+1, x[i], y[i])
		}
	}
	return fmt.Sprintf("%d lines and %d", len(x), len(y))
}

// scriptWays returns two ways of scripts/smith-ways.txt that this machine runs, a
// plain one and the checked mode: the native ones, or those of a C compiler where the
// native backend writes no programs. The ways of gcc are there on a Mac too, whose
// gcc is clang: the script says so and builds with it.
func scriptWays(t *testing.T) (plain, checked string) {
	t.Helper()
	if testutil.Native() {
		return "native", "native-checked"
	}
	return plainCC(t), "gcc-checked"
}

// needScriptWays skips the test on a machine that cannot build and run a program in
// the ways given of scripts/smith-ways.txt: the ones of scriptWays, and those of gcc.
func needScriptWays(t *testing.T, ways ...string) {
	t.Helper()
	testutil.NeedRuntime(t)
	if !slices.ContainsFunc(ways, func(way string) bool { return strings.HasPrefix(way, "gcc") }) {
		return
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skipf("there is no command gcc, which one of the ways %v builds with", ways)
	}
}

// TestSmithScript runs scripts/smith.sh for two programs in three ways, and with a
// compiler that is wrong in one of them: a program that does something else there,
// one that it refuses and one that does not end are each counted and kept.
// covers: VR-2005 VR-3164 VR-3165 VR-3357 VR-3473
func TestSmithScript(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	plain, checked := scriptWays(t)
	// What the script keeps of a program that the ways given ran.
	ran := func(ways ...string) []string {
		names := []string{"main.vare"}
		for _, way := range ways {
			names = append(names, way+".exit", way+".stderr", way+".stdout")
		}
		return names
	}
	both := ran("gcc-no-simd", plain)
	// The builds with -no-simd of the wrong compiler are what broken makes of them.
	wrong := func(t *testing.T, broken string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "varemara")
		text := "#!/bin/sh\n'" + compiler + "' \"$@\" || exit\ncase \" $* \" in *' -no-simd '*) ;; *) exit 0 ;; esac\n" +
			"while [ \"$1\" != -o ]; do shift; done\n" + broken + "\n"
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const seeds = "1 2"
	for _, tt := range []struct {
		name     string
		compiler string
		exit     int
		want     string // the last line
		kept     []string
	}{
		{"no difference", compiler, 0, "programs: 2   ways: 3   differences: 0   refused by the compiler: 0   too slow: 0", nil},
		{"another output", wrong(t, `printf '#!/bin/sh\necho other\n' > "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0", both},
		{"another exit code", wrong(t, `mv "$2" "$2.right"; printf '#!/bin/sh\n"$0.right"\nexit 3\n' > "$2"; chmod +x "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0", both},
		{"one line more of the errors", wrong(t, `mv "$2" "$2.right"; printf '#!/bin/sh\n"$0.right"\ncode=$?\necho more >&2\nexit $code\n' > "$2"; chmod +x "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0", both},
		{"refused", wrong(t, `echo no >&2; exit 1`), 1, "programs: 2   ways: 3   differences: 0   refused by the compiler: 2   too slow: 0", append(ran(plain), "gcc-no-simd.build")},
		{"no end", wrong(t, `printf '#!/bin/sh\nexec sleep 60\n' > "$2"`), 1, "programs: 2   ways: 3   differences: 0   refused by the compiler: 0   too slow: 2", both},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			needScriptWays(t, plain, "gcc-no-simd", checked)
			keep := filepath.Join(t.TempDir(), "keep")
			cmd := testutil.Timed(t, scriptLimit, smithScript, "-programs", "2", "-from", "1", "-jobs", "2", "-timeout", "5", "-ways", plain+" gcc-no-simd "+checked, "-keep", keep, "--", "-size", "20")
			cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+tt.compiler)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if cmd.ProcessState == nil {
				t.Fatal(err)
			}
			if got := cmd.ProcessState.ExitCode(); got != tt.exit {
				t.Errorf("exit code %d, want %d", got, tt.exit)
			}
			if got := strings.TrimSpace(stdout.String()); got != tt.want {
				t.Errorf("the script prints\n%s\nwant\n%s\n%s", got, tt.want, stderr.String())
			}
			for seed := range strings.FieldsSeq(seeds) {
				entries, err := os.ReadDir(filepath.Join(keep, seed))
				if err != nil && tt.kept != nil {
					t.Error(err)
				}
				var names []string
				for _, e := range entries {
					names = append(names, e.Name())
				}
				if !slices.Equal(names, slices.Sorted(slices.Values(tt.kept))) {
					t.Errorf("of the program %s the script keeps %v, want %v", seed, names, tt.kept)
				}
			}
			if _, err := os.Stat(keep); tt.kept == nil && !os.IsNotExist(err) {
				t.Errorf("the directory of what is kept is there: %v", err)
			}
		})
	}
	// Each case requires and records invocations of only its own emulator.
	for _, tt := range []struct{ target, way, emulator string }{
		{arm64Target, "native-arm64", "qemu-aarch64-static"},
		{riscv64Target, "native-riscv64", "qemu-riscv64-static"},
	} {
		t.Run("in the emulator of "+tt.way, func(t *testing.T) {
			if len(testutil.NativeCrossVariants(t, tt.target)) == 0 {
				t.Skip("there is no emulator for " + tt.target)
			}
			// The machine may start such a program without a word, so the emulator tells.
			emulator := testutil.Runner(t, tt.target).Command[0]
			tools := t.TempDir()
			mark := filepath.Join(tools, "mark")
			if err := os.WriteFile(filepath.Join(tools, tt.emulator), []byte("#!/bin/sh\necho >> '"+mark+"'\nexec '"+emulator+"' \"$@\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(smithScript, "-programs", "2", "-from", "1", "-ways", "native "+tt.way, "-keep", filepath.Join(t.TempDir(), "keep"), "--", "-size", "20")
			cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "PATH="+tools+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			if want := "programs: 2   ways: 2   differences: 0   refused by the compiler: 0   too slow: 0\n"; err != nil || string(out) != want {
				t.Errorf("%v\n%swant\n%s", err, out, want)
			}
			if marks, err := os.ReadFile(mark); err != nil || len(marks) != 2 {
				t.Errorf("the emulator started %d programs, want 2 (%v)", len(marks), err)
			}
		})
	}
	t.Run("Windows", func(t *testing.T) {
		v := windowsVariant(t)
		var prefix string
		for _, e := range v.Env {
			if dir, ok := strings.CutPrefix(e, "WINEPREFIX="); ok {
				prefix = filepath.Dir(dir)
			}
		}
		cmd := exec.Command(smithScript, "-programs", "2", "-from", "1", "-jobs", "2", "-timeout", "120", "-ways", "native native-windows", "--", "-size", "20")
		cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "VAREMARA_WINEPREFIX="+prefix)
		out, err := cmd.CombinedOutput()
		if want := "programs: 2   ways: 2   differences: 0   refused by the compiler: 0   too slow: 0\n"; err != nil || string(out) != want {
			t.Errorf("%v\n%swant\n%s", err, out, want)
		}
	})
	t.Run("no device of Android", func(t *testing.T) {
		tools := t.TempDir()
		if err := os.WriteFile(filepath.Join(tools, "adb"), []byte("#!/bin/sh\necho 'List of devices attached'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(smithScript, "-programs", "1", "-android")
		cmd.Env = append(os.Environ(), "VAREMARA="+compiler, "ANDROID_SERIAL=", "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 77 || string(out) != "smith.sh: there is no device in adb devices that runs programs for android/arm64 or android/amd64\n" {
			t.Errorf("%v\n%s", err, out)
		}
	})
	t.Run("a wrong flag", func(t *testing.T) {
		for _, args := range [][]string{{}, {"-minutes"}, {"-minutes", "x"}, {"-programs", "1", "-ways", "none"}, {"-seed", "7"}} {
			out, err := exec.Command(smithScript, args...).CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 2 || !bytes.HasPrefix(out, []byte("scripts/smith.sh -minutes N")) {
				t.Errorf("%q: %v\n%s", args, err, out)
			}
		}
	})
}

// TestSmithDiffers runs scripts/smith-differs.sh, the command that a difference is
// made small with (cmd/varereduce): with a right compiler the two ways do the same,
// with a wrong one they do not, and a program that the first way refuses is no
// difference. Then varereduce makes a program small with it.
// covers: VR-2006 VR-3166
func TestSmithDiffers(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	plain, checked := scriptWays(t)
	dir := t.TempDir()
	write := func(name, text string, mode os.FileMode) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// The wrong compiler turns 77 into 78 in the checked mode.
	wrong := write("wrong", "#!/bin/sh\ncase \" $* \" in *' -checked '*)\n"+
		"	for file; do :; done\n	sed 's/77/78/g' \"$file\" > \"$file.vare\" && mv \"$file.vare\" \"$file\" ;;\nesac\nexec '"+compiler+"' \"$@\"\n", 0o755)
	refuses := write("refuses", "#!/bin/sh\ncase \" $* \" in *' -checked '*) exit 1 ;; esac\nexec '"+compiler+"' \"$@\"\n", 0o755)
	program := write("program.vare", "package main\n\nfunc twice(x int) int { return x * 2 }\n\nfunc main() {\n\tprintln(\"start\")\n\tfor i := range 3 {\n\t\tprintln(twice(i) + 77)\n\t}\n}\n", 0o644)
	invalid := write("invalid.vare", "package main\n\nfunc main() { x }\n", 0o644)
	const script = "../../scripts/smith-differs.sh"
	for _, tt := range []struct {
		name, compiler string
		args           []string
		exit           int
	}{
		{"the same", compiler, []string{plain, checked, program}, 1},
		{"another output", wrong, []string{plain, checked, program}, 0},
		{"refused by the second", refuses, []string{plain, checked, program}, 0},
		{"refused by the first", refuses, []string{checked, plain, program}, 1},
		{"refused by both", compiler, []string{plain, checked, invalid}, 1},
		{"no such way", compiler, []string{plain, "none", program}, 2},
		{"no such file", compiler, []string{plain, checked, filepath.Join(dir, "none.vare")}, 2},
		{"too few arguments", compiler, []string{plain, program}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.exit != 2 { // the script says 2 before it builds a program
				needScriptWays(t, plain, checked)
			}
			cmd := testutil.Timed(t, scriptLimit, script, tt.args...)
			cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+tt.compiler)
			out, _ := cmd.CombinedOutput()
			if got := cmd.ProcessState.ExitCode(); got != tt.exit {
				t.Errorf("exit code %d, want %d\n%s", got, tt.exit, out)
			}
		})
	}
	t.Run("made small", func(t *testing.T) {
		needScriptWays(t, plain, checked)
		abs, err := filepath.Abs(script)
		if err != nil {
			t.Fatal(err)
		}
		cmd := testutil.Timed(t, scriptLimit, "go", "run", "../../cmd/varereduce", "-keep", "'"+abs+"' "+plain+" "+checked, program)
		cmd.Env = append(testutil.CompilerEnv(compiler), "VAREMARA="+wrong)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v\n%s", err, stderr.String())
		}
		if want := "package main\n\nfunc main() {\n\tprintln(77)\n}\n"; stdout.String() != want {
			t.Errorf("what is left:\n%s\nwant\n%s", stdout.String(), want)
		}
	})
}
