package build

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/cpu"
	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/std"
)

// TestManifestFiles: the manifest of a build has every file that the compiler
// read, the ones of the library too, and no other; and every file that the build
// left, whatever -keep keeps.
// covers: VR-3269
func TestManifestFiles(t *testing.T) {
	needCC(t)
	tests := []struct {
		name string
		dir  string
		opts Options
	}{
		{"native", "../../testdata/run/3.5-wrap", Options{Backend: BackendNative, Debug: true}},
		{"native with C", "../../testdata/run/17.2-callback", Options{Backend: BackendNative}},
		{"native, checked", "../../testdata/run/3.5-wrap", Options{Backend: BackendNative, Checked: true}},
		{"native, a call by the address of a function", "../../testdata/run/40.5-call-kinds", Options{Backend: BackendNative}},
		{"C", "../../testdata/run/9.4-counter", Options{Backend: BackendC}},
		{"C with a header", "../../testdata/run/12.1-include", Options{Backend: BackendC}},
		{"a release with crypto", "../../testdata/run/24.5-crypto", Options{Backend: BackendC, Release: true, CPU: cpu.AVX2}},
		{"strict C", "../../testdata/run/17.2-callback", Options{Backend: BackendC, StrictC: true}},
		{"a freestanding program", "../../examples/kernel", Options{Backend: BackendNative, Target: TargetFreestanding}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.opts.Backend == BackendNative {
				nativeOnly(t)
			}
			opts := tt.opts
			if tt.name == "native with C" {
				hosttest.LinuxAMD64(t, "the linker that joins the native code and the C")
			}
			work := t.TempDir()
			var err error
			if tt.dir, err = filepath.Abs(tt.dir); err != nil {
				t.Fatal(err)
			}
			opts.Dir, opts.Manifest = tt.dir, true
			if opts.Checked {
				opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion
			}
			opts.Output, opts.Keep = filepath.Join(work, "program"), filepath.Join(work, "kept")
			res, err := Build(opts)
			if err != nil || res.Diags.Len() > 0 {
				t.Fatalf("err %v, diagnostics:\n%s", err, diagnostics(t, res.Set, res.Diags))
			}
			m, err := res.Manifest(opts, []string{"build", "."}, ManifestCompiler{})
			if err != nil {
				t.Fatal(err)
			}
			validators := slices.DeleteFunc(slices.Clone(m.Tools), func(tool ManifestTool) bool { return tool.Name != "varecheck" })
			if checked := m.Checked != nil; checked != opts.Checked || checked != (len(validators) == 1 && validators[0].Version == "varecheck "+testVersion) {
				t.Errorf("the manifest has %+v and the tools %+v", m.Checked, m.Tools)
			}

			want := map[string]bool{}
			var hasOS, hasReactor bool
			for _, f := range res.Set.Files() {
				hasOS = hasOS || strings.HasPrefix(f.Name, "std/os/")
				hasReactor = hasReactor || strings.HasPrefix(f.Name, "std/internal/reactor/")
				name, ok := strings.CutPrefix(f.Name, "std/")
				if ok {
					name = "std:" + name
				} else if name, err = filepath.Rel(tt.dir, f.Name); err != nil {
					t.Fatal(err)
				}
				want[name+" "+hashOf(f.Content)] = true
			}
			got := map[string]bool{}
			for _, f := range m.Inputs {
				// Apple's clang names the file with the version of its headers beside them.
				if ext := filepath.Ext(f.Path); ext != ".c" && ext != ".h" && f.Path != "SDKSettings.json" {
					got[f.Path+" "+f.SHA256] = true
				}
			}
			// A file that a line //vare:build leaves out was read for that line, and a
			// change of it can change the program.
			leftOut := []string{"std:mem/words32.vare", "std:runtime/words32.vare"} // for words of 32 bits
			system := targetOf(opts.Target, "").System
			if hasReactor && (system == "linux" || system == "darwin") {
				leftOut = append(leftOut, "std:internal/reactor/set_other.vare")
				if system == "linux" {
					leftOut = append(leftOut, "std:internal/reactor/wake_other.vare")
				}
			}
			if tt.opts.Target == TargetFreestanding {
				leftOut = append(leftOut, "std:time/zoneinfo_unix.vare", "std:runtime/kernel_hosted_nondarwin.vare")
			} else if system == "darwin" {
				leftOut = append(leftOut, "std:runtime/kernel_hosted_nondarwin.vare")
				if hasOS {
					leftOut = append(leftOut, "std:os/sys_nonmac.vare", "std:os/dirrest_nondarwin.vare")
				}
			}
			for _, name := range leftOut {
				content, err := fs.ReadFile(std.FS, strings.TrimPrefix(name, "std:"))
				if err != nil {
					t.Fatal(err)
				}
				key := name + " " + hashOf(content)
				if want[key] {
					t.Errorf("%s was compiled despite its build constraint", name)
				}
				want[key] = true
			}
			if !maps.Equal(got, want) {
				t.Errorf("the inputs are\n%v\nwant\n%v", slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
			}
			err = filepath.WalkDir(tt.dir, func(path string, _ fs.DirEntry, err error) error {
				if filepath.Ext(path) != ".c" {
					return err
				}
				name, relErr := filepath.Rel(tt.dir, path)
				if !slices.ContainsFunc(m.Inputs, func(f ManifestFile) bool { return f.Path == name }) {
					t.Errorf("the inputs have no %s (%v)", name, relErr)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}

			left := map[string]bool{"program": true}
			if err := filepath.WalkDir(opts.Keep, func(file string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				name, err := filepath.Rel(opts.Keep, file)
				if err != nil {
					return err
				}
				left["kept/"+filepath.ToSlash(name)] = true
				return nil
			}); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			outputs := map[string]bool{}
			for _, f := range m.Outputs {
				outputs[f.Path] = true
			}
			if !maps.Equal(left, outputs) || len(m.Outputs) != len(left) {
				t.Errorf("the outputs are %v, want %v", m.Outputs, slices.Sorted(maps.Keys(left)))
			}
		})
	}
}

// TestDependencies reads what gcc and clang write with -MMD.
func TestDependencies(t *testing.T) {
	tests := []struct{ name, rule, want string }{
		{"one file", "a.o: a.c\n", "a.c"},
		{"two lines", "a.o: /x/a.c /x/a.h \\\n  b.h\n", "/x/a.c|/x/a.h|b.h"},
		{"odd names", "a.o: with\\ blank.c c\\#.h cost$$.h back\\slash.h\n", "with blank.c|c#.h|cost$.h|back\\slash.h"},
		{"a target with a colon", "C:a.o: a.c\n", "a.c"},
		{"nothing", "a.o:\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Join(dependencies(tt.rule), "|"); got != tt.want {
				t.Errorf("the files are %q, want %q", got, tt.want)
			}
		})
	}
}

