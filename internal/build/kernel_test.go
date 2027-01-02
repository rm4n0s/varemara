package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/rm4n0s/varemara/internal/hosttest"
	"github.com/rm4n0s/varemara/internal/lower"
	"github.com/rm4n0s/varemara/internal/source"
	"github.com/rm4n0s/varemara/internal/types"
)

// kernelStructs are the structs of the runtime that Linux or its C library reads
// or writes, with the struct of C that each one is and the name that each of its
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
	{"Usage", "struct rusage", "UserSec=ru_utime.tv_sec UserUsec=ru_utime.tv_usec SystemSec=ru_stime.tv_sec SystemUsec=ru_stime.tv_usec rest=ru_maxrss"},
	{"PollFD", "struct pollfd", "Fd=fd Events=events Revents=revents"},
	{"EpollEvent", "struct epoll_event", "Events=events Data=data"},
	{"utsname", "struct utsname", "sysname=sysname nodename=nodename release=release version=version machine=machine domain=domainname"},
	{"itimerval", "struct itimerval", "intervalSec=it_interval.tv_sec intervalUsec=it_interval.tv_usec valueSec=it_value.tv_sec valueUsec=it_value.tv_usec"},
	{"iovec", "struct iovec", "base=iov_base len=iov_len"},
	{"SockaddrInet4", "struct sockaddr_in", "Family=sin_family Port=sin_port Addr=sin_addr Zero=sin_zero"},
	{"SockaddrInet6", "struct sockaddr_in6", "Family=sin6_family Port=sin6_port Flow=sin6_flowinfo Addr=sin6_addr Scope=sin6_scope_id"},
	{"SockaddrUnix", "struct sockaddr_un", "Family=sun_family Path=sun_path"},
	{"Iovec", "struct iovec", "Base=iov_base Len=iov_len"},
	{"Msghdr", "struct msghdr", "Name=msg_name Namelen=msg_namelen Iov=msg_iov Iovlen=msg_iovlen Control=msg_control Controllen=msg_controllen Flags=msg_flags"},
	{"ifreq", "struct ifreq", "name=ifr_name index=ifr_ifindex"},
	{"libcAction", "struct sigaction", "handler=sa_handler mask=sa_mask flags=sa_flags restorer=sa_restorer"},
	{"stat_t", "struct stat", "dev=st_dev ino=st_ino nlink=st_nlink mode=st_mode uid=st_uid gid=st_gid rdev=st_rdev size=st_size blksize=st_blksize blocks=st_blocks " +
		"atime=st_atim mtime=st_mtim ctime=st_ctim"},
	{"addrinfo", "struct addrinfo", "flags=ai_flags family=ai_family socktype=ai_socktype protocol=ai_protocol addrlen=ai_addrlen canonname=ai_canonname addr=ai_addr next=ai_next"},
}

// structsOf are the structs of kernelStructs that not every target has: those of a
// layer, and of a system.
var structsOf = map[string]func(Target) bool{
	"libcAction": func(t Target) bool { return t.Layer == LayerLibc },
	"stat_t":     func(t Target) bool { return t.System == systemAndroid },
	"addrinfo":   func(t Target) bool { return t.System == systemAndroid },
	"statxTime":  func(t Target) bool { return t.System != systemAndroid },
	"statx":      func(t Target) bool { return t.System != systemAndroid },
}

