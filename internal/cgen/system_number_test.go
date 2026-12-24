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
var numberHeaders = []string{"dirent.h", "net/if.h", "netinet/in.h", "netinet/tcp.h", "stddef.h", "sys/un.h"}

// nameInC matches a constant that has the name of a macro of C.
var nameInC = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)*$`)

// numbersInC says what the other constants of the runtime are in C, for those
// that a function of the system is given.
var numbersInC = map[string]string{
	"atEaccess":          "AT_EACCESS",
	"atEmptyPath":        "AT_EMPTY_PATH",
	"atFdCwd":            "AT_FDCWD",
	"atRemoveDir":        "AT_REMOVEDIR",
	"atSymlinkNoFollow":  "AT_SYMLINK_NOFOLLOW",
	"clockMonotonic":     "CLOCK_MONOTONIC",
	"clockRealtime":      "CLOCK_REALTIME",
	"clockThreadCPUTime": "CLOCK_THREAD_CPUTIME_ID",
	"fDupfdCloexec":      "F_DUPFD_CLOEXEC",
	"fGetfl":             "F_GETFL",
	"fSetfd":             "F_SETFD",
	"fSetfl":             "F_SETFL",
	"fdCloexec":          "FD_CLOEXEC",
	"itimerProf":         "ITIMER_PROF",
	"mapPrivAnon":        "MAP_PRIVATE | MAP_ANON",
	"msgNosignal":        "MSG_NOSIGNAL",
	"pPid":               "P_PID",
	"protRW":             "PROT_READ | PROT_WRITE",
	"saRestart":          "SA_RESTART",
	"saSiginfo":          "SA_SIGINFO",
	"scPageSize":         "_SC_PAGESIZE",
	"sigBlock":           "SIG_BLOCK",
	"sigDfl":             "SIG_DFL",
	"sigIgn":             "SIG_IGN",
	"sigSetmask":         "SIG_SETMASK",
	"sigUnblock":         "SIG_UNBLOCK",
	"siocgifindex":       "SIOCGIFINDEX",
	"siocgifname":        "SIOCGIFNAME",
	"sockCloexec":        "SOCK_CLOEXEC",
	"sockNonblock":       "SOCK_NONBLOCK",
	"statxBasicStats":    "STATX_BASIC_STATS",
	"wExited":            "WEXITED",
	"wNowait":            "WNOWAIT",
}

// numbersOfDarwin are the constants of the runtime that have another number on
// macOS, each with that number, or "none" when macOS has no such thing. The
// files for macOS have them so (step 50.2, which empties this list).
var numbersOfDarwin = map[string]string{
	"AF_INET6":            "30",
	"EADDRINUSE":          "48",
	"EADDRNOTAVAIL":       "49",
	"EAFNOSUPPORT":        "47",
	"EAGAIN":              "35",
	"EALREADY":            "37",
	"ECONNABORTED":        "53",
	"ECONNREFUSED":        "61",
	"ECONNRESET":          "54",
	"EHOSTUNREACH":        "65",
	"EINPROGRESS":         "36",
	"EISCONN":             "56",
	"ELOOP":               "62",
	"ENAMETOOLONG":        "63",
	"ENETUNREACH":         "51",
	"ENOSYS":              "78",
	"ENOTCONN":            "57",
	"ENOTSUP":             "45",
	"ENOTEMPTY":           "66",
	"EOPNOTSUPP":          "102",
	"EPROTONOSUPPORT":     "43",
	"ETIMEDOUT":           "60",
	"IPV6_JOIN_GROUP":     "12",
	"IPV6_MULTICAST_HOPS": "10",
	"IPV6_MULTICAST_IF":   "9",
	"IPV6_MULTICAST_LOOP": "11",
	"IPV6_V6ONLY":         "27",
	"IP_ADD_MEMBERSHIP":   "12",
	"IP_MULTICAST_IF":     "9",
	"IP_MULTICAST_LOOP":   "11",
	"IP_MULTICAST_TTL":    "10",
	"MSG_CMSG_CLOEXEC":    "none",
	"MSG_CTRUNC":          "32",
	"MSG_TRUNC":           "16",
	"O_APPEND":            "8",
	"O_CLOEXEC":           "16777216",
	"O_CREAT":             "512",
	"O_DIRECTORY":         "1048576",
	"O_EXCL":              "2048",
	"O_NOFOLLOW":          "256",
	"O_PATH":              "none",
	"O_SYNC":              "128",
	"O_TRUNC":             "1024",
	"POLLRDHUP":           "none",
	"SOL_SOCKET":          "65535",
	"SOMAXCONN":           "128",
	"SO_BROADCAST":        "32",
	"SO_ERROR":            "4103",
	"SO_KEEPALIVE":        "8",
	"SO_LINGER":           "128",
	"SO_RCVBUF":           "4098",
	"SO_REUSEADDR":        "4",
	"SO_SNDBUF":           "4097",
	"SO_TYPE":             "4104",
	"TCP_KEEPCNT":         "258",
	"TCP_KEEPIDLE":        "none",
	"TCP_KEEPINTVL":       "257",
	"UTIME_OMIT":          "-2",
	"atEaccess":           "16",
	"atEmptyPath":         "none",
	"atFdCwd":             "-2",
	"atRemoveDir":         "128",
	"atSymlinkNoFollow":   "32",
	"clockMonotonic":      "6",
	"clockThreadCPUTime":  "16",
	"fDupfdCloexec":       "67",
	"mapPrivAnon":         "4098",
	"msgNosignal":         "524288",
	"saRestart":           "2",
	"saSiginfo":           "64",
	"scPageSize":          "29",
	"sigBlock":            "1",
	"sigSetmask":          "3",
	"sigUnblock":          "2",
	"siocgifindex":        "none",
	"siocgifname":         "none",
	"sockCloexec":         "none",
	"sockNonblock":        "none",
	"statxBasicStats":     "none",
	"wNowait":             "32",
}

// A systemStruct is a struct of the runtime that a function of the system reads
// or fills in: its name in C, and where its fields are there.
type systemStruct struct {
	name, inC string
	fields    [][2]string
}

// systemStructs are those structs. The timeval of macOS has 4 bytes of
// microseconds and 4 that say nothing.
var systemStructs = []systemStruct{
	{"Iovec", "struct iovec", [][2]string{{"Base", "iov_base"}, {"Len", "iov_len"}}},
	{"JumpBuf", "jmp_buf", nil}, // long enough for every system, so no field and no length
	{"Msghdr", "struct msghdr", [][2]string{{"Name", "msg_name"}, {"Namelen", "msg_namelen"}, {"Iov", "msg_iov"}, {"Iovlen", "msg_iovlen"}, {"Control", "msg_control"}, {"Controllen", "msg_controllen"}, {"Flags", "msg_flags"}}},
	{"PollFD", "struct pollfd", [][2]string{{"Fd", "fd"}, {"Events", "events"}, {"Revents", "revents"}}},
	{"SockaddrInet4", "struct sockaddr_in", [][2]string{{"Family", "sin_family"}, {"Port", "sin_port"}, {"Addr", "sin_addr"}, {"Zero", "sin_zero"}}},
	{"SockaddrInet6", "struct sockaddr_in6", [][2]string{{"Family", "sin6_family"}, {"Port", "sin6_port"}, {"Flow", "sin6_flowinfo"}, {"Addr", "sin6_addr"}, {"Scope", "sin6_scope_id"}}},
	{"SockaddrUnix", "struct sockaddr_un", [][2]string{{"Family", "sun_family"}, {"Path", "sun_path"}}},
	{"Usage", "struct rusage", [][2]string{{"UserSec", "ru_utime.tv_sec"}, {"UserUsec", "ru_utime.tv_usec"}, {"SystemSec", "ru_stime.tv_sec"}, {"SystemUsec", "ru_stime.tv_usec"}}},
	{"ifreq", "struct ifreq", [][2]string{{"name", "ifr_name"}, {"index", "ifr_ifru"}}},
	{"iovec", "struct iovec", [][2]string{{"base", "iov_base"}, {"len", "iov_len"}}},
	{"itimerval", "struct itimerval", [][2]string{{"intervalSec", "it_interval.tv_sec"}, {"intervalUsec", "it_interval.tv_usec"}, {"valueSec", "it_value.tv_sec"}, {"valueUsec", "it_value.tv_usec"}}},
	{"libcAction", "struct sigaction", [][2]string{{"handler", "sa_handler"}, {"mask", "sa_mask"}, {"flags", "sa_flags"}}},
	{"timespec", "struct timespec", [][2]string{{"sec", "tv_sec"}, {"nsec", "tv_nsec"}}},
	{"utsname", "struct utsname", [][2]string{{"sysname", "sysname"}, {"nodename", "nodename"}, {"release", "release"}, {"version", "version"}, {"machine", "machine"}}},
}

// shapesOfDarwin says where the structs of the runtime are others on macOS, as
// TestSystemStructs reports it (step 50.2, which empties this list).
var shapesOfDarwin = []string{
	"Msghdr: 56 bytes, 48 on macOS",
	"Msghdr.Iovlen: 8 bytes at 24, 4 at 24 on macOS",
	"Msghdr.Controllen: 8 bytes at 40, 4 at 40 on macOS",
	"Msghdr.Flags: 4 bytes at 48, 4 at 44 on macOS",
	"SockaddrInet4.Family: 2 bytes at 0, 1 at 1 on macOS",
	"SockaddrInet6.Family: 2 bytes at 0, 1 at 1 on macOS",
	"SockaddrUnix: 110 bytes, 106 on macOS",
	"SockaddrUnix.Family: 2 bytes at 0, 1 at 1 on macOS",
	"SockaddrUnix.Path: 108 bytes at 2, 104 at 2 on macOS",
	"Usage.UserUsec: 8 bytes at 8, 4 at 8 on macOS",
	"Usage.SystemUsec: 8 bytes at 24, 4 at 24 on macOS",
	"ifreq: 40 bytes, 32 on macOS",
	"ifreq.index: 4 bytes at 16, 16 at 16 on macOS",
	"itimerval.intervalUsec: 8 bytes at 8, 4 at 8 on macOS",
	"itimerval.valueUsec: 8 bytes at 24, 4 at 24 on macOS",
	"libcAction: 152 bytes, 16 on macOS",
	"libcAction.mask: 128 bytes at 8, 4 at 8 on macOS",
	"libcAction.flags: 4 bytes at 136, 4 at 12 on macOS",
	"utsname: 390 bytes, 1280 on macOS",
	"utsname.sysname: 65 bytes at 0, 256 at 0 on macOS",
	"utsname.nodename: 65 bytes at 65, 256 at 256 on macOS",
	"utsname.release: 65 bytes at 130, 256 at 512 on macOS",
	"utsname.version: 65 bytes at 195, 256 at 768 on macOS",
	"utsname.machine: 65 bytes at 260, 256 at 1024 on macOS",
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
		if numbersOfDarwin[name] != found[name] {
			t.Errorf("%s is %s here, and %s on macOS", name, consts[name], found[name])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(numbersOfDarwin)) {
		if found[name] == "" {
			t.Errorf("%s is the one of macOS: take it out of numbersOfDarwin", name)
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
	if !slices.Equal(got, shapesOfDarwin) {
		t.Errorf("the structs that are others on macOS:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(shapesOfDarwin, "\n"))
	}
}
