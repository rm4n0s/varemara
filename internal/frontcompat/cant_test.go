package frontcompat

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// cantFunc matches the head of a function or a method of a source file with a cant in its
// signature: the receiver type and the name, which a route names "Func" or "Type.Method".
var cantFunc = regexp.MustCompile(`(?m)^func (?:\(\w* ?\*?(\w+)(?:\[[^\]]*\])?\) )?(\w+)(?:\[[^\]]*\])?\([^\n]*\) [^\n{]*\bcant\b`)

// cantFunctions returns the names, as a route has them, of the functions of the package main
// in dir that have a cant in their signature: the files that start with "package main", the
// functions found in the source by the word, in the order of the files and of the source.
func cantFunctions(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot, dir))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".vare") || strings.HasSuffix(e.Name(), "_test.vare") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(repoRoot, dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`(?m)^package main\b`).Match(src) {
			continue
		}
		for _, m := range cantFunc.FindAllSubmatch(src, -1) {
			name := string(m[2])
			if len(m[1]) > 0 {
				name = string(m[1]) + "." + name
			}
			names = append(names, name)
		}
	}
	return names
}

// TestCantOfPrograms is step 42.8's third test: for the first twenty directories of testdata/run,
// in the order of their names, in which the package main has a function with cant, and for every
// such function of that package (the test finds them in the source by the word), "dump cant"
// prints what "varemara cant -routes" prints (the same bytes and the same exit code), and the tree that "varemara cant" draws is the same as the tree of "dump cant -tree".
// covers: VR-1359
func TestCantOfPrograms(t *testing.T) {
	testutil.NeedRuntime(t)
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)
	dump := buildDump(t, compiler, env)

	type target struct{ dir, name string }
	var targets []target
	dirs := 0
	for _, dir := range programDirs(t, "testdata/run") {
		names := cantFunctions(t, dir)
		if len(names) == 0 {
			continue
		}
		dirs++
		for _, name := range names {
			targets = append(targets, target{dir, name})
		}
		if dirs == 20 {
			break
		}
	}
	if dirs != 20 || len(targets) < 30 {
		t.Fatalf("%d directories with %d functions with cant, want 20 directories and 30 functions or more", dirs, len(targets))
	}
	keys := make([]string, len(targets))
	for i, tg := range targets {
		keys[i] = tg.dir + " " + tg.name
	}
	forEach(t, keys, func(key string) string {
		dir, name, _ := strings.Cut(key, " ")
		for _, flags := range [][2][]string{
			{{"cant", "-routes", dir, name}, {"cant", dir, name}},
			{{"cant", dir, name}, {"cant", "-tree", dir, name}},
		} {
			want, err := run(env, repoRoot, compiler, flags[0]...)
			if err != nil {
				return err.Error()
			}
			got, err := run(env, repoRoot, dump, flags[1]...)
			if err != nil {
				return err.Error()
			}
			if got.exit != want.exit || !bytes.Equal(got.stdout, want.stdout) {
				return fmt.Sprintf("%v: exit codes %d and %d: %s", flags[0], want.exit, got.exit, firstDifference(want.stdout, got.stdout))
			}
		}
		return ""
	})
}

var updateRoutes = flag.Bool("update-routes", false, "write std/vare/routes/testdata/functions.txt")

// growsFunc is cantFunc for a function with grows in its signature.
var growsFunc = regexp.MustCompile(`(?m)^func (?:\(\w* ?\*?(\w+)(?:\[[^\]]*\])?\) )?(\w+)(?:\[[^\]]*\])?\([^\n]*\) [^\n{]*\bgrows\b`)

// routesPackage is the directory of vare/routes: its tests run in it, and the compiler is run in
// it for the programs of testdata/functions.txt, so that both name the programs alike.
const routesPackage = repoRoot + "/std/vare/routes"

