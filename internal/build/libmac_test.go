package build

import (
	"bytes"
	"debug/macho"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// needMac skips the test on another system than macOS, whose C compiler the
// test calls.
func needMac(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skipf("the C compiler of macOS makes the program, and this machine is %s", runtime.GOOS)
	}
	needCC(t)
}

// TestSameLibraryOnMac: a library for macOS that is built twice, in two directories,
// is the same bytes (SPEC §22.12), and a shared one has its debug information beside it.
func TestSameLibraryOnMac(t *testing.T) {
	needMac(t)
	const src = "package main\n\n//vare:export half\nfunc half(x int64) int64 { return x / 2 }\n"
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"static", Options{Lib: LibStatic}},
		{"static, release", Options{Lib: LibStatic, Release: true}},
		{"static, debug", Options{Lib: LibStatic, Debug: true}},
		{"shared", Options{Lib: LibShared}},
		{"shared, release", Options{Lib: LibShared, Release: true}},
		{"shared, debug", Options{Lib: LibShared, Debug: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var libraries [][]byte
			for _, below := range []string{"a", filepath.Join("x", "y", "a")} {
				dir := filepath.Join(t.TempDir(), below)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				write(t, dir, "main.vare", src)
				t.Chdir(dir)
				opts := tt.opts
				opts.Backend, opts.Output = BackendC, filepath.Join(t.TempDir(), LibraryOutput(opts.Lib, "half", ""))
				if res, err := Build(opts); err != nil || res.Diags.Len() > 0 {
					t.Fatalf("%v %v", res.Diags, err)
				}
				data, err := os.ReadFile(opts.Output)
				if err != nil {
					t.Fatal(err)
				}
				libraries = append(libraries, data)
				symbols := filepath.Join(opts.Output+".dSYM", "Contents", "Resources", "DWARF", filepath.Base(opts.Output))
				if _, err := os.Stat(symbols); (err == nil) != (opts.Debug && opts.Lib == LibShared) {
					t.Errorf("the debug information beside the library: %v", err)
				}
			}
			if !bytes.Equal(libraries[0], libraries[1]) {
				t.Error("the same library in two directories is not the same bytes")
			}
		})
	}
}

// TestBothProcessorsOfMac: on a Mac -target builds through C for either processor of a
// Mac, and the program runs where the Mac runs such programs.
func TestBothProcessorsOfMac(t *testing.T) {
	needMac(t)
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport \"os\"\n\nfunc main() { os.Exit(42) }\n")
	for _, tt := range []struct {
		target string
		cpu    macho.Cpu
	}{{"darwin/arm64", macho.CpuArm64}, {"darwin/amd64", macho.CpuAmd64}} {
		t.Run(tt.target, func(t *testing.T) {
			opts := Options{Dir: dir, Output: filepath.Join(t.TempDir(), "program"), Backend: BackendC, Target: tt.target}
			if res, err := Build(opts); err != nil || res.Diags.Len() > 0 {
				t.Fatalf("%v %v", res.Diags, err)
			}
			file, err := macho.Open(opts.Output)
			if err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			if file.Cpu != tt.cpu {
				t.Errorf("the program is for %v, want %v", file.Cpu, tt.cpu)
			}
			switch {
			case tt.target == hostTarget():
			case tt.cpu == macho.CpuArm64:
				t.Skip("the program was built and not run: a Mac with an Intel processor runs none for arm64")
			default:
				if why := hosttest.NoIntel(t); why != "" {
					t.Skip("the program was built and not run: " + why)
				}
			}
			cmd := hosttest.Timed(t, 20, opts.Output)
			if out, err := cmd.CombinedOutput(); cmd.ProcessState.ExitCode() != 42 {
				t.Errorf("the program ends with %v, want 42\n%s", err, out)
			}
		})
	}
}

// TestBoundAtStartOnMac is TestBoundAtStart for macOS: a program whose stack has a limit
// has no function that the dynamic linker finds when it is called first. The linker keeps
// the addresses of those in a section of their own, which a program for x86-64 and macOS 12
// has without the flag.
func TestBoundAtStartOnMac(t *testing.T) {
	needMac(t)
	for _, tt := range []struct {
		target string
		limit  int
		later  bool
	}{{"darwin/amd64", 0, true}, {"darwin/amd64", 1000000, false}, {"darwin/arm64", 1000000, false}} {
		opts := Options{Dir: testdata + "samecode", Output: filepath.Join(t.TempDir(), "x"), Backend: BackendC, Target: tt.target, StackLimit: tt.limit}
		if res, err := Build(opts); err != nil || res.Diags.Len() > 0 {
			t.Fatalf("%v, %s", err, diagnostics(t, res.Set, res.Diags))
		}
		file, err := macho.Open(opts.Output)
		if err != nil {
			t.Fatal(err)
		}
		const kind, lazyPointers = 0xff, 7 // SECTION_TYPE, S_LAZY_SYMBOL_POINTERS of the format
		later := false
		for _, s := range file.Sections {
			later = later || s.Flags&kind == lazyPointers
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if later != tt.later {
			t.Errorf("%s, limit %d: functions that are found later: %v, want %v", tt.target, tt.limit, later, tt.later)
		}
	}
}
