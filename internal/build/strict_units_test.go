package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/cgen"
	"github.com/rm4n0s/varemara/internal/hosttest"
)

func strictExample(t *testing.T) string {
	t.Helper()
	return writeTree(t, map[string]string{
		"vare.mod": "module example.org/t\n",
		"part/node.vare": `package part
type Node struct { Next *Node; Value int }
var Head Node
//vare:extern abs
func magnitude(x int32) int32
func local(x int) int { return x+1 }
func Set(x int) { Head.Value=local(x)+int(magnitude(-1)) }
`,
		"part/data.vare": "package part\nvar Count int = 1\n",
		"main.vare": `package main
import "example.org/t/part"
//vare:extern abs
func abs(x int32) int32
func main(){
 part.Set(38)
 println(part.Head.Value+part.Count+int(abs(-1)))
}
`,
	})
}

// Check the actual jobs and the agreement across units, with both a
// static function and a single foreign declaration used by two packages.
func TestStrictUnits(t *testing.T) {
	for _, cc := range []string{"clang", "gcc"} {
		t.Run(cc, func(t *testing.T) {
			needCC(t, cc)
			dir := strictExample(t)
			for _, mode := range []string{ModePlain, ModeRelease, ModeSanitize} {
				o := driveC(t, dir)
				o.units = nil
				o.StrictC, o.Release, o.Sanitize = true, mode == ModeRelease, mode == ModeSanitize
				script, commands := loggingCC(t, hosttest.OpenCC(t, cc))
				o.CC = script
				runDriver(t, o)
				runTreeProgram(t, o.Output, "42\n")
				files := keptProject(t, o.Keep)
				for file, part := range map[string]string{
					"main/main.c":                      "main_main(",
					"main/part/node.c":                 "static int64_t example_org__t__part_local(",
					"main/part/part.h":                 "extern example_org__t__part_Node example_org__t__part_Head;",
					"main/part/data.c":                 "example_org__t__part_Count = ",
					"support/private/main/main.h":      "abs(",
					"support/private/main/part/node.h": "abs(",
				} {
					if !strings.Contains(string(files[file]), part) {
						t.Errorf("%s missing %s", file, part)
					}
				}
				count := 0
				for _, line := range commands() {
					if !strings.Contains(line, " -c ") || !strings.HasSuffix(line, ".c") {
						continue
					}
					count++
					for _, flag := range cgen.Flags(true) {
						if !strings.Contains(" "+line+" ", " "+flag+" ") {
							t.Fatalf("missing %s: %s", flag, line)
						}
					}
					if strings.Contains(line, "-fwrapv") {
						t.Fatal(line)
					}
				}
				if count < 4 {
					t.Fatalf("only %d strict units", count)
				}
			}
		})
	}
}

// Ask the C compiler and linker to reject the broken contracts.
func TestStrictUnitFaults(t *testing.T) {
	o := driveC(t, strictExample(t))
	o.StrictC = true
	runDriver(t, o)
	for _, tc := range []struct {
		name, extra string
		link        bool
	}{
		{"conflict", "double example_org__t__part_Set(void);\n", false},
		{"undeclared", "int x(void); int x(void){return missing();}\n", false},
		{"duplicate", "int64_t example_org__t__part_Count = 0;\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(o.Keep, "main/main.c")
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			input := write(t, t.TempDir(), "broken.c", string(data)+tc.extra)
			object := filepath.Join(t.TempDir(), "broken.o")
			args := append(cgen.Flags(true), "-I", o.Keep, "-c", input, "-o", object)
			out, err := hosttest.Timed(t, 20, o.CC, args...).CombinedOutput()
			if !tc.link {
				if err == nil || !strings.Contains(string(out), "error:") {
					t.Fatalf("bad unit accepted or wrong error: %v %s", err, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("compile: %v %s", err, out)
			}
			other := filepath.Join(t.TempDir(), "data.o")
			args = append(cgen.Flags(true), "-I", o.Keep, "-c", filepath.Join(o.Keep, "main/part/data.c"), "-o", other)
			if out, err := hosttest.Timed(t, 20, o.CC, args...).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			out, err = hosttest.Timed(t, 20, o.CC, "-nostdlib", "-r", object, other, "-o", o.Output+".o").CombinedOutput()
			if err == nil || !strings.Contains(string(out), "example_org__t__part_Count") {
				t.Fatalf("duplicate symbol: %v %s", err, out)
			}
		})
	}
}
