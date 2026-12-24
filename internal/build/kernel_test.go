package build

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// kernelStructs are the structs of the Linux layer that the kernel reads or
// writes, with the struct of C that each one is and the name that each of its
// fields has there.
var kernelStructs = []struct {
	name, c string
	fields  string // "field=c_field", in the order of the struct
}{
	{"timespec", "struct timespec", "sec=tv_sec nsec=tv_nsec"},
	{"statxTime", "struct statx_timestamp", "sec=tv_sec nsec=tv_nsec"},
	{"statx", "struct statx", "mask=stx_mask blksize=stx_blksize attributes=stx_attributes nlink=stx_nlink uid=stx_uid gid=stx_gid mode=stx_mode " +
		"ino=stx_ino size=stx_size blocks=stx_blocks attributesMask=stx_attributes_mask atime=stx_atime btime=stx_btime ctime=stx_ctime mtime=stx_mtime " +
		"rdevMajor=stx_rdev_major rdevMinor=stx_rdev_minor devMajor=stx_dev_major devMinor=stx_dev_minor"},
}

// kernelConsts are the numbers of the layer whose names in C do not follow
// from their names there.
var kernelConsts = map[string]string{
	"protRW":            "PROT_READ | PROT_WRITE",
	"mapPrivAnon":       "MAP_PRIVATE | MAP_ANONYMOUS",
	"mremapMayMove":     "MREMAP_MAYMOVE",
	"futexWaitPrivate":  "FUTEX_WAIT_PRIVATE",
	"futexWakePrivate":  "FUTEX_WAKE_PRIVATE",
	"clockRealtime":     "CLOCK_REALTIME",
	"clockMonotonic":    "CLOCK_MONOTONIC",
	"atFdCwd":           "AT_FDCWD",
	"atSymlinkNoFollow": "AT_SYMLINK_NOFOLLOW",
	"atEmptyPath":       "AT_EMPTY_PATH",
	"statxBasicStats":   "STATX_BASIC_STATS",
}

// syscallName returns the name in C of the number of a system call:
// "SYS_clock_gettime" for "sysClockGettime".
func syscallName(name string) string {
	var b strings.Builder
	b.WriteString("SYS")
	for _, r := range strings.TrimPrefix(name, "sys") {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// TestKernelNumbers compares what the layer of Linux (SPEC §16.6) knows of the
// kernel with the headers of C: the numbers of the system calls, of the
// errors, of the flags, and the size of each struct with the place of each
// field. Another system has no such headers: there the test ends when it has
// found every name in the layer.
func TestKernelNumbers(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "main.vare", "package main\n\nimport (\n\t\"os\"\n\t\"time\"\n)\n\nfunc main() {\n\tinfo, err := os.Stat(\".\")\n\tprintln(info.Size(), err == nil, time.Now().Unix())\n}\n")
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{Layer: LayerLinux}).LoadProgram(dir, set, &diags)
	if err != nil {
		t.Fatal(err)
	}
	if diags.Len() > 0 {
		t.Fatalf("diagnostics:\n%s", diagnostics(t, set, &diags))
	}
	var scope *types.Scope
	var list []lower.Package
	for _, p := range pkgs {
		list = append(list, lower.Package{Path: p.Path, Result: p.Result})
		if p.Path == lower.RuntimePath {
			scope = p.Result.Pkg.Scope()
		}
	}

	// What the layer says, and the same in C.
	want := map[string]string{}
	var body strings.Builder
	add := func(name, value, c string) {
		want[name] = value
		fmt.Fprintf(&body, "\tprintf(\"%s %%lld\\n\", (long long)(%s));\n", name, c)
	}
	calls, errnos := 0, 0
	for _, name := range scope.Names() {
		c, ok := scope.Lookup(name).(*types.Const)
		if !ok {
			continue
		}
		inC := kernelConsts[name]
		switch {
		case inC != "":
		case strings.HasPrefix(name, "sys"):
			inC = syscallName(name)
			calls++
		case name[0] == 'E' && name == strings.ToUpper(name):
			inC = name
			errnos++
		case strings.HasPrefix(name, "O_"):
			inC = name
		default:
			continue
		}
		add(name, c.Val().ExactString(), inC)
	}
	if calls < 20 || errnos < 10 {
		t.Errorf("%d system calls and %d errors: the test does not find them", calls, errnos)
	}
	for name := range kernelConsts {
		if want[name] == "" {
			t.Errorf("the layer has no constant %s", name)
		}
	}
	prog, err := lower.Lower(list, set, &diags, lower.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range kernelStructs {
		var layout *lower.Struct
		for _, st := range prog.Types {
			if st.Name == lower.RuntimePath+"_"+s.name {
				layout = st
			}
		}
		if layout == nil {
			t.Errorf("the program has no struct %s", s.name)
			continue
		}
		add("sizeof:"+s.name, fmt.Sprint(lower.Sizeof(layout)), "sizeof("+s.c+")")
		for _, pair := range strings.Fields(s.fields) {
			field, inC, _ := strings.Cut(pair, "=")
			at := -1
			for i, f := range layout.Fields {
				if f.Name == field {
					at = i
				}
			}
			if at < 0 {
				t.Errorf("%s has no field %s", s.name, field)
				continue
			}
			add(s.name+"."+field, fmt.Sprint(lower.Offsetof(layout, at)), "offsetof("+s.c+", "+inC+")")
		}
	}

	if t.Failed() {
		return
	}
	hosttest.LinuxAMD64(t, "the layer, whose names were found and whose numbers are compared with the headers of the system,")
	cc, err := FindCC("")
	if err != nil {
		t.Skip("no C compiler is installed: gcc or clang is needed to read the headers")
	}
	src := write(t, dir, "numbers.c", "#define _GNU_SOURCE\n#include <errno.h>\n#include <stddef.h>\n#include <stdio.h>\n#include <time.h>\n#include <sys/mman.h>\n#include <sys/syscall.h>\n"+
		"#include <linux/fcntl.h>\n#include <linux/futex.h>\n#include <linux/stat.h>\n\nint main(void) {\n"+body.String()+"\treturn 0;\n}\n")
	program := filepath.Join(dir, "numbers")
	if out, err := exec.Command(cc, "-o", program, src).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := hosttest.Timed(t, 20, program).Output()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		name, value, _ := strings.Cut(line, " ")
		got[name] = value
	}
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if got[name] != want[name] {
			t.Errorf("%s is %s in the layer and %s in C", name, want[name], got[name])
		}
	}
}
