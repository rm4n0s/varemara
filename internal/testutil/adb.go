package testutil

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/build"
)

// The test programs built for Android natively or with NDK Clang, run on a
// device, a phone or an emulator, that "adb devices" lists (SPEC §23.5).

// androidTargets are the targets of AndroidVariants.
var androidTargets = []string{"android/arm64", "android/amd64"}

// staticName is the variant whose programs have Android's C library in them, and
// that the emulator of the processor runs on this machine.
const staticName = "android-static"

// AndroidVariants returns the ways in which every test program is also built for
// Android, when its NDK is there:
//
//   - "android-static", for the programs that need nothing of Android but its C
//     library (Variant.For): for arm64, linked with that library, and run by
//     qemu-aarch64-static on this machine. It is no test of Android.
//   - "native-android-arm64" on an arm64 device, for direct system calls.
//   - "android-arm64" and "android-amd64", run on the device that adb has for the
//     processor. Without one the programs that android-static does not run are
//     built for arm64 and not run, and the test of each is skipped then, with a
//     message that says so.
//
// Without the NDK there is none, with a note in the log of the test.
func AndroidVariants(t testing.TB) []Variant {
	t.Helper()
	clang, err := (&build.Options{Target: androidTargets[0]}).CompilerPath()
	if err != nil {
		t.Logf("the test programs are not built for Android: %v", err)
		return nil
	}
	var list []Variant
	static := false
	if emulator, err := exec.LookPath("qemu-aarch64-static"); err != nil {
		t.Log("the emulator qemu-aarch64-static is not installed: the variant " + staticName + " is left out")
	} else {
		static = true
		list = append(list, Variant{
			Name:   staticName,
			Flags:  []string{"-backend", "c", "-target", androidTargets[0], "-cc", staticCompiler(t, clang)},
			Target: androidTargets[0],
			Static: true,
			runner: &build.Runner{Command: []string{emulator}, Env: []string{"VAREMARA_EMULATOR=qemu-aarch64-static"}},
		})
	}
	started := !adbServerRuns()
	found := false
	for _, target := range androidTargets {
		runner, err := (&build.Options{Target: target}).FindRunner("", exec.LookPath)
		if err != nil {
			t.Log(err)
			continue
		}
		found = true
		v := androidVariant(target, &runner)
		list = append(list, v)
		// The x86 emulator translates bionic programs. A standalone native
		// executable uses arm64 system calls directly.
		if target == "android/arm64" && !v.Translated() {
			list = append(list, Variant{Name: "native-android-arm64", Native: true, Flags: []string{"-backend", "native", "-target", target}, Target: target, runner: &runner})
		}
	}
	if !found {
		if adb, err := exec.LookPath("adb"); err == nil && started {
			// The search has started the server of adb, and nobody needs it.
			_ = exec.Command(adb, "kill-server").Run()
		}
		v := androidVariant(androidTargets[0], nil)
		v.NotStatic = static
		list = append(list, v)
	}
	return list
}

// androidVariant is the variant for the target on the device of the runner, or one
// that only builds, for nil.
func androidVariant(target string, runner *build.Runner) Variant {
	return Variant{Name: strings.ReplaceAll(target, "/", "-"), Flags: []string{"-backend", "c", "-target", target}, Target: target, runner: runner, BuildOnly: runner == nil}
}

// OnDevice reports whether the variant is one that a device of Android runs.
func (v Variant) OnDevice() bool {
	if v.runner == nil {
		return false
	}
	_, serial := v.runner.Device()
	return serial != ""
}

// Translated reports whether the device translates the programs of the variant for its
// own processor, as the emulator of Android for x86-64 does for arm64.
func (v Variant) Translated() bool {
	return v.OnDevice() && slices.Contains(v.runner.Env, "VAREMARA_EMULATOR=android-translator")
}

// staticCompiler writes a script that calls the clang of the NDK for a program with
// the C library of Android in it, and returns its path.
func staticCompiler(t testing.TB, clang string) string {
	t.Helper()
	script := filepath.Join(t.TempDir(), "android-static-clang")
	text := "#!/bin/sh\nexec '" + strings.ReplaceAll(clang, "'", `'\''`) + "' --target=aarch64-linux-android28 -static -Wno-unused-command-line-argument \"$@\"\n"
	if err := os.WriteFile(script, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

// adbServerRuns reports whether the server of adb, which every call of adb talks to
// and starts when it is not there, runs already.
func adbServerRuns() bool {
	port := os.Getenv("ANDROID_ADB_SERVER_PORT")
	if port == "" {
		port = "5037"
	}
	c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), time.Second)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

// ofSystem are the packages that ask the system for more than its C library: a
// program that imports one is no program for android-static.
var ofSystem = []string{"os", "os/exec", "net", "time", "thread"}

// importedPath finds the path of an import in a source.
var importedPath = regexp.MustCompile(`(?m)^(?:import\s+)?\s*(?:[A-Za-z_.][A-Za-z0-9_]*\s+)?"([^"\n]+)"\s*(?://.*)?$`)

// needsSystem reports whether the test program in dir starts threads (tsan) or has
// a file that imports a package of ofSystem.
func needsSystem(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, tsanFile)); err == nil {
		return true
	}
	found := false
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".vare" {
			return err
		}
		data, err := os.ReadFile(path)
		head, _, _ := strings.Cut(string(data), "\nfunc ")
		for _, m := range importedPath.FindAllStringSubmatch(head, -1) {
			found = found || slices.Contains(ofSystem, m[1])
		}
		return err
	})
	return found || err != nil
}
