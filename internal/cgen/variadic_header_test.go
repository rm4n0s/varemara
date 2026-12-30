package cgen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// variadicHeaders are the headers of the functions of the table variadic, on
// the systems that have them.
var variadicHeaders = []string{
	"fcntl.h", "unistd.h", "stdio.h", "stdlib.h", "wchar.h", "monetary.h", "semaphore.h", "mqueue.h", "signal.h", "syslog.h", "ucontext.h",
	"ulimit.h", "err.h", "sys/ioctl.h", "sys/mman.h", "sys/prctl.h", "sys/sem.h", "sys/shm.h", "sys/msg.h", "sys/stat.h", "sys/socket.h",
}

// notInTable matches the functions of macOS with a "..." that the table leaves
// out: the ones with a name that a program may give to its own function, the ones
// that take a locale, and the ones that Apple keeps to itself.
var notInTable = regexp.MustCompile(`^(err|errc|errx|warn|warnc|warnx|(sem|shm|msg)sys|_.*|.*_l|.*_np)$`)

// declaration matches a function in the dump of clang: its name and its type.
var declaration = regexp.MustCompile(`(?m)^.*-FunctionDecl .* (\w+) '([^']*)'`)

// TestVariadicHeaders compares the table of the functions of C that have a
// "..." with the headers of the machine of the test: it begins where they say,
// and on a Mac, where a call without it goes wrong, the table has all of them
// but the ones of notInTable (SPEC §14.1).
func TestVariadicHeaders(t *testing.T) {
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang, which lists the declarations of a header, is not installed")
	}
	var src strings.Builder
	for _, name := range variadicHeaders {
		src.WriteString("#if __has_include(<" + name + ">)\n#include <" + name + ">\n#endif\n")
	}
	path := filepath.Join(t.TempDir(), "a.c")
	if err := os.WriteFile(path, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(clang, "-D_GNU_SOURCE", "-D_DARWIN_C_SOURCE", "-D_XOPEN_SOURCE=700", "-w", "-fsyntax-only", "-Xclang", "-ast-dump", path)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	dump, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}

	found := map[string]bool{}
	for _, m := range declaration.FindAllStringSubmatch(string(dump), -1) {
		name, typ := m[1], m[2]
		if !strings.HasSuffix(typ, ", ...)") || found[name] {
			continue
		}
		found[name] = true
		// No function with a "..." has a parameter whose type has a comma.
		fixed := strings.Count(typ, ",")
		switch said, known := variadic[name]; {
		case known && said != fixed:
			t.Errorf("%s has its ... behind %d parameters in the table, and behind %d in the header: %s", name, said, fixed, typ)
		case !known && runtime.GOOS == "darwin" && !notInTable.MatchString(name):
			t.Errorf("%s has a ... behind %d parameters, and the table does not know it: %s", name, fixed, typ)
		}
	}
	sure := []string{"open", "openat", "fcntl", "ioctl", "printf", "sem_open", "swprintf"}
	if runtime.GOOS == "darwin" {
		sure = append(sure, "shm_open")
	}
	for _, name := range sure {
		if !found[name] {
			t.Errorf("no declaration of %s with a ... in the headers: the test reads the dump wrongly", name)
		}
	}
}
