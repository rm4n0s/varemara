package build

import (
	"debug/macho"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestSystemFlags: a program for macOS says from which version on it runs, and
// -min-os stands with no other target, whatever system the compiler runs on.
func TestSystemFlags(t *testing.T) {
	for _, tt := range []struct {
		target, host, asked string
		want                string // the flags, or "refused"
	}{
		{"", "darwin", "", "-mmacosx-version-min=12.0"},
		{"darwin/arm64", "darwin", "", "-mmacosx-version-min=12.0"},
		{"darwin/amd64", "linux", "13", "-mmacosx-version-min=13"},
		{"", "darwin", "12.3.1", "-mmacosx-version-min=12.3.1"},
		{"", "darwin", "26.0", "-mmacosx-version-min=26.0"},
		{"", "darwin", "11.7", "refused"},
		{"", "darwin", "10.15", "refused"},
		{"", "darwin", "monterey", "refused"},
		{"", "darwin", "12.", "refused"},
		{"", "darwin", "12.0 -O3", "refused"},
		{"", "darwin", "-12", "refused"},
		{"", "darwin", "12.0\n", "refused"},
		{"", "linux", "", ""},
		{"", "linux", "12.0", "refused"},
		{"linux/amd64", "darwin", "", ""},
		{"linux/amd64", "darwin", "12.0", "refused"},
		{TargetFreestanding, "darwin", "", ""},
		{TargetFreestanding, "darwin", "12.0", "refused"},
	} {
		t.Run(fmt.Sprintf("%s on %s %q", tt.target, tt.host, tt.asked), func(t *testing.T) {
			got, err := systemFlags(tt.target, tt.host, tt.asked)
			if tt.want == "refused" {
				if meta := wantError(t, err, TagMinOSRefused, "systemFlags.MinOSRefused"); meta["min-os"] != tt.asked {
					t.Errorf("metadata %v, want the version %q", meta, tt.asked)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, " ") != tt.want {
				t.Errorf("flags %q, want %q", got, tt.want)
			}
		})
	}
}

// TestMinOSRefused: Build refuses the version before it reads the program.
func TestMinOSRefused(t *testing.T) {
	for _, opts := range []Options{
		{Backend: BackendC, MinOS: "monterey"},
		{Target: TargetFreestanding, MinOS: "12.0"},
	} {
		opts.Dir, opts.Output = filepath.Join(t.TempDir(), "none"), filepath.Join(t.TempDir(), "program")
		_, err := Build(opts)
		wantError(t, err, TagMinOSRefused, "Build->systemFlags.MinOSRefused")
	}
}

// TestMinOS builds a program with a header, a file of C and a check of the
// processor on a Mac: the C compiler is told the oldest macOS each time that it
// compiles or links, and the program has it, whatever the environment says.
func TestMinOS(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skipf("the test reads a program for macOS, and this machine is %s", runtime.GOOS)
	}
	t.Setenv("MACOSX_DEPLOYMENT_TARGET", "13.1")
	dir := writeTree(t, map[string]string{
		"vare.mod":  "module example.com/m\n",
		"main.vare": "//vare:include \"twice.h\"\npackage main\n\n//vare:extern\nfunc twice(n int32) int32\n\nfunc main() { println(twice(21)) }\n",
		"twice.h":   "int twice(int n);\n",
		"twice.c":   "#include \"twice.h\"\nint twice(int n) { return 2 * n; }\n",
	})
	for _, tt := range []struct {
		name    string
		opts    Options
		version string // in the program
	}{
		{"by itself", Options{}, "12.0"},
		{"asked", Options{MinOS: "14.2"}, "14.2"},
		{"release", Options{Release: true}, "12.0"},
		{"strict C", Options{StrictC: true}, "12.0"},
		{"sanitizers", Options{Sanitize: true, MinOS: "13"}, "13.0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cc, commands := loggingCC(t, hosttest.OpenCC(t, "clang"))
			opts := tt.opts
			opts.Dir, opts.Output, opts.CC, opts.Backend = dir, filepath.Join(t.TempDir(), "program"), cc, BackendC
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() > 0 {
				t.Fatalf("diagnostics: %v", res.Diags)
			}
			flag, compiled := minOSFlag+tt.version, 0
			if opts.MinOS != "" {
				flag = minOSFlag + opts.MinOS
			}
			for _, line := range commands() {
				words := strings.Fields(line)
				if strings.Contains(line, "varemara-probe-") || strings.Contains(line, " -E ") {
					continue // a question about a flag
				}
				compiled++
				if n := strings.Count(line, minOSFlag); n != 1 || !slices.Contains(words, flag) {
					t.Errorf("the C compiler was not told %s: %s", flag, line)
				}
			}
			if compiled < 3 {
				t.Errorf("the C compiler ran %d times, want it for the header, the file of C and the program", compiled)
			}
			if got := minimumOS(t, opts.Output); got != tt.version {
				t.Errorf("the program is for macOS %s and later, want %s", got, tt.version)
			}
		})
	}
}

// minimumOS returns the oldest macOS that the program runs on, as its command
// LC_BUILD_VERSION says it to the loader.
func minimumOS(t *testing.T, program string) string {
	t.Helper()
	f, err := macho.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	version := "no version"
	for _, l := range f.Loads {
		const buildVersion = 0x32 // LC_BUILD_VERSION: the command, its size, the platform, the version
		if raw := l.Raw(); len(raw) >= 16 && f.ByteOrder.Uint32(raw) == buildVersion {
			v := f.ByteOrder.Uint32(raw[12:])
			version = fmt.Sprintf("%d.%d", v>>16, v>>8&0xff)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return version
}
