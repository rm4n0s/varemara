package build

import (
	"bytes"
	"debug/dwarf"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	modpkg "github.com/rm4n0s/varemara/internal/mod"
)

// debugMain is the function main of the program of debugModule.
const debugMain = "package main\n\nimport \"mod/text\"\n\nfunc main() {\n\tprintln(text.Width(40))\n\tprintln(text.Width(4))\n}\n"

// debugModule writes the module mod with a program of two packages, in the
// directory dir, and returns the directory of its program, whose file is
// main.
func debugModule(t *testing.T, dir, main string) string {
	t.Helper()
	app := filepath.Join(dir, "app")
	if err := os.MkdirAll(filepath.Join(dir, "text"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(app, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, dir, ModFile, "module mod\n")
	write(t, filepath.Join(dir, "text"), "text.vare", "package text\n\nfunc Width(n int) int {\n\tif n > 10 {\n\t\treturn 10\n\t}\n\treturn n * 2\n}\n")
	write(t, app, "main.vare", main)
	return app
}

// debugSections returns the names of the sections that a debugger reads.
func debugSections(t *testing.T, program []byte) []string {
	t.Helper()
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range f.Sections {
		if strings.HasPrefix(s.Name, ".debug_") {
			names = append(names, s.Name)
		}
	}
	return names
}

// TestDebug builds a program with and without debug information: the sections
// are only there when asked for, name the files by their place in the module, and the same
// program is the same bytes wherever the module is. The freestanding program is
// built on every machine.
func TestDebug(t *testing.T) {
	t.Run("hosted", func(t *testing.T) {
		nativeOnly(t)
		debugProgram(t, debugMain, "std/runtime/start_hosted.vare", Options{})
	})
	t.Run("freestanding", func(t *testing.T) {
		main := strings.Replace(freeHook, "main\n", "main\n\nimport \"mod/text\"\n", 1) + "\n//vare:export\nfunc kmain(n int) int { return text.Width(n) }\n"
		debugProgram(t, main, "", Options{Target: TargetFreestanding, Entry: "kmain"})
	})
}

// debugProgram builds the program of debugModule with the options, with and
// without debug information, and checks what the information says. Its table of
// lines has the file of the runtime given, when there is one.
func debugProgram(t *testing.T, main, runtimeFile string, opts Options) {
	t.Helper()
	opts.Dir = debugModule(t, t.TempDir(), main)
	plain, _ := cachedBuild(t, opts)
	if got := debugSections(t, plain); len(got) > 0 {
		t.Errorf("a build without debug information has %v", got)
	}
	opts.Debug = true
	debug, _ := cachedBuild(t, opts)
	want := []string{".debug_abbrev", ".debug_info", ".debug_line", ".debug_frame"}
	if got := debugSections(t, debug); !slices.Equal(got, want) {
		t.Errorf("sections %v, want %v", got, want)
	}
	if len(debug) <= len(plain) {
		t.Errorf("the program with debug information is %d bytes, the one without %d", len(debug), len(plain))
	}

	f, err := elf.NewFile(bytes.NewReader(debug))
	if err != nil {
		t.Fatal(err)
	}
	// The sections are not loaded: the segments that the system maps are the
	// same size with and without them, so a program that runs pays nothing
	// for them, not in memory and not in the time of its start.
	if got, want := loadedBytes(t, debug), loadedBytes(t, plain); got != want {
		t.Errorf("the segments that are loaded are %d bytes with debug information and %d without", got, want)
	}
	d, err := f.DWARF()
	if err != nil {
		t.Fatal(err)
	}
	r := d.Reader()
	unit, err := r.Next()
	if err != nil || unit == nil {
		t.Fatalf("no unit: %v", err)
	}
	if got := unit.Val(dwarf.AttrName); got != "app/main.vare" {
		t.Errorf("the unit is %v, want the file of the package main as a trace names it", got)
	}
	lines, err := d.LineReader(unit)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, f := range lines.Files() {
		if f != nil {
			files[f.Name] = true
		}
	}
	for _, name := range []string{"app/main.vare", "text/text.vare", runtimeFile} {
		if name != "" && !files[name] {
			t.Errorf("the table of lines has no file %s: %v", name, files)
		}
	}
	// The lines of mod/text.Width are those of its statements.
	var rows []dwarf.LineEntry
	for {
		var at dwarf.LineEntry
		if err := lines.Next(&at); err != nil {
			break
		}
		rows = append(rows, at)
	}
	var found []int
	declared := false
	for {
		e, err := r.Next()
		if err != nil || e == nil {
			break
		}
		if e.Val(dwarf.AttrName) != "mod/text.Width" {
			continue
		}
		declared = true
		low := e.Val(dwarf.AttrLowpc).(uint64)
		high := low + uint64(e.Val(dwarf.AttrHighpc).(int64))
		for _, at := range rows {
			if at.Address >= low && at.Address < high && !at.EndSequence && at.File.Name == "text/text.vare" {
				found = append(found, at.Line)
			}
		}
		if e.Val(dwarf.AttrDeclLine) != int64(3) {
			t.Errorf("mod/text.Width is declared at line %v, want 3", e.Val(dwarf.AttrDeclLine))
		}
	}
	if !declared {
		t.Error("no function mod/text.Width")
	}
	for _, line := range []int{3, 4, 5, 7} {
		if !slices.Contains(found, line) {
			t.Errorf("mod/text.Width has no line %d: %v", line, found)
		}
	}

	// The same module somewhere else gives the same bytes; the cache is the
	// same too, and it keeps the program with debug information apart.
	opts.Dir = debugModule(t, filepath.Join(t.TempDir(), "deeper", "still"), main)
	again, _ := cachedBuild(t, opts)
	if !bytes.Equal(debug, again) {
		t.Error("the same module in another directory gives another program")
	}
}

// TestDebugCache says that the program with debug information and the one
// without are two entries of the cache.
func TestDebugCache(t *testing.T) {
	nativeOnly(t)
	app := debugModule(t, t.TempDir(), debugMain)
	cache := t.TempDir()
	var first [2][]byte
	for i, debug := range []bool{false, true} {
		var cached bool
		first[i], cached = cachedBuild(t, Options{Dir: app, Cache: cache, Debug: debug})
		if cached {
			t.Errorf("debug %v: the build comes from the cache that another build wrote", debug)
		}
	}
	for i, debug := range []bool{false, true} {
		got, cached := cachedBuild(t, Options{Dir: app, Cache: cache, Debug: debug})
		if !cached || !bytes.Equal(got, first[i]) {
			t.Errorf("debug %v: cached %v, and the program is the one of the first build: %v", debug, cached, bytes.Equal(got, first[i]))
		}
	}
	if bytes.Equal(first[0], first[1]) {
		t.Error("the two programs are the same")
	}
}

// TestDebugObject builds a program that uses C natively, which a C compiler
// links: the debug information of the native part is in the linked program, or,
// where nothing links for Linux, in the object file (hosttest.LinkCC).
func TestDebugObject(t *testing.T) {
	nativeOnly(t)
	cc := hosttest.LinkCC(t, "gcc")
	if _, err := exec.LookPath(cc); err != nil {
		t.Skip("gcc is not installed")
	}
	dir := t.TempDir()
	write(t, dir, ModFile, "module mod\n")
	write(t, dir, "main.vare", "//vare:include <stdlib.h>\npackage main\n\n//vare:extern abs\nfunc abs(x int32) int32\n\nfunc main() {\n\tprintln(abs(-5))\n}\n")
	program, _ := cachedBuild(t, Options{Dir: dir, Debug: true, CC: cc, Backend: BackendNative})
	if got := debugSections(t, program); !slices.Contains(got, ".debug_line") || !slices.Contains(got, ".debug_frame") {
		t.Errorf("sections %v", got)
	}
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		t.Fatal(err)
	}
	d, err := f.DWARF()
	if err != nil {
		t.Fatal(err)
	}
	unit, err := d.Reader().Next()
	if err != nil || unit == nil || unit.Val(dwarf.AttrProducer) != producer {
		t.Fatalf("the first unit is %v (%v)", unit, err)
	}
	plain, _ := cachedBuild(t, Options{Dir: dir, CC: cc, Backend: BackendNative})
	if got := debugSections(t, plain); len(got) > 0 {
		t.Errorf("a build without debug information has %v", got)
	}
}

// TestDebugCFlags says what the C compiler is given.
func TestDebugCFlags(t *testing.T) {
	tests := []struct {
		mode  string
		debug bool
		want  string // the end of the flags
	}{
		{ModePlain, false, "-O0"},
		{ModePlain, true, "-O0 -g"},
		{ModeRelease, true, "-g"},
		{ModeThreads, false, "-O1 -g1 -fsanitize=thread -fno-omit-frame-pointer"},
		// A sanitizer has -g1 whichever is asked: with the whole of -g the C
		// compiler takes several times as long (the review of M43, finding 7).
		{ModeThreads, true, "-O1 -g1 -fsanitize=thread -fno-omit-frame-pointer"},
		{ModeSanitize, true, "-O1 -g1 -fsanitize=address,undefined -fno-omit-frame-pointer -fno-sanitize-recover=all"},
		{ModeSanitize, false, "-O1 -g1 -fsanitize=address,undefined -fno-omit-frame-pointer -fno-sanitize-recover=all"},
	}
	for _, tt := range tests {
		got := strings.Join(ccFlags(Compiler{Path: "gcc"}, tt.mode, tt.debug, false), " ")
		if !strings.HasSuffix(got, tt.want) {
			t.Errorf("ccFlags(%s, %v) = %q, want it to end with %q", tt.mode, tt.debug, got, tt.want)
		}
		if tt.mode == ModeRelease && !tt.debug && strings.Contains(got, "-g") {
			t.Errorf("a release without debug information has -g: %s", got)
		}
	}
	for _, mode := range []string{ModeRelease, ModePlain} {
		if got := strings.Join(ccFlags(Compiler{Path: "gcc"}, mode, false, false), " "); strings.Contains(got, " -g") {
			t.Errorf("%s without debug information has -g: %s", mode, got)
		}
	}
}

// TestDebugCFileFlags: the C files of a package have -g with debug information,
// and with a sanitizer -g1 only, as the C of the program has.
func TestDebugCFileFlags(t *testing.T) {
	for _, tt := range []struct {
		mode  string
		debug bool
		g     string
	}{
		{ModePlain, true, "-g"}, {ModePlain, false, ""}, {ModeRelease, true, "-g"},
		{ModeSanitize, true, "-g1"}, {ModeSanitize, false, "-g1"}, {ModeThreads, true, "-g1"},
	} {
		var got string
		for _, f := range cFileFlags(Compiler{Path: "gcc"}, tt.mode, tt.debug, false) {
			if strings.HasPrefix(f, "-g") {
				got += f
			}
		}
		if got != tt.g {
			t.Errorf("cFileFlags(%s, %v) has %q, want %q", tt.mode, tt.debug, got, tt.g)
		}
	}
}

// varsProgram is a function that has parameters, and variables in blocks.
const varsProgram = `
type Point struct{ x, y int }

func area(p Point, scale int) int {
	total := p.x * p.y
	if scale > 1 {
		extra := total * scale
		total += extra
	}
	return total
}
`

// TestDebugVars builds a program with debug information and reads the
// variables of one function back with the package of Go that reads DWARF: the
// names, the types, the blocks that hold the names of an inner block, and the
// place of each, which depends on nothing outside the function. The
// freestanding program is built on every machine.
func TestDebugVars(t *testing.T) {
	t.Run("hosted", func(t *testing.T) {
		nativeOnly(t)
		debugVars(t, "package main\n"+varsProgram+"\nfunc main() {\n\tprintln(area(Point{3, 4}, 2))\n}\n", Options{})
	})
	t.Run("freestanding", func(t *testing.T) {
		debugVars(t, freeHook+varsProgram+"\n//vare:export\nfunc kmain() int { return area(Point{3, 4}, 2) }\n", Options{Target: TargetFreestanding, Entry: "kmain"})
	})
}

// debugVars builds the program with the options, and checks what the debug
// information says of its function area.
func debugVars(t *testing.T, program string, opts Options) {
	t.Helper()
	opts.Dir = t.TempDir()
	write(t, opts.Dir, ModFile, "module mod\n")
	write(t, opts.Dir, "main.vare", program)
	opts.Debug = true
	debug, _ := cachedBuild(t, opts)
	f, err := elf.NewFile(bytes.NewReader(debug))
	if err != nil {
		t.Fatal(err)
	}
	d, err := f.DWARF()
	if err != nil {
		t.Fatal(err)
	}
	r := d.Reader()
	var tree []string
	inArea, depth := false, 0
	for {
		e, err := r.Next()
		if err != nil || e == nil {
			break
		}
		if e.Tag == 0 {
			depth--
			continue
		}
		if e.Tag == dwarf.TagSubprogram {
			inArea = e.Val(dwarf.AttrName) == "main.area"
			depth = 0
		}
		if inArea {
			name, _ := e.Val(dwarf.AttrName).(string)
			line := strings.Repeat(" ", depth) + e.Tag.String() + " " + name
			if e.Tag == dwarf.TagFormalParameter || e.Tag == dwarf.TagVariable {
				typ, err := d.Type(e.Val(dwarf.AttrType).(dwarf.Offset))
				if err != nil {
					t.Fatal(err)
				}
				line += " " + typ.String()
				if loc, ok := e.Val(dwarf.AttrLocation).([]byte); !ok || len(loc) == 0 || loc[0] != 0x91 {
					t.Errorf("%s has the place % x, want one from the frame base", name, loc)
				}
			}
			tree = append(tree, line)
		}
		if e.Children {
			depth++
		}
	}
	want := []string{
		"Subprogram main.area",
		" FormalParameter p struct main.Point",
		" FormalParameter scale int",
		" LexDwarfBlock ",
		"  Variable total int",
		"  LexDwarfBlock ",
		"   Variable extra int",
	}
	if len(tree) != len(want) {
		t.Fatalf("the function has\n%s\nwant\n%s", strings.Join(tree, "\n"), strings.Join(want, "\n"))
	}
	for i := range want {
		if tree[i] != want[i] {
			t.Errorf("entry %d is %q, want %q", i, tree[i], want[i])
		}
	}
	// Without debug information the program has none of it.
	opts.Debug = false
	plain, _ := cachedBuild(t, opts)
	if len(debugSections(t, plain)) != 0 {
		t.Error("a build without debug information has sections")
	}
}

// loadedBytes returns the bytes of the file that the segments of the program
// that are loaded (PT_LOAD) take, in the file and in memory.
func loadedBytes(t *testing.T, program []byte) [2]uint64 {
	t.Helper()
	f, err := elf.NewFile(bytes.NewReader(program))
	if err != nil {
		t.Fatal(err)
	}
	var total [2]uint64
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD {
			total[0] += p.Filesz
			total[1] += p.Memsz
		}
	}
	if total[0] == 0 {
		t.Fatal("the program has no segment that is loaded")
	}
	return total
}

