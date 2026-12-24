package e2e

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// evidenceDir holds the packages whose tests write the stream of evidence
// (SPEC §28.3), in one module: each has want.evidence, the stream with
// "build *" and "source *" in place of those two lines, and may have a file
// "flags" with the flags of every run, a file "evidence-flags" with those of
// the runs with evidence alone (-evidence-limit), and a file "tsan".
const evidenceDir = "../../testdata/coverage/evidence"

// TestEvidence runs "varemara test -evidence" on every package of
// evidenceDir in every variant, with the native backend, gcc and clang,
// plain, sanitized and optimized, and under the thread sanitizer for the
// packages with threads. The stream is the one of want.evidence, its line
// "build" names the backend and the options of the variant, and what the
// program prints and its exit code are those of the same run without
// evidence.
func TestEvidence(t *testing.T) {
	dirs := evidencePackages(t)
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the tests")
	}
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	t.Run("packages", func(t *testing.T) {
		for _, dir := range dirs {
			want, err := os.ReadFile(filepath.Join(dir, "want.evidence"))
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range variants {
				if !v.For(dir) || v.Vectors {
					continue
				}
				t.Run(filepath.Base(dir)+"/"+v.Name, func(t *testing.T) {
					t.Parallel()
					plain := testutil.TestPackage(t, compiler, dir, v)
					file := filepath.Join(t.TempDir(), "tests.evidence")
					got := testutil.TestPackageWith(t, compiler, dir, v, append([]string{"-evidence", file}, evidenceFlags(t, dir)...)...)
					if !bytes.Equal(got.Output, plain.Output) || got.Exit != plain.Exit || !bytes.Equal(got.Stderr, plain.Stderr) {
						t.Errorf("with evidence the run is another one:\n%s(exit %d, standard error %q)\n--- without:\n%s(exit %d, standard error %q)", got.Output, got.Exit, got.Stderr, plain.Output, plain.Exit, plain.Stderr)
					}
					stream, err := os.ReadFile(file)
					if err != nil {
						t.Fatal(err)
					}
					checkStream(t, string(stream), string(want), v.Flags)
				})
			}
		}
	})
}

