package cgen

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/ast"
	"github.com/rm4n0s/varemara/internal/parser"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/token"
)

// numberHeaders are the headers of macOS with the numbers and the structs that
// the runtime gives to its functions, besides systemHeaders.
var numberHeaders = []string{"dirent.h", "net/if.h", "netdb.h", "netinet/in.h", "netinet/tcp.h", "stddef.h", "sys/attr.h", "sys/event.h", "sys/un.h"}

// nameInC matches a constant that has the name of a macro of C.
var nameInC = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)

// numbersInC says what the other constants of the runtime are in C, for those
// that a function of the system is given.
var numbersInC = map[string]string{
	"atEaccess":          "AT_EACCESS",
	"atFdCwd":            "AT_FDCWD",
	"atRemoveDir":        "AT_REMOVEDIR",
	"atSymlinkNoFollow":  "AT_SYMLINK_NOFOLLOW",
	"attrBitMapCount":    "ATTR_BIT_MAP_COUNT",
	"attrError":          "ATTR_CMN_ERROR",
	"attrFileID":         "ATTR_CMN_FILEID",
	"attrName":           "ATTR_CMN_NAME",
	"attrReturned":       "ATTR_CMN_RETURNED_ATTRS",
	"attrType":           "ATTR_CMN_OBJTYPE",
	"clockMonotonic":     "CLOCK_MONOTONIC_RAW", // the other one counts microseconds
	"clockRealtime":      "CLOCK_REALTIME",
	"clockThreadCPUTime": "CLOCK_THREAD_CPUTIME_ID",
	"itimerProf":         "ITIMER_PROF",
	"mapPrivAnon":        "MAP_PRIVATE | MAP_ANON",
	"msgNosignal":        "MSG_NOSIGNAL",
	"protRW":             "PROT_READ | PROT_WRITE",
	"saRestart":          "SA_RESTART",
	"saSiginfo":          "SA_SIGINFO",
	"scPageSize":         "_SC_PAGESIZE",
	"sigBlock":           "SIG_BLOCK",
	"sigDfl":             "SIG_DFL",
	"sigIgn":             "SIG_IGN",
	"sigSetmask":         "SIG_SETMASK",
	"sigUnblock":         "SIG_UNBLOCK",
	"waitExited":         "WEXITED",
	"waitNowait":         "WNOWAIT",
	"waitPid":            "P_PID",
	"accessExecute":      "X_OK",
	"TCP_KEEPIDLE":       "TCP_KEEPALIVE", // the same option by another name
}

// notInC are the constants of the runtime with the name of a macro of Linux that
// macOS does not have: the layer for it does without what they say, and gives them
// a number that changes nothing (std/runtime/consts_darwin.vare).
var notInC = []string{"MSG_CMSG_CLOEXEC", "POLLRDHUP"}

// msgNosignal is 0 on purpose: MSG_NOSIGNAL is in the headers, and no header says
// since which macOS (SO_NOSIGPIPE is there instead).
var otherOnPurpose = map[string]string{"msgNosignal": "524288"}

// A systemStruct is a struct of the runtime that a function of the system reads
// or fills in: its name in C, and where its fields are there.
type systemStruct struct {
	name, inC string
	fields    [][2]string
}

