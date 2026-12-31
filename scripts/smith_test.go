package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stubWays is a compiler, the generator of programs and cmd/mutants in one. A
// program that it builds prints 42, or 43 with the flag $WRONG; it refuses a
// build with the flag $REFUSES; and with $PID the program writes its number
// there and does not end, as cmd/mutants does itself, which without $PID prints
// the tests that it is to run and its arguments.
const stubWays = `#!/bin/sh
case $1 in
version) echo "varemara 1"; echo "  native: $NATIVE"; exit ;;
-seed) echo "program $2"; exit ;;
-test)
	[ -z "$PID" ] || { echo $$ >"$PID.new"; mv "$PID.new" "$PID"; exec sleep 60; }
	eval "cat ${2#sh }"; echo "arguments: $*"; exit ;;
esac
[ -z "$REFUSES" ] || case " $* " in *" $REFUSES "*) echo no >&2; exit 1 ;; esac
answer=42
[ -z "$WRONG" ] || case " $* " in *" $WRONG "*) answer=43 ;; esac
while [ "$1" != -o ]; do shift; done
if [ -n "$PID" ]; then
	cat >"$2" <<'PROGRAM'
#!/bin/sh
trap 'sleep 0.3; exit' TERM
echo $$ >"$PID.new"
mv "$PID.new" "$PID"
sleep 60
PROGRAM
else
	printf '#!/bin/sh\necho %s\n' "$answer" >"$2"
fi
chmod +x "$2"
`

// stubGCC is a gcc that says which compiler it is: clang, or itself.
const stubGCC = "#!/bin/sh\necho \"#define $GCC_IS 1\"\n"

// searchTree makes a repository with the scripts that look for mistakes of the
// compiler, and returns its directory and the environment of a machine whose
// gcc and whose native backend are as they are named.
func searchTree(t *testing.T, gcc, native string, env ...string) (string, []string) {
	t.Helper()
	for _, tool := range []string{"go", "git", "timeout"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: the scripts cannot run", tool)
		}
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	const hostGo = `#!/bin/sh
case "$1 $2" in
"env GOHOSTOS") echo "${TEST_HOST%/*}"; exit ;;
"env GOHOSTARCH") echo "${TEST_HOST#*/}"; exit ;;
esac
` + stubGo
	// The stub compiler emits shell scripts for both emulated targets.
	const emulator = "#!/bin/sh\nexec \"$@\"\n"
	const wineboot = `#!/bin/sh
[ "$HOLD_WINEBOOT" = true ] || exit 0
echo $$ >"$PID.new"
mv "$PID.new" "$PID"
exec sleep 60
`
	files := map[string]string{
		"bin/go": hostGo, "bin/gcc": stubGCC, "bin/clang": stubGCC, "stub": stubWays,
		"bin/qemu-aarch64-static": emulator, "bin/qemu-riscv64-static": emulator,
		"bin/wine": emulator, "bin/wineserver": "#!/bin/sh\nexit 0\n", "bin/wineboot": wineboot,
		"cmd/mutants/programs.txt": "3.1-hello\n4.2-more\n", "program.vare": "program\n",
	}
	for _, name := range []string{"portable.sh", "smith.sh", "smith-differs.sh", "smith-ways.txt", "smith-targets.txt", "smith-ways-android.txt", "mutants.sh"} {
		files["scripts/"+name] = read(t, name)
	}
	for name, text := range files {
		path := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(repo, "tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	return repo, append(append(os.Environ(),
		"PATH="+filepath.Join(repo, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STUB="+filepath.Join(repo, "stub"), "REAL_GO="+realGo, "TMPDIR="+filepath.Join(repo, "tmp"),
		"TEST_HOST="+forHost, "GCC_IS="+gcc, "NATIVE="+native, "WRONG=", "REFUSES=", "PID=", "VAREMARA="), env...)
}

// What gcc is, and what the native backend writes programs for.
const (
	isGCC     = "__GNUC__"
	isClang   = "__clang__"
	forHost   = "linux/amd64"
	forOthers = "none/none"
)

// checkRun runs a script in the tree and checks its exit code, parts of its
// output, and that it leaves nothing among the temporary files.
func checkRun(t *testing.T, repo string, env []string, code int, want []string, script string, args ...string) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{"scripts/" + script}, args...)...)
	cmd.Dir, cmd.Env = repo, env
	out, err := cmd.CombinedOutput()
	if got := cmd.ProcessState.ExitCode(); got != code {
		t.Errorf("exit code %d, want %d: %v\n%s", got, code, err, out)
	}
	for _, part := range want {
		if !strings.Contains(string(out), part) {
			t.Errorf("no %q in:\n%s", part, out)
		}
	}
	nothingLeft(t, repo)
}

