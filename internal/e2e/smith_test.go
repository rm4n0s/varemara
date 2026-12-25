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
// machine has no compiler or no emulator for. The first one is the reference.
func smithWays(t *testing.T) []testutil.Variant {
	t.Helper()
	data, err := os.ReadFile("../../scripts/smith-ways.txt")
	if err != nil {
		t.Fatal(err)
	}
	var ways []testutil.Variant
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 13 {
		t.Fatalf("smith-ways.txt has %d ways, want 13", len(lines))
	}
	for _, line := range lines {
		words := strings.Fields(line)
		way := testutil.Variant{Name: words[0], Flags: words[1:], Native: slices.Contains(words, "native")}
		if way.Native && !testutil.Native() {
			t.Logf("%s: the native backend writes no programs for this machine", way.Name)
			continue
		}
		if i := slices.Index(words, "-cc"); i > 0 {
			if _, err := exec.LookPath(words[i+1]); err != nil {
				t.Logf("%s: %s is not installed", way.Name, words[i+1])
				continue
			}
		}
		if i := slices.Index(words, "-target"); i > 0 {
			cross := testutil.NativeCrossVariants(t, words[i+1])
			if len(cross) == 0 { // it says why
				continue
			}
			way.Target = words[i+1]
		}
		ways = append(ways, way)
	}
	return ways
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
	files, err := filepath.Glob(filepath.Join(smithDir, "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 200 {
		t.Fatalf("%d programs in %s, want 200", len(files), smithDir)
	}
	issues, err := os.ReadFile(knownIssues)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	open := openIssues(string(issues))
	compiler := testutil.BuildCompiler(t)
	for _, file := range files {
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

// TestSmithScript runs scripts/smith.sh for two programs in three ways, and with a
// compiler that is wrong in one of them: a program that does something else there,
// one that it refuses and one that does not end are each counted and kept.
// covers: VR-2005 VR-3164 VR-3165 VR-3357
func TestSmithScript(t *testing.T) {
	if !testutil.Native() {
		t.Skip("the native backend writes no programs for this machine")
	}
	compiler := testutil.BuildCompiler(t)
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
		{"another output", wrong(t, `printf '#!/bin/sh\necho other\n' > "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0",
			[]string{"gcc-no-simd.exit", "gcc-no-simd.stderr", "gcc-no-simd.stdout", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
		{"another exit code", wrong(t, `mv "$2" "$2.right"; printf '#!/bin/sh\n"$0.right"\nexit 3\n' > "$2"; chmod +x "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0",
			[]string{"gcc-no-simd.exit", "gcc-no-simd.stderr", "gcc-no-simd.stdout", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
		{"one line more of the errors", wrong(t, `mv "$2" "$2.right"; printf '#!/bin/sh\n"$0.right"\ncode=$?\necho more >&2\nexit $code\n' > "$2"; chmod +x "$2"`), 1, "programs: 2   ways: 3   differences: 2   refused by the compiler: 0   too slow: 0",
			[]string{"gcc-no-simd.exit", "gcc-no-simd.stderr", "gcc-no-simd.stdout", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
		{"refused", wrong(t, `echo no >&2; exit 1`), 1, "programs: 2   ways: 3   differences: 0   refused by the compiler: 2   too slow: 0",
			[]string{"gcc-no-simd.build", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
		{"no end", wrong(t, `printf '#!/bin/sh\nexec sleep 60\n' > "$2"`), 1, "programs: 2   ways: 3   differences: 0   refused by the compiler: 0   too slow: 2",
			[]string{"gcc-no-simd.exit", "gcc-no-simd.stderr", "gcc-no-simd.stdout", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := exec.LookPath("gcc"); err != nil {
				t.Skip("gcc is not installed")
			}
			keep := filepath.Join(t.TempDir(), "keep")
			cmd := exec.Command(smithScript, "-programs", "2", "-from", "1", "-jobs", "2", "-timeout", "5", "-ways", "native gcc-no-simd native-checked", "-keep", keep, "--", "-size", "20")
			cmd.Env = append(os.Environ(), "VAREMARA="+tt.compiler)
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
				if !slices.Equal(names, tt.kept) {
					t.Errorf("of the program %s the script keeps %v, want %v", seed, names, tt.kept)
				}
			}
			if _, err := os.Stat(keep); tt.kept == nil && !os.IsNotExist(err) {
				t.Errorf("the directory of what is kept is there: %v", err)
			}
		})
	}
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
	if !testutil.Native() {
		t.Skip("the native backend writes no programs for this machine")
	}
	compiler := testutil.BuildCompiler(t)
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
		{"the same", compiler, []string{"native", "native-checked", program}, 1},
		{"another output", wrong, []string{"native", "native-checked", program}, 0},
		{"refused by the second", refuses, []string{"native", "native-checked", program}, 0},
		{"refused by the first", refuses, []string{"native-checked", "native", program}, 1},
		{"refused by both", compiler, []string{"native", "native-checked", invalid}, 1},
		{"no such way", compiler, []string{"native", "none", program}, 2},
		{"no such file", compiler, []string{"native", "native-checked", filepath.Join(dir, "none.vare")}, 2},
		{"too few arguments", compiler, []string{"native", program}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(script, tt.args...)
			cmd.Env = append(os.Environ(), "VAREMARA="+tt.compiler)
			out, _ := cmd.CombinedOutput()
			if got := cmd.ProcessState.ExitCode(); got != tt.exit {
				t.Errorf("exit code %d, want %d\n%s", got, tt.exit, out)
			}
		})
	}
	t.Run("made small", func(t *testing.T) {
		abs, err := filepath.Abs(script)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", "../../cmd/varereduce", "-keep", "'"+abs+"' native native-checked", program)
		cmd.Env = append(os.Environ(), "VAREMARA="+wrong)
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