// TestEvidenceOfATree runs "varemara test -evidence dir" on every package of
// evidenceDir at once: each package with tests writes its stream into a file
// of its own in dir, named after its import path, and the one without tests,
// which is not built, writes none.
func TestEvidenceOfATree(t *testing.T) {
	dirs := evidencePackages(t)
	testutil.NeedCC(t)
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	out := filepath.Join(t.TempDir(), "streams")
	v := testutil.Variants(t)[0] // the native backend, or the first C compiler where that writes no programs
	got := testutil.TestPackageWith(t, compiler, evidenceDir+"/...", v, "-evidence", out)
	if got.Exit != 1 {
		t.Errorf("exit code %d, want 1: basic fails, and interrupted ends with 3\n%s", got.Exit, got.Output)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	without := 0
	for _, dir := range dirs {
		name := "example.org%2fevidence%2f" + filepath.Base(dir) + ".evidence"
		// notests has no test files, and asserts is the helper of the tests of checks.
		if base := filepath.Base(dir); base == "notests" || base == "asserts" {
			without++
			if slices.Contains(names, name) {
				t.Errorf("a stream of the package without tests: %s", name)
			}
			continue
		}
		if !slices.Contains(names, name) {
			t.Errorf("no file %s in %v", name, names)
			continue
		}
		want, err := os.ReadFile(filepath.Join(dir, "want.evidence"))
		if err != nil {
			t.Fatal(err)
		}
		stream, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		// The flags of a package, which the run of the tree does not give:
		// filtered, limit and noisy run all of their tests without a limit.
		if len(testutil.ReadFlags(t, dir))+len(evidenceFlags(t, dir)) > 0 {
			if !strings.HasPrefix(string(stream), "varemara-evidence 1\n") || !strings.HasSuffix(string(stream), "\ndone\n") {
				t.Errorf("%s: the stream is not whole:\n%s", name, stream)
			}
			continue
		}
		checkStream(t, string(stream), string(want), v.Flags)
	}
	if len(names) != len(dirs)-without {
		t.Errorf("the files %v, want one for each of the %d packages with tests", names, len(dirs)-without)
	}
}

// coverageBasic is the module of step 60.1, whose packages with tests have the
// streams that "varemara test -evidence dir ./..." writes for them in its
// directory evidence: the Varemara tests of tools/routes/internal/evidence
// merge them into its inventory (SPEC §28.3, step 61.5).
const coverageBasic = "../../testdata/coverage/basic"

// childrenDir has a package whose tests start the program of the tests again.
const childrenDir = "../../testdata/coverage/children"

// TestEvidenceOfChildren: a test that starts its own program does not give it the
// channel. The stream has one header, the two tests and what they did, and nothing
// of the children, which were given the file descriptor 3 and wrote a stream into
// the middle of it (step 64.2); and the child that has a pipe there writes nothing
// into it. The package checks that and the closed descriptor itself.
func TestEvidenceOfChildren(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	for _, flags := range [][]string{{"-backend", "native"}, {"-backend", "c", "-cc", plainCC(t)}, {"-backend", "c", "-cc", "clang", "-sanitize"}} {
		v := testutil.Variant{Name: strings.TrimLeft(strings.Join(flags[1:], ""), "-"), Flags: flags, Native: flags[1] == "native"}
		t.Run(v.Name, func(t *testing.T) {
			t.Parallel()
			if v.Native {
				testutil.NeedNative(t)
			} else {
				testutil.NeedCC(t, flags[3])
			}
			file := filepath.Join(t.TempDir(), "tests.evidence")
			got := testutil.TestPackageWith(t, compiler, childrenDir, v, "-evidence", file)
			if got.Exit != 0 {
				t.Fatalf("exit code %d, want 0:\n%s%s", got.Exit, got.Output, got.Stderr)
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			// What the library did in the tests is left out: it has lines of the
			// files of std.
			var lines []string
			for line := range strings.Lines(string(data)) {
				kind := strings.Fields(line)[0]
				if kind == "build" || kind == "source" || strings.Contains(line, " std/") {
					continue
				}
				if kind == "fail" || kind == "exit" || kind == "check" {
					line = strings.Join(strings.Fields(line)[:3], " ") + "\n"
				}
				lines = append(lines, line)
			}
			run := func(id, name string) string {
				return "start " + id + " 0 0 " + name + "\nfail " + id + " example.org/children:Half:Odd\nexit " + id + " example.org/children:Half:Odd\ncheck " + id + " example.org/children/children_test.vare:15:20\nend " + id + " pass\n"
			}
			want := "varemara-evidence 1\npackage example.org/children\n" + run("1", "TestChild") + run("2", "TestPipe") + run("3", "TestFile") + "dropped 0\ndone\n"
			if stream := strings.Join(lines, ""); stream != want {
				t.Errorf("the stream is\n%s--- want\n%s", stream, want)
			}
		})
	}
}

// deepDir has a package whose test makes an error under 3000 calls of one function.
const deepDir = "../../testdata/coverage/deep"

// TestEvidenceOfARecursion: the error leaves 3001 functions, and the stream has its
// route once, with the record "fail": an "exit" of more than 64 steps says how many
// of them are its own ("+K/N"). With every step in every record the stream had 99 MB
// here, and the one of text/template 1 GB, which varemara routes could not read (step
// 64.2). The report still has the route of the inventory and the one that ran.
func TestEvidenceOfARecursion(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	for _, flags := range [][]string{{"-backend", "native"}, {"-backend", "c"}} {
		t.Run(flags[1], func(t *testing.T) {
			t.Parallel()
			native := flags[1] == "native"
			if native {
				testutil.NeedNative(t)
			} else {
				flags = append(flags, "-cc", testutil.AnyCC(t))
			}
			file := filepath.Join(t.TempDir(), "tests.evidence")
			got := testutil.TestPackageWith(t, compiler, deepDir, testutil.Variant{Name: flags[1], Flags: flags, Native: native}, "-evidence", file)
			if got.Exit != 0 {
				t.Fatalf("exit code %d, want 0:\n%s%s", got.Exit, got.Output, got.Stderr)
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) > 1<<20 {
				t.Errorf("the stream has %d bytes, want less than 1 MB", len(data))
			}
			all, left := 0, 0 // the steps of the fail, and the functions that its error left
			for line := range strings.Lines(string(data)) {
				f := strings.Fields(line)
				if len(f) < 5 || f[1] != "1" {
					continue
				}
				switch f[0] {
				case "fail":
					all = len(f) - 4
				case "exit":
					left++
					steps := strconv.Itoa(len(f) - 4)
					if strings.HasPrefix(f[4], "+") {
						steps = f[4]
					}
					want := strconv.Itoa(left)
					if left > 64 {
						want = "+" + strconv.Itoa(left) + "/" + strconv.Itoa(all)
					}
					if steps != want {
						t.Fatalf("the exit number %d has the steps %s, want %s", left, steps, want)
					}
				}
			}
			if left != 3002 { // down 3001 times, and Open
				t.Errorf("the error left %d functions, want 3002", left)
			}
			out := routesReport(t, compiler, deepDir, flags...)
			for _, want := range []string{"checked   Open->down.Bottom  ", " -> (2986 more) -> example.org/deep.down", "1 route: 1 checked, 0 ran but not checked, 0 not run."} {
				if !strings.Contains(out, want) {
					t.Errorf("the report has no %q:\n%s", want, out)
				}
			}
		})
	}
}

// routesReport returns what "varemara routes" prints for the package in dir with
// the flags given. When the command fails, the test does, with what the command
// said on the standard error output.
func routesReport(t *testing.T, compiler, dir string, flags ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := testutil.CompilerCommand(t, compileLimit, compiler, slices.Concat([]string{"routes"}, flags, []string{dir})...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("routes: %v\n%s%s", err, stdout.String(), stderr.String())
	}
	return stdout.String()
}

// repeatsDir is a package whose tests make the same errors thousands of times.
const repeatsDir = "../../testdata/coverage/repeats"

// TestEvidenceOfALoop: what a run does again, an error with the same ways out of the same functions, is in
// the stream once, so that a loop does not fill it (step 64.4), and no route is lost: an error that was like
// an earlier one, and then leaves one function more, has its records after all.
func TestEvidenceOfALoop(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	for _, flags := range [][]string{{"-backend", "native"}, {"-backend", "c"}} {
		t.Run(flags[1], func(t *testing.T) {
			t.Parallel()
			native := flags[1] == "native"
			if native {
				testutil.NeedNative(t)
			} else {
				flags = append(flags, "-cc", testutil.AnyCC(t))
			}
			file := filepath.Join(t.TempDir(), "tests.evidence")
			got := testutil.TestPackageWith(t, compiler, repeatsDir, testutil.Variant{Name: flags[1], Flags: flags, Native: native}, "-evidence", file, "-evidence-limit", "100")
			if got.Exit != 0 {
				t.Fatalf("exit code %d, want 0:\n%s%s", got.Exit, got.Output, got.Stderr)
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var kinds []string
			for line := range strings.Lines(string(data)) {
				f := strings.Fields(line)
				switch f[0] {
				case "fail":
					kinds = append(kinds, "fail "+f[2][strings.LastIndex(f[2], ":")+1:])
				case "exit":
					kinds = append(kinds, strconv.Itoa(len(f)-4))
				case "check", "start", "dropped":
					kinds = append(kinds, strings.Join(f[:2], " "))
				}
			}
			// After "fail": how many functions the error had left at each "exit".
			want := []string{
				"start 1", "fail Empty", "1", "2", "check 1", "fail Broken", "1", "2",
				"fail Broken", "1", "2", "3", "fail Broken", "1", "2", "3", "check 1",
				"start 2", "fail Full", "1", "fail Closed", "1", "fail Full", "1", "2", "3", "check 2",
				"start 3", "fail Closed", "1", "check 3", "dropped 0",
			}
			if !slices.Equal(kinds, want) {
				t.Errorf("the stream has\n%q, want\n%q", kinds, want)
			}
			out := routesReport(t, compiler, repeatsDir, flags...)
			for _, want := range []string{
				"checked   Load->read.Empty ", "ran       Load->read.Broken ", "checked   Reload->Load->read.Broken ",
				"checked   Store->Save->write.Full ", "ran       write.Full ", "checked   shut.Closed ",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("the report has no %q:\n%s", want, out)
				}
			}
		})
	}
}

// TestEvidenceOfBasic keeps those streams true: in every variant the module
// writes them, with "build *", the leaves numbered, and the line "source" as it
// is, which the merge checks against the hashes that tools/routes works out.
func TestEvidenceOfBasic(t *testing.T) {
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the tests")
	}
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	stored := filepath.Join(coverageBasic, "evidence")
	entries, err := os.ReadDir(stored)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 2 {
		t.Fatalf("the streams %v, want those of store and service", names)
	}
	t.Run("variants", func(t *testing.T) {
		for _, v := range variants {
			if !v.For(coverageBasic) || v.Vectors {
				continue
			}
			t.Run(v.Name, func(t *testing.T) {
				t.Parallel()
				out := filepath.Join(t.TempDir(), "streams")
				got := testutil.TestPackageWith(t, compiler, coverageBasic+"/...", v, "-evidence", out)
				if got.Exit != 0 || len(got.Stderr) > 0 {
					t.Fatalf("exit %d\n%s%s", got.Exit, got.Output, got.Stderr)
				}
				written, err := os.ReadDir(out)
				if err != nil {
					t.Fatal(err)
				}
				if len(written) != len(names) {
					t.Errorf("%d streams, want %d", len(written), len(names))
				}
				for _, name := range names {
					want, err := os.ReadFile(filepath.Join(stored, name))
					if err != nil {
						t.Fatal(err)
					}
					stream, err := os.ReadFile(filepath.Join(out, name))
					if err != nil {
						t.Fatal(err)
					}
					wantLines := strings.Split(string(want), "\n")
					gotLines := strings.Split(string(stream), "\n")
					if len(wantLines) < 3 || len(gotLines) < 3 || gotLines[2] != wantLines[2] {
						t.Errorf("%s: the line source is not the stored one", name)
						continue
					}
					wantLines[2] = "source *"
					checkStream(t, string(stream), strings.Join(wantLines, "\n"), v.Flags)
				}
			})
		}
	})
}

// evidenceFlags returns the flags of the file "evidence-flags" of dir, one
// on each line, for the runs with evidence alone.
func evidenceFlags(t *testing.T, dir string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "evidence-flags"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

// evidencePackages returns the directories of evidenceDir.
func evidencePackages(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(evidenceDir)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join(evidenceDir, e.Name()))
		}
	}
	if len(dirs) == 0 {
		t.Fatalf("no package in %s", evidenceDir)
	}
	return dirs
}

