package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/lower"
)

// The version of the compiler in the tests of the checked mode.
const testVersion = "1.2.3"

// validatorOf writes a script that answers as a validator of the version
// testVersion, and otherwise does what is given, and returns its path.
func validatorOf(t *testing.T, does string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "varecheck")
	text := "#!/bin/sh\nif [ \"$1\" = -version ]; then echo varecheck " + testVersion + "; exit; fi\n" + does + "\n"
	if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return name
}

// writesOutput is what a script does that takes the place of a C compiler: it
// writes a byte into the file behind -o.
const writesOutput = "while [ $# -gt 0 ]; do [ \"$1\" = -o ] && echo > \"$2\"; shift; done\n"

// The lines with which such a validator says that it shows everything, and that
// it does not.
const (
	saysShown = `project=
case "$5" in */project.json) project=$(python3 -c 'import sys,hashlib; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$5") ;; esac
echo '{"project":"'"$project"'","version":"1.2.3","functions":3,"functionsShown":3,"tables":2,"tablesShown":2,"entries":1,"taken":["std/a.s"]}'`
	saysNot = `echo 'main.f: not shown: 1 is not 2'; echo '{"version":"1.2.3","functions":3,"functionsShown":2,"tables":2,"tablesShown":2,"entries":1,"taken":[]}'; exit 1`
)

// TestChecked: a build in the checked mode leaves the lowered form with -keep and
// nothing without it, does not touch the cache, neither to write nor to read,
// and fails with its tag where the file cannot be made (SPEC §22.4).
// covers: VR-1399 VR-1970 VR-1973 VR-3156
func TestChecked(t *testing.T) {
	nativeOnly(t)
	const dir = "../../testdata/run/3.4-hello"
	work := t.TempDir()
	temp := filepath.Join(work, "temp")
	if err := os.Mkdir(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", temp)
	output, cache, keep := filepath.Join(work, "hello"), filepath.Join(work, "cache"), filepath.Join(work, "kept")
	checked := Options{Dir: dir, Output: output, Backend: BackendNative, Cache: cache, Checked: true, Debug: true, Validator: validatorOf(t, saysShown), Version: testVersion}
	if _, err := Build(checked); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{cache, output + loweredSuffix} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Errorf("a build in the checked mode left %s (%v)", name, err)
		}
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("the directory for temporary files has %v (%v)", left, err)
	}
	// The cache has the program of a build without the mode: it is not taken.
	plain := checked
	plain.Checked = false
	if _, err := Build(plain); err != nil {
		t.Fatal(err)
	}
	if res, err := Build(checked); err != nil || res.Cached {
		t.Errorf("the checked mode took the program from the cache (%v)", err)
	}
	checked.Keep = keep
	if _, err := Build(checked); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(keep, "hello.low"))
	if err != nil || !strings.HasPrefix(string(text), "varemara lowered 2\n") {
		t.Errorf("the lowered form that was kept starts with %.40q (%v)", text, err)
	}

	// What a backend gets is what the file has: here nothing stays in it.
	null := filepath.Join(work, "null")
	if err := os.Mkdir(null, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.DevNull, filepath.Join(null, "hello.low")); err != nil {
		t.Fatal(err)
	}
	checked.Keep = null
	_, err = Build(checked)
	wantError(t, err, lower.TagLoweredVersion, "Build->throughFile->ReadFile.LoweredVersion")

	// A directory has the name of the file, and a file that of the directory.
	if err := os.MkdirAll(filepath.Join(work, "other", "hello.low"), 0o755); err != nil {
		t.Fatal(err)
	}
	for bad, route := range map[string]string{
		filepath.Join(work, "other"):  "Build->throughFile->WriteFile->Output.Commit.LoweredFileFailed",
		filepath.Join(output, "kept"): "Build->throughFile.LoweredFileFailed",
	} {
		checked.Keep = bad
		_, err := Build(checked)
		wantError(t, err, TagLoweredFileFailed, route)
	}
}

