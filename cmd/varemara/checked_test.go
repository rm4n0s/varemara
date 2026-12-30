package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// TestTheVersionsAreOne: the validator, which imports nothing of the compiler,
// has the version of the compiler, or no build with -checked would take it.
func TestTheVersionsAreOne(t *testing.T) {
	text, err := os.ReadFile("../varecheck/version.go")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(`(?m)^const Version = "(.*)"$`).FindSubmatch(text)
	if found == nil {
		t.Fatal("cmd/varecheck/version.go has no constant Version")
	}
	if got := string(found[1]); got != version {
		t.Errorf("the validator is of version %s, and the compiler of %s", got, version)
	}
}

// TestCheckedBuild: what a build with -checked says of a program that is shown,
// with -v and without it, and of one that is not (SPEC §22.4).
// covers: VR-1975 VR-1977 VR-1979 VR-1995 VR-3169 VR-3172 VR-3173 VR-3175 VR-3176
func TestCheckedBuild(t *testing.T) {
	testutil.NeedCC(t)
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	validator := filepath.Join(filepath.Dir(testutil.BuildCompiler(t)), validatorName)
	says := func(name, does string) string {
		file := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(file, []byte("#!/bin/sh\n[ \"$1\" = -version ] && exec '"+validator+"' -version\n"+does+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return file
	}
	// The validator itself, with the operation of a program changed in the file
	// that it reads.
	// Give the changed program its own inventory so the C validator
	// compares the operations. A stale inventory fails before comparison.
	wrong := says("wrong", `set -eu
sed 's/ % 7:/ % 8:/; s/ % 7)/ % 8)/' "$3" > "$3.x"
mv "$3.x" "$3"
if [ "$4" = -c ]; then
	sum=$(sha256sum "$3")
	sed 's/"Lowered":"[0-9a-f]*"/"Lowered":"'"${sum%% *}"'"/' "$5" > "$5.x"
	set -- "$1" "$2" "$3" "$4" "$5.x"
fi
exec '`+validator+`' "$@"`)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.vare"), []byte("package main\n\nfunc rest(n int) int { return n % 7 }\n\nfunc main() { println(rest(40)) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	const counts = `checked: \d+ functions, \d+ tables of data, 1 entry: shown equal to the lowered form \(varecheck ` + version + `\)\n`
	for _, tt := range []struct {
		name   string
		args   []string
		code   int
		stderr string // a pattern
	}{
		{"native", []string{"-backend", "native", dir}, exitOK, ""},
		{"native, with -v", []string{"-backend", "native", "-v", dir}, exitOK, `backend: native\n` + counts + `taken as written: 2 assembly files of std/runtime\n`},
		{"C, with -v", []string{"-backend", "c", "-v", dir}, exitOK, `backend: c\n` + counts},
		{"native, with C files", []string{"-backend", "native", "-v", "../../testdata/run/20.2-layout"}, exitOK,
			`backend: native\n` + counts + `taken as written: 1 C file of the root of the module, 2 C files of the compiler\nlinked by .*: not checked\n`},
		{"a kernel", []string{"-target", "freestanding/amd64", "-backend", "native", "-entry", "start32", "-base", "0x100000", "-v", "../../examples/kernel"}, exitOK,
			`backend: native\n` + counts + `taken as written: 3 assembly files of the root of the module, 1 assembly file of std/runtime\n`},
		{"not shown, natively", []string{"-backend", "native", "-v", "-validator", wrong, dir}, exitDiagnostics,
			`backend: native\nmain\.rest: not shown: .* \(.*main\.vare:3:24\)\n` + notChecked + `\n`},
		{"not shown, through C", []string{"-backend", "c", "-validator", wrong, dir}, exitDiagnostics,
			`main\.rest: not shown: .* \(.*main\.vare:3:24\)\n` + notChecked + `\n`},
		{"a program with a mistake", []string{"-backend", "c", "-v", "testdata/build/none"}, exitError, `(?s).*`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			validatorFlag := []string{"-validator", validator}
			for _, a := range tt.args {
				if a == "-validator" {
					validatorFlag = nil
				}
			}
			output := filepath.Join(t.TempDir(), "program")
			code, stdout, stderr := runCommand(append(append([]string{"build", "-checked", "-o", output}, validatorFlag...), tt.args...)...)
			if code != tt.code || stdout != "" || !regexp.MustCompile("^"+tt.stderr+"$").MatchString(stderr) {
				t.Errorf("exit code %d, stdout %q, stderr %q", code, stdout, stderr)
			}
			if _, err := os.Stat(output); (err == nil) != (tt.code == exitOK) {
				t.Errorf("the program: %v", err)
			}
		})
	}
	// Without the flag it is the program beside the compiler.
	self, err := os.Executable()
	if want := filepath.Join(filepath.Dir(self), validatorName); err != nil || validatorBeside() != want {
		t.Errorf("the validator is %s, want %s (%v)", validatorBeside(), want, err)
	}
}

// TestFilesTaken counts files by what they are and where they stand.
// covers: VR-3277
func TestFilesTaken(t *testing.T) {
	v := &build.Validation{Version: "1.2.3", Functions: 1, Tables: 2, Entries: 0, Linker: "gcc",
		Taken: []string{"a/x_amd64.s", "a/y.c", "std/runtime/s.s", "a/z_amd64.s", "start.c", "compiler:start.c"}}
	want := "checked: 1 function, 2 tables of data, 0 entries: shown equal to the lowered form (varecheck 1.2.3)\n" +
		"taken as written: 2 assembly files of a, 1 C file of a, 1 assembly file of std/runtime, 1 C file of the root of the module, 1 C file of the compiler\nlinked by gcc: not checked\n"
	if got := validated(v); got != want {
		t.Errorf("%s", got)
	}
	if got := validated(&build.Validation{Version: "1"}); strings.Count(got, "\n") != 1 {
		t.Errorf("%s", got)
	}
}