var (
	buildLine  = regexp.MustCompile(`^build [0-9]+\.[0-9]+\.[0-9]+ [a-z0-9]+/[a-z0-9]+ (native|c)((?: [a-z=,0-9-]+)*)$`)
	sourceLine = regexp.MustCompile(`^source [0-9a-f]{64}$`)
)

// shortRuns returns the line with "a{20000}" in place of 20000 times the letter
// a: a text that a test wrote to fill the buffer of the channel. A run of fewer
// than 200 stays.
func shortRuns(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		j := i
		for j < len(line) && line[j] == line[i] {
			j++
		}
		if j-i < 200 {
			b.WriteString(line[i:j])
		} else {
			fmt.Fprintf(&b, "%c{%d}", line[i], j-i)
		}
		i = j
	}
	return b.String()
}

// checkStream compares the stream with want, which has "build *" and
// "source *" for those lines and shortRuns of the others, and checks that the
// two are of their format: the backend and the options of the flags of the
// variant.
func checkStream(t *testing.T, stream, want string, flags []string) {
	t.Helper()
	if stream == "" && want == "" {
		return // the program closed the stream before it was opened
	}
	lines := strings.Split(stream, "\n")
	if len(lines) < 4 {
		t.Fatalf("the stream is too short:\n%s", stream)
	}
	m := buildLine.FindStringSubmatch(lines[1])
	if m == nil {
		t.Fatalf("the line build: %q", lines[1])
	}
	backend := "c"
	if slices.Contains(flags, "native") {
		backend = "native"
	}
	if m[1] != backend {
		t.Errorf("the line build %q names the backend %s, want %s", lines[1], m[1], backend)
	}
	options := strings.Fields(m[2])
	for _, f := range []string{"-release", "-sanitize", "-sanitize-threads", "-no-simd"} {
		if slices.Contains(flags, f) != slices.Contains(options, f[1:]) {
			t.Errorf("the line build %q and the flag %s", lines[1], f)
		}
	}
	if !sourceLine.MatchString(lines[2]) {
		t.Errorf("the line source: %q", lines[2])
	}
	lines[1], lines[2] = "build *", "source *"
	numberLeaves(t, lines)
	for i := range lines {
		lines[i] = shortRuns(lines[i])
	}
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("the stream is\n%s--- want\n%s", got, want)
	}
}