// TestWrittenNames: the names that a build writes for the files of a program
// with modules and with a file of assembly, in the C, in the lowered form of the
// checked mode and in the program of a test, natively and through C: none has the
// directory of the build, and two builds in two directories write the same.
// covers native: VR-2098 VR-3265
// covers c: VR-2098 VR-2372 VR-3265
func TestWrittenNames(t *testing.T) {
	needCC(t)
	const text = "package text\n\nimport \"fmt\"\n\nfunc Log(n int) {\n\tfmt.Println(n)\n}\n"
	var built [2]map[string][]byte
	var places [2]string
	for i := range places {
		places[i] = filepath.Join(t.TempDir(), strings.Repeat("deeper/", i))
		app, mods := filepath.Join(places[i], "app"), filepath.Join(places[i], "mods")
		units := modpkg.ModuleDir(mods, "example.org/units", "v1.2.0")
		for _, dir := range []string{filepath.Join(app, "cmd"), filepath.Join(app, "text"), filepath.Join(units, "text")} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		write(t, units, ModFile, "module example.org/units\n")
		write(t, filepath.Join(units, "text"), "log.vare", text)
		hash, err := modpkg.HashDir(units)
		if err != nil {
			t.Fatal(err)
		}
		sum := modpkg.NewSum()
		sum.Add("example.org/units", "v1.2.0", hash)
		write(t, app, modpkg.SumFileName, string(sum.Format()))
		write(t, app, ModFile, "module example.org/app\n\nrequire example.org/units v1.2.0\n")
		write(t, filepath.Join(app, "text"), "log.vare", text)
		write(t, filepath.Join(app, "cmd"), "main.vare", "package main\n\nimport (\n\t\"example.org/app/text\"\n\tunits \"example.org/units/text\"\n)\n\n//vare:extern one\nfunc one() int64\n\nfunc main() {\n\ttext.Log(int(one()))\n\tunits.Log(2)\n}\n")
		write(t, filepath.Join(app, "cmd"), "one_amd64.s", "\t.global one\none:\n\tmov eax, 1\n\tret\n")
		write(t, filepath.Join(app, "cmd"), "main_test.vare", "package main\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif one() != 1 {\n\t\tt.Error(\"not one\")\n\t}\n}\n")
		built[i] = map[string][]byte{}
		for name, opts := range map[string]Options{
			"c":            {Backend: BackendC, Debug: true},
			"c-checked":    {Backend: BackendC, Checked: true},
			"c-test":       {Backend: BackendC, Test: true},
			"native":       {Backend: BackendNative, Debug: true},
			"native-check": {Backend: BackendNative, Checked: true},
			"native-test":  {Backend: BackendNative, Test: true},
		} {
			if opts.Backend == BackendNative && runtime.GOOS+"/"+runtime.GOARCH != nativeTarget {
				continue
			}
			opts.Dir, opts.Loader.ModDir = filepath.Join(app, "cmd"), mods
			if runtime.GOOS == "darwin" {
				opts.Target = "darwin/amd64" // of the assembly file, on both processors of a Mac
			}
			opts.Keep = filepath.Join(t.TempDir(), "kept")
			if opts.Checked {
				opts.Validator, opts.Version = validatorOf(t, saysShown), testVersion
			}
			built[i][name], _ = cachedBuild(t, opts)
			for file, data := range keptProject(t, opts.Keep) {
				built[i][name+"/"+file] = data
			}
		}
	}
	for name, data := range built[0] {
		if !bytes.Equal(data, built[1][name]) {
			t.Errorf("%s: the two builds write other bytes", name)
		}
		if bytes.Contains(data, []byte(places[0])) {
			t.Errorf("%s has the directory of the build", name)
		}
	}
	for name, wants := range map[string][]string{
		"c/main/cmd/main.c":                          {" \"example.org/app/cmd/main.vare\"\n"},
		"c/main/text/log.c":                          {" \"example.org/app/text/log.vare\"\n"},
		"c/deps/example.org/units/v1.2.0/text/log.c": {" \"example.org/units/text/log.vare\"\n"},
		"c/std/fmt/print.c":                          {" \"std/fmt/print.vare\"\n"},
		"c-test/main/cmd/main_test.c":                {" \"example.org/app/cmd/main_test.vare\"\n"},
		"c-checked/program.low":                      {" \"cmd/main.vare\"\n", " \"text/log.vare\"\n", " \"example.org/units/text/log.vare\"\n", " \"cmd/one_amd64.s\"\n", "written \"cmd/one_amd64.s\"\n", " \"vare.mod\"\n", " \"vare.sum\"\n"},
		"native-check/program.low":                   {" \"cmd/main.vare\"\n", " \"example.org/units/text/log.vare\"\n"},
		"native":                                     {"cmd/main.vare\x00", "example.org/units/text/log.vare\x00"},
	} {
		if strings.HasPrefix(name, "native") && built[0]["native"] == nil {
			continue
		}
		for _, want := range wants {
			if !bytes.Contains(built[0][name], []byte(want)) {
				t.Errorf("%s has no %q", name, want)
			}
		}
	}
}

