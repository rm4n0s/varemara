package build

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// nilWays has the ways in which the program of testdata/build/nil follows a nil
// pointer, by the arguments that it takes. What stands behind the colon is the
// function whose route the panic has, when it is not the one of that name.
const nilWays = `read write add field store address far whole index element slice ranged
	value method:method->point.set bound expr iface embedded promoted promotedNil twice
	atomicAdd register registers deferred`

// TestNilWays: with the safety profile a pointer is looked at before it is followed,
// in every way in which a program follows one, and a nil pointer is the panic of
// SPEC §22.8 with the route of the function that follows it.
//
// covers: VR-2023 VR-3224 VR-3225
func TestNilWays(t *testing.T) {
	needCC(t)
	for _, tt := range []struct {
		name string
		opts Options
	}{
		{"native", Options{Backend: BackendNative}},
		{"native, checked", Options{Backend: BackendNative, Checked: true}},
		{"gcc", Options{Backend: BackendC, CC: "gcc"}},
		{"gcc, optimized", Options{Backend: BackendC, CC: "gcc", Release: true}},
		{"clang, optimized", Options{Backend: BackendC, CC: "clang", Release: true}},
		{"clang with the sanitizers", Options{Backend: BackendC, CC: "clang", Sanitize: true}},
		{"gcc, checked", Options{Backend: BackendC, CC: "gcc", Checked: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			opts := tt.opts
			opts.Dir, opts.Output = testdata+"nil", filepath.Join(t.TempDir(), "nil")
			if why := hosttest.MissingCC(opts.CC); opts.CC != "" && why != "" {
				t.Skip(why)
			}
			elsewhere := opts.Backend == BackendNative && !hosttest.RunsLinuxAMD64()
			if elsewhere && opts.Checked {
				t.Skip("the checked mode of the native backend is for Linux on x86-64, and so is its program")
			}
			if elsewhere {
				opts.Target = crossTarget // which every machine builds
			}
			opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion // for Checked; check reads the programs of testdata/run
			res, err := Build(opts)
			if err != nil {
				t.Fatal(err)
			}
			if res.Diags.Len() != 0 {
				t.Fatalf("diagnostics:\n%s", diagnostics(t, res.Set, res.Diags))
			}
			if elsewhere {
				t.Skip("the program was built for " + crossTarget + " and not run on this machine")
			}
			ways := strings.Fields(nilWays)
			if len(ways) != 25 {
				t.Fatalf("%d ways, want 25", len(ways))
			}
			for _, way := range ways {
				arg, route, ok := strings.Cut(way, ":")
				if !ok {
					route = arg
				}
				cmd := exec.Command("timeout", "-k", "5", "60", opts.Output, arg)
				out, err := cmd.CombinedOutput()
				if cmd.ProcessState == nil {
					t.Fatal(err)
				}
				if code := cmd.ProcessState.ExitCode(); code != 2 {
					t.Errorf("%s: exit code %d, want 2", arg, code)
				}
				want := regexp.MustCompile(`^panic: nil pointer\n.*main->` + regexp.QuoteMeta(route) + `\n`)
				if !want.Match(out) {
					t.Errorf("%s: the program prints:\n%s\nwant the panic with the route main->%s", arg, out, route)
				}
			}
		})
	}
}