func nothingLeft(t *testing.T, repo string) {
	t.Helper()
	left, err := os.ReadDir(filepath.Join(repo, "tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("left among the temporary files: %v", left)
	}
}

// TestSmithWays: smith.sh compares the ways that the machine has, names those
// that it leaves out, and never counts what cannot be built here as a mistake of
// the compiler.
func TestSmithWays(t *testing.T) {
	t.Parallel()
	const noNative = "without the way native, which needs a native backend for this machine\n"
	for _, tt := range []struct {
		name, gcc, native string
		env, args         []string
		code              int
		want              []string
		kept              []string // of the program 7
	}{
		{"every way", isGCC, forHost, nil, nil, 0, []string{"programs: 2   ways: 13   differences: 0   refused by the compiler: 0   too slow: 0\n"}, nil},
		{"native on Apple silicon", isClang, "darwin/arm64", []string{"TEST_HOST=darwin/arm64"}, nil, 0, []string{"without the way native-checked, which needs the native validator for linux/amd64", "ways: 9   differences: 0"}, nil},
		{"checked native on Apple silicon", isClang, "darwin/arm64", []string{"TEST_HOST=darwin/arm64"}, []string{"-ways", "native native-checked"}, 77, []string{"the way native-checked needs what is not here: the native validator for linux/amd64"}, nil},
		{"on a Mac", isClang, forOthers, nil, nil, 0, []string{noNative, "without the way native-checked, which", "without the way gcc: gcc is clang here\n",
			"without the way gcc-release: gcc", "smith.sh: the way gcc-strict: gcc is clang here\n", "programs: 2   ways: 8   differences: 0"}, nil},
		{"a difference on a Mac", isClang, forOthers, []string{"WRONG=-strict-c"}, nil, 1, []string{"seed 7: different: gcc-strict", "ways: 8   differences: 2   refused by the compiler: 0"},
			[]string{"clang.exit", "clang.stderr", "clang.stdout", "gcc-strict.exit", "gcc-strict.stderr", "gcc-strict.stdout", "main.vare"}},
		{"a program that is refused", isGCC, forHost, []string{"REFUSES=-release"}, nil, 1, []string{"seed 8: refused: gcc-release clang-release", "refused by the compiler: 2"},
			[]string{"clang-release.build", "gcc-release.build", "main.vare", "native.exit", "native.stderr", "native.stdout"}},
		{"a way that is named and not here", isClang, forOthers, nil, []string{"-ways", "native gcc"}, 77, []string{"smith.sh: the way native needs what is not here: a native backend for this machine\n"}, nil},
		{"the ways of gcc by name", isClang, forOthers, nil, []string{"-ways", "gcc gcc-strict"}, 0, []string{"the way gcc: gcc is clang here\n", "ways: 2   differences: 0"}, nil},
		{"no such way", isGCC, forHost, nil, []string{"-ways", "none"}, 2, []string{"scripts/smith.sh -minutes N"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo, env := searchTree(t, tt.gcc, tt.native, tt.env...)
			checkRun(t, repo, env, tt.code, tt.want, "smith.sh", append([]string{"-programs", "2", "-from", "7", "-jobs", "2", "-keep", filepath.Join(repo, "keep")}, tt.args...)...)
			var kept []string
			if entries, err := os.ReadDir(filepath.Join(repo, "keep", "7")); err == nil {
				for _, e := range entries {
					kept = append(kept, e.Name())
				}
			}
			if !slices.Equal(kept, tt.kept) {
				t.Errorf("kept %v, want %v", kept, tt.kept)
			}
		})
	}
}

// TestSmithDiffersWays: smith-differs.sh ends with 0 for a difference alone, and
// with 2 when this machine cannot compare the two ways.
func TestSmithDiffersWays(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, gcc, native, a, b string
		env                     []string
		code                    int
		want                    string
	}{
		{"the same", isGCC, forHost, "native", "gcc-strict", nil, 1, ""},
		{"another output", isGCC, forHost, "native", "gcc-strict", []string{"WRONG=-strict-c"}, 0, ""},
		{"refused by the first", isGCC, forHost, "gcc-strict", "native", []string{"REFUSES=-strict-c"}, 1, ""},
		{"refused by the second", isGCC, forHost, "native", "gcc-strict", []string{"REFUSES=-strict-c"}, 0, ""},
		{"no native backend for the first", isClang, forOthers, "native", "clang", nil, 2, "the way native needs what is not here: a native backend"},
		{"no native backend for the second", isClang, forOthers, "clang", "native-checked", nil, 2, "the way native-checked needs what is not here: a native backend"},
		{"a gcc that is clang and clang", isClang, forOthers, "clang-release", "gcc-release", nil, 2, "gcc is clang here: clang-release and gcc-release are the same way"},
		{"a gcc that is clang in two ways", isClang, forOthers, "gcc", "gcc-strict", []string{"WRONG=-strict-c"}, 0, ""},
		{"gcc and clang", isGCC, forOthers, "gcc", "clang", nil, 1, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo, env := searchTree(t, tt.gcc, tt.native, tt.env...)
			checkRun(t, repo, env, tt.code, []string{tt.want}, "smith-differs.sh", tt.a, tt.b, "program.vare")
		})
	}
}

