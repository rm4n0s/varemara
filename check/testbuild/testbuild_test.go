package testbuild

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// A recorder is a test whose end is looked at: what it said when it failed or was
// skipped.
type recorder struct {
	testing.TB
	dir    string
	said   string
	helped bool
}

func (r *recorder) Helper()         { r.helped = true }
func (r *recorder) TempDir() string { return r.dir }
func (r *recorder) Fatal(args ...any) {
	r.said = "fatal: " + fmt.Sprint(args...)
	runtime.Goexit()
}
func (r *recorder) Fatalf(format string, args ...any) {
	r.said = "fatal: " + fmt.Sprintf(format, args...)
	runtime.Goexit()
}
func (r *recorder) Skip(args ...any) {
	r.said = "skip: " + fmt.Sprint(args...)
	runtime.Goexit()
}
func (r *recorder) Skipf(format string, args ...any) {
	r.said = "skip: " + fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// record runs a part of a test and returns what it said at its end, or "".
func record(t *testing.T, f func(t testing.TB)) string {
	t.Helper()
	r := &recorder{dir: t.TempDir()}
	done := make(chan bool)
	go func() {
		defer close(done)
		f(r)
	}()
	<-done
	if !r.helped {
		t.Error("a failure names a line of the helper")
	}
	return r.said
}

func write(t *testing.T, name, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// TestRoot looks for the directory with the go.mod from here and from below, and
// where there is none.
func TestRoot(t *testing.T) {
	root := Root(t)
	for _, name := range []string{"go.mod", "check/testbuild/testbuild.go"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Error(err)
		}
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a", "go.mod"), "module a\n", 0o644)
	write(t, filepath.Join(dir, "a", "b", "c", "x"), "", 0o644)
	want, err := filepath.EvalSymlinks(filepath.Join(dir, "a"))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(want, "b", "c"))
	if got := Root(t); got != want {
		t.Errorf("the directory above is %s, want %s", got, want)
	}
	t.Chdir(string(filepath.Separator))
	if said := record(t, func(t testing.TB) { Root(t) }); said != "fatal: no directory above the test has a go.mod" {
		t.Errorf("%q", said)
	}
	gone := filepath.Join(want, "gone")
	write(t, filepath.Join(gone, "x"), "", 0o644)
	t.Chdir(gone)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}
	why := "no such file or directory"
	if _, err := os.Getwd(); err == nil {
		// macOS still names a directory that was removed, but not one that the user
		// may not read.
		locked := filepath.Join(want, "locked")
		if err := os.Mkdir(locked, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(locked, 0o755); err != nil { // so that it can be removed
				t.Error(err)
			}
		})
		t.Chdir(locked)
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Getwd(); err == nil {
			t.Skip("the system names a directory that was removed, and this user may read every directory")
		}
		why = "permission denied"
	}
	if said := record(t, func(t testing.TB) { Root(t) }); !strings.HasPrefix(said, "fatal: ") || !strings.HasSuffix(said, why) {
		t.Errorf("%q", said)
	}
}

// TestNeeds asks for programs that are there and for one that is not.
func TestNeeds(t *testing.T) {
	for _, c := range []struct {
		names []string
		said  string
	}{
		{nil, ""},
		{[]string{"go"}, ""},
		{[]string{"go", "no-such-program"}, "skip: no-such-program is not installed"},
		{[]string{"no-such-program", "go"}, "skip: no-such-program is not installed"},
	} {
		if said := record(t, func(t testing.TB) { NeedTools(t, c.names...) }); said != c.said {
			t.Errorf("%q: %q", c.names, said)
		}
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "gcc"), "#!/bin/sh\necho Apple clang version 21.0.0\n", 0o755)
	t.Run("another program of that name", func(t *testing.T) {
		t.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
		if said := record(t, func(t testing.TB) { NeedTools(t, "gcc") }); said != "skip: the command gcc of this machine is the one of LLVM, and the one of GNU is not installed" {
			t.Errorf("%q", said)
		}
	})
	want := "skip: the native backend writes programs for linux/amd64 alone"
	if runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		want = ""
	}
	if said := record(t, func(t testing.TB) { NeedNative(t) }); said != want {
		t.Errorf("%q", said)
	}
}

