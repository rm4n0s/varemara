package docs

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// compiled are the first bytes of the files that a compiler or a linker writes.
var compiled = map[string]string{
	"\x7fELF":          "a program or an object file (ELF)",
	"MZ":               "a program of Windows",
	"\xcf\xfa\xed\xfe": "a program or an object file (Mach-O)",
	"\xca\xfe\xba\xbe": "a program of several processors (Mach-O)",
	"!<arch>\n":        "a library (ar)",
	"\x00asm":          "a program (WebAssembly)",
}

// compiledKind says what a file that starts with these bytes is, or "" when no
// compiler wrote it.
func compiledKind(head []byte) string {
	for magic, kind := range compiled {
		if bytes.HasPrefix(head, []byte(magic)) {
			return kind
		}
	}
	return ""
}

// TestNoPrograms: git has no compiled program, object file or library, but for the
// golden files under a testdata (CLAUDE.md, "Don't"). A test or a proof that leaves
// one in the tree is seen here before it is in a release.
func TestNoPrograms(t *testing.T) {
	out, err := exec.Command("git", "-C", "..", "ls-files", "-z").Output()
	if err != nil {
		t.Skipf("the tree is no git repository: %v", err)
	}
	files := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	if len(files) < 1000 {
		t.Fatalf("git names %d files", len(files))
	}
	for _, name := range files {
		if strings.Contains("/"+name, "/testdata/") {
			continue
		}
		file, err := os.Open(filepath.Join("..", name))
		if os.IsNotExist(err) {
			continue // taken away, and not committed yet
		}
		if err != nil {
			t.Fatal(err)
		}
		head := make([]byte, 8)
		n, err := io.ReadFull(file, head)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			t.Errorf("%s: %v", name, err)
		}
		if err := file.Close(); err != nil {
			t.Error(err)
		}
		if kind := compiledKind(head[:n]); kind != "" {
			t.Errorf("%s is %s, and git has it: git rm it", name, kind)
		}
	}
}

func TestCompiledKind(t *testing.T) {
	for head, want := range map[string]bool{
		"\x7fELF\x02\x01\x01\x00": true, "MZ\x90\x00": true, "\xcf\xfa\xed\xfe\x0c\x00\x00\x01": true, "!<arch>\n": true, "\x00asm\x01\x00\x00\x00": true,
		"": false, "\x7f": false, "package ": false, "#!/bin/s": false, "\x89PNG\r\n\x1a\n": false,
	} {
		if got := compiledKind([]byte(head)) != ""; got != want {
			t.Errorf("%q: %v, want %v", head, got, want)
		}
	}
}
