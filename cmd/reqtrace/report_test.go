package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/variant"
)

const traceData = "testdata/trace"

// TestReport runs report over the small tree of testdata/trace: a rule
// with tests for both backends (VR-0001), one with a program that only C
// builds (VR-0002), one that is open (VR-0003), one that is open and
// covered (VR-0004), one whose test was skipped (VR-0005), a Go test of the
// native backend and one of the C backend (VR-0006, VR-0007), a program of
// testdata/errors (VR-0008), a withdrawn rule (VR-0009), a test of a tool
// (VR-0010), a package of testdata/vtest that failed with gcc (VR-0011),
// a program whose first comment stands under its package clause (VR-0012),
// a program of testdata/errors whose files are all in a directory below it
// (VR-0013), one whose line covers: stands under its package clause
// (VR-0014), a test of the assembler, which counts for the front end too
// (VR-0015), a test of a package of no backend that says that it covers a rule
// for C (VR-0016), two rules about one processor with a test of its package (VR-0017 and
// VR-0018), and the rule of a package of std that its tests cover (VL-0001). For arm64 one of the
// variants of VR-0012 failed, and the one of VL-0001 was skipped; for RISC-V the one of
// VR-0001 failed.
// covers: VR-3354 VR-3355 VR-3356
func TestReport(t *testing.T) {
	tests := []struct {
		name     string
		open     string
		wantCode int
		want     string
	}{
		{
			"the tree as it is",
			"identifier\tbackend\treason\nVR-0003\tfront\twaits for step 27.6\nVR-0004\tfront\twaits for step 27.6\nVR-0001\tnative-arm64\tneeds a tool\nVR-0012\tnative-arm64\tneeds a tool\n",
			exitMissing,
			"rules: 19 (18 in force, 1 withdrawn)\n" +
				"front end: 6 of 7 have a test\n" +
				"native:    5 of 7\n" +
				"  arm64: 3 of 8\n" +
				"  riscv64: 4 of 8\n" +
				"  Windows: 0 of 0\n" +
				"C:         6 of 8\n" +
				"open (OPEN): 1: 1 of the front end, 0 native, 0 C\n" +
				"  and for arm64 alone: 2\n" +
				"  and for riscv64 alone: 0\n" +
				"  and for Windows alone: 0\n" +
				"on linux/amd64: 5 have a test that passed there\n" +
				"on linux/arm64: 2 have a test that passed there\n" +
				"on android/arm64: 2 have a test that passed there\n" +
				"on linux/riscv64: 3 have a test that passed there\n" +
				"VL-0001 (§17.1) native-arm64: no test that passed, and not in the list of open ones\n" +
				"VR-0001 (§4) native-riscv64: no test that passed, and not in the list of open ones\n" +
				"VR-0002 (§4) native: no test that passed, and not in the list of open ones\n" +
				"VR-0002 (§4) native-arm64: no test that passed, and not in the list of open ones\n" +
				"VR-0002 (§4) native-riscv64: no test that passed, and not in the list of open ones\n" +
				"VR-0004 (§4) front end: in the list of open ones (waits for step 27.6), and covered by testdata/errors/e.vare\n" +
				"VR-0005 (§5) native: no test that passed, and not in the list of open ones\n" +
				"VR-0005 (§5) C: no test that passed, and not in the list of open ones\n" +
				"VR-0005 (§5) native-arm64: no test that passed, and not in the list of open ones\n" +
				"VR-0005 (§5) native-riscv64: no test that passed, and not in the list of open ones\n" +
				"VR-0006 (§16.4) native-arm64: no test that passed, and not in the list of open ones\n" +
				"VR-0006 (§16.4) native-riscv64: no test that passed, and not in the list of open ones\n" +
				"VR-0011 (§9) C: no test that passed, and not in the list of open ones\n",
		},
		{
			"every gap open, and nothing open that is covered",
			"identifier\tbackend\treason\nVR-0002\tnative\tthe native backend lacks it\nVR-0003\tfront\twaits\nVR-0005\tnative\twaits\nVR-0005\tc\twaits\nVR-0011\tc\twaits\nVL-0001\tnative-arm64\twaits\nVR-0006\tnative-arm64\twaits\nVR-0012\tnative-arm64\twaits\nVR-0001\tnative-riscv64\twaits\nVR-0006\tnative-riscv64\twaits\n",
			exitOK,
			"rules: 19 (18 in force, 1 withdrawn)\n" +
				"front end: 6 of 7 have a test\n" +
				"native:    5 of 7\n" +
				"  arm64: 3 of 8\n" +
				"  riscv64: 4 of 8\n" +
				"  Windows: 0 of 0\n" +
				"C:         6 of 8\n" +
				"open (OPEN): 5: 1 of the front end, 2 native, 2 C\n" +
				"  and for arm64 alone: 3\n" +
				"  and for riscv64 alone: 2\n" +
				"  and for Windows alone: 0\n" +
				"on linux/amd64: 5 have a test that passed there\n" +
				"on linux/arm64: 2 have a test that passed there\n" +
				"on android/arm64: 2 have a test that passed there\n" +
				"on linux/riscv64: 3 have a test that passed there\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			open := write(t, filepath.Join(dir, "open.tsv"), tt.open)
			traceFile := filepath.Join(dir, "TRACE.md")
			var out, stderr bytes.Buffer
			code := run([]string{"report", "-root", filepath.Join(traceData, "root"), "-list", filepath.Join(traceData, "requirements.tsv"), "-open", open, "-trace", traceFile, "-json", filepath.Join(traceData, "test.json")}, &out, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code %d, want %d\n%s", code, tt.wantCode, stderr.String())
			}
			if got := strings.ReplaceAll(out.String(), open, "OPEN"); got != tt.want {
				t.Errorf("got\n%s\nwant\n%s", got, tt.want)
			}
			md, err := os.ReadFile(traceFile)
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantCode != exitMissing {
				return
			}
			for _, row := range []string{
				"| Rule | § | Need | Front end | Native | arm64 | riscv64 | Windows | C | linux/amd64 | linux/arm64 | android/arm64 | linux/riscv64 |\n",
				"| VL-0001 | 17.1 | both |  | `std/strings` | **none** | as native |  | `std/strings` |",
				"| VR-0001 | 4 | both |  | `testdata/run/a` | `testdata/run/a`, open: needs a tool | **none** |  | `testdata/run/a` | 1 | 1 | 1 |  |\n",
				"| VR-0002 | 4 | both |  | **none** | as native | as native |  | `testdata/run/b` |",
				"| VR-0006 | 16.4 | native |  | `internal/native.TestX`, `internal/native/arm64.TestR` | **none** | **none** |  |  |",
				"| VR-0007 | 16.5 | c |  |  |  |  |  | `internal/cgen.TestY` |",
				"| VR-0009 | 5 | both | withdrawn 0.11.0 | | | | | |",
				"| VR-0010 | 25 | front | `tools/fmt.TestFmt` |  |  |  |  |  |",
				"| VR-0011 | 9 | both |  | `testdata/vtest/v.TestV` | as native | as native |  | **none** |",
				"| VR-0012 | 4 | both |  | `testdata/run/d` | open: needs a tool | as native |  | `testdata/run/d` | 1 |  |  | 1 |\n",
				"| VR-0013 | 4 | front | `testdata/errors/m` |  |  |  |  |  |",
				"| VR-0014 | 4 | front | `internal/e2e.TestW`, `testdata/errors/f.vare` |  |  |  |  |  |",
				"| VR-0016 | 22.11 | c |  |  |  |  |  | `internal/e2e.TestW` |",
				"| VR-0015 | 14.3 | front | `internal/asm.TestZ` |  |  |  |  |  |",
				"| VR-0017 | 16.4 | native-arm64 |  |  | `internal/native/arm64.TestR` |  |  |  |",
				"| VR-0018 | 16.4 | native-riscv64 |  |  |  | `internal/native/riscv64.TestR` |  |  |",
			} {
				if !strings.Contains(string(md), "\n"+row) {
					t.Errorf("TRACE.md has no row %q:\n%s", row, md)
				}
			}
		})
	}
}

