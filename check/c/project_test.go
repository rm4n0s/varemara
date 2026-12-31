package c

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/varemara/check/lowered"
)

func projectJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestProject(t *testing.T) {
	const text = `varemara lowered 2
file 1 "a.vare"
file 2 "b.vare"
type Context size 8 align 8 builtin {
	route ptr at 0
}
global @number int64 = 5
func @check "check" (%ctx *Context, %kind int32, %a int64, %b int64, %c int64) void
func @callee "callee" () void { !1:1:1
	@number = 1
}
func @caller "caller" () void { !2:1:1
	call fn(@callee)()
}
check @check
end 1 0 1 3
`
	low, err := lowered.Read([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	layout := projectJSON(t, lowered.CLayout{Version: 1, Sources: []lowered.CSource{{Path: "main/a.c", File: 1}, {Path: "main/b.c", File: 2}}, Globals: []int{2}})
	w := &writer{done: map[string]bool{}}
	w.typ(low.Struct("Context").Type)
	guard := func(path, part string) string {
		hash := sha256.Sum256([]byte(path))
		return fmt.Sprintf("#ifndef VR_HEADER_%X\n#define VR_HEADER_%X\n%s\n#endif\n", hash[:8], hash[:8], part)
	}
	files := map[string]string{
		headPath:  guard(headPath, head),
		typesPath: guard(typesPath, "#include <support/base.h>\n"+w.names.String()+w.structs.String()),
		sharedPath: guard(sharedPath, `#include <support/types.h>
_Noreturn void vr_panic(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
void check(vr_ctx *ctx, int32_t kind, int64_t a, int64_t b, int64_t c);
void callee(void);
extern int64_t number;
`),
		entryPath:  unitStart + strings.TrimPrefix(strings.Replace(panicText, "CHECK", "check", 1), "static ") + "\n",
		"main/a.c": unitStart + "void callee(void) { number = INT64_C(1); }\n",
		"main/b.c": unitStart + "static void caller(void);\nint64_t number = INT64_C(5);\nstatic void caller(void) { callee(); }\n",
	}
	for _, fault := range []string{"good", "include", "helper", "prototype", "type", "owner", "duplicate", "unexpected", "absent", "stale", "flags", "layout", "call", "data", "symbol", "order", "missing", "extra", "part", "source", "typedef"} {
		t.Run(fault, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name string, b []byte) {
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, b, 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("app.low", []byte(text))
			write("app.low.units", layout)
			m := maps.Clone(files)
			inv := inventory{Version: 1, Lowered: digest([]byte(text)), Layout: digest(layout), Names: []string{"number", "check", "callee", "caller"}}
			switch fault {
			case "helper":
				m[headPath] = strings.Replace(m[headPath], "return", "return 0 +", 1)
			case "include":
				m["main/a.c"] = "#include <support/types.h>\n" + m["main/a.c"]
			case "prototype":
				m[sharedPath] = strings.Replace(m[sharedPath], "void callee", "int64_t callee", 1)
			case "type":
				m[sharedPath] = strings.Replace(m[sharedPath], "int64_t number", "uint64_t number", 1)
			case "owner":
				m["main/a.c"], m["main/b.c"] = m["main/b.c"], m["main/a.c"]
			case "duplicate":
				m["main/a.c"] += "void callee(void) {number=INT64_C(1);}\n"
			case "unexpected":
				write("main/surprise.c", []byte("int x;\n"))
			case "layout":
				inv.Layout = ""
			case "call":
				m["main/b.c"] = strings.Replace(m["main/b.c"], "callee();", "caller();", 1)
			case "data":
				m["main/b.c"] = strings.Replace(m["main/b.c"], "(5)", "(6)", 1)
			case "symbol":
				inv.Names[2] = "missing"
			case "missing":
				delete(m, "main/a.c")
			case "extra":
				m["extra.c"] = unitStart
			case "part":
				m[entryPath] = strings.Replace(m[entryPath], "true", "false", 1)
			case "typedef":
				m["main/b.c"] += "typedef struct x x;\n"
			case "source":
				m["main/b.c"] = unitStart
			}
			for _, name := range slices.Sorted(maps.Keys(m)) {
				row := input{Path: name, Sum: digest([]byte(m[name]))}
				if strings.HasSuffix(name, ".c") {
					row.Flags = strings.Fields(requiredFlags + " -Wno-unused -Wno-unused-parameter -Wno-self-assign -O0 -I.")
				}
				inv.Files = append(inv.Files, row)
				if fault != "absent" || name != "main/a.c" {
					write(name, []byte(m[name]))
				}
			}
			switch fault {
			case "flags":
				inv.Files[0].Flags = append(inv.Files[0].Flags, "-flto")
			case "order":
				inv.Files[0] = inv.Files[1]
			case "stale":
				write("main/a.c", []byte("int different;\n"))
			}
			raw := projectJSON(t, inv)
			write("project.json", raw)
			r, err := ReadProject(low, filepath.Join(dir, "app.low"), filepath.Join(dir, "project.json"))
			if err != nil {
				app, ok := errors.FromError(err)
				if !ok || fault == "good" || !app.HasRoute("ReadProject") {
					t.Fatalf("%v: %+v", err, app)
				}
				switch fault {
				case "flags", "order", "stale", "extra", "missing", "layout", "unexpected":
					if !app.HasRoute("ReadProject.BadCProject") {
						t.Fatal(app.Route())
					}
				case "typedef":
					if !app.HasRoute("ReadProject->placementIndex.parse->parseUnit.BadCProject") {
						t.Fatal(app.Route())
					}
				case "absent":
					if !app.HasRoute("ReadProject.FileUnreadable") {
						t.Fatal(app.Route())
					}
				case "helper", "owner", "include", "type":
					if !app.HasRoute("ReadProject->placementIndex.parse.BadCProject") {
						t.Fatal(app.Route())
					}
				}
				return
			}
			if (fault == "good") != r.Shown() || r.Project != digest(raw) {
				t.Fatalf("shown=%v: %+v", r.Shown(), r)
			}
		})
	}
	if blocks := fenced(document(t), "c-threads"); len(blocks) != 1 || blocks[0] != threadTemplate {
		t.Fatal("adapter differs from specification")
	}
}

// A project entry can have no ordinary function between vr_panic and
// the declarations of the sanitizer. They belong to the fixed text.
func TestProjectEntry(t *testing.T) {
	for _, tc := range []struct {
		name, sanitizer, text string
		parts                 int
	}{
		{"address", lowered.SanitizeAddress, poisonAddressText, 5},
		{"thread", lowered.SanitizeThread, strings.ReplaceAll(optionsText, "OPTIONS", "__tsan_default_options"), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low := &lowered.Program{Word: 8, Sanitizer: tc.sanitizer}
			types, err := parse([]token{{kind: endToken}}, tc.sanitizer, low.Word)
			if err != nil {
				t.Fatal(err)
			}
			types.types["vr_ctx"] = &ctype{kind: structKind, name: "vr_ctx"}
			unit, err := parseUnit(types, low, strings.TrimPrefix(panicText, "static ")+"\n"+tc.text)
			if err != nil {
				t.Fatal(err)
			}
			if len(unit.parts) != tc.parts {
				t.Fatalf("got %d parts, want %d", len(unit.parts), tc.parts)
			}
		})
	}
}