// TestManifestToolPath: a C compiler below the home of the user is written without
// the name of the user, and one that does not know --version has none.
// covers: VR-3269
func TestManifestToolPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cc := filepath.Join(home, "bin", "cc")
	if err := os.MkdirAll(filepath.Dir(cc), 0o755); err != nil {
		t.Fatal(err)
	}
	const text = "#!/bin/sh\nexit 1\n"
	if err := os.WriteFile(cc, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	m := &made{}
	if err := m.tool(cc, "--version"); err != nil {
		t.Fatal(err)
	}
	if want := (ManifestTool{Name: "cc", Path: "~/bin/cc", SHA256: hashOf([]byte(text))}); len(m.tools) != 1 || m.tools[0] != want {
		t.Errorf("the tools are %v, want %v", m.tools, want)
	}
}

// TestManifestRoutes: the files that a manifest needs and that cannot be read.
func TestManifestRoutes(t *testing.T) {
	needCC(t)
	dir := t.TempDir()
	silent := filepath.Join(dir, "cc")
	if err := os.WriteFile(silent, []byte("#!/bin/sh\n"+writesOutput), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "gone.o.d", "gone.o: gone.h\n")
	tests := []struct {
		name  string
		do    func() error
		route string
	}{
		{"a C compiler that is gone", func() error { return (&made{}).tool(filepath.Join(dir, "none"), "--version") }, "made.tool.ManifestReadFailed"},
		{"no list of headers", func() error { return (&made{}).headers(filepath.Join(dir, "none.o"), dir, "/work") }, "made.headers.ManifestReadFailed"},
		{"a header that is gone", func() error { return (&made{}).headers(filepath.Join(dir, "gone.o"), dir, "/work") }, "made.headers.ManifestReadFailed"},
		{"a program that is gone", func() error {
			opts := Options{Dir: "../../testdata/run/3.5-wrap", Output: filepath.Join(dir, "program"), Backend: BackendC, Manifest: true}
			res, err := Build(opts)
			if err != nil {
				return err
			}
			if err := os.Remove(opts.Output); err != nil {
				return err
			}
			_, err = res.Manifest(opts, nil, ManifestCompiler{})
			return err
		}, "Result.Manifest.ManifestReadFailed"},
		{"a C compiler that writes no list of headers", func() error {
			_, err := Build(Options{Dir: "../../testdata/run/17.2-callback", Output: filepath.Join(dir, "program"), Backend: BackendC, CC: silent, Manifest: true})
			return err
		}, "Build->cDriver.compile->cDriver.objects->made.headers.ManifestReadFailed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr, ok := errors.FromError(tt.do())
			if !ok {
				t.Fatal("expected an error of the compiler")
			}
			if !appErr.HasRoute(tt.route) {
				t.Errorf("unexpected failure path: %s", appErr.Route())
			}
		})
	}
}

// TestManifestChecked: the result of a validator stands in the manifest, in the
// place of the key among the others, and a manifest that was written is read back.
// covers: VR-1978
func TestManifestChecked(t *testing.T) {
	res := &Result{Validation: &Validation{Version: "0.13.0", Functions: 213, FunctionsShown: 212, Tables: 40, TablesShown: 38, Entries: 1, Taken: []string{"std/runtime/start_sys_linux_amd64.s"}},
		made: &made{inputs: &inputs{}}}
	name := filepath.Join(t.TempDir(), "program")
	if err := os.WriteFile(name, []byte("program"), 0o755); err != nil {
		t.Fatal(err)
	}
	m, err := res.Manifest(Options{Output: name, Target: TargetFreestanding}, []string{"build", "."}, ManifestCompiler{Version: "0.13.0"})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(name+".json", m); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	const want = "{\n  \"checked\": {\n    \"by\": \"varecheck 0.13.0\",\n    \"entries\": 1,\n    \"functions\": 212,\n    \"not_shown\": 3,\n    \"tables\": 38,\n    \"taken\": [\n      \"std/runtime/start_sys_linux_amd64.s\"\n    ]\n  },\n  \"command\": ["
	if !strings.HasPrefix(string(text), want) {
		t.Errorf("the manifest starts with\n%s\nwant\n%s", text, want)
	}
	again, err := ReadManifest(name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m, again) {
		t.Errorf("the manifest is read back as %v, want %v", again, m)
	}
}
