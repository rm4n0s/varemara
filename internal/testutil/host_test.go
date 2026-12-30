package testutil

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestClangBehind: a C compiler is what it says it is, and not what the command
// is called.
func TestClangBehind(t *testing.T) {
	for _, tt := range []struct{ name, version, want string }{
		{"a Mac", "Apple clang version 21.0.0 (clang-2100.5.3.3)\nTarget: arm64-apple-darwin27.2.0\n", "Apple clang version 21.0.0 (clang-2100.5.3.3)"},
		{"clang", "clang version 20.1.8\nTarget: x86_64-pc-linux-gnu\n", "clang version 20.1.8"},
		{"clang of a distribution", "Ubuntu clang version 18.1.3 (1ubuntu1)\n", "Ubuntu clang version 18.1.3 (1ubuntu1)"},
		{"gcc", "gcc (GCC) 15.2.1 20260103\nCopyright (C) 2025 Free Software Foundation, Inc.\n", ""},
		{"gcc of Homebrew", "gcc-15 (Homebrew GCC 15.2.0) 15.2.0\n", ""},
		{"clang below the first line", "gcc (GCC) 15.2.1\nnot clang version 1\n", ""},
		{"nothing", "", ""},
	} {
		if got := clangBehind(tt.version); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

// fakeCCs makes the only programs that the test finds a gcc and a clang that
// say the versions given; one with an empty version is not there.
func fakeCCs(t *testing.T, versions map[string]string) {
	t.Helper()
	dir := t.TempDir()
	for cc, version := range versions {
		if version == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, cc), []byte("#!/bin/sh\necho '"+version+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

// TestCCs: the compilers that the variants are made of, on a machine with both,
// with one, and on a Mac, and what the tests that name one do there.
func TestCCs(t *testing.T) {
	const gcc, clang, apple = "gcc (GCC) 15.2.1", "clang version 20.1.8", "Apple clang version 21.0.0 (clang-2100.5.3.3)"
	for _, tt := range []struct {
		name       string
		gcc, clang string
		want       []string
		strict     []string
	}{
		{"both", gcc, clang, []string{"gcc", "clang"}, []string{"gcc-strict", "clang-strict", "gcc-strict-sanitize"}},
		{"a Mac", apple, apple, []string{"clang"}, []string{"clang-strict", "clang-strict-sanitize"}},
		{"gcc alone", gcc, "", []string{"gcc"}, []string{"gcc-strict", "gcc-strict-sanitize"}},
		{"clang alone", "", clang, []string{"clang"}, []string{"clang-strict", "clang-strict-sanitize"}},
		{"none", "", "", nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fakeCCs(t, map[string]string{"gcc": tt.gcc, "clang": tt.clang})
			if got := CCs(t); !slices.Equal(got, tt.want) {
				t.Errorf("the C compilers are %q, want %q", got, tt.want)
			}
			var strict []string
			for _, v := range StrictVariants(t) {
				strict = append(strict, v.Name)
				if !v.Strict || !slices.Contains(v.Flags, "-strict-c") || !v.For(t.TempDir()) {
					t.Errorf("%s: %+v", v.Name, v)
				}
				if cc, _, _ := strings.Cut(v.Name, "-"); !slices.Contains(v.Flags, cc) {
					t.Errorf("%s is built with %q", v.Name, v.Flags)
				}
			}
			if !slices.Equal(strict, tt.strict) {
				t.Errorf("the variants of strict C are %q, want %q", strict, tt.strict)
			}
			var checked, wantChecked []string
			for _, v := range CheckedVariants(t) {
				if !v.Native { // which has no C compiler
					checked = append(checked, v.Name)
				}
			}
			for _, cc := range tt.want {
				wantChecked = append(wantChecked, cc+"-checked")
			}
			if !slices.Equal(checked, wantChecked) {
				t.Errorf("the variants of the checked mode are %q, want %q", checked, wantChecked)
			}
			skips := func(need func(t *testing.T)) (skipped bool) {
				t.Run("need", func(t *testing.T) {
					defer func() { skipped = t.Skipped() }()
					need(t)
				})
				return skipped
			}
			for _, cc := range []string{"gcc", "clang"} {
				if got, want := skips(func(t *testing.T) { NeedCC(t, cc) }), !slices.Contains(tt.want, cc); got != want {
					t.Errorf("a test that needs %s is skipped: %t, want %t", cc, got, want)
				}
			}
			if got, want := skips(func(t *testing.T) { NeedCC(t) }), len(tt.want) == 0; got != want {
				t.Errorf("a test that needs a C compiler is skipped: %t, want %t", got, want)
			}
			if got, want := skips(func(t *testing.T) {
				if cc := AnyCC(t); cc != tt.want[0] {
					t.Errorf("any C compiler is %s, want %s", cc, tt.want[0])
				}
			}), len(tt.want) == 0; got != want {
				t.Errorf("a test that takes any C compiler is skipped: %t, want %t", got, want)
			}
		})
	}
}

// TestNoThreadSanitizer: why no program runs under the thread sanitizer of a C
// compiler is said as it is, and a machine without the command timeout asks too.
func TestNoThreadSanitizer(t *testing.T) {
	const timeout = "#!/bin/sh\nshift 3\nexec \"$@\"\n"
	// A C compiler that writes the program given to the path behind -o.
	writes := func(program string) string {
		return "#!/bin/sh\nprintf '#!/bin/sh\\n" + program + "\\n' > \"$4\"\n/bin/chmod +x \"$4\"\n"
	}
	for _, tt := range []struct{ name, cc, timeout, want string }{
		{"it works", writes("exit 0"), timeout, ""},
		{"no library", "#!/bin/sh\necho 'cannot find -ltsan' >&2\necho more >&2\nexit 1\n", timeout,
			"clang builds no program with -fsanitize=thread (exit status 1: cannot find -ltsan)"},
		{"no place for its memory", writes("echo FATAL: ThreadSanitizer; exit 66"), timeout,
			"a program that clang built with -fsanitize=thread does not run (exit status 66: FATAL: ThreadSanitizer)"},
		{"it says nothing", writes("exit 1"), timeout,
			"a program that clang built with -fsanitize=thread does not run (exit status 1)"},
		{"no timeout", writes("exit 0"), "", ""},
		{"no timeout and no place", writes("exit 66"), "",
			"a program that clang built with -fsanitize=thread does not run (exit status 66)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, script := range map[string]string{"clang": tt.cc, "timeout": tt.timeout} {
				if script == "" {
					continue
				}
				if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", dir)
			if got := noThreadSanitizer(t, "clang"); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
			skipped := false
			t.Run("need", func(t *testing.T) {
				defer func() { skipped = t.Skipped() }()
				NeedThreadSanitizer(t, "clang")
			})
			if want := tt.want != ""; skipped != want {
				t.Errorf("a test that needs the thread sanitizer is skipped: %t, want %t", skipped, want)
			}
		})
	}
}

// TestSanitizerEnv: a program of C that a sanitizer reports something in ends with
// the same exit code on every machine, in the environment that the harness gives the
// programs of the tests.
func TestSanitizerEnv(t *testing.T) {
	const address = `#include <stdlib.h>
int main(int argc, char **argv) { char *p = malloc(8); (void)argv; free(p); return p[argc]; }
`
	const returned = `static int *volatile keep;
__attribute__((noinline)) static void leave(void) { int a[8] = {1}; keep = a; }
int main(void) { leave(); return keep[0] == 7; }
`
	const undefined = `#include <limits.h>
int main(int argc, char **argv) { volatile int x = INT_MAX; (void)argv; x = x + argc; return 0; }
`
	// A relaxed atomic lets both threads start without ordering the accesses
	// to samples. Visit several addresses so the probe can detect a race
	// regardless of which thread enters the loop first.
	const threads = `#include <pthread.h>
#include <stdatomic.h>

static volatile int samples[32];
static atomic_int ready;

static void *add(void *p) {
    atomic_fetch_add_explicit(&ready, 1, memory_order_relaxed);
    while (atomic_load_explicit(&ready, memory_order_relaxed) != 2) {
    }
    for (int i = 0; i < 32; ++i) {
        samples[i]++;
    }
    return p;
}

int main(void) {
    pthread_t thread;
    if (pthread_create(&thread, 0, add, 0)) return 3;
    add(0);
    return pthread_join(thread, 0) ? 4 : 0;
}
`
	for _, cc := range CCs(t) {
		for _, tt := range []struct {
			name, source, flag string
			env                []string
			want               int
		}{
			{"address", address, "address", sanitizerEnv(), 1},
			{"address, leaks", address, "address", []string{AsanLeaks()}, 1},
			{"address, no leaks", address, "address", []string{AsanNoLeaks()}, 1},
			{"address, a variable of a function that returned", returned, "address", sanitizerEnv(), 1},
			{"undefined", undefined, "undefined", sanitizerEnv(), 1},
			{"thread", threads, "thread", sanitizerEnv(), 66},
		} {
			t.Run(cc+"/"+tt.name, func(t *testing.T) {
				if tt.flag == "thread" {
					NeedThreadSanitizer(t, cc)
				}
				if tt.source == returned && !onMac {
					t.Skip("whether this is reported without an option is for the version of the C compiler to say; the harness asks for it on a Mac")
				}
				dir := t.TempDir()
				source, program := filepath.Join(dir, "main.c"), filepath.Join(dir, "main")
				if err := os.WriteFile(source, []byte(tt.source), 0o644); err != nil {
					t.Fatal(err)
				}
				if out, err := Timed(t, 60, cc, "-g", "-pthread", "-fsanitize="+tt.flag, "-fno-sanitize-recover=undefined", "-o", program, source).CombinedOutput(); err != nil {
					t.Skipf("%s builds no program with -fsanitize=%s (%s)", cc, tt.flag, failure(err, out))
				}
				// The thread sanitizer does not see a race in every run.
				for attempt := 1; ; attempt++ {
					cmd := Timed(t, 30, program)
					cmd.Env = append(os.Environ(), tt.env...)
					out, _ := cmd.CombinedOutput() // the exit code is looked at
					if TimedOut(cmd.ProcessState) {
						t.Fatalf("%s:\n%s", ReportHangs, out)
					}
					code := ExitCode(cmd.ProcessState)
					reported := len(out) > 0
					if tt.flag == "thread" {
						reported = strings.Contains(string(out), "WARNING: ThreadSanitizer: data race")
					}
					if code == tt.want && reported {
						break
					}
					if code != 0 || attempt == 5 {
						t.Fatalf("the program ends with %d, want %d and a report:\n%s", code, tt.want, out)
					}
				}
			})
		}
	}
}

// TestVariantNames: which variants a machine has, in their order, without
// asking this one.
func TestVariantNames(t *testing.T) {
	for _, tt := range []struct {
		name string
		host hostParts
		want string
	}{
		{"Linux on x86-64", hostParts{native: true, ccs: []string{"gcc", "clang"}, avx2: true, threads: "clang"},
			"native native-nosimd gcc gcc-sanitize gcc-release gcc-nosimd gcc-sanitize-nosimd gcc-release-nosimd clang clang-sanitize clang-release clang-nosimd clang-sanitize-nosimd clang-release-nosimd native-avx2 gcc-avx2 native-libc clang-threads"},
		{"a Mac", hostParts{ccs: []string{"clang"}, leaks: true, threads: "clang"},
			"clang clang-sanitize clang-release clang-nosimd clang-sanitize-nosimd clang-release-nosimd clang-threads"},
		{"no C compiler", hostParts{native: true}, "native native-nosimd"},
		{"no thread sanitizer", hostParts{ccs: []string{"gcc"}}, "gcc gcc-sanitize gcc-release gcc-nosimd gcc-sanitize-nosimd gcc-release-nosimd"},
		{"nothing", hostParts{}, ""},
	} {
		var names []string
		for _, v := range tt.host.variants() {
			names = append(names, v.Name)
			if v.Threads != strings.HasSuffix(v.Name, "-threads") {
				t.Errorf("%s: %+v", tt.name, v)
			}
			// Leaks are looked for once, without a sanitizer, which has its own memory.
			if v.Leaks != (tt.host.leaks && v.Name == tt.host.ccs[0]) {
				t.Errorf("%s: %s looks for leaks: %t", tt.name, v.Name, v.Leaks)
			}
		}
		if got := strings.Join(names, " "); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
	}
}

// TestHasRuntime: a machine with a processor for arm64 has the runtime when
// std/runtime has files for its system over the C library, for every processor or
// for that one, and with Linux always.
func TestHasRuntime(t *testing.T) {
	library := func(names ...string) fstest.MapFS {
		files := fstest.MapFS{"runtime/os_libc.vare": {}}
		for _, name := range names {
			files["runtime/"+name] = &fstest.MapFile{}
		}
		return files
	}
	for _, tt := range []struct {
		name, goos string
		files      fstest.MapFS
		want       bool
	}{
		{"Linux", "linux", library(), true},
		{"a Mac without a layer", "darwin", library("os_linux.vare", "consts_darwin.vare", "types_darwin_arm64.vare"), false},
		{"a Mac with a layer", "darwin", library("os_libc_darwin.vare"), true},
		{"a layer for a processor", "darwin", library("os_libc_darwin_arm64.vare"), true},
		{"a layer for another processor", "darwin", library("os_libc_darwin_amd64.vare"), false},
		{"the layer of another system", "freebsd", library("os_libc_darwin.vare"), false},
		{"a file that is no source", "darwin", library("os_libc_darwin.md"), false},
	} {
		got, err := hasRuntime(tt.files, tt.goos, "arm64")
		if err != nil || got != tt.want {
			t.Errorf("%s: %t and %v, want %t", tt.name, got, err, tt.want)
		}
	}
	if _, err := hasRuntime(fstest.MapFS{}, "darwin", "arm64"); err == nil {
		t.Error("a library without a runtime is no error")
	}
}

// TestMissingAssembly: a program with assembly for x86-64 alone runs on no other
// processor, wherever the file stands, and one with a file for each runs on both.
func TestMissingAssembly(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files []string
		arch  string
		want  string
	}{
		{"none", []string{"main.vare", "add.c"}, "arm64", ""},
		{"x86-64 on x86-64", []string{"main.vare", "count_amd64.s"}, "amd64", ""},
		{"x86-64 on arm64", []string{"main.vare", "count_amd64.s"}, "arm64", "count_amd64.s is assembly for amd64, and the program has none for arm64"},
		{"a package below", []string{"main.vare", "wide/wide_amd64.s"}, "arm64", "wide/wide_amd64.s is assembly for amd64, and the program has none for arm64"},
		{"one for each", []string{"count_amd64.s", "count_arm64.s"}, "arm64", ""},
		{"one of two for each", []string{"count_amd64.s", "count_arm64.s", "wide_amd64.s"}, "arm64", "wide_amd64.s is assembly for amd64, and the program has none for arm64"},
	} {
		files := fstest.MapFS{}
		for _, name := range tt.files {
			files[name] = &fstest.MapFile{}
		}
		if got, err := missingAssembly(files, tt.arch); err != nil || got != tt.want {
			t.Errorf("%s: %q and %v, want %q", tt.name, got, err, tt.want)
		}
	}
	if _, err := missingAssembly(os.DirFS(filepath.Join(t.TempDir(), "none")), "arm64"); err == nil {
		t.Error("a program that is not there is no error")
	}
}