// TestSmithStopped: a signal to one of the scripts alone ends what it runs, and
// removes the temporary files.
func TestSmithStopped(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		script   string
		wineboot bool
		code     int
	}{
		{"scripts/smith.sh -programs 1 -jobs 1 -keep keep", false, 130},
		{"scripts/smith.sh -programs 1 -jobs 1 -keep keep -ways 'native native-windows'", false, 130},
		{"scripts/smith.sh -programs 1 -jobs 1 -keep keep -ways 'native native-windows'", true, 130},
		{"scripts/smith-differs.sh gcc gcc-strict program.vare", false, 143},
		{"scripts/mutants.sh internal/asm -memory 0", false, 143},
	} {
		name := tt.script
		if tt.wineboot {
			name += " during wineboot"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pid := filepath.Join(t.TempDir(), "pid")
			repo, env := searchTree(t, isGCC, forHost, "PID="+pid, "VAREMARA_WINEPREFIX=", fmt.Sprintf("HOLD_WINEBOOT=%t", tt.wineboot))
			gitCommit(t, repo, env)
			cmd := exec.Command("bash", "-c", `bash `+tt.script+` & script=$!
				i=0; until [ -s "$PID" ] || [ $i -ge 300 ]; do sleep 0.1; i=$((i + 1)); done
				kill "$script"; code=0; wait "$script" || code=$?
				kill -0 "$(cat "$PID")" && echo "it still runs"; exit "$code"`)
			cmd.Dir, cmd.Env = repo, env
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != tt.code || strings.Contains(string(out), "it still runs") {
				t.Errorf("exit code %d, want %d and no process: %v\n%s", code, tt.code, err, out)
			}
			nothingLeft(t, repo)
			noWork(t, repo)
		})
	}
}

// gitCommit makes the tree a repository with a commit, which mutants.sh names.
func gitCommit(t *testing.T, repo string, env []string) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "one"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(slices.Clone(env), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.org", "GIT_CONFIG_GLOBAL="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
}

// noWork checks that mutants.sh removed the copies of the module.
func noWork(t *testing.T, repo string) {
	t.Helper()
	if left, err := filepath.Glob(filepath.Join(repo, ".git", "mutants", "work.*")); err != nil || len(left) > 0 {
		t.Errorf("left: %v, %v", left, err)
	}
}