// systemStructs are those structs.
var systemStructs = []systemStruct{
	{"Addrinfo", "struct addrinfo", [][2]string{{"Flags", "ai_flags"}, {"Family", "ai_family"}, {"Socktype", "ai_socktype"}, {"Protocol", "ai_protocol"}, {"Addrlen", "ai_addrlen"}, {"Canonname", "ai_canonname"}, {"Addr", "ai_addr"}, {"Next", "ai_next"}}},
	{"Iovec", "struct iovec", [][2]string{{"Base", "iov_base"}, {"Len", "iov_len"}}},
	{"JumpBuf", "jmp_buf", nil}, // long enough for every system, so no field and no length
	{"Msghdr", "struct msghdr", [][2]string{{"Name", "msg_name"}, {"Namelen", "msg_namelen"}, {"Iov", "msg_iov"}, {"Iovlen", "msg_iovlen"}, {"Control", "msg_control"}, {"Controllen", "msg_controllen"}, {"Flags", "msg_flags"}}},
	{"PollFD", "struct pollfd", [][2]string{{"Fd", "fd"}, {"Events", "events"}, {"Revents", "revents"}}},
	{"SockaddrInet4", "struct sockaddr_in", [][2]string{{"Family", "sin_family"}, {"Port", "sin_port"}, {"Addr", "sin_addr"}, {"Zero", "sin_zero"}}},
	{"SockaddrInet6", "struct sockaddr_in6", [][2]string{{"Family", "sin6_family"}, {"Port", "sin6_port"}, {"Flow", "sin6_flowinfo"}, {"Addr", "sin6_addr"}, {"Scope", "sin6_scope_id"}}},
	{"SockaddrUnix", "struct sockaddr_un", [][2]string{{"Family", "sun_family"}, {"Path", "sun_path"}}},
	{"Usage", "struct rusage", [][2]string{{"UserSec", "ru_utime.tv_sec"}, {"UserUsec", "ru_utime.tv_usec"}, {"SystemSec", "ru_stime.tv_sec"}, {"SystemUsec", "ru_stime.tv_usec"}}},
	{"darwinStat", "struct stat", [][2]string{{"dev", "st_dev"}, {"mode", "st_mode"}, {"nlink", "st_nlink"}, {"ino", "st_ino"}, {"uid", "st_uid"}, {"gid", "st_gid"}, {"rdev", "st_rdev"}, {"atime", "st_atimespec"}, {"mtime", "st_mtimespec"}, {"ctime", "st_ctimespec"}, {"birthtime", "st_birthtimespec"}, {"size", "st_size"}, {"blocks", "st_blocks"}, {"blksize", "st_blksize"}}},
	{"attrList", "struct attrlist", [][2]string{{"count", "bitmapcount"}, {"reserved", "reserved"}, {"common", "commonattr"}, {"volume", "volattr"}, {"dir", "dirattr"}, {"file", "fileattr"}, {"fork", "forkattr"}}},
	{"iovec", "struct iovec", [][2]string{{"base", "iov_base"}, {"len", "iov_len"}}},
	{"itimerval", "struct itimerval", [][2]string{{"intervalSec", "it_interval.tv_sec"}, {"intervalUsec", "it_interval.tv_usec"}, {"valueSec", "it_value.tv_sec"}, {"valueUsec", "it_value.tv_usec"}}},
	{"keventArgs", "struct kevent", [][2]string{{"ident", "ident"}, {"filter", "filter"}, {"flags", "flags"}, {"fflags", "fflags"}, {"data", "data"}, {"udata", "udata"}}},
	{"libcAction", "struct sigaction", [][2]string{{"handler", "sa_handler"}, {"mask", "sa_mask"}, {"flags", "sa_flags"}}},
	{"timespec", "struct timespec", [][2]string{{"sec", "tv_sec"}, {"nsec", "tv_nsec"}}},
	{"utsname", "struct utsname", [][2]string{{"sysname", "sysname"}, {"nodename", "nodename"}, {"release", "release"}, {"version", "version"}, {"machine", "machine"}}},
}

// runtimeDecls reads the files of std/runtime that a program for macOS through
// C has, and returns the values of its constants and the types that it
// declares, as they are written, by their names.
func runtimeDecls(t *testing.T) (consts map[string]string, types map[string]ast.Expr) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("../..", "std", "runtime", "*.vare"))
	if err != nil {
		t.Fatal(err)
	}
	consts, types = map[string]string{}, map[string]ast.Expr{}
	for _, path := range paths {
		if otherSystem.MatchString(path) {
			continue
		}
		file, err := source.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var diags source.Diagnostics
		set := source.NewSet()
		tree := parser.ParseFile(set.Add(file), &diags)
		if diags.Len() > 0 {
			t.Fatalf("%s: %d diagnostics", path, diags.Len())
		}
		for _, decl := range tree.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				switch spec := spec.(type) {
				case *ast.ValueSpec:
					if gen.Tok != token.Const {
						continue
					}
					for i, value := range spec.Values {
						consts[spec.Names[i].Name] = string(file.Content[set.Offset(value.Pos()):set.Offset(value.End())])
					}
				case *ast.TypeSpec:
					types[spec.Name.Name] = spec.Type
				}
			}
		}
	}
	return consts, types
}