// TestWindowsTrace checks the Windows column and its required evidence.
// covers: VR-3460
func TestWindowsTrace(t *testing.T) {
	rules := []Rule{
		{ID: "VR-0001", Section: "16.4", State: stateInForce, Need: needWindows},
		{ID: "VR-0002", Section: "16.4", State: stateInForce, Need: needWindows},
		{ID: "VR-0003", Section: "16.4", State: stateInForce, Need: needBoth},
	}
	units := []unit{
		{name: "Windows program", pkg: "e2e", test: "TestRun/programs/w/", native: true, rules: []string{"VR-0001", "VR-0003"}},
		{name: "Linux program", pkg: "e2e", test: "TestRun/programs/l/", native: true, rules: []string{"VR-0002"}},
	}
	res := results{"e2e": {
		"TestRun/programs/w/native-windows": "pass",
		"TestRun/programs/l/native":         "pass",
	}}
	variants, err := variant.Read(filepath.Join(traceData, "root", filepath.FromSlash(variant.File)))
	if err != nil {
		t.Fatal(err)
	}
	tr := makeTrace(rules, units, res, nil, variants)
	var out bytes.Buffer
	ok, err := tr.write(&out, "open.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if ok || !strings.Contains(out.String(), "Windows: 1 of 2") ||
		!strings.Contains(out.String(), "VR-0002 (§16.4) native-windows: no test") {
		t.Fatalf("unexpected report: %s", out.String())
	}
	for _, row := range []string{
		"| Rule | § | Need | Front end | Native | arm64 | riscv64 | Windows | C |",
		"| VR-0001 | 16.4 | native-windows |  |  |  |  | `Windows program` |  |",
		"| VR-0003 | 16.4 | both |  | **none** | as native | as native | `Windows program` | **none** |",
	} {
		if !strings.Contains(tr.markdown(), row) {
			t.Errorf("missing trace row %q", row)
		}
	}
}

// TestCoveredFor: which backends a test counts for, by its variants.
func TestCoveredFor(t *testing.T) {
	res := results{"internal/e2e": {
		"TestRun/programs/p/native":                    "pass",
		"TestRun/programs/p/native-nosimd":             "fail",
		"TestRun/programs/p/gcc":                       "pass",
		"TestRun/programs/p/clang-sanitize":            "pass",
		"TestRun/programs/p/gcc-strict":                "skip",
		"TestRun/programs/q/clang":                     "pass",
		"TestRun/programs/q/native":                    "pass",
		"TestRun/programs/pq/gcc":                      "pass",
		"TestRun/programs/r/native-arm64":              "pass",
		"TestRun/programs/r/native-riscv64":            "fail",
		"TestRun/programs/r/native-libc-riscv64":       "pass",
		"TestRun/programs/w/native-windows":            "pass",
		"TestRun/programs/w/native-mingw":              "skip",
		"TestRun/programs/x/native-windows":            "pass",
		"TestRun/programs/x/native-mingw":              "fail",
		"TestRun/programs/x/native":                    "pass",
		"TestVaremaraTests/packages/std/vare/x/native": "pass",
		"TestVaremaraTests/packages/std/vare/x/gcc":    "pass",
		"TestVaremaraTests/packages/std/vare/y/native": "pass",
		"TestVaremaraTests/packages/std/vare/y/gcc":    "fail",
	}, "internal/obj": {"TestELF": "pass", "TestMachO": "skip"}}
	tests := []struct {
		name string
		u    unit
		want string
	}{
		{"a native variant failed", unit{pkg: "internal/e2e", test: "TestRun/programs/p/", native: true}, "c"},
		{"skip-native counts no native variant", unit{pkg: "internal/e2e", test: "TestRun/programs/q/"}, "c"},
		{"both", unit{pkg: "internal/e2e", test: "TestRun/programs/q/", native: true}, "native c"},
		{"a Windows variant passed", unit{pkg: "internal/e2e", test: "TestRun/programs/w/", native: true}, "native-windows"},
		{"a Windows variant failed", unit{pkg: "internal/e2e", test: "TestRun/programs/x/", native: true}, "native"},
		{"a variant for a processor", unit{pkg: "internal/e2e", test: "TestRun/programs/r/", native: true}, "native-arm64"},
		{"a name that only starts like another", unit{pkg: "internal/e2e", test: "TestRun/programs/p", native: true}, ""},
		{"a Go test that passed", unit{pkg: "internal/obj", test: "TestELF", backend: needNative}, "native"},
		{"a Go test that was skipped", unit{pkg: "internal/obj", test: "TestMachO", backend: needNative}, ""},
		{"a Go test that did not run", unit{pkg: "internal/obj", test: "TestPE", backend: needNative}, ""},
		{"the variants of a test of the front end", unit{pkg: "internal/e2e", test: "TestRun/programs/q/", backend: needFront}, "front"},
		{"a test of std/vare counts for the front end too", unit{pkg: "internal/e2e", test: "TestVaremaraTests/packages/std/vare/x/", native: true, front: true}, "front native c"},
		{"not when a variant failed", unit{pkg: "internal/e2e", test: "TestVaremaraTests/packages/std/vare/y/", native: true, front: true}, "native"},
		{"a test of the assembler counts for the front end too", unit{pkg: "internal/obj", test: "TestELF", backend: needNative, front: true}, "front native"},
		{"not when it was skipped", unit{pkg: "internal/obj", test: "TestMachO", backend: needNative, front: true}, ""},
	}
	variants, err := variant.Read(filepath.Join(traceData, "root", filepath.FromSlash(variant.File)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(coveredFor(tt.u, res, variants), " "); got != tt.want {
				t.Errorf("coveredFor = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRanOn: on which targets a test passed, by its variants.
// covers: VR-3472
func TestRanOn(t *testing.T) {
	variants, err := variant.Read(filepath.Join(traceData, "root", filepath.FromSlash(variant.File)))
	if err != nil {
		t.Fatal(err)
	}
	res := results{"internal/e2e": {
		"TestRun/programs/p/native":           "pass",
		"TestRun/programs/p/gcc":              "fail",
		"TestRun/programs/p/native-arm64":     "pass",
		"TestRun/programs/p/android-static":   "skip",
		"TestRun/programs/q/android-static":   "pass",
		"TestRun/programs/q/unknown":          "pass",
		"TestRun/programs/r/android-static/a": "pass",
		"TestRun/programs/r/android-static/b": "fail",
		"TestRun/programs/s/android-static/a": "pass",
		"TestRun/programs/s/android-static/b": "skip",
		"TestX":                               "pass",
	}}
	for _, tt := range []struct {
		name string
		u    unit
		want string
	}{
		{"one that passed, one that failed, one that was skipped", unit{pkg: "internal/e2e", test: "TestRun/programs/p/", native: true}, "linux/arm64"},
		{"without the native backend", unit{pkg: "internal/e2e", test: "TestRun/programs/p/"}, ""},
		{"a failing subtest disqualifies its variant", unit{pkg: "internal/e2e", test: "TestRun/programs/r/"}, ""},
		{"a skipped subtest leaves a pass intact", unit{pkg: "internal/e2e", test: "TestRun/programs/s/"}, "android/arm64"},
		{"a variant that is not in the table", unit{pkg: "internal/e2e", test: "TestRun/programs/q/"}, "android/arm64"},
		{"a Go test", unit{pkg: "internal/e2e", test: "TestX", backend: needC}, ""},
	} {
		if got := strings.Join(ranOn(tt.u, res, variants), " "); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestReportErrors: the errors of report with their routes.
func TestReportErrors(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(traceData, "requirements.tsv")
	root := filepath.Join(traceData, "root")
	json := filepath.Join(traceData, "test.json")
	unknown := filepath.Join(dir, "unknown")
	write(t, filepath.Join(unknown, "testdata", "run", "x", "main.vare"), "// covers: VR-0099\npackage main\n")
	badWord := filepath.Join(dir, "badword")
	write(t, filepath.Join(badWord, "std", "a", "a_test.vare"), "package a\n\n// covers: VR-12\nfunc TestA(t *testing.T) {}\n")
	backend := filepath.Join(dir, "backend")
	write(t, filepath.Join(backend, "std", "a", "a_test.vare"), "package a\n\n// covers c: VR-0001\nfunc TestA(t *testing.T) {}\n")
	noWalk := filepath.Join(dir, "nowalk")
	shut := filepath.Join(noWalk, "testdata", "errors", "x", "shut")
	if err := os.MkdirAll(shut, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(shut, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(shut, 0o755) })
	noMain := filepath.Join(dir, "nomain")
	if err := os.MkdirAll(filepath.Join(noMain, "testdata", "run", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		args  []string
		route string
	}{
		{"no output of the tests", []string{"-list", list}, "reportCommand." + tagUsage},
		{"an unknown flag", []string{"-x"}, "reportCommand." + tagUsage},
		{"no list", []string{"-list", filepath.Join(dir, "none.tsv"), "-json", json}, "reportCommand." + tagListReadFailed},
		{"a list that is wrong", []string{"-list", write(t, filepath.Join(dir, "bad.tsv"), "x\n"), "-json", json}, "reportCommand->readList." + tagBadListLine},
		{"an open.tsv that is a directory", []string{"-list", list, "-open", dir, "-json", json}, "reportCommand." + tagOpenReadFailed},
		{"a line of open.tsv without a reason", []string{"-list", list, "-open", write(t, filepath.Join(dir, "o1.tsv"), "VR-0003\tfront\n"), "-json", json}, "reportCommand->readOpen." + tagBadOpenLine},
		{"open.tsv with a backend that the rule does not need", []string{"-list", list, "-open", write(t, filepath.Join(dir, "o2.tsv"), "VR-0003\tnative\tx\n"), "-json", json}, "reportCommand->readOpen." + tagBadOpenLine},
		{"open.tsv with a line twice", []string{"-list", list, "-open", write(t, filepath.Join(dir, "o3.tsv"), "VR-0003\tfront\tx\nVR-0003\tfront\ty\n"), "-json", json}, "reportCommand->readOpen." + tagBadOpenLine},
		{"open.tsv with a rule that is not in the list", []string{"-list", list, "-open", write(t, filepath.Join(dir, "o4.tsv"), "VR-0099\tfront\tx\n"), "-json", json}, "reportCommand->readOpen." + tagUnknownRule},
		{"a test that names a rule that is not in the list", []string{"-root", unknown, "-list", list, "-json", json}, "reportCommand->findTests->findTests.func1." + tagUnknownRule},
		{"a comment covers: with a word that is no identifier", []string{"-root", badWord, "-list", list, "-json", json}, "reportCommand->findTests->testFunctions->findTests.func1." + tagBadCovers},
		{"a test in Varemara that names a backend", []string{"-root", backend, "-list", list, "-json", json}, "reportCommand->findTests->testFunctions." + tagBackendOfVare},
		{"a program without its main.vare", []string{"-root", noMain, "-list", list, "-json", json}, "reportCommand->findTests->firstComment." + tagTestsReadFailed},
		{"a program of testdata/errors with a directory that cannot be read", []string{"-root", noWalk, "-list", list, "-json", json}, "reportCommand->findTests->firstVare." + tagTestsWalkFailed},
		{"no output of go test", []string{"-root", root, "-list", list, "-json", filepath.Join(dir, "none.json")}, "reportCommand." + tagTestOutputReadFailed},
		{"output of go test that is no JSON", []string{"-root", root, "-list", list, "-json", write(t, filepath.Join(dir, "bad.json"), "{\"Action\":\"pass\"}\nPASS\n")}, "reportCommand->readResults." + tagBadTestOutput},
		{"TRACE.md that cannot be written", []string{"-root", root, "-list", list, "-json", json, "-trace", filepath.Join(dir, "no", "TRACE.md")}, "reportCommand." + tagTraceWriteFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := tt.args
			if !slices.Contains(args, "-trace") {
				args = append(slices.Clone(args), "-trace", filepath.Join(dir, "TRACE.md"))
			}
			_, err := reportCommand(args, strings.NewReader(""), &bytes.Buffer{})
			assertRoute(t, err, tt.route)
		})
	}
	_, err := reportCommand([]string{"-root", root, "-list", list, "-json", json, "-trace", ""}, nil, failingWriter{})
	assertRoute(t, err, "reportCommand->trace.write."+tagOutputWriteFailed)
}

// TestReportReadsStdin: -json - reads the output of go test from the
// standard input.
func TestReportReadsStdin(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(traceData, "test.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code, err := reportCommand([]string{"-root", filepath.Join(traceData, "root"), "-list", filepath.Join(traceData, "requirements.tsv"), "-open", filepath.Join(traceData, "open.tsv"), "-trace", "", "-json", "-"}, bytes.NewReader(data), &out)
	if err != nil || code != exitMissing || !strings.HasPrefix(out.String(), "rules: 19 (18 in force, 1 withdrawn)\n") {
		t.Errorf("exit code %d, error %v, output\n%s", code, err, out.String())
	}
}
