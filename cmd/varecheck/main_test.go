package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/check/elf"
	"github.com/rm4n0s/varemara/check/testbuild"
)

func TestRun(t *testing.T) {
	good := filepath.Join("..", "..", "check", "lowered", "testdata", "everything.low")
	bad := filepath.Join(t.TempDir(), "bad.low")
	text, err := os.ReadFile(good)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, bytes.Replace(text, []byte("return (%i &^ 1)"), []byte("return (%j &^ 1)"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
		code int
		out  string
		err  string
	}{
		{"the version", []string{"-version"}, 0, "varecheck " + Version + "\n", ""},
		{"a file", []string{"-lowered", good}, 0, "6 functions, 10 tables of data, 1 entry\n", ""},
		{"a damaged file", []string{"-lowered", bad}, 2, "", bad + ": line 95: the function has no variable with the name: name j"},
		{"no such file", []string{"-lowered", bad + "x"}, 2, "", "no such file or directory"},
		{"a program that is none", []string{"-lowered", good, "-native", good}, 2, "", good + ": bad magic number"},
		{"no such program", []string{"-lowered", good, "-native", bad + "x"}, 2, "", "no such file or directory"},
		{"nothing", nil, 2, "", "give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone"},
		{"both", []string{"-version", "-lowered", good}, 2, "", "give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone"},
		{"two programs", []string{"-lowered", good, "-native", good, "-c", good}, 2, "", "give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone"},
		{"no such C file", []string{"-lowered", good, "-c", bad + "x"}, 2, "", "no such file or directory"},
		{"a C file that is none", []string{"-lowered", good, "-c", good}, 2, "", good + ": open " + good + ".units: no such file or directory"},
		{"a file without its flag", []string{"-lowered", good, good}, 2, "", "give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone"},
		{"JSON of nothing", []string{"-lowered", good, "-json"}, 2, "", "give -lowered <file>, with -native <file> or -c <file> to compare, or -version alone"},
		{"an unknown flag", []string{"-raised", good}, 2, "", "flag provided but not defined: -raised"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(c.args, &out, &errOut)
			if code != c.code || out.String() != c.out || !strings.Contains(errOut.String(), c.err) || (c.err == "") != (errOut.Len() == 0) {
				t.Errorf("exit code %d, output %q, error output %q", code, out.String(), errOut.String())
			}
		})
	}
}

// TestNative compares a program with its lowered form, and then with an
// instruction, a byte of a table and the entry changed.
func TestNative(t *testing.T) {
	testbuild.NeedNative(t)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("..", "..", "check", "native", "testdata", "straight"))
	check := func(program string) (int, []string) {
		var out, errOut bytes.Buffer
		code := run([]string{"-lowered", b.Lowered, "-native", program}, &out, &errOut)
		if errOut.Len() > 0 {
			t.Errorf("error output %q", errOut.String())
		}
		return code, strings.Split(strings.TrimSpace(out.String()), "\n")
	}
	line := func(lines []string, name string) string {
		for _, l := range lines {
			if strings.HasPrefix(l, name+": ") {
				return l
			}
		}
		return ""
	}
	last := regexp.MustCompile(`^(\d+) of (\d+) functions shown, (\d+) of (\d+) tables of data, 1 entry$`)
	code, lines := check(b.Program)
	if line(lines, "main.integers") != "" || line(lines, "taken as written") == "" || !last.MatchString(lines[len(lines)-1]) {
		t.Errorf("exit code %d:\n%s", code, strings.Join(lines, "\n"))
	}
	if code != 0 {
		t.Errorf("exit code %d", code)
	}
	// sub rax, rcx in main.integers, the one instruction of its kind, becomes
	// sub rcx, rax.
	text, err := os.ReadFile(b.Program)
	if err != nil {
		t.Fatal(err)
	}
	file, err := elf.Read(text)
	if err != nil {
		t.Fatal(err)
	}
	s := file.Symbol("main_integers")
	at := int(s.Value-s.Section.Addr+s.Section.Offset) + bytes.Index(must(s.Bytes()), []byte{0x48, 0x29, 0xc8})
	text[at+2] = 0xc1
	// Then a byte of a table, and the entry.
	s = file.Symbol("main_origin")
	text[s.Value-s.Section.Addr+s.Section.Offset] = 9
	text[24]++
	wrong := filepath.Join(t.TempDir(), "wrong")
	if err := os.WriteFile(wrong, text, 0o755); err != nil {
		t.Fatal(err)
	}
	code, lines = check(wrong)
	want := regexp.MustCompile(`^main\.integers: not shown: block 1, instruction at 0x[0-9a-f]+: returns .*, and the lowered form .*: in ` + "`return .*`" + ` \(main\.vare:\d+:2\)$`)
	if got := line(lines, "main.integers"); code != 1 || !want.MatchString(got) {
		t.Errorf("exit code %d: %q", code, got)
	}
	if got := line(lines, "main_origin"); got != "main_origin: not shown: byte 0 is 0x09, and in the lowered form 0x01" {
		t.Errorf("%q", got)
	}
	if got := line(lines, "the file"); !strings.HasPrefix(got, "the file: not shown: the program starts at 0x") {
		t.Errorf("%q", got)
	}
	// For the compiler: the same messages, and the numbers as one object.
	for _, c := range []struct {
		program  string
		code     int
		messages int
		want     string // a pattern
	}{
		{b.Program, 0, 0, `^{"version":"` + regexp.QuoteMeta(Version) + `","functions":(\d+),"functionsShown":\d+,"tables":(\d+),"tablesShown":\d+,"entries":1,"taken":\["std/runtime/start_sys_linux_amd64\.s","std/runtime/sys_sys_linux_amd64\.s"\]}$`},
		{wrong, 1, len(lines) - 3, `^{"version":"` + regexp.QuoteMeta(Version) + `","functions":(\d+),"functionsShown":\d+,"tables":(\d+),"tablesShown":\d+,"entries":1,"taken":\[.*\]}$`},
	} {
		var out, errOut bytes.Buffer
		code := run([]string{"-json", "-lowered", b.Lowered, "-native", c.program}, &out, &errOut)
		said := strings.Split(strings.TrimSpace(out.String()), "\n")
		if code != c.code || errOut.Len() > 0 || len(said) != c.messages+1 || !regexp.MustCompile(c.want).MatchString(said[len(said)-1]) {
			t.Errorf("-json: exit code %d, %q, %q", code, said, errOut.String())
		}
		if c.messages > 0 && !slices.Equal(said[:c.messages], lines[:c.messages]) {
			t.Errorf("-json has the messages %q, and without it they are %q", said[:c.messages], lines[:c.messages])
		}
	}
	lastLine := lines[len(lines)-1]
	if !regexp.MustCompile(`^\d+ of \d+ functions shown, \d+ of \d+ tables of data, 0 of 1 entry$`).MatchString(lastLine) {
		t.Errorf("%q", lastLine)
	}
}

