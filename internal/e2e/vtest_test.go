package e2e

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/build"
	"github.com/rm4n0s/varemara/internal/testutil"
)

// vtestDir holds the packages with tests written in Varemara, one
// directory each; stdDir is the tree of the standard library.
const (
	vtestDir = "../../testdata/vtest"
	stdDir   = "../../std"
	// toolsDir holds the tools written in Varemara (SPEC §25.6): each one is a
	// package with tests, run like an example.
	toolsDir = "../../tools"
)

// threadPackages are the packages of the standard library whose tests
// start threads: they are run under the thread sanitizer too.
var threadPackages = map[string]bool{
	"std/sync":        true,
	"std/sync/atomic": true,
	"std/thread":      true,
	"std/time":        true,
	"std/log":         true,
	"std/log/slog":    true,
	"std/math/rand":   true,
	"std/math/big":    true,
	// Threads that allocate, resize and free through one guarded tracker (step 54.2).
	"std/mem": true,
	// The tests of its streams have a writer and a reader at once.
	"std/encoding/base32": true,
	"std/regexp":          true,
	// Pipes between a thread that compresses and the test that reads.
	"std/compress/zlib": true,
	"std/compress/lzw":  true,
	// Threads that read the files of one archive at once.
	"std/archive/zip": true,
	// A thread copies each stream of a command that is no file.
	"std/os/exec": true,
	// A thread writes into a pipe that the test reads.
	"std/os": true,
	// The thread that hands the signals on, and threads that send them.
	"std/os/signal": true,
	// Threads that read one Reader, or one side of a pipe, at once.
	"std/bytes":   true,
	"std/strings": true,
	"std/io":      true,
	// A table that a thread makes while the test uses it.
	"std/hash/crc32": true,
	"std/cancel":     true,
	// Clients and servers of TLS, each side on a thread of its own.
	"std/crypto/tls": true,
	// A second thread may wake the owner or close a socket.
	"std/internal/netfd": true,
	"std/io/async":       true,
	"std/net":            true,
	"std/net/textproto":  true,
	"std/mime":           true,
	"std/mime/multipart": true,
	// Threads that read random bytes at the same time.
	"std/crypto/rand":             true,
	"std/crypto/internal/sysrand": true,
	// One thread writes the body that another one reads.
	"std/net/http":          true,
	"std/net/http/httptest": true,
	"std/net/http/httputil": true,
	"std/net/http/internal": true,
	// The helpers of the tests (step 64.4): threads that are started and joined,
	// and an allocator that refuses the blocks of threads.
	"std/internal/testfaults":   true,
	"std/internal/testoutcomes": true,
	// Threads that share one jar.
	"std/net/http/cookiejar": true,
	// A connection has a thread that reads, one that writes and one for each stream (step 41.8).
	"std/net/http/internal/http2": true,
	// A server answers on threads of its own, and the test is its client.
	"examples/http": true,
	// A server answers on threads of its own, and fetch is its client.
	"examples/recording": true,
	// Two workers share a batch, and are joined.
	"examples/routes-events": true,
	// A timer stops a worker that runs too long, on a thread of its own (step 42.11).
	"tools/fuzz": true,
	// The server runs on a thread of the test, which talks to it through two pipes (step 45.2).
	"tools/lsp": true,
	// The server of httptest answers on threads of its own, and the test is its client (step 45.6).
	"tools/play": true,
	// A function that fails runs on a thread, and its error is asked on the other (step 26.7).
	"std/errors": true,
	// A Tx and a Rows under a token have a thread, and a DB is for many.
	"std/database/sql": true,
	// Several threads execute one template at once.
	"std/text/template": true,
	// Several threads execute the templates of one set, whose first execution escapes it.
	"std/html/template": true,
	// Several threads marshal and unmarshal at once, each with an Encoder and a Decoder of its own (no cache of types is shared).
	"std/encoding/xml": true,
	// Four threads and the main one use the processor while a CPU profile runs, and
	// the handler of its signal writes a sample on whichever thread the system
	// chooses (step 43.4).
	"std/runtime/pprof": true,
	// Threads decode while another registers a format, and several threads draw
	// from one source onto images of their own.
	"std/image":      true,
	"std/image/draw": true,
	// Threads decode and encode PNG at once, each with an allocator of its own (step 41.5).
	"std/image/png": true,
}

