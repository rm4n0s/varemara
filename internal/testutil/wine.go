package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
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