// TestCheckedOptions: what the checked mode decides itself.
// covers: VR-1965 VR-1970 VR-1971
func TestCheckedOptions(t *testing.T) {
	for _, backend := range []string{BackendNative, BackendC} {
		o := Options{Backend: backend, Checked: true, Debug: true, Cache: "cache"}
		o.checkedOptions()
		if !o.NoSIMD || o.Debug || o.Cache != "" || o.StrictC != (backend == BackendC) {
			t.Errorf("%s: %+v", backend, o)
		}
	}
	o := Options{Backend: BackendC, Debug: true, Cache: "cache"}
	if o.checkedOptions(); o.NoSIMD || !o.Debug || o.Cache == "" || o.StrictC {
		t.Errorf("without the mode: %+v", o)
	}
}

// TestValidator: the program is there when the validator says that everything is
// shown, and otherwise no file is, not even the one of an earlier build. A
// validator that is not there, that is of another version, or that fails is an
// error of the build.
// covers: VR-1975 VR-3170 VR-3171
func TestValidator(t *testing.T) {
	const dir = "../../testdata/run/3.4-hello"
	other := filepath.Join(t.TempDir(), "varecheck")
	if err := os.WriteFile(other, []byte("#!/bin/sh\necho varecheck 1.2.4\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, validator string
		messages        []string // of a program that is not shown
		tag, route      string
	}{
		{"shown", validatorOf(t, saysShown), nil, "", ""},
		{"not shown", validatorOf(t, saysNot), []string{"main.f: not shown: 1 is not 2"}, "", ""},
		{"none", filepath.Join(dir, "varecheck"), nil, TagValidatorMissing, "Build->Options.askValidator.ValidatorMissing"},
		{"no name", "", nil, TagValidatorMissing, "Build->Options.askValidator.ValidatorMissing"},
		{"another version", other, nil, TagWrongValidator, "Build->Options.askValidator.WrongValidator"},
		{"a crash", validatorOf(t, "echo 'panic: x' >&2; exit 2"), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"a signal", validatorOf(t, "kill -9 $$"), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"no result", validatorOf(t, "echo 3 of 3"), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"nothing", validatorOf(t, ""), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"shown, and the code of not shown", validatorOf(t, saysShown+"; exit 1"), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"a function too few, and the code of shown", validatorOf(t, strings.Replace(saysShown, `Shown":3`, `Shown":2`, 1)), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"a table too few, and the code of shown", validatorOf(t, strings.Replace(saysShown, `tablesShown":2`, `tablesShown":1`, 1)), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"a message, and the code of shown", validatorOf(t, "echo main.f: not shown: x; "+saysShown), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
		{"a result of another version", validatorOf(t, strings.Replace(saysShown, "1.2.3", "1.2.4", 1)), nil, TagValidatorFailed, "handedOver.validate.ValidatorFailed"},
	} {
		for _, backend := range []string{BackendNative, BackendC} {
			t.Run(tt.name+"/"+backend, func(t *testing.T) {
				t.Parallel()
				if backend == BackendC {
					needCC(t)
				} else if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
					t.Skip("the native backend writes programs for linux/amd64 alone")
				}
				work := t.TempDir()
				output := filepath.Join(work, "hello")
				if err := os.WriteFile(output, []byte("of an earlier build"), 0o755); err != nil {
					t.Fatal(err)
				}
				res, err := Build(Options{Dir: dir, Output: output, Backend: backend, Checked: true, Validator: tt.validator, Version: testVersion})
				if tt.tag != "" {
					wantError(t, err, tt.tag, tt.route)
				} else if err != nil {
					t.Fatal(err)
				}
				var left []string
				if entries, err := os.ReadDir(work); err != nil {
					t.Error(err)
				} else {
					for _, e := range entries {
						left = append(left, e.Name())
					}
				}
				shown := tt.tag == "" && tt.messages == nil
				if want := []string{"hello"}; shown && !slices.Equal(left, want) || !shown && len(left) > 0 {
					t.Errorf("the build left %q", left)
				}
				if tt.tag != "" {
					return
				}
				v := res.Validation
				if v == nil || v.Shown() != shown || !slices.Equal(v.Messages, tt.messages) || v.Functions != 3 || v.Entries != 1 || v.Linker != "" {
					t.Errorf("the validation is %+v", v)
				}
				if shown && !slices.Equal(v.Taken, []string{"std/a.s"}) {
					t.Errorf("taken as written: %q", v.Taken)
				}
			})
		}
	}
}

// TestCheckedKeepsADirectory: a build with -checked that writes no program
// removes the file of an earlier build with the name of the output, and not a
// directory that has that name. An empty one was removed.
func TestCheckedKeepsADirectory(t *testing.T) {
	const dir = "../../testdata/run/3.4-hello"
	other := filepath.Join(t.TempDir(), "varecheck")
	if err := os.WriteFile(other, []byte("#!/bin/sh\necho varecheck 1.2.4\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, validator string
	}{
		{"none", filepath.Join(dir, "varecheck")},
		{"another version", other},
		{"not shown", validatorOf(t, saysNot)},
		{"a crash", validatorOf(t, "echo 'panic: x' >&2; exit 2")},
	} {
		for _, backend := range []string{BackendNative, BackendC} {
			t.Run(tt.name+"/"+backend, func(t *testing.T) {
				t.Parallel()
				if backend == BackendC {
					needCC(t)
				} else if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
					t.Skip("the native backend writes programs for linux/amd64 alone")
				}
				output := filepath.Join(t.TempDir(), "hello")
				if err := os.Mkdir(output, 0o700); err != nil {
					t.Fatal(err)
				}
				// Whether the build fails, and how, is for TestValidator and
				// TestBuildErrors: here it must leave the directory.
				_, buildErr := Build(Options{Dir: dir, Output: output, Backend: backend, Checked: true, Validator: tt.validator, Version: testVersion})
				if info, err := os.Stat(output); err != nil || !info.IsDir() {
					t.Errorf("the directory with the name of the output is gone (%v); the build said: %v", err, buildErr)
				}
			})
		}
	}
}

// TestOrigin: what the lowered form says of the build that it is of, and the file
// that the validator gets beside it: the program, or the object file or the C
// before a C compiler has seen it.
// covers: VR-1976 VR-1995
func TestOrigin(t *testing.T) {
	needCC(t)
	if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
		t.Skip("the native backend writes programs for linux/amd64 alone")
	}
	runs := "../../testdata/run/"
	for _, tt := range []struct {
		name   string
		opts   Options
		want   lower.Origin
		flag   string // of the validator
		file   string // the name of the file behind it, or its start
		linked bool
	}{
		{"native", Options{Dir: runs + "3.4-hello", Backend: BackendNative},
			lower.Origin{Target: nativeTarget, Files: []string{"std/runtime/start_sys_linux_amd64.s", "std/runtime/sys_sys_linux_amd64.s"}}, "-native", unfinishedPrefix, false},
		{"C", Options{Dir: runs + "3.4-hello", Backend: BackendC}, lower.Origin{Target: nativeTarget}, "-c", checkedFile, false},
		{"C, with the address sanitizer", Options{Dir: runs + "3.4-hello", Backend: BackendC, Sanitize: true},
			lower.Origin{Target: nativeTarget, Sanitizer: lower.SanitizeAddress}, "-c", checkedFile, false},
		{"C, with the thread sanitizer", Options{Dir: runs + "10.3-threads", Backend: BackendC, CC: "clang", Threads: true}, // the library of gcc is often not installed
			lower.Origin{Target: nativeTarget, Sanitizer: lower.SanitizeThread, Files: []string{"compiler:threads.c"}}, "-c", checkedFile, false},
		{"native, with threads", Options{Dir: runs + "10.3-threads", Backend: BackendNative},
			lower.Origin{Target: nativeTarget, Files: []string{"std/runtime/start_sys_linux_amd64.s", "std/runtime/sys_sys_linux_amd64.s", "std/runtime/thread_sys_linux_amd64.s"}}, "-native", unfinishedPrefix, false},
		{"native, with C", Options{Dir: runs + "20.2-layout", Backend: BackendNative},
			lower.Origin{Target: nativeTarget, Files: []string{"addr.c", "compiler:start.c", "compiler:threads.c"}}, "-native", "program.o", true},
		{"C, with C", Options{Dir: runs + "20.2-layout", Backend: BackendC},
			lower.Origin{Target: nativeTarget, Files: []string{"addr.c", "compiler:threads.c"}}, "-c", checkedFile, false},
		{"a kernel", Options{Dir: "../../examples/kernel", Backend: BackendNative, Target: TargetFreestanding, Entry: "start32", Base: 0x100000},
			lower.Origin{Target: TargetFreestanding, Entry: "start32", Base: 0x100000, Files: []string{"boot_amd64.s", "io_amd64.s", "switch_amd64.s", "std/runtime/panic_freestanding_amd64.s"}}, "-native", unfinishedPrefix, false},
		{"a kernel through C", Options{Dir: "../../examples/kernel", Backend: BackendC, Target: TargetFreestanding},
			lower.Origin{Target: TargetFreestanding, Files: []string{"boot_amd64.s", "io_amd64.s", "switch_amd64.s", "std/runtime/panic_freestanding_amd64.s"}}, "-c", "program.c", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			keep, said := t.TempDir(), filepath.Join(t.TempDir(), "said")
			o := tt.opts
			if o.CC != "" {
				if _, err := exec.LookPath(o.CC); err != nil {
					t.Skipf("%s is not installed", o.CC)
				}
			}
			o.Output, o.Keep, o.Checked, o.Version = filepath.Join(t.TempDir(), "p"), keep, true, testVersion
			o.Validator = validatorOf(t, `echo "$*" > '`+said+"'\n"+saysShown)
			res, err := Build(o)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v, %d mistakes", err, res.Diags.Len())
			}
			file, err := os.Open(filepath.Join(keep, "p.low"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = file.Close() }()
			prog, _, err := lower.ReadFile("p.low", file)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(prog.Origin, tt.want) {
				t.Errorf("the file says %+v, want %+v", prog.Origin, tt.want)
			}
			text, err := os.ReadFile(said)
			if err != nil {
				t.Fatal(err)
			}
			args := strings.Fields(string(text))
			if len(args) != 5 || args[0] != "-json" || args[1] != "-lowered" || filepath.Base(args[2]) != "p.low" || args[3] != tt.flag || !strings.HasPrefix(filepath.Base(args[4]), tt.file) {
				t.Errorf("the validator got %q", args)
			}
			if (res.Validation.Linker != "") != tt.linked {
				t.Errorf("linked by %q", res.Validation.Linker)
			}
		})
	}
}