// kernelConsts are the numbers of the runtime for Linux whose names in C do not
// follow from their names there.
var kernelConsts = map[string]string{
	"protRW":             "PROT_READ | PROT_WRITE",
	"mapPrivAnon":        "MAP_PRIVATE | MAP_ANONYMOUS",
	"msSync":             "MS_SYNC",
	"mremapMayMove":      "MREMAP_MAYMOVE",
	"futexWaitPrivate":   "FUTEX_WAIT_PRIVATE",
	"futexWakePrivate":   "FUTEX_WAKE_PRIVATE",
	"clockRealtime":      "CLOCK_REALTIME",
	"clockMonotonic":     "CLOCK_MONOTONIC",
	"clockThreadCPUTime": "CLOCK_THREAD_CPUTIME_ID",
	"atFdCwd":            "AT_FDCWD",
	"atSymlinkNoFollow":  "AT_SYMLINK_NOFOLLOW",
	"atRemoveDir":        "AT_REMOVEDIR",
	"atEaccess":          "AT_EACCESS",
	"atEmptyPath":        "AT_EMPTY_PATH",
	"accessExecute":      "X_OK",
	"statxBasicStats":    "STATX_BASIC_STATS",
	"scPageSize":         "_SC_PAGESIZE",
	"grndNonblock":       "GRND_NONBLOCK",
	"grndInsecure":       "0x0004", // GRND_INSECURE, which not every header has
	"SIGUNUSED":          "SIGSYS", // the headers of the C library dropped the name
	"saSiginfo":          "SA_SIGINFO",
	"saRestart":          "SA_RESTART",
	"sigBlock":           "SIG_BLOCK",
	"sigUnblock":         "SIG_UNBLOCK",
	"sigSetmask":         "SIG_SETMASK",
	"waitPid":            "P_PID",
	"waitExited":         "WEXITED",
	"waitNowait":         "WNOWAIT",
	"itimerProf":         "ITIMER_PROF",
	"sockNonblock":       "SOCK_NONBLOCK",
	"sockCloexec":        "SOCK_CLOEXEC",
	"msgNosignal":        "MSG_NOSIGNAL",
}

// processorConsts are those whose names in C are other ones on each processor.
var processorConsts = map[string]map[string]string{
	"amd64": {
		"ucPC":    "offsetof(ucontext_t, uc_mcontext.gregs) + REG_RIP * sizeof(greg_t)",
		"ucFP":    "offsetof(ucontext_t, uc_mcontext.gregs) + REG_RBP * sizeof(greg_t)",
		"ucSP":    "offsetof(ucontext_t, uc_mcontext.gregs) + REG_RSP * sizeof(greg_t)",
		"ucAside": "offsetof(ucontext_t, uc_mcontext.gregs) + REG_R11 * sizeof(greg_t)",
	},
	"arm64": {
		"ucPC":    "offsetof(ucontext_t, uc_mcontext.pc)",
		"ucFP":    "offsetof(ucontext_t, uc_mcontext.regs) + 29 * sizeof(uint64_t)",
		"ucSP":    "offsetof(ucontext_t, uc_mcontext.sp)",
		"ucAside": "offsetof(ucontext_t, uc_mcontext.regs) + 30 * sizeof(uint64_t)",
	},
	"riscv64": {
		"ucPC":         "offsetof(ucontext_t, uc_mcontext.__gregs)",
		"ucFP":         "offsetof(ucontext_t, uc_mcontext.__gregs) + 8 * sizeof(uint64_t)",
		"ucSP":         "offsetof(ucontext_t, uc_mcontext.__gregs) + 2 * sizeof(uint64_t)",
		"ucAside":      "offsetof(ucontext_t, uc_mcontext.__gregs) + 1 * sizeof(uint64_t)",
		"SYS_renameat": "SYS_renameat2", // Linux has no other one there
	},
}

// layerConsts are the ones of kernelConsts that only one layer has.
var layerConsts = map[string]string{"mremapMayMove": LayerSys, "futexWaitPrivate": LayerSys, "futexWakePrivate": LayerSys, "scPageSize": LayerLibc}

// ownConsts are the constants of the files of numbers that C does not have.
var ownConsts = []string{"SignalCount", "signalNotifiable", "signalDropped", "signalStays", "profileStays"}

// nameOfC is a name that a constant has in the headers too: O_RDONLY, SIGHUP,
// SYS_openat.
var nameOfC = regexp.MustCompile(`^(SYS_[a-z0-9_]+|[A-Z][A-Z0-9_]+)$`)

// systemCall is a line of sysnum_linux_<processor>.vare: the name and the number.
var systemCall = regexp.MustCompile(`(?m)^\t(SYS_\w+) += (\d+)$`)

