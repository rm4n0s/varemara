//go:build unix

package e2e

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/testutil"
)

// The compiler under bad conditions (SPEC §22.14): each test makes something go
// wrong around a build, and looks at what the compiler says, at its exit code, and
// at what lies on the disk afterwards.

// before is what an earlier build has left under the name of the output.
const before = "the program of an earlier build"

// An anomaly is one thing that goes wrong.
type anomaly struct {
	name     string
	backends []string // native and c when nil
	flags    []string
	files    map[string]string // more files of the module; one that starts with #! can be run
	env      []string
	shell    string // what a shell does before it becomes the compiler
	change   func(t *testing.T, s *scene)

	// For what happens in the middle of a build: the phase at which it waits, and
	// what happens then. The build goes on afterwards.
	phase string
	then  func(t *testing.T, s *scene)
	// Or a file that a tool makes when it has started.
	begun string

	code  int
	says  string // a pattern for a part of the standard error output
	route string // the end of the route of the error
	gone  bool   // the program of the earlier build is taken away (SPEC §22.4)
	built bool   // the program is built all the same
	weak  bool   // the compiler had no time to take away its temporary files
}

// A scene is the place where it happens.
type scene struct {
	compiler string
	module   string // the directory of the module
	bin      string // the directory of the output
	tmp      string // the directory for temporary files
	cache    string
	process  *os.Process
}

// A C compiler, and a validator, that does what is given. The first asks for
// nothing but its version and flags; the second answers with its version.
func ccThat(does string) string {
	return "#!/bin/sh\ncase \" $* \" in *' --version '*|*' -E '*) exit 0;; esac\n" + does + "\n"
}
func validatorThat(does string) string {
	return "#!/bin/sh\n[ \"$1\" = -version ] && exec \"$VARECHECK\" -version\n" + does + "\n"
}

// waits is a tool that says that it has begun and does not end by itself.
const waits = `: > "$BEGUN"; sleep 600`

