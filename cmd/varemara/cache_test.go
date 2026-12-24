package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/errors"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

// TestMain gives the commands that the tests run a cache of their own: no
// test reads or writes the cache of the user.
func TestMain(m *testing.M) {
	os.Exit(withOwnCache(m))
}

func withOwnCache(m *testing.M) int {
	dir, err := os.MkdirTemp("", "varemara-cache-")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		panic(err)
	}
	return m.Run()
}

// entries returns the number of programs in the cache in dir.
func entries(t *testing.T, dir string) int {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(dir, "programs", "*.program"))
	if err != nil {
		t.Fatal(err)
	}
	return len(names)
}

// TestCacheFlags builds a program with each way to name the cache, and looks where it is; then "varemara dev cache clean" empties that of the user.
// covers: VR-1384 VR-1385
func TestCacheFlags(t *testing.T) {
	builtNative(t)
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	user := filepath.Join(home, "varemara")
	mod := t.TempDir()
	app := filepath.Join(mod, "app")
	if err := os.Mkdir(app, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{build.ModFile: "module mod\n", "app/main.vare": "package main\n\nfunc main() {}\n"} {
		if err := os.WriteFile(filepath.Join(mod, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	local := filepath.Join(mod, build.LocalCacheDir)
	tests := []struct {
		name                string
		args                []string
		wantUser, wantLocal int // the programs in each cache afterwards
	}{
		{"no cache", []string{"run", "-backend", "native", "-no-cache", app}, 0, 0},
		{"no cache wins", []string{"run", "-backend", "native", "-no-cache", "-cache", "local", app}, 0, 0},
		{"the C backend has none", []string{"run", "-backend", "c", app}, 0, 0},
		{"beside vare.mod", []string{"run", "-backend", "native", "-cache", "local", app}, 0, 1},
		{"of the user", []string{"run", "-backend", "native", app}, 1, 1},
		{"of the user, again", []string{"run", "-backend", "native", app}, 1, 1},
		{"every package below a directory", []string{"test", "-backend", "native", "-cache", "local", mod + "/..."}, 1, 1},
		{"clean", []string{"dev", "cache", "clean"}, 0, 1},
		{"clean when there is nothing", []string{"dev", "cache", "clean"}, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			needCC(t, tt.args)
			if tt.args[0] == "run" && !hosttest.RunsLinuxAMD64() {
				// The program is built the same way, and not run.
				if tt.args[2] == build.BackendC {
					openCC(t)
				}
				tt.args = append([]string{"build", "-o", filepath.Join(t.TempDir(), "x")}, tt.args[1:]...)
			}
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != exitOK || stderr.Len() != 0 {
				t.Fatalf("exit code %d, stderr:\n%s", code, stderr.String())
			}
			if gotUser, gotLocal := entries(t, user), entries(t, local); gotUser != tt.wantUser || gotLocal != tt.wantLocal {
				t.Errorf("%d programs in the cache of the user and %d in that of the module, want %d and %d", gotUser, gotLocal, tt.wantUser, tt.wantLocal)
			}
		})
	}
}

// TestCacheCleanFails has entries that cannot be removed.
func TestCacheCleanFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	programs := filepath.Join(home, "varemara", "programs")
	if err := os.MkdirAll(programs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(programs, "x.program"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(programs, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(programs, 0o700) })
	var stdout, stderr bytes.Buffer
	code, err := dispatch([]string{"dev", "cache", "clean"}, &stdout, &stderr)
	if err == nil {
		t.Skip("this user can remove a file without permission")
	}
	appErr, isApp := errors.FromError(err)
	if !isApp {
		t.Fatalf("expected *errors.Error, got %T: %v", err, err)
	}
	if code != exitError || !appErr.HasRoute("dispatch->cmdDev->devCache->CleanCache.CacheCleanFailed") {
		t.Errorf("exit code %d, route %s", code, appErr.Route())
	}
}
