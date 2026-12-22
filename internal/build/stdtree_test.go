package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAssemblyOfTheTree builds the tests of a package of a tree of the library:
// the assembly of the runtime is the one of that tree, as its other files are,
// and not the one inside the compiler, and the cache looks at it.
// covers: VR-1305
func TestAssemblyOfTheTree(t *testing.T) {
	nativeOnly(t)
	names := []string{"call_amd64.s", "sys_sys_linux_amd64.s"} // read by reflectCallObjects and by runtimeObjects
	files := map[string]string{"calls/calls_test.vare": `package calls

import (
	"reflect"
	"testing"
)

func double(a int) int { return 2 * a }

func TestCall(t *testing.T) {
	out, _ := reflect.ValueOf(double).Call([]reflect.Value{reflect.ValueOf(2)})
	if out[0].Int() != 4 {
		t.Error("not 4")
	}
	reflect.FreeResults(out)
}
`}
	for _, name := range names {
		content, err := os.ReadFile(filepath.Join("../../std/runtime", name))
		if err != nil {
			t.Fatal(err)
		}
		files["runtime/"+name] = string(content)
	}
	root := libraryTree(t, files)
	opts := Options{Dir: filepath.Join(root, "calls"), Test: true, Backend: BackendNative, Cache: t.TempDir(), Output: filepath.Join(t.TempDir(), "tests")}
	build := func() (cached bool, diags string) {
		t.Helper()
		res, err := Build(opts)
		if err != nil {
			t.Fatal(err)
		}
		return res.Cached, diagnostics(t, res.Set, res.Diags)
	}
	for i, want := range []bool{false, true} {
		if cached, diags := build(); cached != want || diags != "" {
			t.Fatalf("build %d: from the cache %v, want %v; diagnostics:\n%s", i+1, cached, want, diags)
		}
	}
	for _, name := range names {
		good := files["runtime/"+name]
		write(t, root, "runtime/"+name, good+"\n\tnosuchinstruction\n")
		if cached, diags := build(); cached || !strings.Contains(diags, "std/runtime/"+name) {
			t.Errorf("%s with a mistake: from the cache %v, diagnostics:\n%s", name, cached, diags)
		}
		write(t, root, "runtime/"+name, good)
	}
}
