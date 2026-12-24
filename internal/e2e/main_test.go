package e2e

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain gives the tests a cache of the user that is an empty directory, and
// fails when one of them has written into it: it ran the compiler without the
// environment of testutil.CompilerCommand, and would have left the sources of the
// tools in the cache of whoever runs the tests, once more for each compiler.
func TestMain(m *testing.M) { os.Exit(withoutCache(m.Run)) }

// withoutCache returns what run returns, which runs the tests, and 1 when they
// wrote into the cache of the user.
func withoutCache(run func() int) int {
	// On Linux the cache of Go is in the same directory unless GOCACHE names it.
	goCache, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		return failed("go env GOCACHE", err)
	}
	cache, err := os.MkdirTemp("", "varemara-e2e-cache-")
	if err != nil {
		return failed("the cache of the tests", err)
	}
	for name, value := range map[string]string{"GOCACHE": strings.TrimSpace(string(goCache)), "XDG_CACHE_HOME": cache} {
		if err := os.Setenv(name, value); err != nil {
			return failed(name, err)
		}
	}
	code := run()
	written, err := filepath.Glob(filepath.Join(cache, "varemara", "*"))
	if err == nil {
		err = os.RemoveAll(cache)
	}
	if err != nil {
		return failed("the cache of the tests", err)
	}
	if len(written) > 0 {
		return failed("a test ran the compiler without testutil.CompilerEnv, and it wrote into the cache of the user", written)
	}
	return code
}

// failed says on the standard error output what failed and why, and returns 1.
func failed(what string, why any) int {
	fmt.Fprintf(os.Stderr, "%s: %v\n", what, why)
	return 1
}

// TestWithoutCache: a run of the tests that writes into the cache of the user
// fails, and another one ends as it did; neither leaves the directory behind.
func TestWithoutCache(t *testing.T) {
	for _, tt := range []struct {
		name   string
		writes string // a directory that the run makes in the cache
		code   int
		want   int
	}{
		{"nothing written", "", 0, 0},
		{"the tests fail", "", 2, 2},
		{"the tools written", "varemara/tools", 0, 1},
		{"the cache of another program", "other", 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, name := range []string{"GOCACHE", "XDG_CACHE_HOME"} {
				t.Setenv(name, os.Getenv(name)) // what is set is taken back
			}
			cache := ""
			got := withoutCache(func() int {
				cache = os.Getenv("XDG_CACHE_HOME")
				if err := os.MkdirAll(filepath.Join(cache, filepath.FromSlash(tt.writes)), 0o755); err != nil {
					t.Fatal(err)
				}
				return tt.code
			})
			if got != tt.want {
				t.Errorf("the run ends with %d, want %d", got, tt.want)
			}
			if _, err := os.Stat(cache); !os.IsNotExist(err) {
				t.Errorf("the directory of the cache is left behind: %v", err)
			}
		})
	}
}
