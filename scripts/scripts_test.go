// Package scripts has the tests of what the scripts of this directory need
// from Linux and from macOS (step 50.1).
package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// linuxOnly is what GNU's tools, the kernel of Linux and a bash newer than the
// 3.2 of macOS have and a Mac lacks, each with what a script uses instead.
var linuxOnly = []struct {
	name    string
	pattern *regexp.Regexp
	instead string
}{
	{"nproc", regexp.MustCompile(`\bnproc\b`), "processors"},
	{"/proc", regexp.MustCompile(`/proc/`), "load_average, memory_gb"},
	{"stat -c", regexp.MustCompile(`\bstat (-c|--)`), "file_size"},
	{"time -f", regexp.MustCompile(`/usr/bin/time\s+-`), "measured"},
	{"sha256sum", regexp.MustCompile(`\bsha256sum\s`), "sha256"},
	{"wc -l without its blanks", regexp.MustCompile(`\bwc -[lc]\b`), "count_lines, file_size"},
	{"xargs -d", regexp.MustCompile(`\bxargs\b.*\s(-d|--)`), "tr '\\n' '\\0' | xargs -0"},
	{"xargs -I", regexp.MustCompile(`\bxargs\b.*\s-I`), "xargs -n 1 (a Mac's -I ends at 255 bytes)"},
	{"sed -i", regexp.MustCompile(`\bsed\b.*\s(-i|--in-place)`), "a file and mv"},
	{"grep -P", regexp.MustCompile(`\bgrep\s+-[a-zA-Z]*P`), "grep -E"},
	{"paste without a file", regexp.MustCompile(`\bpaste -s\S*\s*($|[|)])`), "paste -sd, -"},
	{"date -d", regexp.MustCompile(`\bdate\s+(-d|--)`), "date +"},
	{"cp with a long flag", regexp.MustCompile(`\bcp\s+(-\S+\s+)*--`), "cp -R"},
	{"find -printf", regexp.MustCompile(`\bfind\b.*\s-printf`), "find and awk"},
	{"head -n -N", regexp.MustCompile(`\bhead\s+-n\s*-`), "awk or sed"},
	{"tac", regexp.MustCompile(`(^|[|;(]\s*)tac\b`), "awk"},
	{"setsid", regexp.MustCompile(`\bsetsid\b`), "timeout"},
	{"flock", regexp.MustCompile(`\bflock\b`), "mkdir"},
	{"bash 4: mapfile", regexp.MustCompile(`\b(mapfile|readarray)\b`), "while read"},
	{"bash 4: declare -A, local -n", regexp.MustCompile(`\b(declare|local|typeset)\s+-[a-zA-Z]*[An]`), "awk"},
	{"bash 4: ${x,,}", regexp.MustCompile(`\$\{\w+(,,?|\^\^?)[^}]*\}`), "tr"},
	{"bash 5: EPOCHREALTIME", regexp.MustCompile(`\bEPOCH(REALTIME|SECONDS)\b`), "date"},
}

// allowed are the lines that use one of them behind a check of their own: the
// file and a part of the line.
var allowed = map[string]string{
	"audit-std.sh": "g=/sys/fs/cgroup", // in a control group of systemd-run, which a Mac has not
}

// TestPortable reads every script, so that one that comes later is held to the
// same: none uses what a Mac lacks but through portable.sh.
func TestPortable(t *testing.T) {
	files, err := filepath.Glob("*.sh")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts: %v", err)
	}
	for _, file := range files {
		if file == "portable.sh" {
			continue
		}
		for n, line := range strings.Split(read(t, file), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				continue
			}
			if part := allowed[file]; part != "" && strings.Contains(line, part) {
				continue
			}
			for _, l := range linuxOnly {
				if l.pattern.MatchString(line) {
					t.Errorf("%s:%d: a Mac has no %s; use %s (portable.sh): %s", file, n+1, l.name, l.instead, strings.TrimSpace(line))
				}
			}
		}
	}
}

// TestSyntax: the shell of the first line of each script reads it. On a Mac
// that is bash 3.2.
func TestSyntax(t *testing.T) {
	files, err := filepath.Glob("*.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		shell := "sh"
		if first, _, _ := strings.Cut(read(t, file), "\n"); strings.Contains(first, "bash") {
			shell = "bash"
		}
		if out, err := exec.Command(shell, "-n", file).CombinedOutput(); err != nil {
			t.Errorf("%s -n %s: %v\n%s", shell, file, err, out)
		}
	}
}