// TestMutantsKilled: mutants.sh names the directory that a run which SIGKILL ended
// left, and neither that of a run that goes on nor removes any.
func TestMutantsKilled(t *testing.T) {
	t.Parallel()
	repo, env := searchTree(t, isGCC, forHost)
	gitCommit(t, repo, env)
	ended := exec.Command("true")
	if err := ended.Run(); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(repo, ".git", "mutants")
	left := filepath.Join(kept, fmt.Sprintf("work.%d.aaaaaa", ended.Process.Pid))
	runs := filepath.Join(kept, fmt.Sprintf("work.%d.aaaaaa", os.Getpid()))
	for _, dir := range []string{left, runs} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "scripts/mutants.sh", "internal/asm", "-memory", "0")
	cmd.Dir, cmd.Env = repo, env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if n := strings.Count(string(out), "a run that was killed left "); n != 1 || !strings.Contains(string(out), filepath.Base(left)+": ") {
		t.Errorf("want one line, with %s:\n%s", filepath.Base(left), out)
	}
	have, err := filepath.Glob(filepath.Join(kept, "work.*"))
	if err != nil || len(have) != 2 || !slices.Contains(have, left) || !slices.Contains(have, runs) {
		t.Errorf("the directories are %v (%v), want %s and %s", have, err, left, runs)
	}
}

// TestMutantsWays: mutants.sh runs the test programs with the compiler that the
// machine has, says when they do not run, and records nothing that is not of
// Linux.
func TestMutantsWays(t *testing.T) {
	t.Parallel()
	const variants = `-run '^TestRun$/^programs$/^(3\.1-hello|4\.2-more)$/^(`
	for _, tt := range []struct {
		name, system, gcc, native string
		args                      []string
		code                      int
		want                      []string
	}{
		{"the C backend with gcc", "Linux", isGCC, forHost, []string{"internal/cgen", "-memory", "0"}, 0, []string{variants + `gcc|gcc-strict|gcc-checked)$'`, ".alive internal/cgen\n"}},
		{"the C backend on a Mac", "Darwin", isClang, forOthers, []string{"internal/cgen", "-memory", "0"}, 0, []string{variants + `clang|clang-strict|clang-checked)$'`}},
		{"the native backend", "Linux", isGCC, forHost, []string{"internal/native", "-memory", "0", "-again"}, 0, []string{variants + `native|native-checked)$'`, "-again internal/native internal/native/amd64 internal/native/fix internal/native/walk\n"}},
		{"the arm64 backend on Apple silicon", "Darwin", isClang, "darwin/arm64", []string{"internal/native/arm64", "-memory", "0"}, 0, []string{variants + `native|native-nosimd)$'`}},
		{"the object writer on Apple silicon", "Darwin", isClang, "darwin/arm64", []string{"internal/obj", "-memory", "0"}, 0, []string{variants + `native)$'`}},
		{"the native backend on a Mac", "Darwin", isClang, forOthers, []string{"internal/asm", "-memory", "0"}, 0, []string{"mutants.sh: no native backend for this machine: the test programs do not run"}},
		{"a limit on a Mac", "Darwin", isClang, forOthers, []string{"internal/native", "-memory", "2"}, 0, []string{"ulimit -v $(($(ps -o vsz= -p $$) + 2048 * 1024)) || exit 1\ngo test -vet=off -count=1 -run '^TestListing$' ./internal/native/amd64 &&\n"}},
		{"no limit for the address sanitizer on a Mac", "Darwin", isClang, forOthers, []string{"internal/cgen"}, 2, []string{"mutants.sh: the address sanitizer in the tests of internal/cgen cannot run with a limit"}},
		{"the files of a name", "Darwin", isClang, forOthers, []string{"internal/asm", "-memory", "0", "-only", "a*.go", "-sample", "7"}, 0, []string{"internal-asm-only-sample.alive", "-only a*.go -sample 7 internal/asm\n"}},
		{"a record on Linux", "Linux", isGCC, forHost, []string{"internal/asm", "-memory", "0", "-record"}, 0, []string{"-record internal/asm\n"}},
		{"a record on a Mac", "Darwin", isClang, forOthers, []string{"internal/asm", "-memory", "0", "-record"}, 2, []string{"is of runs on Linux"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo, env := searchTree(t, tt.gcc, tt.native)
			if tt.system == "Darwin" {
				env = append(env, "TEST_HOST=darwin/arm64")
			}
			if err := os.WriteFile(filepath.Join(repo, "bin", "uname"), []byte("#!/bin/sh\necho "+tt.system+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			gitCommit(t, repo, env)
			checkRun(t, repo, env, tt.code, tt.want, "mutants.sh", tt.args...)
			noWork(t, repo)
		})
	}
}