// routesFunctions lists the functions that testdata/functions.txt has, as lines "<dir> <Func>":
// the functions with cant or grows in their signature of the package main of the first 30
// programs of testdata/run that have one, and of the programs that the tests of the commands cant
// and grows use.
func routesFunctions(t *testing.T) []string {
	t.Helper()
	extra := []string{"7.6-challenge", "9.1-events", "9.1-resume", "38.2-anon-routes", "38.2-promoted-routes", "7.6-routes", "7.7-accepted", "37.2-init"}
	var keys []string
	count := 0
	for _, dir := range programDirs(t, "testdata/run") {
		names := cantFunctions(t, dir)
		for _, name := range growsFunctionNames(t, dir) {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		base := strings.TrimPrefix(dir, "testdata/run/")
		wanted := slices.Contains(extra, base)
		if len(names) == 0 || count >= 30 && !wanted {
			continue
		}
		if !wanted || count < 30 {
			count++
		}
		for _, name := range names {
			keys = append(keys, "../../../"+dir+" "+name)
		}
	}
	return keys
}

// growsFunctionNames is cantFunctions for grows.
func growsFunctionNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repoRoot, dir))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".vare") || strings.HasSuffix(e.Name(), "_test.vare") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(repoRoot, dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`(?m)^package main\b`).Match(src) {
			continue
		}
		for _, m := range growsFunc.FindAllSubmatch(src, -1) {
			name := string(m[2])
			if len(m[1]) > 0 {
				name = string(m[1]) + "." + name
			}
			names = append(names, name)
		}
	}
	return names
}

// compilerFunctionText is what the commands cant and grows write for the function name of the
// program in dir (from routesPackage): the routes, the tree, the routes to an outcome and the tree
// of what it grows, each after a line "---" and a line that says the exit code when it is not 0
// (std/vare/routes's TestFunctions makes the same text from the graph).
func compilerFunctionText(compiler string, env []string, dir, name string) (string, error) {
	var b strings.Builder
	for _, args := range [][]string{
		{"cant", "-routes", dir, name}, {"cant", dir, name}, {"grows", "-routes", dir, name}, {"grows", dir, name},
	} {
		out, err := run(env, routesPackage, compiler, args...)
		if err != nil {
			return "", err
		}
		if out.exit != 0 {
			fmt.Fprintf(&b, "error\n---\n")
			continue
		}
		fmt.Fprintf(&b, "%s---\n", out.stdout)
	}
	return b.String(), nil
}

// TestRoutesGolden checks (and with -update-routes writes) std/vare/routes/testdata/functions.txt:
// for the functions of routesFunctions, the number of lines and the SHA-256 of what "varemara
// cant -routes", "cant", "grows -routes" and "grows" write. TestFunctions of vare/routes makes the
// same text from the call graph that Load gives, and compares the hash.
func TestRoutesGolden(t *testing.T) {
	compiler := testutil.BuildCompiler(t)
	env := loadEnv(t, compiler)

	file := filepath.Join(routesPackage, "testdata", "functions.txt")
	var keys []string
	if *updateRoutes {
		keys = routesFunctions(t)
	} else {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if f := strings.Fields(line); len(f) == 4 {
				keys = append(keys, f[0]+" "+f[1])
			}
		}
	}
	if len(keys) < 60 {
		t.Fatalf("%d functions, want 60 or more", len(keys))
	}
	lines := make([]string, len(keys))
	forEach(t, keys, func(key string) string {
		dir, name, _ := strings.Cut(key, " ")
		text, err := compilerFunctionText(compiler, env, dir, name)
		if err != nil {
			return err.Error()
		}
		sum := sha256.Sum256([]byte(text))
		for i, k := range keys {
			if k == key {
				lines[i] = fmt.Sprintf("%s %d %x", key, strings.Count(text, "\n"), sum)
			}
		}
		return ""
	})
	out := strings.Join(lines, "\n") + "\n"
	if *updateRoutes {
		if err := os.WriteFile(file, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	have, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(have) != out {
		t.Errorf("%s is not what the compiler writes: %s (run with -update-routes)", file, firstDifference([]byte(out), have))
	}
}