// TestPrograms lists the test programs, each once, and without the library for a page.
func TestPrograms(t *testing.T) {
	list := Programs(t)
	for _, name := range []string{"testdata/run/3.5-wrap", "examples/kernel", "examples/closures"} {
		if !slices.Contains(list, filepath.Join(Root(t), name)) {
			t.Errorf("%s is not among the programs", name)
		}
	}
	for _, library := range []string{"web", "applib"} {
		if slices.Contains(list, filepath.Join(Root(t), "examples", library)) {
			t.Errorf("examples/%s is a library, not a standalone program", library)
		}
	}
	sorted := slices.Sorted(slices.Values(list))
	if len(slices.Compact(sorted)) != len(list) {
		t.Error("a program is listed twice")
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module a\n", 0o644)
	t.Chdir(dir)
	if said := record(t, func(t testing.TB) { Programs(t) }); said != "fatal: there are no test programs" {
		t.Errorf("%q", said)
	}
	dir = filepath.Join(dir, "a[")
	write(t, filepath.Join(dir, "go.mod"), "module a\n", 0o644)
	t.Chdir(dir)
	if said := record(t, func(t testing.TB) { Programs(t) }); said != "fatal: syntax error in pattern" {
		t.Errorf("%q", said)
	}
}

// TestFlags reads the flags of a program, and skips one that the checked mode or
// the native backend does not have.
func TestFlags(t *testing.T) {
	for _, c := range []struct {
		name   string
		files  map[string]string
		native bool
		flags  string
		said   string
	}{
		{"plain", nil, true, "", ""},
		{"flags", map[string]string{"flags": "-no-simd  -strict-c\n"}, true, "-no-simd -strict-c", ""},
		{"no-native", map[string]string{"skip-native": ""}, true, "", "skip: the program has a file skip-native"},
		{"no-native", map[string]string{"skip-native": "", "flags": "-x"}, false, "-x", ""},
		{"cpu", map[string]string{"flags": "-x -cpu=v3"}, false, "", "skip: the program is built with -cpu=v3, which the checked mode does not have"},
		{"layer", map[string]string{"flags": "-layer os"}, true, "", "skip: the program is built with -layer, which the checked mode does not have"},
		{"kernel", map[string]string{"flags": "-x", "run.sh": ""}, true, "-x -target freestanding/amd64", ""},
	} {
		dir := filepath.Join(t.TempDir(), c.name)
		write(t, filepath.Join(dir, "main.vare"), "", 0o644)
		for name, text := range c.files {
			write(t, filepath.Join(dir, name), text, 0o644)
		}
		var flags []string
		said := record(t, func(t testing.TB) { flags = Flags(t, dir, c.native) })
		if got := strings.Join(flags, " "); got != c.flags || said != c.said {
			t.Errorf("%s: %q, and the flags are %q", c.name, said, got)
		}
	}
}

// TestBuild builds with a script in place of the compiler, which writes down how
// it was called.
func TestBuild(t *testing.T) {
	NeedTools(t, "sh", "timeout")
	dir := t.TempDir()
	compiler := filepath.Join(dir, "compiler")
	write(t, compiler, `#!/bin/sh
echo "$@" >`+dir+`/called
if [ "$3" = -bad ]; then echo no; exit 3; fi
keep=$(echo "$@" | sed 's/.*-keep \([^ ]*\) .*/\1/')
if [ "$3" = -object ]; then : >"$keep/program.o"; fi
`, 0o755)
	for _, c := range []struct {
		flags  []string
		native string
	}{{nil, "program"}, {[]string{"-x"}, "program"}, {[]string{"-object", "-y"}, "program.o"}} {
		b := Build(t, compiler, "source", c.flags...)
		text, err := os.ReadFile(filepath.Join(dir, "called"))
		if err != nil {
			t.Fatal(err)
		}
		want := strings.Join(append(append([]string{"build", "-checked"}, c.flags...), "-keep", b.Dir, "-o", b.Dir+"/program", "source"), " ")
		if got := strings.TrimSpace(string(text)); got != want {
			t.Errorf("the compiler was called with %q, want %q", got, want)
		}
		if b.Lowered != b.Dir+"/program.low" || b.Program != b.Dir+"/program" || b.Native != b.Dir+"/"+c.native {
			t.Errorf("%q: the files are %+v", c.flags, b)
		}
	}
	if said := record(t, func(t testing.TB) { Build(t, compiler, "source", "-bad") }); said != "fatal: build: exit status 3\nno\n" {
		t.Errorf("%q", said)
	}
}

// TestCompiler builds the compiler, and asks what lies beside it for its version
// and for a result: everything is shown.
func TestCompiler(t *testing.T) {
	if testing.Short() {
		t.Skip("it builds the compiler")
	}
	compiler := Compiler(t)
	version, err := exec.Command(compiler, "version").Output()
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(version), "\n")
	first = strings.TrimPrefix(first, "varemara ")
	check := filepath.Join(filepath.Dir(compiler), "varecheck")
	for _, c := range []struct{ args, out string }{
		{"-version", "varecheck " + first + "\n"},
		{"-json", `{"version":"` + first + `","taken":[]}` + "\n"},
	} {
		out, err := exec.Command(check, c.args).Output()
		if err != nil || string(out) != c.out {
			t.Errorf("%s: %q, %v", c.args, out, err)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if said := record(t, func(t testing.TB) { Compiler(t) }); !strings.HasPrefix(said, "fatal: go build of the compiler: ") {
		t.Errorf("%q", said)
	}
}

// TestCompilerCalls builds the compiler with a script in place of go.
func TestCompilerCalls(t *testing.T) {
	NeedTools(t, "sh", "dirname", "rm", "touch")
	dir := t.TempDir()
	there := filepath.Join(dir, "there")
	write(t, there, "", 0o644)
	t.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
	const build = `if [ "$1" = build ]; then `
	for _, c := range []struct{ name, script, said string }{
		{"all is well", build + `touch "$3"; else echo ` + there + `; fi`, ""},
		{"no build", build + `echo no; exit 3; fi`, "fatal: go build of the compiler: exit status 3\nno\n"},
		{"no directory", build + `rm -r "$(dirname "$3")"; fi`, "fatal: open DIR/varecheck: no such file or directory"},
		{"no list", build + `exit 0; fi; exit 4`, "fatal: go list of the compiler: exit status 4"},
		{"a file that is not there", build + `exit 0; fi; echo ` + there + ` /no/such/file`, "fatal: stat /no/such/file: no such file or directory"},
	} {
		write(t, filepath.Join(dir, "go"), "#!/bin/sh\n"+c.script+"\n", 0o755)
		var path string
		said := record(t, func(tb testing.TB) {
			defer func() { path = tb.TempDir() + "\n" + path }()
			path = Compiler(tb)
		})
		where, path, _ := strings.Cut(path, "\n")
		if got := strings.ReplaceAll(said, where, "DIR"); got != c.said {
			t.Errorf("%s: %q", c.name, got)
		}
		if said != "" {
			continue
		}
		if want := filepath.Join(where, "varemara"); path != want {
			t.Errorf("the compiler is %q, want %q", path, want)
		}
		if out, err := exec.Command(filepath.Join(where, "varecheck"), "-version").Output(); err != nil || string(out) != "varecheck \n" {
			t.Errorf("the validator beside it: %q, %v", out, err)
		}
	}
}

// TestRewrite gives lines as objdump writes them.
func TestRewrite(t *testing.T) {
	for _, c := range []struct{ line, want string }{
		{"ret", "ret"},
		{" <main_f>", ""},
		{"push   rbp", "push rbp"},
		{"mov    rbp,rsp", "mov rbp, rsp"},
		{"mov    QWORD PTR [rbp-0x8],rdi", "mov qword [rbp - 8], rdi"},
		{"mov    eax,DWORD PTR [rsp+0x10]", "mov eax, dword [rsp + 16]"},
		{"movzx  eax,BYTE PTR [rax]", "movzx eax, byte [rax]"},
		{"mov    WORD PTR [r8],0x1234", "mov word [r8], 4660"},
		{"movabs rax,0xffffffffffffffff", "mov rax, -1"},
		{"add    rax,0xfffffffffffffff8", "add rax, -8"},
		{"lea    rax,[rip+0x10]        # 0x401017 <main_x>", "lea rax, [rel 0x401017]"},
		{"lea    rax,[rip+0x10]        # 401017 <main_x>", "lea rax, [rel 0x401017]"},
		{"mov    ecx,DWORD PTR [rip+0x0]        # 7 <f+0x7>", "mov ecx, dword [rel 0x7]"},
		{"call   401000 <main_f>", "call 0x401000"},
		{"call   rax", "call rax"},
		{"jne    0x00000010", "jne 0x10"},
		{"jmp    ffffffffffffff80 <f>", "jmp 0xffffffffffffff80"},
		{"rep movs BYTE PTR es:[rdi],BYTE PTR ds:[rsi]", "rep movsb"},
		{"rep movs BYTE PTR [rdi],BYTE PTR [rsi]", "rep movsb"},
		{"rep stos BYTE PTR es:[rdi],al", "rep stosb"},
		{"rep stos BYTE PTR [rdi],al", "rep stosb"},
		{"lock cmpxchg QWORD PTR [rdx],rcx", "lock cmpxchg qword [rdx], rcx"},
		{"rex.W push rbp", "push rbp"},
		{"rex push rbp", "push rbp"},
		{"rex.W ret", "ret"},
		{"lock rex.R xadd DWORD PTR [r8-0x80],eax", "lock xadd dword [r8 - 128], eax"},
		{"shl    rax,1", "shl rax, 1"},
		{"mulsd  xmm0,xmm1", "mulsd xmm0, xmm1"},
	} {
		if got := Rewrite(c.line); got != c.want {
			t.Errorf("%q becomes %q, want %q", c.line, got, c.want)
		}
	}
	for _, c := range []struct{ number, want string }{
		{"0", "0"}, {"0x7fffffffffffffff", "9223372036854775807"}, {"0x8000000000000000", "-9223372036854775808"},
		{"18446744073709551615", "-1"}, {"18446744073709551616", "18446744073709551616"}, {"-1", "-1"}, {"al", "al"}, {"", ""},
	} {
		if got := Number(c.number); got != c.want {
			t.Errorf("the number %q becomes %q, want %q", c.number, got, c.want)
		}
	}
}

// TestObjdump lists the instructions of some bytes by their places.
func TestObjdump(t *testing.T) {
	NeedTools(t, "objdump")
	got := ObjdumpCode(t, []byte{0x55, 0x48, 0x89, 0xe5, 0xe8, 0xf7, 0xff, 0xff, 0xff, 0xc3})
	want := map[uint64]string{0: "push rbp", 1: "mov rbp, rsp", 4: "call 0x0", 9: "ret"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%v, want %v", got, want)
	}
	if said := record(t, func(t testing.TB) { Objdump(t, filepath.Join("no", "such", "file")) }); !strings.HasPrefix(said, "fatal: objdump: exit status ") {
		t.Errorf("%q", said)
	}
	said := record(t, func(t testing.TB) {
		if err := os.RemoveAll(t.TempDir()); err == nil {
			ObjdumpCode(t, nil)
		}
	})
	if !strings.HasPrefix(said, "fatal: open ") {
		t.Errorf("%q", said)
	}
}

// TestObjdumpCalls reads what a script in place of objdump writes.
func TestObjdumpCalls(t *testing.T) {
	NeedTools(t, "sh", "cat")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "objdump"), "#!/bin/sh\necho \"$@\" >'"+dir+"/called'\ncat '"+dir+"/list'\n", 0o755)
	t.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
	for _, c := range []struct{ name, list, want, said string }{
		{"a head, and two lines", "file: elf64\n\n 10:\tret\nffffffffffffff80:\tleave\n", "map[16:ret 18446744073709551488:leave]", ""},
		{"no address", "zz:\tret\n", "map[]", "fatal: objdump: \"zz:\\tret\\n\": strconv.ParseUint: parsing \"zz\": invalid syntax"},
	} {
		write(t, filepath.Join(dir, "list"), c.list, 0o644)
		var got map[uint64]string
		said := record(t, func(t testing.TB) { got = Objdump(t, "file", "-x") })
		if fmt.Sprint(got) != c.want || said != c.said {
			t.Errorf("%s: %v, %q", c.name, got, said)
		}
		if text, err := os.ReadFile(filepath.Join(dir, "called")); err != nil || string(text) != "-x -d -w -M intel --no-show-raw-insn file\n" {
			t.Errorf("objdump was called with %q, %v", text, err)
		}
	}
}