// TestCProjectDebug checks the locations consumed by three independent
// tools. Faults are injected into the generated return, after mapping.
func TestCProjectDebug(t *testing.T) {
	p := sourceProject(t, "../cgen/testdata/origin")
	dir := t.TempDir()
	put(t, dir, p.Headers())
	src, _ := p.Render("main/main.c", true)
	cc, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	build := func(code string, flags ...string) (string, error) {
		t.Helper()
		write(t, dir, "example.c", code)
		cmd := hosttest.Timed(t, 40, cc, append([]string{"-std=c11", "-I.", "example.c"}, flags...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	const location = "example.org/location/main.vare:7"
	if out, err := build(strings.Replace(src, "return value;", "return missing_name;", 1), "-fsyntax-only"); err == nil || !strings.Contains(out, location) {
		t.Fatalf("diagnostic: %v\n%s", err, out)
	}
	if out, err := build(src, "-c", "-g", "-o", "example.o"); err != nil {
		t.Fatalf("debug build: %v\n%s", err, out)
	}
	t.Run("debugger", func(t *testing.T) {
		lldb, err := exec.LookPath("lldb")
		if err != nil {
			t.Skip("lldb unavailable")
		}
		cmd := hosttest.Timed(t, 40, lldb, "--no-lldbinit", "--batch", "-o", "target create example.o", "-o", "image lookup -v -f main.vare -l 7")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil || !bytes.Contains(out, []byte(location)) {
			t.Fatalf("debugger: %v\n%s", err, out)
		}
	})
	// Supply only the route records used by this unit. The compiler
	// normally links those from the runtime metadata.
	fault := "static volatile int divisor;\n" + strings.Replace(src, "return value;", "return value / divisor;", 1) + `
const runtime_FuncDesc main_main_step = {0};
const runtime_FuncDesc main_Identity__int_step = {0};
const runtime_FuncDesc main_Identity__bool_step = {0};
int main(void) {
    vr_ctx ctx = {0};
    main_main(&ctx);
    return 0;
}
`
	exe := filepath.Join(dir, "check")
	if out, err := build(fault, "-fsanitize=undefined", "-fno-sanitize-recover=all", "-o", exe); err != nil {
		t.Fatalf("sanitizer build: %v\n%s", err, out)
	}
	if out, err := hosttest.Timed(t, 15, exe).CombinedOutput(); err == nil || !bytes.Contains(out, []byte(location)) || !bytes.Contains(out, []byte("division by zero")) {
		t.Fatalf("sanitizer: %v\n%s", err, out)
	}
}