// TestCheckedRelease checks the actual optimization and vectorization
// switches per source, including the calls that cross package boundaries.
// covers c: VR-3174
func TestCheckedRelease(t *testing.T) {
	work := t.TempDir()
	log, cc, keep := filepath.Join(work, "log"), filepath.Join(work, "cc"), filepath.Join(work, "keep")
	// A C compiler that takes every flag and compiles nothing.
	if err := os.WriteFile(cc, []byte("#!/bin/sh\necho \"$*\" >> '"+log+"'\n"+writesOutput), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		dir       string
		optimizer string
	}{{"21.13-crypto", "-O1"}, {"3.4-hello", "-O2"}} {
		if err := os.RemoveAll(log); err != nil {
			t.Fatal(err)
		}
		opts := Options{Dir: "../../testdata/run/" + tt.dir, Output: filepath.Join(work, "p"), Backend: BackendC, CC: cc, Keep: keep,
			Release: true, Checked: true, Validator: validatorOf(t, saysShown), Version: testVersion}
		if _, err := Build(opts); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(keep, cryptoFile)); !os.IsNotExist(err) {
			t.Errorf("%s: the C has a second file (%v)", tt.dir, err)
		}
		text, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		ordinary, restricted := 0, 0
		for line := range strings.SplitSeq(string(text), "\n") {
			flags := strings.Fields(line)
			if !slices.Contains(flags, "-c") {
				continue
			}
			name := flags[len(flags)-1]
			if !strings.HasPrefix(name, "./") || !strings.HasSuffix(name, ".c") {
				continue
			}
			limit := strings.HasPrefix(name, "./std/crypto/") || name == "./support/helpers.c" && slices.Contains(flags, "-fno-lto")
			if limit {
				restricted++
			} else {
				ordinary++
			}
			if slices.Contains(flags, "-O1") != limit || slices.Contains(flags, "-O2") == limit || slices.Contains(flags, "-fno-tree-vectorize") != limit || slices.Contains(flags, "-fno-tree-slp-vectorize") != limit || slices.Contains(flags, "-fno-lto") != limit {
				t.Errorf("%s: wrong options for %s: %q", tt.dir, name, flags)
			}
		}
		if ordinary < 2 || (restricted > 0) != (tt.optimizer == "-O1") {
			t.Fatalf("%s: %d ordinary and %d restricted units", tt.dir, ordinary, restricted)
		}

	}
}