func anomalies(t *testing.T) []anomaly {
	remove := func(name string) func(*testing.T, *scene) {
		return func(t *testing.T, s *scene) {
			if err := os.Remove(filepath.Join(s.module, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	mode := func(perm fs.FileMode, place func(s *scene) string) func(*testing.T, *scene) {
		return func(t *testing.T, s *scene) {
			if os.Geteuid() == 0 {
				t.Skip("nothing is forbidden to root")
			}
			name := place(s)
			if err := os.Chmod(name, perm); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(name, 0o755) })
		}
	}
	send := func(sig syscall.Signal) func(*testing.T, *scene) {
		return func(t *testing.T, s *scene) {
			if err := s.process.Signal(sig); err != nil {
				t.Fatal(err)
			}
		}
	}
	native, throughC := []string{"native"}, []string{"c"}
	tools := func(name, text string) map[string]string { return map[string]string{"tools/" + name: text} }
	cc, validator := []string{"-cc", "tools/cc"}, []string{"-checked", "-validator", "tools/varecheck"}

	list := []anomaly{
		{name: "nothing", built: true},
		{name: "a source file that cannot be read", change: mode(0, func(s *scene) string { return filepath.Join(s.module, "more.vare") }),
			code: 2, says: `more\.vare: permission denied`, route: "ReadFile.SourceReadFailed"},
		{name: "a source file that goes away", phase: "listed", then: remove("more.vare"),
			code: 2, says: `more\.vare: no such file or directory`, route: "ReadFile.SourceReadFailed"},
		{name: "a directory that cannot be written to", change: mode(0o555, func(s *scene) string { return s.bin }),
			code: 2, says: `bin/app: permission denied`, route: "Output.create.ExeWriteFailed", backends: native},
		{name: "a directory that cannot be written to, through C", change: mode(0o555, func(s *scene) string { return s.bin }),
			code: 2, says: `(?i)permission denied`, route: "RunCC.CCFailed", backends: throughC},
		{name: "no room for the program", shell: "ulimit -f 8", backends: native,
			code: 2, says: `bin/app: file too large`, route: "WriteExecutable.ExeWriteFailed"},
		{name: "no room for the C", shell: "ulimit -f 8", backends: throughC,
			code: 2, says: `/varemara-build-[0-9]+/[^:\n]+\.(c|h): file too large`, route: "Build->cDriver.compile->cDriver.stage.CWriteFailed"},
		{name: "no room for the lowered form", shell: "ulimit -f 8", flags: []string{"-checked"},
			code: 2, says: `app\.low: file too large`, route: "WriteFile.LoweredWriteFailed"},
		{name: "too little memory", shell: littleMemory(runtime.GOOS), code: 2, says: `(?i)memory`, weak: true},

		{name: "no C compiler", flags: []string{"-cc", "tools/none"}, backends: throughC,
			code: 2, says: `no C compiler found`, route: "FindCC.CCNotFound"},
		{name: "no validator", flags: []string{"-checked", "-validator", "tools/none"}, gone: true,
			code: 2, says: `-checked needs the validator`, route: "askValidator.ValidatorMissing"},
		{name: "a validator that is killed", flags: validator, files: tools("varecheck", validatorThat("kill -9 $$")), gone: true,
			code: 2, says: `the validator failed`, route: "validate.ValidatorFailed"},
		{name: "a validator that shows nothing", flags: validator, gone: true,
			files: tools("varecheck", validatorThat(`echo "main.main: not shown: no"; echo '{"version":"'$("$VARECHECK" -version | cut -d" " -f2)'","functions":1,"functionsShown":0}'; exit 1`)),
			code:  1, says: `main\.main: not shown: no\n.*the build is not checked; no file was written`},

		{name: "a manifest that cannot be written", flags: []string{"-manifest", "none/app.json"}, built: true,
			code: 2, says: `none/app\.json: no such file or directory`, route: "WriteManifest->writeText->WriteFile->Output.create.ManifestWriteFailed"},
		{name: "a file with the name of the directory of -keep", flags: []string{"-keep", "more.vare"},
			code: 2, says: `more\.vare: not a directory`, route: "WriteFailed"},

		{name: "a cache that cannot be written", backends: native, env: []string{"XDG_CACHE_HOME=/dev/null"}, built: true},
	}
	// Fail once while compiling a source and once while linking. For the
	// latter, let cc write the objects so that the build reaches the link.
	const compile = "cDriver.run.CCFailed"
	const link = "RunCC.CCFailed"
	const compileObjects = `case " $* " in *' -c '*) exec cc "$@";; esac
`
	for _, test := range []struct{ name, script, says, linkSays string }{
		{"fails", "echo oh no >&2; exit 3", `exit status 3(.*\n)*.*output: oh no`, ""},
		{"is killed", "kill -9 $$", `signal: killed`, ""},
		{"writes half the output and is killed", `while [ "$1" != -o ]; do shift; done; echo half > "$2"; kill -9 $$`, `signal: killed`, ""},
		{"writes nothing", "exit 0", `the C compiler produced no object`, "the C compiler says that all is well and has written nothing"},
	} {
		a := anomaly{name: "a C compiler that " + test.name, flags: cc, backends: throughC, code: 2,
			files: tools("cc", ccThat(test.script)), says: test.says, route: compile}
		list = append(list, a)
		a.name += " at link time"
		a.files, a.route = tools("cc", ccThat(compileObjects+test.script)), link
		if test.linkSays != "" {
			a.says = test.linkSays
		}
		list = append(list, a)
	}
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		stopped := func(a anomaly) anomaly {
			a.name += ", " + sig.String()
			a.then, a.code, a.says, a.route = send(sig), 128+int(sig), "the build was stopped: the compiler got the signal "+sig.String(), "goOn.Stopped"
			return a
		}
		for _, phase := range []string{"listed", "lowered", "written"} {
			list = append(list, stopped(anomaly{name: "stopped when it is " + phase, phase: phase}))
		}
		list = append(list,
			stopped(anomaly{name: "stopped while the program has no name, checked", phase: "written", flags: []string{"-checked"}}),
			stopped(anomaly{name: "stopped in the C compiler", begun: "tools/begun", flags: cc, files: tools("cc", ccThat(waits)), backends: throughC}),
			stopped(anomaly{name: "stopped in the validator", begun: "tools/begun", flags: validator, files: tools("varecheck", validatorThat(waits))}))
	}
	return append(list, anomaly{name: "killed", phase: "written", then: send(syscall.SIGKILL), code: -1, weak: true},
		anomaly{name: "killed in the C compiler", begun: "tools/begun", flags: cc, files: tools("cc", ccThat(": > \"$BEGUN\"; exec sleep 600")), backends: throughC,
			then: send(syscall.SIGKILL), code: -1, weak: true})
}

// TestAnomalies makes each of them happen. Every time the compiler says what went
// wrong and ends with a code that is not 0; the program of an earlier build is as it
// was, and no other file is there. On a machine that runs no program of the native
// backend, that backend writes one for Linux (testutil.BuildLinuxCompiler): what goes
// wrong around the build is the same.
// covers: VR-2110 VR-2111 VR-3278 VR-3279 VR-3280 VR-3282 VR-3283
func TestAnomalies(t *testing.T) {
	compilers := map[string]string{"native": testutil.BuildLinuxCompiler(t), "c": testutil.BuildCompiler(t)}
	for _, a := range anomalies(t) {
		backends := a.backends
		if backends == nil {
			backends = []string{"native", "c"}
		}
		for _, backend := range backends {
			t.Run(a.name+"/"+backend, func(t *testing.T) {
				if backend == "c" {
					testutil.NeedCC(t)
				}
				t.Parallel()
				a.run(t, compilers[backend], backend)
			})
		}
	}
}

func (a anomaly) run(t *testing.T, compiler, backend string) {
	if a.code > 128 {
		heard(t, syscall.Signal(a.code-128))
	}
	root := t.TempDir()
	s := &scene{compiler: compiler, module: filepath.Join(root, "module"), bin: filepath.Join(root, "module", "bin"), tmp: filepath.Join(root, "tmp"), cache: filepath.Join(root, "cache")}
	begun, goFile := filepath.Join(s.module, "tools", "begun"), filepath.Join(root, "go")
	files := map[string]string{
		"vare.mod":  "module example.org/app\n",
		"main.vare": "package main\n\nfunc main() { println(more()) }\n",
		"more.vare": "package main\n\nfunc more() int { return 7 }\n",
		"bin/app":   before,
		"tools/x":   "",
	}
	for name, text := range a.files {
		files[name] = text
	}
	for name, text := range files {
		perm := fs.FileMode(0o644)
		if strings.HasPrefix(text, "#!") {
			perm = 0o755
		}
		name = filepath.Join(s.module, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(text), perm); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(s.tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	if a.change != nil {
		a.change(t, s)
	}

	args := append(append([]string{"build", "-backend", backend, "-o", "bin/app"}, a.flags...), ".")
	cmd := exec.Command(compiler, args...)
	if a.shell != "" {
		cmd = exec.Command("sh", append([]string{"-c", a.shell + ` && exec "$0" "$@"`, compiler}, args...)...)
	}
	cmd.Dir = s.module
	cmd.Env = append(os.Environ(), "TMPDIR="+s.tmp, "XDG_CACHE_HOME="+s.cache, "BEGUN="+begun, "VARECHECK="+filepath.Join(filepath.Dir(compiler), "varecheck"))
	cmd.Env = append(cmd.Env, a.env...)
	if a.phase != "" {
		cmd.Env = append(cmd.Env, "VAREMARA_TEST_STOP="+a.phase, "VAREMARA_TEST_GO="+goFile)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	s.process = cmd.Process
	ended := make(chan struct{})
	go func() {
		_ = cmd.Wait() // the code is looked at below
		close(ended)
	}()
	if a.then != nil {
		sign := goFile + ".waiting"
		if a.begun != "" {
			sign = begun
		}
		wait(t, ended, sign, &stderr)
		a.then(t, s)
		if a.phase != "" && a.code < 128 && a.code >= 0 {
			if err := os.WriteFile(goFile, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	select {
	case <-ended:
	case <-time.After(3 * time.Minute):
		_ = cmd.Process.Kill()
		<-ended
		t.Fatalf("the compiler does not end\n%s", &stderr)
	}

	code, said := cmd.ProcessState.ExitCode(), stderr.String()
	if code != a.code || !regexp.MustCompile(a.says).MatchString(said) || (a.says == "" && a.code == 0 && said != "") {
		t.Errorf("exit code %d, want %d\n%s\nwant %q", code, a.code, said, a.says)
	}
	if a.route != "" && !regexp.MustCompile(`(?m)^  route: .*`+regexp.QuoteMeta(a.route)+`$`).MatchString(said) {
		t.Errorf("the route is not one to %s:\n%s", a.route, said)
	}

	// What lies there.
	program, err := os.ReadFile(filepath.Join(s.bin, "app"))
	switch {
	case a.gone:
		if !os.IsNotExist(err) {
			t.Errorf("a program is there (%v)", err)
		}
	case err != nil:
		t.Errorf("the program is gone: %v", err)
	case a.built:
		saysSeven(t, filepath.Join(s.bin, "app"), backend)
	case string(program) != before:
		t.Errorf("the program of the earlier build is another one, of %d bytes", len(program))
	}
	if a.begun != "" && (!a.weak || runtime.GOOS == "linux") {
		processesGone(t, begun)
	}
	if a.weak {
		return
	}
	goos := runtime.GOOS
	if backend == "native" {
		goos = "linux"
	}
	want := programFiles(goos, a.gone, a.built)
	if got := names(t, s.bin); !slices.Equal(got, want) {
		t.Errorf("the directory of the program has %q, want %q", got, want)
	}
	if got := names(t, s.tmp); len(got) > 0 {
		t.Errorf("the directory for temporary files has %q", got)
	}
}

// saysSeven asks that the program, which the backend wrote, writes 7. One of the native
// backend is for Linux, and where it does not run it is looked at.
func saysSeven(t *testing.T, program, backend string) {
	t.Helper()
	if backend == "native" && !testutil.Native() {
		if info, err := os.Stat(program); err != nil || info.Mode()&0o100 == 0 {
			t.Errorf("the program cannot be started (%v)", err)
		}
		checkLinuxProgram(t, readFile(t, program))
		return
	}
	if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != "7\n" {
		t.Errorf("the program says %q (%v)", out, err)
	}
}

// littleMemory is what a shell on the system goos does to give the compiler 300 MB of
// addresses. A process of a Mac has more than 400 GB of them when it starts, and a
// limit below those is refused: there the 300 MB are counted from what the shell has.
func littleMemory(goos string) string {
	if goos == "darwin" {
		return "ulimit -v $(($(ps -o vsz= -p $$) + 300000))"
	}
	return "ulimit -v 300000"
}

// programFiles returns the names that lie in the directory of the program app after a
// build on the system goos: none when the program was taken away, and app otherwise. A
// program that was built for macOS has its debug information in a directory beside it
// (SPEC §23.1), and the one of the earlier build, which is no program, has none.
func programFiles(goos string, gone, built bool) []string {
	switch {
	case gone:
		return nil
	case built && goos == "darwin":
		return []string{"app", "app.dSYM"}
	}
	return []string{"app"}
}

// TestProgramFiles has the names for both systems, and TestAnomalies asks for those of
// this one.
func TestProgramFiles(t *testing.T) {
	for _, tt := range []struct {
		goos        string
		gone, built bool
		want        []string
	}{
		{"linux", false, true, []string{"app"}},
		{"linux", false, false, []string{"app"}},
		{"linux", true, false, nil},
		{"darwin", false, true, []string{"app", "app.dSYM"}},
		{"darwin", false, false, []string{"app"}},
		{"darwin", true, false, nil},
	} {
		if got := programFiles(tt.goos, tt.gone, tt.built); !slices.Equal(got, tt.want) {
			t.Errorf("%s, gone %t, built %t: %q, want %q", tt.goos, tt.gone, tt.built, got, tt.want)
		}
	}
}

// heard skips the test when whoever started it has set the signal to be ignored, as
// a shell does with an interrupt for a command behind "&": the compiler keeps that.
func heard(t *testing.T, sig syscall.Signal) {
	t.Helper()
	if signal.Ignored(sig) {
		t.Skipf("the signal %s is set to be ignored", sig)
	}
}

// wait waits for a file that says that the build has come to a place.
func wait(t *testing.T, ended chan struct{}, file string, stderr *bytes.Buffer) {
	t.Helper()
	for range 60 * 200 {
		if _, err := os.Stat(file); err == nil {
			return
		}
		select {
		case <-ended:
			t.Fatalf("the build ended before it came to the place\n%s", stderr)
		case <-time.After(5 * time.Millisecond):
		}
	}
	t.Fatalf("after a minute there is no %s", file)
}

// names returns the names of what the directory has.
func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, e := range entries {
		list = append(list, e.Name())
	}
	return list
}

// processesGone checks that no process runs any more that a tool has started: each
// has the text in its environment. The system may need a moment to end them.
func processesGone(t *testing.T, text string) {
	t.Helper()
	var left []string
	for range 200 {
		environments, err := filepath.Glob("/proc/[0-9]*/environ")
		if err != nil {
			t.Fatal(err)
		}
		left = nil
		for _, name := range environments {
			if env, err := os.ReadFile(name); err == nil && bytes.Contains(env, []byte("BEGUN="+text+"\x00")) {
				left = append(left, filepath.Dir(name))
			}
		}
		if left == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("%q run on", left)
}

// TestDamagedCache: a program of the cache that is not the one that was written is
// built again, whatever part of the entry is damaged.
// covers: VR-2110
func TestDamagedCache(t *testing.T) {
	// The programs of the native backend alone are in the cache.
	compiler, root := testutil.BuildLinuxCompiler(t), t.TempDir()
	module := filepath.Join(root, "module")
	if err := os.MkdirAll(module, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"vare.mod": "module example.org/app\n", "main.vare": "package main\n\nfunc main() { println(7) }\n"} {
		if err := os.WriteFile(filepath.Join(module, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	build := func() []byte {
		t.Helper()
		cmd := exec.Command(compiler, "build", "-backend", "native", "-o", "app", ".")
		cmd.Dir, cmd.Env = module, append(os.Environ(), "XDG_CACHE_HOME="+filepath.Join(root, "cache"))
		if said, err := cmd.CombinedOutput(); err != nil || len(said) > 0 {
			t.Fatalf("%v\n%s", err, said)
		}
		saysSeven(t, filepath.Join(module, "app"), "native")
		return readFile(t, filepath.Join(module, "app"))
	}
	first := build()
	for _, damage := range []struct {
		name, ending string
		do           func(content []byte) []byte
	}{
		{"a byte of the program", ".program", func(c []byte) []byte { c[len(c)/2]++; return c }},
		{"half a program", ".program", func(c []byte) []byte { return c[:len(c)/2] }},
		{"no program", ".program", func([]byte) []byte { return nil }},
		{"half a list", ".json", func(c []byte) []byte { return c[:len(c)/2] }},
		{"a list that is none", ".json", func([]byte) []byte { return []byte("{}") }},
	} {
		entries, err := filepath.Glob(filepath.Join(root, "cache", "varemara", "programs", "*"+damage.ending))
		if err != nil || len(entries) != 1 {
			t.Fatalf("%s: the cache has %q (%v)", damage.name, entries, err)
		}
		content, err := os.ReadFile(entries[0])
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(entries[0], damage.do(bytes.Clone(content)), 0o644); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(build(), first) {
			t.Errorf("%s: the program is not the one of the first build", damage.name)
		}
		if again, err := os.ReadFile(entries[0]); err != nil || !bytes.Equal(again, content) {
			t.Errorf("%s: the entry is still damaged (%v)", damage.name, err)
		}
	}
}

// TestSignalsOfARun: what a signal does that the compiler gets while the program of
// "varemara run" runs: SIGTERM goes to the program too, and SIGINT, which a terminal
// gives to both, does not. The compiler waits for the program each time, has its
// exit code, and leaves no temporary file. A profile that the program did not come
// to write leaves the one from before. The program is built through C where the native
// backend writes none that runs.
// covers: VR-3278 VR-3281
func TestSignalsOfARun(t *testing.T) {
	how := []string{"-backend", "native"}
	if !testutil.Native() {
		testutil.NeedRuntime(t)
		how = []string{"-backend", "c", "-cc", testutil.AnyCC(t)}
	}
	compiler := testutil.BuildCompiler(t)
	const counts = "\nmode: statement\n"
	program := func(ends string) string {
		return `package main

import (
	"os"
	"time"
)

func main() {
	_ = os.WriteFile("begun", nil, 0o644)
	for i := 0; i < 6000; i++ {
		if _, err := os.Stat("end"); err == nil {
			` + ends + `
		}
		time.Sleep(10 * time.Millisecond)
	}
}
`
	}
	for _, tt := range []struct {
		name    string
		sig     syscall.Signal
		ends    string // what the program does when the file end is there
		code    int
		profile bool // it writes its profile
	}{
		{"SIGTERM", syscall.SIGTERM, "return", 128 + int(syscall.SIGTERM), false},
		{"SIGHUP", syscall.SIGHUP, "return", 128 + int(syscall.SIGHUP), false},
		{"SIGINT", syscall.SIGINT, "os.Exit(5)", 5, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			heard(t, tt.sig)
			root := t.TempDir()
			module, tmp := filepath.Join(root, "module"), filepath.Join(root, "tmp")
			for _, dir := range []string{module, tmp} {
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for name, text := range map[string]string{"vare.mod": "module example.org/app\n", "main.vare": program(tt.ends), "cover.out": before} {
				if err := os.WriteFile(filepath.Join(module, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(compiler, append(append([]string{"run"}, how...), "-cover", "-coverprofile", "cover.out", ".")...)
			goFile := filepath.Join(root, "continue")
			if err := os.WriteFile(goFile, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			cmd.Dir, cmd.Stderr = module, &stderr
			cmd.Env = append(testutil.CompilerEnv(compiler), "TMPDIR="+tmp, "VAREMARA_TEST_STOP=running", "VAREMARA_TEST_GO="+goFile)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			ended := make(chan struct{})
			go func() {
				_ = cmd.Wait()
				close(ended)
			}()
			// The child can write begun before the compiler has finished starting it.
			wait(t, ended, goFile+".waiting", &stderr)
			wait(t, ended, filepath.Join(module, "begun"), &stderr)
			if err := cmd.Process.Signal(tt.sig); err != nil {
				t.Fatal(err)
			}
			if tt.sig == syscall.SIGINT {
				select {
				case <-ended:
					t.Errorf("the compiler did not wait for the program\n%s", &stderr)
				case <-time.After(300 * time.Millisecond):
				}
				if err := os.WriteFile(filepath.Join(module, "end"), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			select {
			case <-ended:
			case <-time.After(time.Minute):
				_ = cmd.Process.Kill()
				t.Fatal("the compiler does not end")
			}
			if code := cmd.ProcessState.ExitCode(); code != tt.code || stderr.Len() > 0 {
				t.Errorf("exit code %d, want %d\n%s", code, tt.code, &stderr)
			}
			if got := names(t, tmp); len(got) > 0 {
				t.Errorf("the directory for temporary files has %q", got)
			}
			profile, err := os.ReadFile(filepath.Join(module, "cover.out"))
			if err != nil || strings.HasPrefix("\n"+string(profile), counts) != tt.profile || !tt.profile && string(profile) != before {
				t.Errorf("the profile is %q (%v)", profile, err)
			}
			if got := names(t, module); slices.ContainsFunc(got, func(name string) bool { return strings.HasPrefix(name, ".varemara-") }) {
				t.Errorf("the module has %q", got)
			}
		})
	}
}