// evidenceStress is the package whose tests write the stream from four
// threads at once, 3000 records each, and one record of 100000 bytes, more
// than the buffer of the runtime holds.
const evidenceStress = "../../testdata/coverage/evidence-stress"

// TestEvidenceStress runs it in every variant, under the thread sanitizer
// too: every record is there once, whole, on a line of its own, and the
// stream ends.
func TestEvidenceStress(t *testing.T) {
	variants := testutil.Variants(t)
	if len(variants) == 0 {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the tests")
	}
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	var large strings.Builder
	for i := 0; i < 100000; i++ {
		large.WriteByte(byte('a' + i%26))
	}
	t.Run("variants", func(t *testing.T) {
		for _, v := range variants {
			if !v.For(evidenceStress) || v.Vectors {
				continue
			}
			t.Run(v.Name, func(t *testing.T) {
				t.Parallel()
				file := filepath.Join(t.TempDir(), "tests.evidence")
				got := testutil.TestPackageWith(t, compiler, evidenceStress, v, "-evidence", file)
				if got.Exit != 0 || len(got.Stderr) > 0 {
					t.Fatalf("exit %d\n%s%s", got.Exit, got.Output, got.Stderr)
				}
				data, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
				if len(lines) < 4 || lines[3] != "package example.org/evidencestress" {
					t.Fatalf("the header is %q", lines[:min(4, len(lines))])
				}
				seen := map[string]int{}
				var other []string
				for _, line := range lines[4:] {
					if strings.HasPrefix(line, "mark 1 w") {
						seen[line]++
						continue
					}
					if strings.HasPrefix(line, "mark 2 ") && len(line) > 1000 {
						if line != "mark 2 "+large.String() {
							t.Errorf("the large record is not whole: %d bytes", len(line))
						}
						continue
					}
					other = append(other, line)
				}
				for k := 0; k < 4; k++ {
					for i := 0; i < 3000; i++ {
						if line := "mark 1 w" + strconv.Itoa(k) + "%20" + strconv.Itoa(i); seen[line] != 1 {
							t.Fatalf("%q is there %d times", line, seen[line])
						}
					}
				}
				if len(seen) != 12000 {
					t.Errorf("%d records of the threads, want 12000", len(seen))
				}
				want := []string{"start 1 0 0 TestThreads", "end 1 pass", "start 2 0 0 TestLarge", "end 2 pass", "dropped 0", "done"}
				if strings.Join(other, "\n") != strings.Join(want, "\n") {
					t.Errorf("the other lines are\n%s\nwant\n%s", strings.Join(other, "\n"), strings.Join(want, "\n"))
				}
			})
		}
	})
}

