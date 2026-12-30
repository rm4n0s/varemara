package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
)

// The value must survive the store through the alias. The callback
// crosses the module boundary in both directions.
func TestReleaseCalls(t *testing.T) {
	root := t.TempDir()
	put(t, root, map[string]string{
		"app/vare.mod": "module example.org/app\nrequire example.org/dep v1.0.0\nreplace example.org/dep => ../dep\n",
		"dep/vare.mod": "module example.org/dep\n",
		"dep/data.vare": `package dep
type Block struct { Words [12]int }
func Apply(b Block, alias *Block, f func(int) int) Block {
 alias.Words[11] = 100
 b.Words[0] = f(b.Words[11])
 return b
}
`,
		"app/main.vare": `package main
import "example.org/dep"
func plus(x int) int { return x + 2 }
func main() {
 var b dep.Block
 b.Words[11]=40
 fn := dep.Apply
 c := fn(b,&b,plus)
 println(c.Words[0], c.Words[11], b.Words[11])
}
`,
	})
	for _, test := range []struct{ name, dir, want string }{
		{"indirect", filepath.Join(root, "app"), "42 40 100\n"},
		{"addresses", "../../testdata/run/50.2-linkname", ""},
		{"generic", "../../testdata/run/6.1-packages", ""},
	} {
		if test.want == "" {
			want, err := os.ReadFile(filepath.Join(test.dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			test.want = string(want)
		}
		for _, mode := range []string{"native", "clang", "gcc", "clang-lto"} {
			t.Run(test.name+"/"+mode, func(t *testing.T) {
				o := Options{Dir: test.dir, Backend: BackendNative, Output: filepath.Join(t.TempDir(), "app")}
				if mode != "native" {
					cc := mode
					if mode == "clang-lto" {
						cc = "clang"
						o.LTO = true
					}
					if reason := hosttest.MissingCC(cc); reason != "" {
						t.Skip(reason)
					}
					o.Backend, o.CC, o.Release, o.units = BackendC, hosttest.OpenCC(t, cc), true, &cDriver{}
				}
				runDriver(t, o)
				runTreeProgram(t, o.Output, test.want)
			})
		}
	}
}