// askHeaders builds the statements as the body of main, behind the headers of
// macOS and what stands before it, and returns the lines that it prints.
func askHeaders(t *testing.T, before, statements string) []string {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("the headers with the numbers of macOS are on a Mac")
	}
	clang, err := exec.LookPath("clang")
	if err != nil {
		t.Skip("clang, which reads the headers, is not installed")
	}
	var src strings.Builder
	for _, name := range slices.Concat(systemHeaders, numberHeaders) {
		src.WriteString("#include <" + name + ">\n")
	}
	src.WriteString(before + "int main(void) {\n" + statements + "return 0;\n}\n")
	dir := t.TempDir()
	path, program := filepath.Join(dir, "a.c"), filepath.Join(dir, "a")
	if err := os.WriteFile(path, []byte(src.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(clang, "-D_DARWIN_C_SOURCE", "-mmacosx-version-min=12.0", "-Wno-everything", "-o", program, path).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := exec.Command(program).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
}

// TestSystemNumbers compares the numbers that the runtime gives to the functions
// of the system, and that it gets from them, with the headers of macOS. Nothing
// else says that one is Linux's: the program is built, and open makes no file,
// or an error has the name of another one.
func TestSystemNumbers(t *testing.T) {
	consts, _ := runtimeDecls(t)
	var body strings.Builder
	asked := 0
	for _, name := range slices.Sorted(maps.Keys(consts)) {
		inC := numbersInC[name]
		if inC == "" && nameInC.MatchString(name) {
			inC = name
		}
		if inC == "" {
			continue
		}
		asked++
		macro, _, _ := strings.Cut(inC, " ")
		if inC == "P_PID" {
			macro = "WEXITED" // P_PID is a value of an enum, beside it
		}
		fmt.Fprintf(&body, "#ifdef %s\nprintf(\"%s %%lld %%lld\\n\", (long long)(%s), (long long)(%s));\n#else\nprintf(\"%s none 0\\n\");\n#endif\n", macro, name, inC, consts[name], name)
	}
	for name := range numbersInC {
		if consts[name] == "" {
			t.Errorf("the runtime has no constant %s", name)
		}
	}
	if asked < 100 {
		t.Errorf("%d numbers in the runtime: the test misses some", asked)
	}
	found := map[string]string{}
	for _, line := range askHeaders(t, "", body.String()) {
		var name, darwin, here string
		if _, err := fmt.Sscan(line, &name, &darwin, &here); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if darwin != here {
			found[name] = darwin
		}
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if otherOnPurpose[name] != found[name] && (found[name] != "none" || !slices.Contains(notInC, name)) {
			t.Errorf("%s is %s here, and %s on macOS", name, consts[name], found[name])
		}
	}
	for _, name := range slices.Concat(notInC, slices.Sorted(maps.Keys(otherOnPurpose))) {
		if found[name] == "" {
			t.Errorf("%s is the one of macOS: it needs no exception", name)
		}
	}
}

// inC writes the declaration of a field of the runtime with the type given in
// C: a struct of Varemara has the layout of C (SPEC §5).
func inC(t *testing.T, name string, typ ast.Expr) string {
	t.Helper()
	switch typ := typ.(type) {
	case *ast.StarExpr, *ast.SelectorExpr: // *T and unsafe.Pointer
		return "void *" + name
	case *ast.ArrayType:
		length, ok := typ.Len.(*ast.BasicLit)
		if !ok {
			t.Fatalf("%s: the length of an array is %T", name, typ.Len)
		}
		return inC(t, name+"["+length.Value+"]", typ.Elt)
	case *ast.Ident:
		switch typ.Name {
		case "byte":
			return "uint8_t " + name
		case "int":
			return "int64_t " + name
		case "microseconds":
			return "int32_t " + name
		case "messageLen":
			return "uint32_t " + name
		case "timespec":
			return "struct timespec " + name
		case "uintptr", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64":
			return typ.Name + "_t " + name
		}
	}
	t.Fatalf("%s: the type %T has no form in C here", name, typ)
	return ""
}

// TestSystemStructs compares the structs that the runtime shares with the system
// with those of the headers of macOS: how long each is, and where its fields
// begin and how long they are. A field that is longer here than there is read
// together with what stands behind it.
func TestSystemStructs(t *testing.T) {
	_, types := runtimeDecls(t)
	var before, body strings.Builder
	for _, s := range systemStructs {
		str, ok := types[s.name].(*ast.StructType)
		if !ok {
			t.Errorf("the runtime has no struct %s", s.name)
			continue
		}
		before.WriteString("struct vare_" + s.name + " {\n")
		blank := 0
		for _, field := range str.Fields.List {
			for _, name := range field.Names {
				text := name.Name
				if text == "_" {
					blank++
					text = fmt.Sprintf("blank%d", blank)
				}
				before.WriteString(inC(t, text, field.Type) + ";\n")
			}
		}
		before.WriteString("};\n")
		here := "struct vare_" + s.name
		differs := "!="
		if s.fields == nil {
			differs = "<"
		}
		fmt.Fprintf(&body, "if (sizeof(%s) "+differs+" sizeof(%s)) printf(\"%s: %%zu bytes, %%zu on macOS\\n\", sizeof(%s), sizeof(%s));\n", here, s.inC, s.name, here, s.inC)
		for _, f := range s.fields {
			a, b := "(("+here+" *)0)->"+f[0], "(("+s.inC+" *)0)->"+f[1]
			fmt.Fprintf(&body, "if (offsetof(%s, %s) != offsetof(%s, %s) || sizeof(%s) != sizeof(%s)) printf(\"%s.%s: %%zu bytes at %%zu, %%zu at %%zu on macOS\\n\", sizeof(%s), offsetof(%s, %s), sizeof(%s), offsetof(%s, %s));\n",
				here, f[0], s.inC, f[1], a, b, s.name, f[0], a, here, f[0], b, s.inC, f[1])
		}
	}
	got := askHeaders(t, before.String(), body.String())
	if text := strings.Join(got, "\n"); text != "" {
		t.Errorf("the structs that are others on macOS:\n%s", text)
	}
}