// TestFunctions runs the functions of portable.sh on this machine, with sh and
// with bash.
func TestFunctions(t *testing.T) {
	const start = "set -eu; . ./portable.sh; "
	tests := []struct {
		name, script string
		code         int
		want         string // a regular expression of the whole output
	}{
		{"processors", "processors", 0, `[1-9][0-9]*\n`},
		{"memory_gb", "memory_gb", 0, `[1-9][0-9]*`},
		{"load_average", "load_average", 0, `[0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [0-9]+\.[0-9]+\n`},
		{"file_size", `printf 12345 >"$T/f"; file_size "$T/f"`, 0, `5\n`},
		{"count_lines", `printf '1\n2\n3\n' | count_lines`, 0, `3\n`},
		{"sha256", `printf abc >"$T/f"; cd "$T"; sha256 f`, 0, `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  f\n`},
		{"need what is there", "need sh awk; echo on", 0, `on\n`},
		{"need what is not", "need sh no-such-tool awk no-other; echo on", 2, `.*: not installed: no-such-tool no-other\n`},
		{"need_clock", "need_clock; echo on", 0, `on\n`},
		{"is_clang of what is no compiler", "is_clang no-such-compiler || echo no", 0, `no\n`},
		{"has_native", hasNative("linux/none, $(go env GOHOSTOS)/$(go env GOHOSTARCH)"), 0, `yes\n`},
		{"has_native without it", hasNative("linux/none, freestanding/amd64"), 0, `no\n`},
		{"own_cache", `own_cache "$T/own"; test -d "$cache"; case $cache in "$T"/own*) echo below ;; esac; go env GOMODCACHE`, 0, `below\n` + regexp.QuoteMeta(goEnv(t, "GOMODCACHE")) + `\n`},
	}
	if _, err := os.Stat("/usr/bin/time"); err == nil {
		tests = append(tests, []struct {
			name, script string
			code         int
			want         string
		}{
			{"measured", `measured "$T/m" sh -c 'echo out'; cat "$T/m"`, 0, `out\n[0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [1-9][0-9]*\n`},
			{"measured keeps the exit code", `measured "$T/m" sh -c 'exit 7' || echo "code $?"`, 0, `code 7\n`},
		}...)
	}
	shells := []string{"sh", "bash"}
	if _, err := exec.LookPath("dash"); err == nil {
		shells = append(shells, "dash") // the sh of many a Linux
	}
	for _, shell := range shells {
		for _, tt := range tests {
			t.Run(shell+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				cmd := exec.Command(shell, "-c", start+tt.script)
				cmd.Env = append(os.Environ(), "T="+t.TempDir())
				out, err := cmd.CombinedOutput()
				if code := cmd.ProcessState.ExitCode(); code != tt.code {
					t.Fatalf("exit code %d, want %d: %v\n%s", code, tt.code, err, out)
				}
				if !regexp.MustCompile(`^` + tt.want + `$`).Match(out) {
					t.Errorf("got %q, want %s", out, tt.want)
				}
			})
		}
	}
}

// hasNative is a script that asks has_native about a compiler whose native
// backend has these targets.
func hasNative(targets string) string {
	return `printf '#!/bin/sh\necho "varemara 1"\necho "  native: %s"\necho "  c (through gcc or clang): linux/none"\n' "` + targets +
		`" >"$T/v"; chmod +x "$T/v"; if has_native "$T/v"; then echo yes; else echo no; fi`
}

// TestIsClang: on a Mac gcc is clang by another name.
func TestIsClang(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("gcc is a name of clang on macOS only")
	}
	if out, err := exec.Command("sh", "-c", ". ./portable.sh; is_clang /usr/bin/gcc && is_clang clang").CombinedOutput(); err != nil {
		t.Errorf("the gcc of macOS is not taken for clang: %v\n%s", err, out)
	}
}

