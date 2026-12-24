package testbuild

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Objdump returns the instructions of the file by their addresses, as objdump
// reads them, in the syntax of the shapes document. What Rewrite does not know
// is left as objdump writes it.
func Objdump(t testing.TB, file string, args ...string) map[uint64]string {
	t.Helper()
	out, err := exec.Command("objdump", append(args, "-d", "-w", "-M", "intel", "--no-show-raw-insn", file)...).Output()
	if err != nil {
		t.Fatalf("objdump: %v", err)
	}
	list := map[uint64]string{}
	for line := range strings.Lines(string(out)) {
		at, text, found := strings.Cut(strings.TrimSpace(line), ":\t")
		if !found {
			continue
		}
		addr, err := strconv.ParseUint(at, 16, 64)
		if err != nil {
			t.Fatalf("objdump: %q: %v", line, err)
		}
		list[addr] = Rewrite(text)
	}
	return list
}

// ObjdumpCode is Objdump for code without a file around it, which starts at the
// address 0. In an object file with two sections of one name, objdump takes the
// symbols of the one for those of the other.
func ObjdumpCode(t testing.TB, code []byte) map[uint64]string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "code")
	if err := os.WriteFile(file, code, 0o644); err != nil {
		t.Fatal(err)
	}
	return Objdump(t, file, "-D", "-b", "binary", "-m", "i386:x86-64")
}

// Rewrite takes out of a line of objdump what is only a way of writing: the
// words for the sizes, the spaces, numbers in hexadecimal and without a sign,
// the name behind an address, and movabs for a mov with a long number.
func Rewrite(text string) string {
	text, comment, _ := strings.Cut(text, "#")
	if i := strings.Index(text, " <"); i >= 0 {
		text = text[:i]
	}
	text = strings.Join(strings.Fields(text), " ")
	switch text {
	case "rep movs BYTE PTR es:[rdi],BYTE PTR ds:[rsi]", "rep movs BYTE PTR [rdi],BYTE PTR [rsi]":
		return "rep movsb"
	case "rep stos BYTE PTR es:[rdi],al", "rep stos BYTE PTR [rdi],al":
		return "rep stosb"
	}
	prefix := ""
	if rest, ok := strings.CutPrefix(text, "lock "); ok {
		prefix, text = "lock ", rest
	}
	// The byte 40 to 4f in front has a bit that is of no use.
	if first, rest, _ := strings.Cut(text, " "); strings.HasPrefix(first, "rex") {
		text = rest
	}
	name, rest, found := strings.Cut(text, " ")
	if !found {
		return prefix + text
	}
	if name == "movabs" {
		name = "mov"
	}
	args := strings.Split(rest, ",")
	for i, a := range args {
		if strings.HasPrefix(name, "j") || name == "call" {
			if n, err := strconv.ParseUint(strings.TrimPrefix(a, "0x"), 16, 64); err == nil {
				args[i] = "0x" + strconv.FormatUint(n, 16)
				continue
			}
		}
		size := ""
		for _, s := range []string{"BYTE", "WORD", "DWORD", "QWORD"} {
			if r, ok := strings.CutPrefix(a, s+" PTR "); ok {
				size, a = strings.ToLower(s)+" ", r
			}
		}
		if strings.HasPrefix(a, "[rip") {
			to, _, _ := strings.Cut(strings.TrimSpace(comment), " ")
			args[i] = size + "[rel 0x" + strings.TrimPrefix(to, "0x") + "]"
			continue
		}
		if strings.HasPrefix(a, "[") {
			a = strings.Trim(a, "[]")
			for _, sign := range []string{"+", "-"} {
				if base, off, ok := strings.Cut(a, sign); ok {
					a = base + " " + sign + " " + Number(off)
				}
			}
			args[i] = size + "[" + a + "]"
			continue
		}
		args[i] = size + Number(a)
	}
	return prefix + name + " " + strings.Join(args, ", ")
}

// Number writes a number as a decimal one with a sign, and leaves everything
// else as it is.
func Number(s string) string {
	n, err := strconv.ParseUint(s, 0, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(int64(n), 10)
}