// TestCheckedStack: a build in the checked mode that writes no program, since it
// only says how much stack the program takes or since that is above its limit, does
// not start the validator; and the file of -flow is there for a program that was
// shown, and not for another one.
func TestCheckedStack(t *testing.T) {
	const dir = "../../testdata/run/3.4-hello"
	for _, tt := range []struct {
		name, validator string
		stack           bool
		limit           int
		flow            bool
		written         bool // the program, and the file of -flow
		validated       bool
		mistakes        int
	}{
		{name: "the stack alone", stack: true},
		{name: "above the limit", validator: validatorOf(t, "exit 2"), limit: 1, mistakes: 1},
		{name: "below the limit", validator: validatorOf(t, saysShown), limit: 1 << 30, written: true, validated: true},
		{name: "the calls of a program that is shown", validator: validatorOf(t, saysShown), flow: true, written: true, validated: true},
		{name: "the calls of a program that is not", validator: validatorOf(t, saysNot), flow: true, validated: true},
	} {
		for _, backend := range []string{BackendNative, BackendC} {
			t.Run(tt.name+"/"+backend, func(t *testing.T) {
				t.Parallel()
				if backend == BackendC {
					needCC(t)
				} else if runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
					t.Skip("the native backend writes programs for linux/amd64 alone")
				}
				validator := tt.validator
				if backend == BackendC && tt.limit == 1 {
					validator = validatorOf(t, saysShown) // it reads the C, which is there before the frames are known
				}
				work := t.TempDir()
				o := Options{Dir: dir, Output: filepath.Join(work, "hello"), Backend: backend, Checked: true, Validator: validator, Version: testVersion, Stack: tt.stack, StackLimit: tt.limit}
				if tt.flow {
					o.Flow = filepath.Join(work, "flow.json")
				}
				res, err := Build(o)
				if err != nil {
					t.Fatal(err)
				}
				if res.Diags.Len() != tt.mistakes || (res.Stack != nil) != (tt.stack || tt.limit > 0) {
					t.Errorf("%d mistakes, and the stack is %v", res.Diags.Len(), res.Stack)
				}
				if backend == BackendNative && (res.Validation != nil) != tt.validated {
					t.Errorf("the validation is %+v", res.Validation)
				}
				if _, err := os.Stat(o.Output); (err == nil) != tt.written {
					t.Errorf("the program: %v", err)
				}
				if _, err := os.Stat(filepath.Join(work, "flow.json")); (err == nil) != (tt.written && tt.flow) {
					t.Errorf("the file of -flow: %v", err)
				}
			})
		}
	}
}
