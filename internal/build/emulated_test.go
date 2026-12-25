package build

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/std"
)

// probedLibrary writes a copy of the standard library, with the tests of the packages
// given, that has another osProfRead: the emulator of arm64 lacks the system call
// process_vm_readv, with which the walk of a CPU profile reads a frame that may not be
// there. In its place the read first asks another call whether the address can be read.
// It is good enough for a test, and not for the runtime: another thread can take the
// memory away in between.
func probedLibrary(t *testing.T, tested ...string) string {
	t.Helper()
	dir := t.TempDir()
	copyFS := func(to string, from fs.FS) {
		if err := os.CopyFS(filepath.Join(dir, to), from); err != nil {
			t.Fatal(err)
		}
	}
	copyFS("", std.FS)
	for _, name := range tested {
		files, err := filepath.Glob("../../std/" + name + "/*" + TestSuffix)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range append(files, "../../std/"+ModFile) {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			to := filepath.Join(dir, name, filepath.Base(file))
			if filepath.Base(file) == ModFile {
				to = filepath.Join(dir, ModFile)
			}
			if err := os.WriteFile(to, data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	file := filepath.Join(dir, "runtime", "profile_vm_sys_linux.vare")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	before, _, found := strings.Cut(string(data), "\nfunc osProfRead(")
	if !found {
		t.Fatalf("%s has no osProfRead", file)
	}
	if err := os.WriteFile(file, []byte(before+`
func osProfRead(pid int, addr uintptr, dst unsafe.Pointer, n uintptr) bool {
	for at := uintptr(0); at < n; at += 8 {
		if rawSyscall(SYS_rt_sigprocmask, 77, addr+at, 0, 8, 0, 0) != -22 { // EINVAL, and EFAULT where nothing is
			return false
		}
		*(*uintptr)(unsafe.Add(dst, int(at))) = *(*uintptr)(unsafe.Pointer(addr + at))
	}
	return true
}
`), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestProfileARM64 runs what the CPU profile does on arm64 in the emulator, natively: the
// walk of the frames at every instruction of the two ends of a function, what a program
// asks of a profile and of a signal that it should not, the tests of
// runtime/pprof, whose samples come while real functions run, and a program with threads.
// With the library as it is all of them are left out in an emulator.
// covers native-arm64: VR-2383 VR-2387
func TestProfileARM64(t *testing.T) {
	opts := Options{Backend: BackendNative, Target: crossTarget}
	runner, err := opts.FindRunner("", exec.LookPath)
	if err != nil {
		t.Skip(err)
	}
	library := probedLibrary(t, "runtime", "runtime/pprof")
	opts.Loader.Std = os.DirFS(library)
	for _, tt := range []struct {
		name, dir string
		test      bool
		args      []string
		want      string
	}{
		{"walk", filepath.Join(library, "runtime"), true, []string{"-v", "-run", "TestProfileWalk"}, "--- PASS: TestProfileWalkStops"},
		{"misuse", filepath.Join(library, "runtime"), true, []string{"-v", "-run", "Misuse"}, "--- PASS: TestSignalMisuse"},
		{"pprof", filepath.Join(library, "runtime", "pprof"), true, []string{"-v"}, "--- PASS: TestWalkReachesTheStart"},
		{"threads", "../../testdata/run/43.4-thread-profile", false, nil, "profile read: true"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := opts
			o.Dir, o.Test, o.Output = tt.dir, tt.test, filepath.Join(t.TempDir(), "program")
			if res, err := Build(o); err != nil {
				t.Fatal(err)
			} else if res.Diags.Len() > 0 {
				t.Fatal(res.Diags.List()[0].Msg)
			}
			cmd := exec.Command("timeout", append(append([]string{"-k", "5", "300"}, runner.Command...), append([]string{o.Output}, tt.args...)...)...)
			cmd.Dir = tt.dir
			cmd.Env = append(os.Environ(), "VAREMARA_EMULATOR=")
			out, err := cmd.CombinedOutput()
			if text := string(out); err != nil || !strings.Contains(text, tt.want) {
				t.Errorf("%v\n%s\nwant %q", err, text, tt.want)
			}
		})
	}
}