func TestProjectTemplates(t *testing.T) {
	doc := document(t)
	if templates := fenced(doc, "c-threads"); len(templates) != 1 || templates[0] != threadTemplate {
		t.Error("the thread template differs from SHAPES-c.md")
	}
	if strings.LastIndex(doc, "## The head") < strings.LastIndex(doc, "## Checked C project") {
		t.Error("the common head must remain the last block of SHAPES-c.md")
	}
}

func TestProjectSanitizerInlining(t *testing.T) {
	x := placementIndex{}
	for _, tt := range []struct {
		name, sanitizer, flags string
		want                   bool
	}{
		{"address", lowered.SanitizeAddress, "-O1 -fsanitize=address,undefined", true},
		{"thread", lowered.SanitizeThread, "-O1 -fsanitize=thread", false},
		{"plain", "", "-O0", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := input{Path: "main/main.c", Flags: strings.Fields(requiredFlags + " -I. -Wno-unused -Wno-unused-parameter -Wno-self-assign " + tt.flags)}
			if x.flags(in, false, tt.sanitizer) == tt.want {
				t.Error("unexpected decision without -fno-inline")
			}
			in.Flags = append(in.Flags, "-fno-inline")
			if x.flags(in, false, tt.sanitizer) != tt.want {
				t.Error("unexpected decision with -fno-inline")
			}
		})
	}
}

func TestProjectLoopBounds(t *testing.T) {
	x := placementIndex{}
	for _, tt := range []struct {
		flags         string
		release, want bool
	}{
		{"-O2", true, true},
		{"-O2 -fno-aggressive-loop-optimizations", true, true},
		{"-O0 -fno-aggressive-loop-optimizations", false, false},
		{"-O2 -Wno-aggressive-loop-optimizations", true, false},
	} {
		in := input{Path: "main/main.c", Flags: strings.Fields(requiredFlags + " -I. -Wno-unused -Wno-unused-parameter -Wno-self-assign " + tt.flags)}
		if got := x.flags(in, tt.release, ""); got != tt.want {
			t.Errorf("flags(%q) = %t, want %t", tt.flags, got, tt.want)
		}
	}
}

func TestProjectWindowsFlags(t *testing.T) {
	for _, tt := range []struct {
		target, flag string
		want         bool
	}{
		{"windows/amd64", "-fno-addrsig", true},
		{"windows/amd64", "-Wa,-muse-unaligned-vector-move", true},
		{"linux/amd64", "-fno-addrsig", false},
		{"linux/amd64", "-Wa,-muse-unaligned-vector-move", false},
	} {
		x := placementIndex{target: tt.target}
		in := input{Path: "main/main.c", Flags: strings.Fields(requiredFlags + " -I. -Wno-unused -Wno-unused-parameter -Wno-self-assign -O0 " + tt.flag)}
		if got := x.flags(in, false, ""); got != tt.want {
			t.Errorf("%s flags(%q) = %t, want %t", tt.target, tt.flag, got, tt.want)
		}
	}
}