// TestReproCompare runs repro-compare.sh in a small repository, whose
// repro-hashes.sh writes the hash of one file of the commit: the file of hashes
// is of the first commit, and the second one changes the file.
func TestReproCompare(t *testing.T) {
	repo := t.TempDir()
	run := func(name string, args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.org", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.org", "GIT_CONFIG_GLOBAL="+os.DevNull)
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil {
			t.Fatalf("%s %q: %v", name, args, err)
		}
		return string(out), cmd.ProcessState.ExitCode()
	}
	must := func(name string, args ...string) string {
		t.Helper()
		out, code := run(name, args...)
		if code != 0 {
			t.Fatalf("%s %q: exit code %d\n%s", name, args, code, out)
		}
		return strings.TrimSpace(out)
	}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const file = "testdata/repro/linux.sha256"
	write("scripts/portable.sh", read(t, "portable.sh"))
	write("scripts/repro-compare.sh", read(t, "repro-compare.sh"))
	write("scripts/repro-hashes.sh", "set -eu\n. scripts/portable.sh\nmkdir -p testdata/repro\n{ echo \"commit $(git rev-parse HEAD)\"; sha256 program; echo '00  second'; } >"+file+"\n")
	write("program", "one\n")
	must("git", "init", "-q")
	must("git", "add", ".")
	must("git", "commit", "-q", "-m", "one")
	first := must("git", "rev-parse", "HEAD")
	must("bash", "scripts/repro-hashes.sh")
	good := read(t, filepath.Join(repo, file))
	write("program", "two\n")
	must("git", "add", ".")
	must("git", "commit", "-q", "-m", "two")

	write("bad.sha256", strings.Replace(good, "00  second", "11  second", 1))
	write("nameless.sha256", strings.Replace(good, first, "unknown", 1))
	write("unknown.sha256", strings.Replace(good, first, strings.Repeat("ab", 20), 1))
	write("empty.sha256", "commit "+first+"\n")
	write("fails.sh", "echo it broke; exit 3\n")
	write("silent.sh", "exit 0\n")
	for _, tt := range []struct {
		name string
		args []string
		code int
		want []string
	}{
		{"the same", nil, 0, []string{"commit " + first, "the same: 2 hashes"}},
		{"the commit given", []string{"-baseline", "nameless.sha256", "-commit", first}, 0, []string{"the same: 2 hashes"}},
		{"another commit", []string{"-commit", "HEAD"}, 1, []string{"on Linux: ", "here:     ", "not the same: 1 of 2"}},
		{"another hash", []string{"-baseline", "bad.sha256"}, 1, []string{"on Linux: 11  second\n", "here:     00  second\n", "not the same: 1 of 2"}},
		{"no commit in the file", []string{"-baseline", "nameless.sha256"}, 2, []string{"names no commit"}},
		{"a commit that is not here", []string{"-baseline", "unknown.sha256"}, 2, []string{"has no commit"}},
		{"no hashes", []string{"-baseline", "empty.sha256"}, 2, []string{"has no hash"}},
		{"no file", []string{"-baseline", "none.sha256"}, 2, []string{"no hashes of Linux"}},
		{"a script that fails", []string{"-script", "fails.sh"}, 2, []string{"it broke", "failed on this machine"}},
		{"a script that writes nothing", []string{"-script", "silent.sh"}, 2, []string{"wrote no " + file}},
		{"no such flag", []string{"-x", "y"}, 2, []string{"scripts/repro-compare.sh [-baseline FILE]"}},
	} {
		out, code := run("bash", append([]string{"scripts/repro-compare.sh"}, tt.args...)...)
		if code != tt.code {
			t.Errorf("%s: exit code %d, want %d:\n%s", tt.name, code, tt.code, out)
		}
		for _, want := range tt.want {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in:\n%s", tt.name, want, out)
			}
		}
	}
	if got := read(t, filepath.Join(repo, file)); got != good {
		t.Errorf("the file of hashes was changed:\n%s", got)
	}
}

// stubGo is a go command that builds a stub in place of the compiler, and is
// the real one for everything else.
const stubGo = `#!/bin/sh
if [ "$1" = build ]; then cp "$STUB" "$3"; exit; fi
exec "$REAL_GO" "$@"
`

// stubCompiler is a compiler for the benchmarks: its programs print 42, it has
// times for one function with a SIMD version, and its native backend writes
// programs for $NATIVE. Each call goes to $CALLS.
const stubCompiler = `#!/bin/sh
echo "$*" >>"$CALLS"
[ "$1" != version ] || { echo "varemara 1"; echo "  native: $NATIVE"; exit; }
timings= out= keep=
for a in "$@"; do
	case $prev in
	-o) out=$a ;;
	-keep) keep=$a ;;
	-json | -html | -evidence) echo report >"$a" ;;
	esac
	[ "$a" != -timings ] || timings=1
	prev=$a
done
case $1 in
build) printf '#!/bin/sh\necho 42\n' >"$out"; chmod +x "$out" ;;
test) printf 'pkg: p\ncpu: c\nBenchmarkF/8-4 100 2.5 ns/op\nBenchmarkFGeneric/8-4 100 5.0 ns/op\n' ;;
esac
[ -z "$timings" ] || printf 'lower 1.5\ntotal 2.5\n' >&2
case "$keep $NATIVE" in ?*' linux/none') ;; ?*' '*) mkdir -p "$keep"; printf 1234 >"$keep/text.bin" ;; esac
`