// The headers of the C library, and those of the kernel: some of their names are
// the same and cannot be in one program, and O_LARGEFILE is 0 in the first.
const (
	headersOfC = "#define _GNU_SOURCE\n#include <dirent.h>\n#include <errno.h>\n#include <fcntl.h>\n#include <linux/futex.h>\n#include <net/if.h>\n#include <netdb.h>\n#include <netinet/in.h>\n" +
		"#include <netinet/tcp.h>\n#include <poll.h>\n#include <sys/epoll.h>\n#include <signal.h>\n#include <stddef.h>\n#include <stdint.h>\n#include <stdio.h>\n#include <sys/auxv.h>\n#include <sys/ioctl.h>\n#include <sys/mman.h>\n" +
		"#include <sys/random.h>\n#include <sys/resource.h>\n#include <sys/socket.h>\n#include <sys/stat.h>\n#include <sys/syscall.h>\n#include <sys/time.h>\n" +
		"#include <sys/uio.h>\n#include <sys/un.h>\n#include <sys/utsname.h>\n#include <sys/wait.h>\n#include <time.h>\n#include <ucontext.h>\n#include <unistd.h>\n" +
		"#ifndef SIGCLD // musl has the newer name alone\n#define SIGCLD SIGCHLD\n#endif\n"
	headersOfLinux = "#include <stdio.h>\n#include <linux/fcntl.h>\n"
)

// TestKernelNumbers compares what the runtime knows of Linux (SPEC §16.6) with
// the headers of C: every number of its files consts_linux.vare,
// consts_linux_amd64.vare, types_linux_amd64.vare and sysnum_linux_amd64.vare,
// the ones of the layer of system calls, and the size of each struct with the
// place of each field. For arm64 it needs a cross compiler or a sysroot, as the
// test programs do (testutil.CrossVariants), and the emulator, and for RISC-V a cross
// compiler and its emulator. The Android cases need the NDK.
func TestKernelNumbers(t *testing.T) {
	t.Run("amd64", func(t *testing.T) {
		cc, err := FindCC("")
		if err != nil {
			t.Skip("no C compiler is installed: gcc or clang is needed to read the headers")
		}
		for _, layer := range []string{LayerSys, LayerLibc} {
			t.Run(layer, func(t *testing.T) { kernelNumbers(t, Compiler{Path: cc}, targetOf("linux/amd64", layer), Runner{}) })
		}
	})
	// Android's C library, inside a program that this machine starts.
	for _, name := range []string{"android/amd64", "android/arm64"} {
		t.Run(name, func(t *testing.T) {
			target := targetOf(name, "")
			cc, err := (&Options{Target: name}).compiler(target)
			if err != nil {
				t.Skip(err)
			}
			cc.Args = append(cc.Args, "-static")
			runner, err := (&Options{Target: "linux/" + target.Processor}).FindRunner("", exec.LookPath)
			if err != nil {
				t.Skip(err)
			}
			kernelNumbers(t, cc, target, runner)
		})
	}
	t.Run("arm64", func(t *testing.T) {
		opts := Options{Target: crossTarget, CC: os.Getenv("VAREMARA_CC_ARM64")}
		target := targetOf(crossTarget, "")
		cc, err := opts.compiler(target)
		if err != nil {
			t.Skip(err)
		}
		runner, err := opts.FindRunner("", exec.LookPath)
		if err != nil {
			t.Skip(err)
		}
		kernelNumbers(t, cc, target, runner)
	})
	t.Run("riscv64", func(t *testing.T) {
		opts := Options{Target: riscvTarget}
		name := os.Getenv("VAREMARA_CC_RISCV64")
		if name == "" {
			t.Skip("VAREMARA_CC_RISCV64 names no cross compiler, whose headers this test reads")
		}
		cc, err := FindCC(name)
		if err != nil {
			t.Fatal(err)
		}
		runner, err := opts.FindRunner("", exec.LookPath)
		if err != nil {
			t.Skip(err)
		}
		kernelNumbers(t, Compiler{Path: cc}, targetOf(riscvTarget, LayerSys), runner)
	})
}

