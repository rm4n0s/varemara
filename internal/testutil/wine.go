package testutil

import (
	_ "embed" // the source of the library that separates the output of Wine
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// Programs for Windows on another system, under Wine (SPEC §23.5).

// windowsTarget is the target of the variant "cc-windows", and mingwCC its C compiler.
const (
	windowsTarget = "windows/amd64"
	mingwCC       = "x86_64-w64-mingw32-gcc"
)

// winePrefixVar is the variable of the environment with a prefix of Wine that is
// there already, for a run of a few programs by hand: to make one takes from five
// seconds to more than a minute. The tests otherwise make their own.
const winePrefixVar = "VAREMARA_WINEPREFIX"

// NativeWindows returns the variants of the native backend for a variant of CrossVariants
// that builds for Windows, with the same prefix of Wine, which takes long to make:
// "native-windows", whose C compiler links a program that uses C and no other, and
// "native-mingw", where it links every one.
func NativeWindows(v Variant) []Variant {
	own := Variant{Name: "native-windows", Flags: append([]string{"-backend", "native"}, v.Flags[2:]...), Native: true, Target: v.Target, Env: v.Env}
	linked := own
	linked.Name, linked.Flags = "native-mingw", append(slices.Clone(own.Flags), "-layer", "libc")
	return []Variant{own, linked}
}

// wineEnv returns the variables for programs under Wine. Its prefix, the
// directory that has the disk and the registry of Windows, is one of the test, in
// which it is made once and whose server ends with the test. Wine would also link
// the directories of the user into the prefix and write entries into their menus, so
// it gets a home of its own and no winemenubuilder. It opens no window, and has
// neither .NET nor a browser, which it would ask to download. why says why there is
// no prefix.
func wineEnv(t testing.TB) (env []string, why string) {
	t.Helper()
	dir, made := os.Getenv(winePrefixVar), false
	if dir == "" {
		dir, made = t.TempDir(), true
	}
	prefix, home := filepath.Join(dir, "prefix"), filepath.Join(dir, "home")
	for _, d := range []string{prefix, home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env = []string{
		"WINEPREFIX=" + prefix,
		"WINEDEBUG=-all",
		"WINEDLLOVERRIDES=mscoree,mshtml,winemenubuilder.exe=",
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"DISPLAY=", "WAYLAND_DISPLAY=",
	}
	env = append(env, separateWine(t)...)
	if !made {
		return env, ""
	}
	// What the commands print goes to a file and not through a pipe: the server that they leave running has their
	// output open, and a pipe would have no end before the server has.
	printed := filepath.Join(dir, "wine.txt")
	wine := func(args ...string) error {
		file, err := os.Create(printed)
		if err != nil {
			return err
		}
		cmd := exec.Command("timeout", append([]string{"-k", "5", "600"}, args...)...)
		cmd.Env, cmd.Stdout, cmd.Stderr = append(os.Environ(), env...), file, file
		err = cmd.Run()
		if closing := file.Close(); err == nil {
			err = closing
		}
		return err
	}
	failed := func(what string, err error) string {
		text, _ := os.ReadFile(printed) // without the text the error has to do
		return what + ": " + err.Error() + ": " + string(text)
	}
	t.Cleanup(func() {
		// Without a server there is nothing to end, and -k says so with its exit code.
		_ = wine("wineserver", "-k")
		_ = wine("wineserver", "-w")
	})
	// The server stays between two programs, or every one would wait for a new one. It is started first: wineboot would
	// start one that goes, and there is one for a prefix.
	if err := wine("wineserver", "-p"); err != nil {
		return nil, failed("wineserver does not start", err)
	}
	if err := wine("wineboot", "-i"); err != nil {
		return nil, failed("wineboot cannot make a prefix", err)
	}
	// Wine may leave localhost commented out. Give the loopback tests a
	// hosts entry so they never need a DNS server for that name.
	hosts := filepath.Join(prefix, "drive_c", "windows", "system32", "drivers", "etc", "hosts")
	if err := os.Remove(hosts); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(hosts, []byte("127.0.0.1 localhost\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return env, ""
}

// wineStderr is the source of the library that gives each process of Wine itself a file for its standard error output, and
// wineStderrVar the variable with the directory of the files.
//
//go:embed winestderr.c.txt
var wineStderr string

const wineStderrVar = "VAREMARA_WINE_STDERR"

// separateWine returns the variables with which the processes that Wine starts by itself write their complaints into files
// and not into the output of the program under test, which they inherit. At the end of the test the log has what they
// wrote. On a machine without a C compiler there are no such variables, and the log says so.
func separateWine(t testing.TB) []string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Log("separating Wine output requires Linux LD_PRELOAD and /proc/self/cmdline")
		return nil
	}
	dir := t.TempDir()
	source, library, files := filepath.Join(dir, "winestderr.c"), filepath.Join(dir, "winestderr.so"), filepath.Join(dir, "stderr")
	if err := os.WriteFile(source, []byte(wineStderr), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(files, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("cc", "-O1", "-Wall", "-Wextra", "-Werror", "-shared", "-fPIC", "-o", library, source).CombinedOutput(); err != nil {
		t.Logf("the processes of Wine write into the output of the programs, and one line of theirs is left out there: %v\n%s", err, out)
		return nil
	}
	t.Cleanup(func() {
		names, err := filepath.Glob(filepath.Join(files, "*"))
		if err != nil {
			t.Error(err)
		}
		for _, name := range names {
			text, err := os.ReadFile(name)
			if err != nil {
				t.Error(err)
			}
			if command, said, _ := strings.Cut(string(text), "\n"); said != "" {
				t.Logf("a process of Wine, %s: %s", strings.TrimSpace(command), said)
			}
		}
	})
	if other := os.Getenv("LD_PRELOAD"); other != "" {
		library += ":" + other
	}
	return []string{"LD_PRELOAD=" + library, wineStderrVar + "=" + files}
}

// wineGone is the line of Wine itself in the output of a program that ends while another of its threads runs, when that
// thread finds the server of Wine gone. The process of the program writes it, and it says nothing of the program: one in C
// that calls nothing but CreateThread, Sleep and ExitProcess has it in 9 of 396 runs (step 48.5).
var wineGone = regexp.MustCompile(`(?m)^wine client error:[0-9a-f]+: .*\n?`)

// wineMemory is the line of glibc about the memory of winedevice.exe, a process of Wine that runs its drivers and nothing of
// the program (step 48.5). It is left out only when the processes of Wine have no files of their own: in the output of the
// program alone it would mean that the program wrote where it may not.
var wineMemory = regexp.MustCompile(`(?m)^tcache_thread_shutdown\(\): unaligned tcache chunk detected\n?`)

// withoutWine returns the standard error output of a program under Wine, which had the variables env, without the lines of
// Wine itself.
func withoutWine(stderr []byte, env []string) []byte {
	stderr = wineGone.ReplaceAll(stderr, nil)
	if slices.ContainsFunc(env, func(v string) bool { return strings.HasPrefix(v, wineStderrVar+"=") }) {
		return stderr
	}
	return wineMemory.ReplaceAll(stderr, nil)
}