// TestC compares the C of a program with its lowered form, and then with an
// operation and a byte of a string changed, and with something that is not in
// the subset.
func TestC(t *testing.T) {
	cc := "gcc"
	if runtime.GOOS == "darwin" {
		cc = "clang"
	}
	testbuild.NeedTools(t, cc)
	b := testbuild.Build(t, testbuild.Compiler(t), filepath.Join("..", "..", "check", "native", "testdata", "ways"), "-backend", "c", "-cc", cc)
	name := filepath.Join(b.Dir, "project.json")
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		old, now string
		code     int
		out, err string // patterns
	}{
		{"the program", "", "", 0, `^taken as written: [\w, ]+\n(\d+) of \d+ functions shown, (\d+) of \d+ tables of data, 1 entry\n$`, `^$`},
		{"an operation", "vr_div_s32(a, b)", "vr_div_s32(b, a)", 1, `(?m)^main\.divide: not shown: line \d+: writes .*, and the lowered form .* \(main\.vare:\d+:2\)$`, `^$`},
		{"a string", `"deferred"`, `"Deferred"`, 1, `(?m)^str_\d+_data: not shown: line \d+: has "Deferred" in 9 bytes, and the lowered form "deferred" and a 0$`, `^$`},
		{"an operator", "vr_div_s32(a, b)", "a / b", 2, `^$`, `^varecheck: .*project\.json: line \d+: expected ";": found /\n$`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.old != "" {
				changeProject(t, name, raw, c.old, c.now)
			}
			var out, errOut bytes.Buffer
			code := run([]string{"-lowered", b.Lowered, "-c", name}, &out, &errOut)
			if code != c.code || !regexp.MustCompile(c.out).MatchString(out.String()) || !regexp.MustCompile(c.err).MatchString(errOut.String()) {
				t.Errorf("exit code %d, output %q, error output %q", code, out.String(), errOut.String())
			}
		})
	}
}

func must(b []byte, _ bool) []byte { return b }

// changeProject re-signs the altered file in the inventory so the validator
// must reject its contents even when the file hash is consistent.
func changeProject(t *testing.T, name string, raw []byte, old, now string) {
	t.Helper()
	var inv struct {
		Version         int
		Lowered, Layout string
		Names           []string
		Files           []struct {
			Path, Sum string
			Flags     []string
		}
	}
	if err := json.Unmarshal(raw, &inv); err != nil {
		t.Fatal(err)
	}
	write := func(file string, b []byte) {
		if err := os.WriteFile(file, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for i, u := range inv.Files {
		f := filepath.Join(filepath.Dir(name), u.Path)
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte(old)) {
			continue
		}
		changed := bytes.Replace(data, []byte(old), []byte(now), 1)
		inv.Files[i].Sum = fmt.Sprintf("%x", sha256.Sum256(changed))
		updated, err := json.Marshal(inv)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { write(f, data); write(name, raw) })
		write(f, changed)
		write(name, updated)
		return
	}
	t.Fatalf("the C has no %q", old)
}