// kernelNumbers is TestKernelNumbers for one target: the C compiler and what
// starts its programs.
func kernelNumbers(t *testing.T, cc Compiler, target Target, runner Runner) {
	dir := t.TempDir()
	write(t, dir, "main.vare", `package main

import (
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"time"
)

func main() {
	info, err := os.Stat(".")
	println(info.Size(), err == nil, time.Now().Unix())
	_, _ = runtime.EpollWait(-1, make([]runtime.EpollEvent, 1), 0)
	_, _ = os.Hostname()
	signal.Ignore(os.Interrupt)
	cmd := exec.Command("true")
	_ = cmd.Run()
	_ = pprof.StartCPUProfile(os.Stdout)
	_, _ = net.Dial("tcp", "[fe80::1%lo]:1")
}
`)
	set := source.NewSet()
	var diags source.Diagnostics
	pkgs, err := (&Config{Layer: target.Layer, Target: target.String()}).LoadProgram(dir, set, &diags)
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

	// What the runtime says, and the same in C.
	want := map[string]string{}
	var body, kernel strings.Builder
	add := func(name, value, c string) {
		want[name] = value
		to := &body
		if name == "O_LARGEFILE" {
			to = &kernel
		}
		fmt.Fprintf(to, "\tprintf(\"%s %%lld\\n\", (long long)(%s));\n", name, c)
	}
	number := func(name string) {
		c, ok := scope.Lookup(name).(*types.Const)
		inC := kernelConsts[name] + processorConsts[target.Processor][name] // one of the two
		switch {
		case !ok:
			t.Errorf("the runtime has no constant %s", name)
			return
		case inC != "":
		case nameOfC.MatchString(name):
			inC = name
		default:
			t.Errorf("no name in C is known of %s", name)
			return
		}
		add(name, c.Val().ExactString(), inC)
	}
	numbers := 0
	files := []string{"consts_linux", "consts_linux_" + target.Processor, "types_linux_" + target.Processor, "sysnum_linux_" + target.Processor}
	if target.System == systemAndroid {
		files = append(files, "consts_android")
	}
	for _, file := range files {
		text, err := os.ReadFile(filepath.Join("..", "..", "std", "runtime", file+".vare"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(file, "sysnum") && target.Layer != LayerSys {
			// The program of this layer has not the file in it: its text is read.
			for _, m := range systemCall.FindAllStringSubmatch(string(text), -1) {
				add(m[1], m[2], m[1])
				numbers++
			}
			continue
		}
		names, _ := sysNames(t, map[string]string{"std/runtime/" + file + ".vare": string(text)})
		for _, name := range names["std/runtime/"+file+".vare"] {
			if _, isType := scope.Lookup(name).(*types.TypeName); isType {
				continue // Architecture-specific layouts are compared below.
			}
			if !slices.Contains(ownConsts, name) {
				number(name)
				numbers++
			}
		}
	}
	if numbers < 170 {
		t.Errorf("%d numbers: the test does not find them", numbers)
	}
	for name := range kernelConsts {
		if layer := layerConsts[name]; want[name] == "" && (layer == "" || layer == target.Layer) {
			number(name)
		}
	}
	prog, err := lower.Lower(list, set, &diags, lower.Options{Arch: target.Processor})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range kernelStructs {
		if s.name == "iovec" && target.Processor == "riscv64" && target.Layer == LayerSys {
			continue // of the CPU profile, which reads memory without it there (profile_vm_sys_linux_riscv64.vare)
		}
		if has := structsOf[s.name]; has != nil && !has(target) {
			continue
		}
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

	headers := headersOfC
	if target.System != systemAndroid {
		headers += "\n#include <linux/io_uring.h>\n"
		for _, test := range []struct{ name, header, fields string }{
			{"ringParams", "io_uring_params", "sq=sq_entries cq=cq_entries features=features submit=sq_off complete=cq_off"},
			{"ringEntry", "io_uring_sqe", "code=opcode fd=fd offset=off address=addr size=len options=msg_flags id=user_data"},
			{"ringResult", "io_uring_cqe", "id=user_data result=res flags=flags"},
		} {
			st := scope.Lookup(test.name).Type().Underlying().(*types.Struct)
			offsets := types.Sizes64.Offsetsof(st)
			add("sizeof:"+test.name, fmt.Sprint(types.Sizes64.Sizeof(st)), "sizeof(struct "+test.header+")")
			for _, pair := range strings.Fields(test.fields) {
				field, member, _ := strings.Cut(pair, "=")
				index := 0
				for index < st.NumFields() && st.Field(index).Name() != field {
					index++
				}
				if index == st.NumFields() {
					t.Fatalf("%s has no field %s", test.name, field)
				}
				add(test.name+"."+field, fmt.Sprint(offsets[index]), "offsetof(struct "+test.header+", "+member+")")
			}
		}
		for name, header := range map[string]string{
			"ringPoll": "POLL_ADD", "ringAccept": "ACCEPT", "ringCancel": "ASYNC_CANCEL",
			"ringConnect": "CONNECT", "ringSend": "SEND", "ringRecv": "RECV",
		} {
			add(name, scope.Lookup(name).(*types.Const).Val().ExactString(), "IORING_OP_"+header)
		}
	}
	if t.Failed() {
		return
	}
	if target.String() == nativeTarget {
		hosttest.LinuxAMD64(t, "what the runtime knows of Linux, whose names were found and whose numbers are compared with the headers of the system,")
	}
	got := map[string]string{}
	for file, text := range map[string]string{
		"numbers": headers + "\nint main(void) {\n#ifndef __GLIBC__\n\tputs(\"musl 1\");\n#endif\n" + body.String() + "\treturn 0;\n}\n",
		"kernel":  headersOfLinux + "\nint main(void) {\n" + kernel.String() + "\treturn 0;\n}\n",
	} {
		program := filepath.Join(dir, file)
		if out, err := cc.command("-o", program, write(t, dir, file+".c", text)).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		start := runner.Start(program)
		start.Env = append(os.Environ(), runner.Env...)
		out, err := start.Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
			name, value, _ := strings.Cut(line, " ")
			got[name] = value
		}
	}
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if got["musl"] == "1" && slices.Contains([]string{"SOMAXCONN", "sizeof:Usage"}, name) {
			continue // musl says 128, and has 16 words behind the fields that the kernel fills in
		}
		if got[name] != want[name] {
			t.Errorf("%s is %s in the runtime and %s in C", name, want[name], got[name])
		}
	}
}

// TestNumbersOfGo compares the numbers of the runtime with those of Go's package
// syscall for each processor: the ones that differ from one to another are in
// the files for the processor, and nothing else is.
func TestNumbersOfGo(t *testing.T) {
	dir := filepath.Join("..", "..", "reference", "go", "src", "syscall")
	if _, err := os.Stat(dir); err != nil {
		t.Skip("reference/go is not here (scripts/fetch-reference.sh fetches it): Go's numbers cannot be read")
	}
	number := regexp.MustCompile(`(?m)^\t(\w+) += (?:Signal\(|Errno\()?(0x[0-9a-f]+|-?\d+)\)?$`)
	numbersOf := func(file string) map[string]string {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		list := map[string]string{}
		for _, m := range number.FindAllStringSubmatch(string(text), -1) {
			var n int64
			if _, err := fmt.Sscan(m[2], &n); err != nil {
				t.Fatalf("%s: %q: %v", file, m[0], err)
			}
			list[m[1]] = fmt.Sprint(n)
		}
		return list
	}
	ours := func(name string) map[string]string {
		return numbersOf(filepath.Join("..", "..", "std", "runtime", name+".vare"))
	}
	both := ours("consts_linux")
	differ := 0
	for _, arch := range []string{"amd64", "arm64", "riscv64"} {
		gos := numbersOf(filepath.Join(dir, "zerrors_linux_"+arch+".go"))
		for name, value := range both {
			if got := gos[name]; got != "" && got != value && name != "SOMAXCONN" {
				t.Errorf("%s is %s in consts_linux.vare, and %s in Go for %s", name, value, got, arch)
			}
		}
		for name, value := range ours("consts_linux_" + arch) {
			// The headers of the C library, which Go's numbers are from, say 0.
			if name == "O_LARGEFILE" {
				continue
			}
			differ++
			if gos[name] != value {
				t.Errorf("%s is %s in consts_linux_%s.vare, and %q in Go", name, value, arch, gos[name])
			}
		}
		// The system calls, whose names are in capitals there. Go's lists
		// do not have the newest ones.
		calls := numbersOf(filepath.Join(dir, "zsysnum_linux_"+arch+".go"))
		text, err := os.ReadFile(filepath.Join("..", "..", "std", "runtime", "sysnum_linux_"+arch+".vare"))
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, m := range systemCall.FindAllStringSubmatch(string(text), -1) {
			name := m[1]
			if arch == "riscv64" && name == "SYS_renameat" {
				name = "SYS_renameat2"
			}
			switch gos := calls[strings.ToUpper(name)]; gos {
			case "":
			case m[2]:
				found++
			default:
				t.Errorf("%s is %s for %s, and %s in Go", m[1], m[2], arch, gos)
			}
		}
		if found < 65 {
			t.Errorf("%d numbers of system calls for %s are in Go's list: the test does not find them", found, arch)
		}
	}
	if len(both) < 150 || differ != 9 {
		t.Errorf("%d numbers for every processor and %d for one: the test does not find them", len(both), differ)
	}
}