// TestThreadPackages: a package of the library or a tool whose tests start a
// thread is in threadPackages. A tool also counts as one when its tests start
// the server of httptest, or a thread of a sync.WaitGroup.
func TestThreadPackages(t *testing.T) {
	roots := []struct{ dir, prefix string }{{stdDir, "std/"}, {toolsDir, "tools/"}}
	for _, root := range roots {
		starts := []string{"thread.Start(", "thread.NewPool(", "time.AfterFunc("}
		if root.prefix == "tools/" {
			starts = append(starts, "httptest.NewServer(", ".Go(func")
		}
		err := filepath.WalkDir(root.dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.vare") || strings.Contains(path, "/testdata/") {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(root.dir, filepath.Dir(path))
			if err != nil {
				return err
			}
			name := root.prefix + filepath.ToSlash(relative)
			for _, start := range starts {
				if strings.Contains(string(data), start) && !threadPackages[name] {
					t.Errorf("%s starts a thread with %s...), and %s is not in threadPackages", path, start, name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// emulatedPackages are the packages of the library whose tests run natively for arm64
// and for RISC-V too without -arm64-only and -riscv64-only: those whose results depend the most on what the
// processor, the generator and the layer to the system do, and those where a version
// with vectors does the work of others.
var emulatedPackages = map[string]bool{
	"std/c":                 true,
	"std/cpu":               true,
	"std/crypto/chacha20":   true,
	"std/errors":            true,
	"std/fmt":               true,
	"std/hash/crc32":        true,
	"std/internal/bytealg":  true,
	"std/internal/bytescan": true,
	"std/math":              true,
	"std/math/bits":         true,
	"std/math/cmplx":        true,
	"std/mem":               true,
	"std/net":               true,
	"std/os":                true,
	"std/os/exec":           true,
	"std/path/filepath":     true,
	"std/runtime":           true,
	"std/strconv":           true,
	"std/sync":              true,
	"std/sync/atomic":       true,
	"std/thread":            true,
	"std/time":              true,
	"std/unicode/utf8":      true,
}

// androidPackages are those that run on a device of Android too without -android-only,
// beside those of emulatedPackages: the ones that ask the system for something that
// Android has in its own way (step 35.3).
var androidPackages = map[string]bool{
	"examples/applib":   true,
	"std/crypto/rand":   true,
	"std/crypto/tls":    true,
	"std/crypto/x509":   true,
	"std/net/http":      true,
	"std/os/signal":     true,
	"std/runtime/pprof": true,
}

// androidFlags are the flags of "varemara test" for a package on Android: os has tags that
// nothing can reach there, those of a hard link that was made and of a user without a
// directory (std/os/PORT.md).
var androidFlags = map[string][]string{"std/os": {"-no-ledger"}}

// ofThisMachine are the packages whose tests read the programs of testdata and the sources
// of the library in this repository, or ask for the compiler: a device of Android has
// none of them.
var ofThisMachine = map[string]bool{
	"42.1-env":         true,
	"std/vare/load":    true,
	"std/vare/parser":  true,
	"std/vare/routes":  true,
	"std/vare/scanner": true,
	"std/vare/types":   true,
}

// libraryVariants returns the variants for the tests of the package of the
// library, or of the example, with the name and the directory given. The one
// of the thread sanitizer is for the packages that start threads. Those for
// vectors, with -no-simd and with -cpu avx2, are for a directory that has a
// file "simd", as for a program that runs (testutil.Variant.For), which the
// examples with vectors have, and for the packages of the library that have
// versions with vectors (SPEC §17.4).
func libraryVariants(t *testing.T, name, dir string, variants []testutil.Variant) []testutil.Variant {
	t.Helper()
	vectors := comparesVectors(t, dir)
	var list []testutil.Variant
	for _, v := range variants {
		if v.Threads && threadPackages[name] || !v.Threads && (v.For(dir) || v.Vectors && vectors) {
			list = append(list, v)
		}
	}
	return list
}

// passingPackages returns the directories below the roots that have a test file,
// with their names: the prefix of the root and the path from it. Those below a
// directory testdata are what the tests of a package work on, and some of them
// fail on purpose: they are none.
func passingPackages(roots map[string]string) (map[string]string, error) {
	passing := map[string]string{}
	for root, prefix := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, build.TestSuffix) {
				return nil
			}
			dir := filepath.Dir(path)
			rel, err := filepath.Rel(root, dir)
			passing[dir] = prefix + filepath.ToSlash(rel)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return passing, nil
}

// TestPassingPackages: the packages of the library, of the examples and of the
// tools are there, and what stands below a directory testdata is not.
func TestPassingPackages(t *testing.T) {
	passing, err := passingPackages(map[string]string{stdDir: "std/", examplesDir: "examples/", toolsDir: "tools/"})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for dir, name := range passing {
		names[name] = true
		if strings.Contains(filepath.ToSlash(dir), "/testdata/") {
			t.Errorf("%s is tested as a package, and it is what the tests of one work on", name)
		}
	}
	for _, name := range []string{"std/strings", "std/vare/routes", "tools/routes", "tools/routes/internal/report"} {
		if !names[name] {
			t.Errorf("%s is not among the packages", name)
		}
	}
}

// TestLibraryVariants checks that the tests of an example with vectors, and of
// a package of the library with versions with vectors, are run in the variants
// for vectors too, and those of a package without them are not.
func TestLibraryVariants(t *testing.T) {
	all := []testutil.Variant{
		{Name: "native", Native: true},
		{Name: "native-nosimd", Native: true, Vectors: true},
		{Name: "native-avx2", Native: true, Vectors: true},
		{Name: "clang-threads", Threads: true},
	}
	for _, tt := range []struct {
		name, dir string
		want      []string
	}{
		{"examples/simd-sum", filepath.Join(examplesDir, "simd-sum"), []string{"native", "native-nosimd", "native-avx2"}},
		{"examples/simd-find", filepath.Join(examplesDir, "simd-find"), []string{"native", "native-nosimd", "native-avx2"}},
		{"examples/simd-gray", filepath.Join(examplesDir, "simd-gray"), []string{"native", "native-nosimd", "native-avx2"}},
		{"examples/generics", filepath.Join(examplesDir, "generics"), []string{"native"}},
		{"std/internal/bytealg", filepath.Join(stdDir, "internal", "bytealg"), []string{"native", "native-nosimd", "native-avx2"}},
		{"std/sync", filepath.Join(stdDir, "sync"), []string{"native", "clang-threads"}},
	} {
		var got []string
		for _, v := range libraryVariants(t, tt.name, tt.dir, all) {
			got = append(got, v.Name)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s runs in %v, want %v", tt.name, got, tt.want)
		}
	}
}

// linuxAsks is what a test file has in it that asks for something of Linux alone:
// a file of /proc, and the processes of one parent from the ps of Linux.
var linuxAsks = []string{`"/proc/`, `"--ppid"`}

// linuxTests has the test files of the library and of the tools with one of
// linuxAsks, and what becomes of them on another system: most of them pass there
// without a check, and TestVaremaraTests says it in its log
// (docs/IMPLEMENTATION.md, step 50.1). The files are named from the directory
// of their package, whose name is in front. A file that only a build for Linux has
// (linuxFile) is none of them.
var linuxTests = map[string]string{
	"std/os/file_nonwindows_test.vare":         "openFds falls back to /dev/fd when /proc/self/fd is unavailable",
	"std/os/left_test.vare":                    "TestHostname does not compare the name with the one that the kernel says",
	"std/os/os_test.vare":                      "TestReadFileProc reads no file whose size is said to be 0, and logs that it is skipped",
	"std/os/root_escape_test.vare":             "the absolute /proc path must be rejected even when it does not exist",
	"std/thread/pool_test.vare":                "the test of the arena of a task does not measure how much memory the program takes",
	"tools/internal/workdir/workdir_test.vare": "nothing is left out: no system lets a program make a directory below /proc/no",
	"tools/play/play_test.vare":                "signal zero checks for a process, but /proc cannot identify a zombie",
}

// linuxFile finds the name of a test file that only a build for Linux has (SPEC §23.2).
var linuxFile = regexp.MustCompile(`_linux(_amd64|_arm64)?_test\.vare$`)

// uncheckedOn returns what the tests of the package with the name and the directory
// given do not check on the system goos because it is not Linux, a line for each file,
// sorted: the files of linuxTests, and those with tests that only a build for Linux has.
func uncheckedOn(t *testing.T, name, dir, goos string) []string {
	t.Helper()
	if goos == "linux" {
		return nil
	}
	var list []string
	for _, file := range testFiles(t, dir) {
		if base := filepath.Base(file); linuxFile.MatchString(base) {
			if tests := testNames.FindAllSubmatch(readFile(t, file), -1); len(tests) > 0 {
				line := name + "/" + base + " is built for Linux alone, and this system is " + goos + ": not run:"
				for _, test := range tests {
					line += " " + string(test[1])
				}
				list = append(list, line)
			}
		}
	}
	for file, what := range linuxTests {
		if path.Dir(file) == name {
			list = append(list, file+" asks for something of Linux, and this system is "+goos+": "+what)
		}
	}
	slices.Sort(list)
	return list
}

// testNames finds the tests of a file.
var testNames = regexp.MustCompile(`(?m)^func (Test\w+)\(`)

// testFiles returns the test files of the package in dir.
func testFiles(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*"+build.TestSuffix))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestLinuxAsks: the test files of the packages that TestVaremaraTests runs and
// that have one of linuxAsks are those of linuxTests, so that a new one is noticed
// on Linux, where it passes, and not on another system only. What only a build for
// Linux has is said with the names of its tests.
func TestLinuxAsks(t *testing.T) {
	dirs, passing := testedPackages(t)
	found := map[string]bool{}
	for _, dir := range dirs {
		name, mustPass := passing[dir]
		if !mustPass {
			name = "vtest/" + filepath.Base(dir)
		}
		for _, file := range testFiles(t, dir) {
			source := string(readFile(t, file))
			if linuxFile.MatchString(file) || !slices.ContainsFunc(linuxAsks, func(ask string) bool { return strings.Contains(source, ask) }) {
				continue
			}
			file = name + "/" + filepath.Base(file)
			found[file] = true
			if linuxTests[file] == "" {
				t.Errorf("%s has one of %q, which Linux alone has: say in linuxTests what the test does without it", file, linuxAsks)
			}
		}
	}
	for file := range linuxTests {
		if !found[file] {
			t.Errorf("linuxTests has %s, which is no test file with one of %q", file, linuxAsks)
		}
	}
	const starts = " asks for something of Linux, and this system is darwin: "
	for _, tt := range []struct {
		name, goos string
		want       []string // how each line starts
	}{
		{"std/os", "linux", nil},
		{"std/os", "darwin", []string{
			"std/os/file_nonwindows_test.vare" + starts,
			"std/os/layer_linux_test.vare is built for Linux alone, and this system is darwin: not run: Test",
			"std/os/left_test.vare" + starts, "std/os/os_test.vare" + starts, "std/os/root_escape_test.vare" + starts,
		}},
		// Its file for Linux has no test, and macOS has one of its own.
		{"std/os/signal", "darwin", nil},
		{"tools/fuzz", "darwin", nil},
		{"std/thread", "darwin", []string{"std/thread/pool_test.vare" + starts}},
	} {
		got := uncheckedOn(t, tt.name, filepath.Join("../..", tt.name), tt.goos)
		if !slices.EqualFunc(got, tt.want, strings.HasPrefix) {
			t.Errorf("not checked in %s on %s: %q, want lines that start with %q", tt.name, tt.goos, got, tt.want)
		}
	}
}

// comparesVectors reports whether a test file of the package in dir imports
// testing/simdtest, which a package does that has a version with vectors and
// the plain one beside it.
func comparesVectors(t *testing.T, dir string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*"+build.TestSuffix))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), "\n\t\"testing/simdtest\"\n") {
			return true
		}
	}
	return false
}

// testedPackages returns the directories of the packages that TestVaremaraTests
// tests, sorted, and the names of those that must pass: the examples, the tools
// and the packages of the library that have a test file. None of them has a
// want-fail; the others are those of testdata/vtest.
func testedPackages(t *testing.T) (dirs []string, passing map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(vtestDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(vtestDir, entry.Name()))
		}
	}
	if len(dirs) == 0 {
		t.Fatalf("no package with tests in %s", vtestDir)
	}
	passing, err = passingPackages(map[string]string{stdDir: "std/", examplesDir: "examples/", toolsDir: "tools/"})
	if err != nil {
		t.Fatal(err)
	}
	for dir := range passing {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	return dirs, passing
}

// TestVaremaraTests runs "varemara test" on every package of
// testdata/vtest, and on every example, every tool of tools and every package
// of the standard library that has tests, with the native backend, and with gcc and with
// clang, plain, under the sanitizers, with the optimizer and with -strict-c
// (SPEC §15, §22.11), and in the checked mode natively and with gcc (§22.4); the packages that
// start threads also under the thread sanitizer. With -strict-only there is only
// -strict-c, with -checked-only only the checked mode, and with -arm64-only only the
// native backend for Linux on arm64, and with -intel-only only an Intel Mac.
// covers native-arm64: VR-3343
// covers native-riscv64: VR-3411
func TestVaremaraTests(t *testing.T) {
	dirs, passing := testedPackages(t)
	byName := make(map[string]string, len(dirs))
	var names []string
	for _, dir := range dirs {
		name, ok := passing[dir]
		if !ok {
			name = filepath.Base(dir)
		}
		names = append(names, name)
		byName[name] = dir
	}
	selected := readSelection(t, names)

	testutil.NeedRuntime(t)
	variants := testutil.Variants(t)
	if len(variants) == 0 && !*androidOnly {
		t.Skip("no C compiler is installed: gcc or clang is needed to build the tests")
	}
	all := everyVariant()
	cross, onlyCross := crossOnly()
	if !all {
		variants = nil
	}
	var ios []testutil.Variant
	if *iosOnly || all && (len(selected.Variants) == 0 || slices.Contains(selected.Variants, "ios-simulator")) {
		for _, v := range testutil.IOSVariants(t) {
			if v.Target == build.TargetSimulator && !v.BuildOnly {
				ios = append(ios, v)
			}
		}
		if *iosOnly && len(ios) == 0 {
			t.Skip("no iOS simulator: install Xcode and run xcrun simctl boot <iPhone-UDID>")
		}
	}
	if *intelOnly {
		variants = testutil.IntelVariants(t)
	}
	if all || *strictOnly {
		variants = append(variants, testutil.StrictVariants(t)...)
	}
	// And in the checked mode (SPEC §22.4), natively and through one C compiler:
	// TestRun has the other one.
	if all || *checkedOnly {
		for _, v := range testutil.CheckedVariants(t) {
			variants = append(variants, v)
			if !v.Native {
				break
			}
		}
	}
	// And natively for Linux on arm64 and on RISC-V, run by the emulator (SPEC §23.5), and as modules of
	// WebAssembly (SPEC §23.1).
	var emulated, wasm []testutil.Variant
	if all || onlyCross {
		emulated = testutil.NativeCrossVariants(t, cross...)
	}
	if all || *wasmOnly {
		wasm = testutil.WasmVariants(t)
	}
	skips := wasmSkips(t)
	// And for Android, on a device.
	var android []testutil.Variant
	if *androidOnly || (all && len(selected.Variants) == 0) {
		for _, v := range testutil.AndroidVariants(t) {
			if v.OnDevice() {
				android = append(android, v)
			}
		}
		if *androidOnly && len(android) == 0 {
			t.Skip("there is no device in adb devices, or no NDK")
		}
	}
	compiler := testutil.BuildCompiler(t)
	// The packages run side by side; the group ends when all have.
	t.Run("packages", func(t *testing.T) {
		for _, name := range selected.ordered(names) {
			dir := byName[name]
			_, mustPass := passing[dir]
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				if mustPass {
					for _, line := range uncheckedOn(t, name, dir, runtime.GOOS) {
						t.Log(line)
					}
					list := libraryVariants(t, name, dir, variants)
					if onlyCross || emulatedPackages[name] {
						// Over the system calls: the C library is what the other processor tests.
						for _, v := range libraryVariants(t, name, dir, emulated) {
							if v.Native {
								list = append(list, v)
							}
						}
					}
					if (*androidOnly || emulatedPackages[name] || androidPackages[name]) && !ofThisMachine[name] && !strings.HasPrefix(name, "tools/") {
						for _, v := range libraryVariants(t, name, dir, android) {
							if name == "std/os/signal" && v.Translated() {
								continue // std/os/signal/PORT.md
							}
							v.Flags = append(slices.Clone(v.Flags), androidFlags[name]...)
							list = append(list, v)
						}
					}
					if strings.HasPrefix(name, "std/") {
						list = append(list, ios...)
					}
					testutil.PassTests(t, compiler, dir, selected.filter(name, append(list, wasmTests(name, skips, wasm)...)))
					return
				}
				list := slices.Concat(variants, emulated, wasm)
				if !ofThisMachine[name] {
					list = append(list, android...)
				}
				testutil.RunTests(t, compiler, dir, selected.filter(name, list), *update)
			})
		}
	})
}