// TestBenchmarks runs the benchmarks with the stub, once for a machine that the
// native backend writes programs for and once for one that it does not, and
// reads their tables: the measuring itself is that of this machine.
func TestBenchmarks(t *testing.T) {
	for _, tool := range []string{"gcc", "clang", "timeout", "/usr/bin/time"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: the benchmarks cannot run", tool)
		}
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not installed: the benchmarks cannot run")
	}
	bin := t.TempDir()
	stub := filepath.Join(bin, "stub")
	for path, text := range map[string]string{filepath.Join(bin, "go"): stubGo, stub: stubCompiler} {
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	host := goEnv(t, "GOHOSTOS") + "/" + goEnv(t, "GOHOSTARCH")
	gcc := "gcc"
	if exec.Command("sh", "-c", ". ./portable.sh; is_clang gcc").Run() == nil {
		gcc = "clang"
	}
	simd := "| `p.F` | 8 | 5.0 | 2.5 | 2.00 |"
	if gcc == "gcc" {
		simd += " 5.0 | 2.5 | 2.00 |"
	}
	const row = ` \| [0-9]+\.[0-9] \| 0 \| [0-9]+\.[0-9] \| ` + "`42`" + ` \|\n`
	cRows := `\| 100 \| C, ` + "`" + gcc + " -O0`" + row + `\| 100 \| C, ` + "`" + gcc + " -O2`" + row
	for _, tt := range []struct {
		name, native string
		args         []string
		want         string // a regular expression of the end of the output
	}{
		{"compile", host, []string{"bench-compile.sh", "-runs", "1", "-warmup", "0", "100"},
			`\| 100 \| native, cold cache` + row + `\| 100 \| native, warm cache` + row + cRows + `(?s:.*)\| lower \| 1\.5 \|\n\| total \| 2\.5 \|\n`},
		{"compile without native", "linux/none", []string{"bench-compile.sh", "-runs", "1", "-warmup", "0", "100"},
			`\|---\|---\|---\|---\|---\|---\|\n` + cRows},
		{"simd", host, []string{"bench-simd.sh", "std/bytes"}, regexp.QuoteMeta(simd+" 5.0 | 2.5 | 2.00 |") + `\n`},
		{"simd without native", "linux/none", []string{"bench-simd.sh"}, regexp.QuoteMeta(simd) + `\n`},
		{"routes", host, []string{"bench-routes.sh", "-runs", "1", stub, "p"},
			`\| p \| [0-9]+\.[0-9]+ \| .* \| 4 B \| 4 B \| 7 B \| .* \| 7 B \| 7 B \|\n\nall the packages at once: .*\n`},
		{"routes without native", "linux/none", []string{"bench-routes.sh", "-runs", "1", stub, "p"},
			`\| p \| [0-9]+\.[0-9]+ \| .* \| - \| - \| 7 B \| .* \| 7 B \| 7 B \|\n\nall the packages at once: .*\n`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calls := filepath.Join(t.TempDir(), "calls")
			cmd := exec.Command("bash", tt.args...)
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "STUB="+stub, "REAL_GO="+realGo, "NATIVE="+tt.native, "CALLS="+calls)
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("%q: %v\n%s%s", tt.args, err, out, stderr.String())
			}
			if !regexp.MustCompile(tt.want + `$`).Match(out) {
				t.Errorf("%q wrote:\n%s\nwant at its end: %s", tt.args, out, tt.want)
			}
			native := strings.Contains(read(t, calls), "-backend native")
			if tt.native != host && native && tt.args[0] != "bench-routes.sh" {
				t.Errorf("%q builds natively for a machine that has no native backend", tt.args)
			}
		})
	}
}

// read returns the text of a file.
func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// goEnv returns a variable of the go command.
func goEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.Command("go", "env", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}
