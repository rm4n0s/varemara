package build

import (
	stdErrors "errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// lookIn returns a function that finds the programs named, as exec.LookPath does.
func lookIn(there ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		if slices.Contains(there, name) {
			return "/usr/bin/" + name, nil
		}
		return "", stdErrors.New("not there")
	}
}

// TestCrossArgs has what each C compiler gets in every call of a build for linux/arm64,
// and for RISC-V.
// covers c: VR-3304
func TestCrossArgs(t *testing.T) {
	for _, tt := range []struct {
		name, cc       string
		sysroot, asked string // the one of the build, and the one of -sysroot
		there          []string
		want           string
	}{
		{"clang with a linker for arm64", "clang", "/arm", "/arm", []string{"aarch64-linux-gnu-ld", "ld.lld"}, "--target=aarch64-linux-gnu --sysroot=/arm"},
		{"clang with the linker of LLVM", "clang", "/arm", "/arm", []string{"ld.lld"}, "--target=aarch64-linux-gnu --sysroot=/arm -fuse-ld=lld -Wno-unused-command-line-argument"},
		{"clang with no linker", "clang", "/arm", "/arm", nil, "--target=aarch64-linux-gnu --sysroot=/arm"},
		{"a clang by its path", "/opt/llvm/bin/clang-23", "/arm", "", []string{"aarch64-linux-gnu-ld"}, "--target=aarch64-linux-gnu --sysroot=/arm"},
		{"a clang that knows its sysroot", "clang", "", "", []string{"aarch64-linux-gnu-ld"}, "--target=aarch64-linux-gnu"},
		{"a cross compiler", "aarch64-linux-gnu-gcc", "", "", []string{"ld.lld"}, ""},
		{"a cross compiler and the variable", "aarch64-linux-gnu-gcc", "/arm", "", nil, ""},
		{"a cross compiler and -sysroot", "aarch64-linux-gnu-gcc", "/arm", "/arm", nil, "--sysroot=/arm"},
	} {
		if got := strings.Join(crossArgs("aarch64-linux-gnu", tt.cc, tt.sysroot, tt.asked, lookIn(tt.there...)), " "); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
	got := strings.Join(crossArgs("riscv64-linux-gnu", "clang", "/risc", "", lookIn("riscv64-linux-gnu-ld")), " ")
	if want := "--target=riscv64-linux-gnu --sysroot=/risc"; got != want {
		t.Errorf("clang with a linker for RISC-V: %q, want %q", got, want)
	}
}

// TestCompilerOfABuild: which C compiler a build calls, and what is wrong when there is none for the target.
// covers c: VR-3304
func TestCompilerOfABuild(t *testing.T) {
	if hostTarget() == crossTarget {
		t.Skip("this machine is the target")
	}
	dir := t.TempDir()
	// A compiler that builds for arm64, as far as it is asked, and one that does not.
	arm, other := filepath.Join(dir, "arm-gcc"), filepath.Join(dir, "other-gcc")
	for name, code := range map[string]string{arm: "0", other: "echo 'error: another processor' >&2; exit 1"} {
		if code == "0" {
			code = "exit 0"
		}
		if err := os.WriteFile(name, []byte("#!/bin/sh\n"+code+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	hello := "../../testdata/run/3.4-hello"
	build := func(o Options) error {
		o.Dir, o.Output, o.Target = hello, filepath.Join(t.TempDir(), "app"), crossTarget
		_, err := Build(o)
		return err
	}
	t.Setenv(SysrootVariable, "")
	meta := wantError(t, build(Options{}), TagNoSysroot, "Build->Options.compiler.NoSysroot")
	if meta["target"] != crossTarget {
		t.Errorf("the metadata is %v", meta)
	}
	for _, name := range []string{"-sysroot", "-cc", SysrootVariable} {
		if err := build(Options{}); !strings.Contains(err.Error(), name) {
			t.Errorf("%v does not name %s", err, name)
		}
	}
	meta = wantError(t, build(Options{CC: other}), TagWrongCompiler, "Build->Options.compiler->Compiler.writesFor.WrongCompiler")
	if meta["cc"] != other || !strings.Contains(meta["output"].(string), "another processor") {
		t.Errorf("the metadata is %v", meta)
	}
	wantError(t, build(Options{CC: filepath.Join(dir, "none")}), TagCCNotFound, "Build->Options.compiler->FindCC.CCNotFound")

	target := targetOf(crossTarget, "")
	if cc, err := (&Options{CC: arm, Sysroot: "/arm"}).compiler(target); err != nil || cc.Path != arm || !slices.Equal(cc.Args, []string{"--sysroot=/arm"}) {
		t.Errorf("the compiler of -cc and -sysroot is %v, %v", cc, err)
	}
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang is not installed")
	}
	// The variable, and before it the flag. The compiler of CC is one for this machine.
	t.Setenv("CC", other)
	t.Setenv(SysrootVariable, "/of/the/variable")
	for _, tt := range []struct{ flag, want string }{{"", "/of/the/variable"}, {"/of/the/flag", "/of/the/flag"}} {
		cc, err := (&Options{Sysroot: tt.flag}).compiler(target)
		if err != nil || filepath.Base(cc.Path) != "clang" || !slices.Contains(cc.Args, "--sysroot="+tt.want) || cc.Args[0] != "--target=aarch64-linux-gnu" {
			t.Errorf("the compiler with -sysroot %q is %v, %v", tt.flag, cc, err)
		}
	}
	// For RISC-V there is another variable, another name of the target, and another
	// question to a compiler, which one for 32 bits answers with no.
	t.Setenv(SysrootVariableRISCV64, "/risc")
	risc := targetOf(riscvTarget, "")
	if cc, err := (&Options{}).compiler(risc); err != nil || cc.Args[0] != "--target=riscv64-linux-gnu" || cc.Args[1] != "--sysroot=/risc" {
		t.Errorf("the compiler for RISC-V is %v, %v", cc, err)
	}
	small := filepath.Join(dir, "clang-32")
	if err := os.WriteFile(small, []byte("#!/bin/sh\nshift\nexec clang --target=riscv32-linux-gnu \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := (&Options{CC: small}).compiler(risc)
	wantError(t, err, TagWrongCompiler, "Options.compiler->Compiler.writesFor.WrongCompiler")
	t.Setenv(SysrootVariableRISCV64, "")
	if _, err := (&Options{}).compiler(risc); err == nil || !strings.Contains(err.Error(), SysrootVariableRISCV64) {
		t.Errorf("a build for RISC-V without a sysroot: %v", err)
	}
	// The variable is for that target alone, and a build for this machine does not ask it.
	if dir := (&Options{}).sysroot(targetOf("android/arm64", "")); dir != "" {
		t.Errorf("the sysroot for Android is %s", dir)
	}
	if cc, err := (&Options{CC: "clang"}).compiler(targetOf("", "")); err != nil || cc.Args != nil {
		t.Errorf("the compiler for this machine is %v, %v", cc, err)
	}
}

// TestFindRunner has what starts a program for each target on machines with other programs.
// covers: VR-3303 VR-3305 VR-3345
// covers c: VR-3306
func TestFindRunner(t *testing.T) {
	noAndroid(t)
	if hostTarget() == crossTarget {
		t.Skip("this machine is the target")
	}
	for _, tt := range []struct {
		name                 string
		target, exec         string
		sysroot, variable    string
		there                []string
		command, env         string
		wantTag, wantMessage string
	}{
		{name: "this machine", there: []string{"qemu-aarch64-static"}},
		{name: "this machine by its name", target: hostTarget(), variable: "/arm"},
		{name: "a command for this machine", exec: " wrapper  -x ", command: "wrapper -x"},
		{name: "the emulator", target: crossTarget, there: []string{"qemu-aarch64", "qemu-aarch64-static"}, command: "/usr/bin/qemu-aarch64-static", env: "VAREMARA_EMULATOR=qemu-aarch64-static"},
		{name: "the other emulator", target: crossTarget, there: []string{"qemu-aarch64"}, command: "/usr/bin/qemu-aarch64", env: "VAREMARA_EMULATOR=qemu-aarch64"},
		{name: "with a sysroot", target: crossTarget, sysroot: "/arm", variable: "/other", there: []string{"qemu-aarch64-static"},
			command: "/usr/bin/qemu-aarch64-static", env: "VAREMARA_EMULATOR=qemu-aarch64-static QEMU_LD_PREFIX=/arm"},
		{name: "with the variable", target: crossTarget, variable: "/arm", there: []string{"qemu-aarch64-static"},
			command: "/usr/bin/qemu-aarch64-static", env: "VAREMARA_EMULATOR=qemu-aarch64-static QEMU_LD_PREFIX=/arm"},
		{name: "the emulator for RISC-V", target: riscvTarget, variable: "/arm", there: []string{"qemu-aarch64-static", "qemu-riscv64-static"},
			command: "/usr/bin/qemu-riscv64-static", env: "VAREMARA_EMULATOR=qemu-riscv64-static"},
		{name: "a command for another machine", target: crossTarget, exec: "ssh board", there: []string{"qemu-aarch64-static"}, command: "ssh board"},
		{name: "no emulator", target: crossTarget, wantTag: TagNoRunner, wantMessage: "cannot run a program for linux/arm64 on this machine: give -exec"},
		{name: "a system without one", target: TargetIOS, there: []string{"qemu-aarch64-static"}, wantTag: TagNoRunner, wantMessage: "cannot run a program for ios/arm64 on this machine: give -exec"},
		{name: "Android needs adb even with a Linux emulator", target: "android/arm64", there: []string{"qemu-aarch64-static"}, wantTag: TagNoDevice, wantMessage: "the program adb of Android's SDK"},
		{name: "a module", target: TargetWasi, there: []string{"node", "wasmtime"}, command: "/usr/bin/wasmtime run --dir=. -S inherit-env=y"},
		{name: "a module in node", target: TargetWasi, there: []string{"node"}, command: "/usr/bin/node --no-warnings --stack-size=4000 --input-type=module --eval " + wasiScript + " --"},
		{name: "a module and a command", target: TargetWasi, exec: "wasmer run", there: []string{"node"}, command: "wasmer run"},
		{name: "nothing for a module", target: TargetWasi, wantTag: TagNoRunner, wantMessage: "cannot run a program for wasip1/wasm32 on this machine: give -exec"},
		{name: "no target", target: "plan9/mips", wantTag: TagUnknownTarget, wantMessage: "there is no such target"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(SysrootVariable, tt.variable)
			r, err := (&Options{Target: tt.target, Sysroot: tt.sysroot}).FindRunner(tt.exec, lookIn(tt.there...))
			if tt.wantTag != "" {
				route := "Options.FindRunner." + tt.wantTag
				if tt.wantTag == TagNoDevice {
					route = "Options.FindRunner->Options.deviceRunner." + tt.wantTag
				}
				if tt.wantTag == TagUnknownTarget {
					route = "Options.FindRunner->ParseTarget." + tt.wantTag
				}
				wantError(t, err, tt.wantTag, route)
				if !strings.Contains(err.Error(), tt.wantMessage) {
					t.Errorf("the message is %q, want %q", err, tt.wantMessage)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(r.Command, " ") != tt.command || strings.Join(r.Env, " ") != tt.env {
				t.Errorf("the runner is %q with %q, want %q with %q", r.Command, r.Env, tt.command, tt.env)
			}
			want := append(slices.Clone(r.Command), "/tmp/app", "a", "b c")
			if got := r.Start("/tmp/app", "a", "b c").Args; !slices.Equal(got, want) {
				t.Errorf("the program is started with %q, want %q", got, want)
			}
		})
	}
}

// TestRunnerOpens: what runs a module is told which directories the module may open files
// in; a program that opens its files itself needs nothing.
//
// covers c: VR-3379
func TestRunnerOpens(t *testing.T) {
	for _, tt := range []struct {
		target, there string
		command, env  []string // what comes in addition
	}{
		{"", "", nil, nil},
		{crossTarget, "qemu-aarch64-static", nil, nil},
		{TargetWasi, "wasmtime", []string{"--dir=/a", "--dir=/b c"}, nil},
		{TargetWasi, "node", nil, []string{"VAREMARA_WASI_DIRS=/a:/b c"}},
	} {
		r, err := (&Options{Target: tt.target}).FindRunner("", lookIn(tt.there))
		if err != nil {
			t.Fatal(err)
		}
		got := r.Opens("/a", "", "relative", "/b c")
		if !slices.Equal(got.Command, append(slices.Clone(r.Command), tt.command...)) || !slices.Equal(got.Env, append(slices.Clone(r.Env), tt.env...)) {
			t.Errorf("%s with %s: %q and %q", tt.target, tt.there, got.Command, got.Env)
		}
	}
}

// TestLinuxAMD64Cross checks that a Mac can build for Linux without handing
// a Linux link to the host C compiler by mistake.
// covers c: VR-3304
func TestLinuxAMD64Cross(t *testing.T) {
	if hostTarget() == nativeTarget {
		t.Skip("linux/amd64 is the host")
	}
	opts := Options{Target: nativeTarget, Backend: BackendC, Dir: "../../testdata/run/3.4-hello", Output: filepath.Join(t.TempDir(), "hello")}
	_, err := Build(opts)
	meta := wantError(t, err, TagNoSysroot, "Build->Options.compiler.NoSysroot")
	if meta["target"] != nativeTarget || !strings.Contains(err.Error(), "-sysroot") || !strings.Contains(err.Error(), "-cc") {
		t.Errorf("missing cross compiler: %v, %v", err, meta)
	}
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("clang is not installed")
	}
	opts.CC, opts.Sysroot = "clang", "/amd64"
	cc, err := opts.compiler(targetOf(nativeTarget, ""))
	if err != nil || !slices.Contains(cc.Args, "--target=x86_64-linux-gnu") || !slices.Contains(cc.Args, "--sysroot=/amd64") {
		t.Errorf("clang for linux/amd64: %v, %v", cc, err)
	}
}