// leafWord is the name of a leaf in a record of the stream: '#' and its
// address.
var leafWord = regexp.MustCompile(`^#[0-9a-f]+$`)

// numberLeaves writes the leaves of the records grow, loaded, copy and check
// of the stream as numbers, which are the same in every variant: the record
// that makes a leaf known (grow, loaded, and the first leaf of copy) gives its
// address the next number, and a copy names the leaf that it copies, and a
// check the leaf that it found, by the number that the address has then, the
// last one that it was given. An address that no record made known is an
// error of the stream.
func numberLeaves(t *testing.T, lines []string) {
	t.Helper()
	known := map[string]string{}
	next := 0
	for i, line := range lines {
		words := strings.Fields(line)
		kind := ""
		for _, w := range words {
			if w == "grow" || w == "loaded" || w == "copy" || w == "check" {
				kind = w
				break
			}
		}
		if kind == "" {
			continue
		}
		first := true
		for j, w := range words {
			if !leafWord.MatchString(w) {
				continue
			}
			if kind == "grow" || kind == "loaded" || kind == "copy" && first {
				next++
				known[w] = "#" + strconv.Itoa(next)
				words[j] = known[w]
				first = false
				continue
			}
			name, ok := known[w]
			if !ok {
				t.Errorf("the line %q names a leaf that no record made known", line)
				name = "#?"
			}
			words[j] = name
		}
		lines[i] = strings.Join(words, " ")
	}
}
