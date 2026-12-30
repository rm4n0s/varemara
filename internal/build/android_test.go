package build

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeNDK makes a directory like that of an NDK, with a clang that says what it is
// asked and files for the levels given.
func fakeNDK(t *testing.T, dir string, levels ...string) string {
	t.Helper()
	tools := filepath.Join(dir, "toolchains", "llvm", "prebuilt", "some-system")
	for _, triple := range androidTriples {
		for _, level := range levels {
			if err := os.MkdirAll(filepath.Join(tools, "sysroot", "usr", "lib", triple, level), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(tools, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "bin", "clang"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// noAndroid takes the variables away that name the tools of Android.
func noAndroid(t *testing.T) {
	t.Helper()
	for _, name := range []string{NDKVariable, SDKVariable, SerialVariable} {
		t.Setenv(name, "")
	}
}

// TestFindNDK: -ndk, then the variable, then the newest one of the SDK.
// covers: VR-3461
func TestFindNDK(t *testing.T) {
	noAndroid(t)
	sdk := t.TempDir()
	for _, version := range []string{"9.0.100", "30.0.16248370", "30.0.9", "notes"} {
		if err := os.MkdirAll(filepath.Join(sdk, "ndk", version), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct{ name, flag, ndk, sdk, want string }{
		{"nothing", "", "", "", ""},
		{"the flag first", "/of/the/flag", "/of/the/variable", sdk, "/of/the/flag"},
		{"then the variable", "", "/of/the/variable", sdk, "/of/the/variable"},
		{"then the newest one of the SDK", "", "", sdk, filepath.Join(sdk, "ndk", "30.0.16248370")},
		{"an SDK without one", "", "", t.TempDir(), ""},
	} {
		t.Setenv(NDKVariable, tt.ndk)
		t.Setenv(SDKVariable, tt.sdk)
		if got := (&Options{NDK: tt.flag}).findNDK(); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestAndroidCompiler: the clang of the NDK with the target and the level, and what is wrong without one.
// covers: VR-3461 VR-3462
func TestAndroidCompiler(t *testing.T) {
	noAndroid(t)
	ndk := fakeNDK(t, t.TempDir(), "21", "28", "35")
	clang := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", "some-system", "bin", "clang")
	for _, tt := range []struct {
		target string
		opts   Options
		want   string
	}{
		{"android/arm64", Options{NDK: ndk}, "--target=aarch64-linux-android28"},
		{"android/amd64", Options{NDK: ndk}, "--target=x86_64-linux-android28"},
		{"android/arm64", Options{NDK: ndk, AndroidAPI: 35}, "--target=aarch64-linux-android35"},
		{"android/arm64", Options{NDK: ndk, CC: "clang"}, "--target=aarch64-linux-android28"},
	} {
		cc, err := tt.opts.compiler(targetOf(tt.target, ""))
		if err != nil || cc.Path != clang || strings.Join(cc.Args, " ") != tt.want {
			t.Errorf("%s: %v, %v, want %s", tt.target, cc, err, tt.want)
		}
	}
	// A compiler that knows the target itself, as those of the NDK with a level in their name.
	if cc, err := (&Options{CC: clang}).compiler(targetOf("android/arm64", "")); err != nil || cc.Path != clang || cc.Args != nil {
		t.Errorf("the compiler of -cc is %v, %v", cc, err)
	}

	build := func(o Options) error {
		o.Dir, o.Output, o.Target = "../../testdata/run/3.4-hello", filepath.Join(t.TempDir(), "app"), "android/arm64"
		_, err := Build(o)
		return err
	}
	err := build(Options{})
	wantError(t, err, TagNoNDK, "Build->Options.compiler->Options.androidCompiler.NoNDK")
	for _, name := range []string{"-ndk", NDKVariable, SDKVariable} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%v does not name %s", err, name)
		}
	}
	empty := t.TempDir()
	if meta := wantError(t, build(Options{NDK: empty}), TagWrongNDK, "Build->Options.compiler->Options.androidCompiler.WrongNDK"); meta["ndk"] != empty {
		t.Errorf("the metadata is %v", meta)
	}
	err = build(Options{NDK: ndk, AndroidAPI: 27})
	if meta := wantError(t, err, TagUnknownAndroidAPI, "Build->Options.compiler->Options.androidCompiler.UnknownAndroidAPI"); meta["android-api"] != 27 {
		t.Errorf("the metadata is %v", meta)
	}
	if !strings.Contains(err.Error(), "21, 28, 35") {
		t.Errorf("%v does not name the levels", err)
	}
	needCC(t)
	host, err := FindCC("")
	if err != nil {
		t.Fatal(err)
	}
	wantError(t, build(Options{CC: "cc-of-nobody"}), TagCCNotFound, "Build->Options.compiler->Options.androidCompiler->FindCC.CCNotFound")
	wantError(t, build(Options{CC: host}), TagWrongCompiler, "Build->Options.compiler->Options.androidCompiler.WrongCompiler")
}

// TestAndroidAPIInTheCache: a program for another version of Android is another entry.
// covers: VR-3462
func TestAndroidAPIInTheCache(t *testing.T) {
	names := map[string]bool{}
	for _, o := range []Options{{Target: "android/arm64"}, {Target: "android/arm64", AndroidAPI: 30}, {Target: "android/amd64"}, {Target: crossTarget}} {
		names[entryName(o, "/some/package", "id")] = true
	}
	if len(names) != 4 {
		t.Errorf("four builds have %d entries", len(names))
	}
	if a, b := entryName(Options{Target: "android/arm64"}, "/p", "id"), entryName(Options{Target: "android/arm64", AndroidAPI: DefaultAndroidAPI}, "/p", "id"); a != b {
		t.Error("the level that is taken without the flag has another entry with it")
	}
}

// fakeAdb writes a program that does what adb does with devices whose files are
// below the directory root of this machine, and returns the directory that it is
// in. Every call is a line of the file calls.
func fakeAdb(t *testing.T, root string) string {
	t.Helper()
	dir := t.TempDir()
	text := `#!/bin/sh
root=` + root + `
echo "$*" | head -1 >>` + dir + `/calls
there() { printf '%s\n' "$1" | sed "s,/data/local/tmp,$root,g"; }
if [ "$1" = devices ]; then
    [ -f ` + dir + `/broken ] && { echo "no server" >&2; exit 1; }
    echo "List of devices attached"; cat ` + dir + `/devices 2>/dev/null; echo; exit 0
fi
serial=$2; shift 2
case $1 in
shell)
    case $2 in getprop*) cat "` + dir + `/$serial"; exit ;; esac
    # An environment and a group of its own, as on a device.
    if command -v setsid >/dev/null 2>&1; then
        exec env -i PATH="$PATH" setsid sh -c "$(there "$2")"
    fi
    # macOS has the system call but no setsid command.
    exec env -i PATH="$PATH" python3 -I -S -c '
import os, sys
os.setsid()
os.execvp("sh", ["sh", "-c", sys.argv[1]])' "$(there "$2")" ;;
exec-out) exec sh -c "$(there "$2")" ;;
push) # A directory that is not there gets what is in the one that is copied.
    to=$(there "$3"); [ -d "$to" ] || [ ! -d "$2" ] || set -- push "$2/." "$to"
    mkdir -p "$(dirname "$to")"; echo "1 file pushed"; exec cp -r "$2" "$to" ;;
pull) exec cp -r "$(there "$2")" "$3" ;;
esac
exit 1
`
	if err := os.WriteFile(filepath.Join(dir, "adb"), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestDeviceRunner: which device runs a program for Android, and why none does.
// covers: VR-3463
func TestDeviceRunner(t *testing.T) {
	noAndroid(t)
	const phone, emulator = "arm64-v8a,armeabi-v7a\n35\n", "x86_64,arm64-v8a\n37\n"
	for _, tt := range []struct {
		name    string
		devices string            // what stands in the list
		answers map[string]string // of each device
		serial  string            // ANDROID_SERIAL
		target  string
		api     int
		want    string // the device
		env     string
		message string
	}{
		{name: "none", target: "android/arm64", message: "there is no device in adb devices"},
		{name: "one that is not ready", devices: "a\tunauthorized\nb\toffline\n", target: "android/arm64", message: "there is no device in adb devices"},
		{name: "a phone", devices: "a\tdevice\n", answers: map[string]string{"a": phone}, target: "android/arm64", want: "a"},
		{name: "a phone for the other processor", devices: "a\tdevice\n", answers: map[string]string{"a": phone}, target: "android/amd64", message: "the device a has another processor (arm64-v8a,armeabi-v7a)"},
		{name: "the first that fits", devices: "a\tdevice\nb\tdevice\nc\tdevice\n", answers: map[string]string{"a": phone, "b": emulator, "c": emulator}, target: "android/amd64", want: "b"},
		{name: "a translator", devices: "b\tdevice\n", answers: map[string]string{"b": emulator}, target: "android/arm64", want: "b", env: "VAREMARA_EMULATOR=android-translator"},
		{name: "the one that is named", devices: "a\tdevice\nb\tdevice\n", answers: map[string]string{"a": phone, "b": emulator}, serial: "b", target: "android/arm64", want: "b", env: "VAREMARA_EMULATOR=android-translator"},
		{name: "the one that is named is not there", devices: "a\tdevice\n", answers: map[string]string{"a": phone}, serial: "z", target: "android/arm64", message: "the device z, which ANDROID_SERIAL names, is not in adb devices"},
		{name: "too old", devices: "a\tdevice\n", answers: map[string]string{"a": phone}, target: "android/arm64", api: 36, message: "the device a has the API level 35 of Android, and the program is for 36 and later (-android-api)"},
		{name: "one that does not answer", devices: "a\tdevice\n", target: "android/arm64", message: "the device a does not answer"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := fakeAdb(t, t.TempDir())
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			t.Setenv(SerialVariable, tt.serial)
			files := map[string]string{"devices": tt.devices}
			for serial, answer := range tt.answers {
				files[serial] = answer
			}
			for name, text := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			adb := func(name string) (string, error) { return filepath.Join(dir, name), nil }
			r, err := (&Options{Target: tt.target, AndroidAPI: tt.api}).FindRunner("", adb)
			if tt.message != "" {
				wantError(t, err, TagNoDevice, "Options.FindRunner->Options.deviceRunner.NoDevice")
				if !strings.Contains(err.Error(), tt.message) {
					t.Errorf("the message is %q, want %q", err, tt.message)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := r.Command[len(r.Command)-1]; got != tt.want || strings.Join(r.Env, " ") != tt.env {
				t.Errorf("the device is %s with %q, want %s with %q", got, r.Env, tt.want, tt.env)
			}
		})
	}
	dir := fakeAdb(t, t.TempDir())
	if err := os.WriteFile(filepath.Join(dir, "broken"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := (&Options{Target: "android/arm64"}).FindRunner("", func(name string) (string, error) { return filepath.Join(dir, name), nil })
	wantError(t, err, TagAdbFailed, "Options.FindRunner->Options.deviceRunner.AdbFailed")
	_, err = (&Options{Target: "android/arm64"}).FindRunner("", lookIn())
	wantError(t, err, TagNoDevice, "Options.FindRunner->Options.deviceRunner.NoDevice")
	if r, err := (&Options{Target: "android/arm64"}).FindRunner("ssh phone", lookIn()); err != nil || !slices.Equal(r.Command, []string{"ssh", "phone"}) || r.With("/dir", true, "/file").Env != nil {
		t.Errorf("with -exec: %v, %v", r, err)
	}
}

// TestAdbScript runs a program through the script and a program that takes the
// place of adb: what the program gets and gives back, and that nothing stays.
// covers: VR-3464
func TestAdbScript(t *testing.T) {
	noAndroid(t)
	root := t.TempDir()
	dir := fakeAdb(t, root)
	for name, text := range map[string]string{"devices": "phone\tdevice\n", "phone": "arm64-v8a\n35\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runner, err := (&Options{Target: "android/arm64"}).FindRunner("", func(name string) (string, error) { return filepath.Join(dir, name), nil })
	if err != nil {
		t.Fatal(err)
	}
	// The package of the program, in a module.
	module := t.TempDir()
	pkg := filepath.Join(module, "a dir", "pkg")
	for name, text := range map[string]string{
		"vare.mod": "module m\n", "testdata/top": "top", "a dir/testdata/middle": "middle", "a dir/pkg/testdata/own": "own", "a dir/pkg/beside": "beside",
	} {
		file := filepath.Join(module, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	program := filepath.Join(t.TempDir(), "program")
	text := `#!/bin/sh
case $1 in
sleep) echo $$ >"$2"; exec sleep 60 ;;
descriptor) if (: <&3) 2>/dev/null; then echo open; else echo closed; fi; exit ;;
esac
for a in "$@"; do printf '<%s>\n' "$a"; done
echo "$VAREMARA_ONE|$VAREMARA_ADB_DIR$VAREMARA_ADB_FILES|$OTHER" >&2
read line; echo "in: $line"
cat ../../testdata/top ../testdata/middle testdata/own beside; echo
echo "profile" > "$2"; echo "cover" > "$VAREMARA_COVER_FILE"; echo evidence >&3
[ -d "$TMPDIR" ] && echo tmp
exit 7
`
	if err := os.WriteFile(program, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	// Only a translated test needs to reserve descriptor 3 before startup.
	for _, tt := range []struct {
		name, dir, emulator, want string
	}{
		{"translated test", pkg, translatorName, "open"},
		{"translated program", "", translatorName, "closed"},
		{"device test", pkg, "", "closed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := runner.With(tt.dir, false)
			cmd := r.Start(program, "descriptor")
			cmd.Env = append(append(os.Environ(), r.Env...), emulatorVariable+"="+tt.emulator, adbFD3Variable+"=")
			if got, err := cmd.CombinedOutput(); err != nil || strings.TrimSpace(string(got)) != tt.want {
				t.Errorf("descriptor 3: got %q, %v, want %s", got, err, tt.want)
			}
			wantNothingLeft(t, root)
		})
	}
	out := t.TempDir()
	profile, cover, evidence := filepath.Join(out, "cpu.out"), filepath.Join(out, "cover.out"), filepath.Join(out, "evidence")
	fd3, err := os.Create(evidence)
	if err != nil {
		t.Fatal(err)
	}
	r := runner.With(pkg, true, profile, cover)
	r.Env = append(r.Env, emulatorVariable+"="+translatorName) // evidence takes precedence
	cmd := r.Start(program, "-cpuprofile", profile, `it's "$HOME" * `, "", "two\nlines")
	cmd.Env = append(append(os.Environ(), "VAREMARA_ONE=a 'b'", "OTHER=x", "VAREMARA_COVER_FILE="+cover), r.Env...)
	cmd.Stdin = strings.NewReader("a line\n")
	cmd.ExtraFiles = []*os.File{fd3}
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if err := fd3.Close(); err != nil {
		t.Fatal(err)
	}
	if code := cmd.ProcessState.ExitCode(); code != 7 {
		t.Fatalf("exit code %d (%v)\n%s%s", code, err, stdout.String(), stderr.String())
	}
	lines := strings.SplitN(stdout.String(), "\n", 3)
	if lines[0] != "<-cpuprofile>" || !strings.HasPrefix(lines[1], "<"+root+"/vare-") || !strings.HasSuffix(lines[1], "/out0/cpu.out>") {
		t.Errorf("the first arguments are %q", lines[:2])
	}
	if want := "<it's \"$HOME\" * >\n<>\n<two\nlines>\nin: a line\ntopmiddleownbeside\ntmp\n"; lines[2] != want {
		t.Errorf("the output ends with %q, want %q", lines[2], want)
	}
	if want := "a 'b'||\n"; stderr.String() != want {
		t.Errorf("the standard error output is %q, want %q", stderr.String(), want)
	}
	for file, want := range map[string]string{profile: "profile\n", cover: "cover\n", evidence: "evidence\n"} {
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Errorf("%s has %q, %v, want %q", file, got, err, want)
		}
	}
	wantNothingLeft(t, root)
	stopsTheProgram(t, runner, program)
	wantNothingLeft(t, root)

	// A device that has gone.
	cmd = runner.Start(filepath.Join(out, "none"))
	said, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState.ExitCode() != 125 || !strings.Contains(string(said), "cannot copy "+filepath.Join(out, "none")+" to the device phone: ") {
		t.Errorf("a program that is not there: %v\n%s", err, said)
	}
	wantNothingLeft(t, root)
}

// stopsTheProgram sends the script a signal while its program runs on the device,
// and looks whether the program has ended.
func stopsTheProgram(t *testing.T, runner Runner, program string) {
	t.Helper()
	running := filepath.Join(t.TempDir(), "running")
	cmd := runner.Start(program, "sleep", running)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := 0
	for end := time.Now().Add(time.Minute); pid == 0 && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		text, _ := os.ReadFile(running) // it is not there yet
		pid, _ = strconv.Atoi(strings.TrimSpace(string(text)))
	}
	if pid == 0 {
		t.Error("the program did not start")
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait() // what it ended with is in its state
	if code := cmd.ProcessState.ExitCode(); code != 128+15 {
		t.Errorf("after a signal the exit code is %d", code)
	}
	if err := syscall.Kill(pid, 0); err == nil {
		t.Errorf("the program %d runs on after the signal", pid)
	}
}

// wantNothingLeft looks for files that a program left on the device.
func wantNothingLeft(t *testing.T, root string) {
	t.Helper()
	left, err := os.ReadDir(root)
	if err != nil || len(left) > 0 {
		t.Errorf("on the device stays %v, %v", left, err)
	}
}
