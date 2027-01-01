// Package scripts has the tests of what the scripts of this directory need
// from Linux and from macOS (step 50.1).
package scripts

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/rm4n0s/varemara/internal/mod"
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
	{"sha256sum", regexp.MustCompile(`\bsha256sum\b`), "sha256, sha256_check"},
	{"sha256 -c that fails for a list without a hash", regexp.MustCompile(`\bsha256\s+(-\w+\s+)*(-\w*c\b|--check)`), "sha256_check"},
	{"wc -l without its blanks", regexp.MustCompile(`\bwc -[lc]\b`), "count_lines, file_size"},
	{"xargs -d", regexp.MustCompile(`\bxargs\b.*\s(-d|--)`), "tr '\\n' '\\0' | xargs -0"},
	{"xargs -I", regexp.MustCompile(`\bxargs\b.*\s-I`), "xargs -n 1 (a Mac's -I ends at 255 bytes)"},
	{"sed -i", regexp.MustCompile(`\bsed\b.*\s(-i|--in-place)`), "a file and mv"},
	{"grep -P", regexp.MustCompile(`\bgrep\s+-[a-zA-Z]*P`), "grep -E"},
	{"paste without a file", regexp.MustCompile(`\bpaste\s+-s\S*(\s+('[^']*'|"[^"]*"))?\s*($|[|)])`), "paste -sd, -"},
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
	{"bash 4: |&, &>>, ;& and ;;&", regexp.MustCompile(`\|&|&>>|;&`), "2>&1"},
	{"bash 4: wait -n", regexp.MustCompile(`\bwait\s+-`), "xargs -P"},
	{"bash 4: ${a[-1]}, which is empty and no failure", regexp.MustCompile(`\$\{\w+\[-`), "${a[${#a[@]}-1]}"},
	{"bash 4: a[-1]=x, which ends the script", regexp.MustCompile(`(^|[\s;(])\w+\[-\d+\]\+?=`), "a[${#a[@]} - 1]=x"},
	{"bash 4: ${x@Q}", regexp.MustCompile(`\$\{\w+(\[[^]]*\])?@[A-Za-z]\}`), "printf %q"},
	{"bash 4: globstar, coproc", regexp.MustCompile(`\b(globstar|coproc)\b`), "find, a pipe"},
	{"bash 4: printf %(...)T", regexp.MustCompile(`\bprintf\b.*%\([^)]*\)T`), "date"},
	// The sed and the awk of a Mac take the first two for a letter: they
	// find nothing, and nothing fails.
	{`\s, \w and \b in sed and awk`, regexp.MustCompile(`\b(sed|awk)\b[^|]*\\[sSwWbB<>]`), "[[:space:]], [[:alnum:]_]"},
	{`\|, \+ and \? in sed without -E`, regexp.MustCompile(`\bsed\s+(-[ne]\s+)*['"][^'"]*\\[|+?]`), "sed -E"},
	{`\U, \L in sed`, regexp.MustCompile(`\bsed\b.*\\[ULE]`), "tr"},
	{"sed -z, sed -s", regexp.MustCompile(`\bsed\s+(-\w+\s+)*-[a-zA-Z]*[zs]\b`), "tr, a loop"},
	{"a line of text in the command a, i or c of sed", regexp.MustCompile(`\bsed\s+(-\w+\s+|'[^']*'\s+|"[^"]*"\s+)*['"]([0-9]+|\$|/[^/]*/)?[aic] ?\w`), "awk or printf"},
	{"the functions of GNU's awk", regexp.MustCompile(`\b(gensub|strftime|systime|asorti?|PROCINFO)\b`), "sort, date"},
	{"realpath, comm, tail, cut, uniq, ls, du, ps or tee with a long flag", regexp.MustCompile(`\b(realpath|comm|cut|uniq|ls|du|ps|tee)\s+(-\w+\s+)*--[a-z]|\btail\b.*--pid`), "their short flags"},
	{"mktemp --suffix", regexp.MustCompile(`\bmktemp\s+(-\w+\s+)*--`), "mktemp -d and a name in it"},
	{"cp -t, cp -u, ln -r, install -D", regexp.MustCompile(`\bcp\s+-[a-zA-Z]*[tu]|\bln\s+-[a-zA-Z]*r|\binstall\s+-[a-zA-Z]*D`), "mkdir -p and cp"},
	{"du -b, base64 -w, xargs -a, find -executable", regexp.MustCompile(`\bdu\s+-[a-zA-Z]*b|\bbase64\s+-w|\bxargs\b.*\s-a|\bfind\b.*\s-executable`), "file_size, base64 | tr, <file, find -perm"},
	{"head -c with K or M", regexp.MustCompile(`\bhead\s+-c\s*[0-9]+[A-Za-z]`), "the number of bytes"},
	{"touch -d @seconds, and -d with a day and no time", regexp.MustCompile(`\btouch\s+-d\s*["']?(@|[0-9-]+["']?(\s|$))`), "touch -t"},
	{"tar --sort, --transform, --format=gnu", regexp.MustCompile(`\btar\b.*--(sort|transform|owner|group|mtime|format=gnu)`), "a list of sorted names"},
	{"a limit of ulimit on memory", regexp.MustCompile(`\bulimit\s+-[a-zA-Z]*[vmd]`), "memory_limit, has_memory_limit"},
	// These two do something else on a Mac, and nothing fails.
	{"mktemp with a text behind the last X: the name is taken as it stands", regexp.MustCompile(`\bmktemp\b.*XXX[^\s"')X]`), "mktemp -d and a name in it"},
	{"mktemp -t with a template: the letters X stay in the name", regexp.MustCompile(`\bmktemp\s+(-\w+\s+)*-\w*t\b`), "mktemp -d \"${TMPDIR:-/tmp}/a.XXXXXX\""},
	{"seq that prints nothing when the last number is below the first: it counts down", regexp.MustCompile(`(^|[|;(]|\bin )\s*seq\s`), "for ((i = 1; i <= n; i++))"},
	{"date -Is", regexp.MustCompile(`\bdate\s+(-u\s+)*-I[a-z]`), "date +%Y-%m-%dT%H:%M:%S"},
	{"getopt with long flags", regexp.MustCompile(`(^|[|;(]\s*)getopt\s`), "a loop over the arguments"},
	{"lscpu, free, prlimit, unshare, chrt, ionice, sponge, b2sum", regexp.MustCompile(`(^|[|;&(]|\b(then|do|exec)\s)\s*(lscpu|free|prlimit|unshare|chrt|ionice|sponge|b2sum)\b(\s+[-\w"$|]|$)`), "processors, memory_gb, sha256"},
	{"/sys", regexp.MustCompile(`(^|[\s"'=<])/sys/`), "a check of uname"},
	{"bash 4: [[ -v x ]]", regexp.MustCompile(`\[\[\s+(!\s+)?-v\s`), "[ -n \"${x+set}\" ]"},
	{"bash 4: ${x:0:-1}", regexp.MustCompile(`\$\{\w+:[^:}]+:\s*-`), "${x%?}"},
	{"bash 4: $BASHPID, which is empty", regexp.MustCompile(`\bBASHPID\b`), "sh -c 'echo $PPID'"},
	{`bash 4: $'\u00e9', which stays as it is written`, regexp.MustCompile(`\$'[^']*\\[uU]`), "the letter itself"},
	{"bash 4: exec {fd}>file", regexp.MustCompile(`\{\w+\}[<>]`), "a number"},
	{"bash 4: read -t with a part of a second", regexp.MustCompile(`\bread\b.*\s-t\s*[0-9]*\.[0-9]`), "whole seconds"},
	{"bash 4: lastpipe, inherit_errexit", regexp.MustCompile(`\b(lastpipe|inherit_errexit)\b`), "a loop that reads < <(...)"},
	// The bash of macOS goes on, or takes another text, and nothing fails.
	{"bash 4: set -e that ends at a [[ ]] or a (( )) that is false", regexp.MustCompile(`^\s*(\[\[\s.*\s\]\]|\(\(.*\)\))\s*$`), "[ ], or || exit 1 behind it, and i=$((i + 1))"},
	{`bash 4: quotes in the new text of "${x/a/"b"}", which stay in it`, regexp.MustCompile(`"[^"]*\$\{\w+(//[^}/]*|/[^}/]+)/["'][^}]*\}`), "a variable for the new text"},
	{"bash 4: {01..10} and {1..9..2}", regexp.MustCompile(`\{0\d+\.\.\d|\{\w+\.\.\w+\.\.`), "for ((...)) and printf %02d"},
	{`\b, \w, \s and \d in =~, which find nothing`, regexp.MustCompile(`=~\s.*\\[bBwWsSdD<>]`), "[[:space:]], [[:alnum:]_]"},
	{"date +%3N, which writes 3N", regexp.MustCompile(`\bdate\b.*%[0-9]N`), "%N, and a division"},
	{"sed 0,/a/ and a label with a command behind it", regexp.MustCompile(`\bsed\b.*(['"\s]0,/|['"];?:\w+;)`), "awk, or a -e for each"},
	{`[ \t] and [^\n] in sed: a Mac takes the letter t or n for one of them`, regexp.MustCompile(`\bsed\b[^|]*\[[^]|]*\\[tnrfv]`), "[[:space:]], [[:blank:]], awk"},
	{"sed {p} without a ; behind the command, sed 1~2p", regexp.MustCompile(`\bsed\b.*([^$\\]\{([^}]*;)?\s*[pdqDPNhHgGxn=]\}|['"\s;]\d+~\d)`), "{p;}, awk"},
	{"cp -R of a name with a / at its end, which copies what is in the directory", regexp.MustCompile(`\bcp\s+(-\w+\s+)*-\w*[rRa]\w*\s+(\S+\s+)*\S*[^\s.]/["']?\s+[^\s|;&#]`), "cp -R a b, or cp -R a/. b"},
	{"substr from 0 or below, which gives as many letters as from 1", regexp.MustCompile(`\bsubstr\([^,()]+,\s*(0|-\d+)\s*,`), "substr(x, 1, n)"},
	{"/bin/true and the like: what is in /bin is not what is in /usr/bin", regexp.MustCompile(`(^|[\s"'=;(!])(/bin/(true|false|env|grep|sed|awk|sort|find|tar|touch|uname|which)|/usr/bin/(bash|sh|cat|cp|mv|rm|ls|ln|echo|date|kill|sleep|mkdir|chmod|ps|pwd|dd|df|test))\b`), "the name alone"},
	{"{,n} in a regular expression", regexp.MustCompile(`\b(grep|sed|awk)\b.*[^$]\{,\d`), "{0,n}"},
	{`\d in grep, which GNU's does not know`, regexp.MustCompile(`\bgrep\b.*\\d`), "[0-9]"},
	{"IGNORECASE, BEGINFILE, ENDFILE, FPAT, strtonum, and()", regexp.MustCompile(`\b(IGNORECASE|BEGINFILE|ENDFILE|FPAT|FIELDWIDTHS|strtonum)\b|\bawk\b.*\b(and|or|xor|lshift|rshift)\(`), "tolower, FNR == 1, $((0x1f))"},
	{"test -v x", regexp.MustCompile(`(^|\s)\[\s+(!\s+)?-v\s|(^|[|;&(!]|\b(if|elif|while|until|then|do|else)\s)\s*test\s+(!\s+)?-v\s`), "[ -n \"${x+set}\" ]"},
	{"fallocate, getent, factor, base32, unbuffer", regexp.MustCompile(`(^|[|;&(]|\b(then|do|exec)\s)\s*(fallocate|getent|factor|base32|unbuffer)\s`), "head -c n /dev/zero, id"},
	{"chmod, rm, mv, ln, join, split or touch with a long flag", regexp.MustCompile(`\b(chmod|rm|mv|ln|join|split|touch)\s+(-\w+\s+)*--[a-z]`), "their short flags"},
	{"readlink -e, realpath -m, mv -T, ln -T, uniq -w, uniq -z, cut -z, pgrep -c", regexp.MustCompile(`\b(readlink|realpath)\s+-[a-z]*[em]\b|\b(mv|ln)\s+-[a-zA-Z]*T|\buniq\s+-[a-z]*[wz]|\bcut\s+-[a-z]*z|\bp(grep|kill)\s+-[a-z]*c`), "readlink -f, awk, tr"},
	{"find without a directory, -regextype, -perm /", regexp.MustCompile(`\bfind\s+-(name|type|path|iname|maxdepth|mindepth|newer|size)\b|\bfind\b.*\s(-regextype|-perm\s+/)`), "find ., grep -E, -perm +"},
	{"expr with length, substr or index", regexp.MustCompile(`\bexpr\s+(length|substr|index)\s`), "${#x}, cut"},
	{"/dev/full, /dev/shm, /etc/os-release", regexp.MustCompile(`/dev/(full|shm)\b|/etc/os-release\b`), "a check of on_linux, a directory of mktemp, uname"},
	{"env, truncate, mkdir, rmdir, wc, tr, nice, cat, join, id, df, pgrep or pkill with a long flag", regexp.MustCompile(`\b(env|truncate|mkdir|rmdir|wc|tr|nice|cat|join|id|df|pgrep|pkill)\s+(-\w+\s+)*--[a-z]`), "their short flags"},
	{"cat -A, head -q, df -B, dd oflag=append", regexp.MustCompile(`\bcat\s+-[a-z]*[AET]|\bhead\s+(-n\s*\d+\s+)?-q|\bdf\s+(-\w+\s+)*-B|\bdd\b.*\boflag=\S*append`), "cat -v, a loop, df -k, >>"},
	{"ps with etimes or a long flag", regexp.MustCompile(`\bps\s.*(\betimes\b|\s--[a-z])`), "etime, and -o with a = behind each name"},
	{"ar with D", regexp.MustCompile(`\bar\s+-?[a-zA-Z]*D[a-zA-Z]*\s`), "ZERO_AR_DATE=1"},
	{"pidof, setarch, pmap, losetup, ldconfig", regexp.MustCompile(`(^|[|;&(]|\b(then|do|exec)\s)\s*(pidof|setarch|pmap|losetup|ldconfig)\b`), "pgrep -x, a check of on_linux"},
	{"names from pgrep -a", regexp.MustCompile(`\bpgrep\s+-[a-zA-Z]*a`), "pgrep -fl"},
	{"cp -n that ends with 0 when the file is there", regexp.MustCompile(`\bcp\s+(-\w+\s+)*-[a-zA-Z]*n`), "[ -e b ] || cp a b"},
	{"sleep infinity, touch -d with words, hostname -I, tee -p, comm -z, head -c -N, tar -I", regexp.MustCompile(`\bsleep\s+inf|\btouch\s+-d\s*["']?[a-z]|\bhostname\s+-I|\btee\s+-p|\bcomm\s+-\w*z|\bhead\s+-c\s*-|\btar\s+(-\w+\s+)*-I\b`), "a loop, touch -t, tr, a pipe"},
	{"strip with a long flag or -s alone", regexp.MustCompile(`\bstrip\s+(-\w+\s+)*(--[a-z]|-s\s)`), "the -ldflags -s of Go, or strip without a flag"},
	// timeout waits for ever for a program that the first signal does not end, as one
	// for x86-64 on a Mac whose Rosetta does not answer; with -k it ends itself.
	{"timeout without -k", regexp.MustCompile(`(^|[|;&({!]|\b(then|do|else|if|while|until|exec)\s)\s*(\w+=\S*\s+)*(timeout|limited)\s+((-s\s*\S+|--signal=\S+|-[fpv]|--foreground|--preserve-status|--verbose)\s+)*("?\$[^@]|[1-9]|0\.)`), "timeout -k 10 60"},
}

// optional are the tools that a machine may not have: a script that runs one
// asks for it first, with need or with command -v, so that it ends with the
// name of the tool and not in the middle of its work.
var optional = strings.Fields(`golangci-lint gcc clang qemu-system-x86_64 qemu-aarch64-static qemu-riscv64-static
	x86_64-linux-gnu-gcc aarch64-linux-gnu-gcc riscv64-linux-gnu-gcc xcodebuild xcrun codesign lipo otool perf patchelf gpg openssl
	go git timeout python3 node readelf objcopy objdump ldd shuf numfmt strace valgrind taskset
	systemd-run gdb lldb clang-tidy llvm-objdump llvm-readelf llvm-readobj llvm-mc wine docker adb jq csmith creduce frama-c
	x86_64-w64-mingw32-gcc wasmtime wasm-ld ld.lld llvm-dwarfdump emulator z3 wget gawk ssh-keygen
	xz zstd parallel pigz socat envsubst cmake shred watch tree`)

// nanoseconds finds the %N that the date of an older macOS writes as a letter.
var nanoseconds = regexp.MustCompile(`(?m)^[^#\n]*\bdate\s[^\n]*%N`)

// unasked returns the optional tools that the script runs without asking, on their
// own or under timeout.
func unasked(script string) []string {
	var code []string
	for _, line := range strings.Split(script, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			code = append(code, line)
		}
	}
	text := strings.Join(code, "\n")
	var tools []string
	for _, tool := range optional {
		if !strings.Contains(text, tool) {
			continue
		}
		name := regexp.QuoteMeta(tool)
		runs := regexp.MustCompile(`(?m)(^|[|;&({]|\b(then|do|else|if|while|exec)\s|!)\s*(\w+=\S*\s+)*((timeout|limited)\s+(-\S+\s+(\w+\s+)?)*\S+\s+)?` + name + `\s+["'$\w./-]`)
		asks := regexp.MustCompile(`(?m)\bneed (.* )?` + name + `( |$)|\bcommand -v ` + name + `([^-\w]|$)|\bif ! ` + name + `\s.*\btrue\b`)
		if runs.MatchString(text) && !asks.MatchString(text) {
			tools = append(tools, tool)
		}
	}
	return tools
}

// allowed are the lines that use one of them behind a check of their own: the
// file and a part of the line.
var allowed = map[string]string{
	"audit-std.sh": "g=/sys/fs/cgroup", // in a control group of systemd-run, which a Mac has not
}

// sorts finds what counts and sorts by the language of the user: a Mac's awk
// reads the number 2.5 as 2 where one writes 2,5.
var sorts = regexp.MustCompile(`(?m)^[^#\n]*\b(awk|sort|comm)\s`)

// emptyArrays returns the arrays that start empty in a script with set -u and are
// used as "${a[@]}", where the bash of macOS ends the script while they are empty:
// without a look at ${#a[@]} anywhere, and not as ${a[@]+"${a[@]}"}.
func emptyArrays(script string) []string {
	if !regexp.MustCompile(`(?m)^\s*set\s+-\w*u`).MatchString(script) {
		return nil
	}
	var names []string
	for _, m := range regexp.MustCompile(`\b(\w+)=\(\)`).FindAllStringSubmatch(script, -1) {
		name, use := m[1], `"${`+m[1]+`[@]}"`
		if strings.Contains(strings.ReplaceAll(script, `${`+name+`[@]+`+use+`}`, ""), use) &&
			!strings.Contains(script, `${#`+name+`[@]}`) && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

// filled are the arrays that start empty and have an element wherever they are
// used: the file and the name.
var filled = map[string]string{
	"audit-std.sh":  "cmd",     // each mode sets it
	"bench-simd.sh": "results", // -count is 1 or more
	"smith.sh":      "differ",  // used for a program with a difference
}

// shEcho finds the flags that echo has in bash and in dash, or in bash alone, and
// text with a backslash: the echo of the sh of macOS and of dash writes a new line
// for \n and ends at \c, also when they come from a variable, as in the output of a
// command that is given to another.
var shEcho = regexp.MustCompile(`\becho\s+-[neE]+\s|\becho\s[^|;&]*\\[abcefnrtv0\\]|\becho\s+"\$\{?\w+\}?"\s*\|`)

var (
	exitsAtError = regexp.MustCompile(`(?m)^\s*set\s+-\w*e`)
	trapsExit    = regexp.MustCompile(`(?m)^[^#\n]*\btrap\s.*\b(EXIT|0)\s*$`)
)

// unsafeTrap says whether a script stops at an error and cleans up in a trap of
// its own.
func unsafeTrap(script string) bool {
	return exitsAtError.MatchString(script) && trapsExit.MatchString(script)
}

// greek is a language that writes 2,5 for the number 2.5. A machine that does
// not have it takes the one of C.
const greek = "LC_ALL=el_GR.UTF-8"

// shellLine is the first line of a script of a shell.
var shellLine = regexp.MustCompile(`^#!.*[/ ](ba|da|z)?sh\b`)

// shellScripts returns the scripts of a shell in this directory and below it: the
// files that end in .sh, and those whose first line names a shell.
func shellScripts(t *testing.T) []string {
	t.Helper()
	files, err := scriptsBelow(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no scripts")
	}
	return files
}

// scriptsBelow returns the scripts of a shell below the directory.
func scriptsBelow(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		if filepath.Ext(path) != ".sh" {
			text, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if first, _, _ := strings.Cut(string(text), "\n"); !shellLine.MatchString(first) {
				return nil
			}
		}
		files = append(files, path)
		return nil
	})
	return files, err
}

// TestScriptsBelow: a script that comes later is found wherever it lies and
// whatever its name is.
func TestScriptsBelow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"a.sh": "", "deep/b.sh": "#!/bin/sh\n", "deep/c": "#!/usr/bin/env bash\n", "d": "#!/bin/dash -e\n",
		"e.py": "#!/usr/bin/env python3\n", "f.txt": "sh\n", "g": "", "h.mjs": "#!/usr/bin/env node\n// sh\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := scriptsBelow(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, file := range files {
		name, err := filepath.Rel(dir, file)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, filepath.ToSlash(name))
	}
	slices.Sort(got)
	if want := []string{"a.sh", "d", "deep/b.sh", "deep/c"}; !slices.Equal(got, want) {
		t.Errorf("the scripts are %q, want %q", got, want)
	}
}

// TestPortable reads every script, so that one that comes later is held to the
// same: none uses what a Mac lacks but through portable.sh.
func TestPortable(t *testing.T) {
	t.Parallel()
	for _, file := range shellScripts(t) {
		if file == "portable.sh" {
			continue
		}
		text := read(t, file)
		if sorts.MatchString(text) && !strings.Contains(text, "portable.sh\"\n") && !strings.Contains(text, ". scripts/portable.sh\n") {
			t.Errorf("%s runs awk, sort or comm and does not read portable.sh, which makes their numbers and their order those of every language", file)
		}
		if unsafeTrap(text) {
			t.Errorf("%s has set -e and a trap of EXIT, and the bash of macOS then ends it with 0 at a variable without a value; use at_exit and finish (portable.sh)", file)
		}
		for _, name := range emptyArrays(text) {
			if filled[file] != name {
				t.Errorf("%s: a Mac ends the script at \"${%s[@]}\" while it is empty; use ${%s[@]+\"${%s[@]}\"}", file, name, name, name)
			}
		}
		for _, mistake := range lacking(file, text) {
			t.Error(mistake)
		}
	}
}

// tars finds a command that writes an archive with tar.
var tars = regexp.MustCompile(`(^|[|;&(!]|\b(then|do|else|if|exec)\s)\s*(\w+=\S*\s+)*tar\s+([a-zA-Z]*c[a-zA-Z]*\s|([^|;&]*\s)?(-[a-zA-Z]*c[a-zA-Z]*|--create)\s)`)

// macArchive says whether a line writes an archive with what a Mac adds to it: the tar of macOS
// packs the attributes of a file in a file "._name" beside it and in the headers, does not show
// them with -t, and macOS gives an attribute to many files that a program writes.
func macArchive(line string) bool {
	return tars.MatchString(line) && (!strings.Contains(line, "COPYFILE_DISABLE=1") || !strings.Contains(line, "--no-xattrs"))
}

// lacking returns the lines of a script that use what a Mac lacks, each with
// what to use instead.
func lacking(file, text string) []string {
	inSh := strings.HasPrefix(text, "#!/bin/sh\n")
	var mistakes []string
	for n, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if inSh && shEcho.MatchString(line) {
			mistakes = append(mistakes, fmt.Sprintf("%s:%d: the echo of the sh of a Mac prints its flags and reads a backslash in the text; use printf: %s", file, n+1, strings.TrimSpace(line)))
		}
		if macArchive(line) {
			mistakes = append(mistakes, fmt.Sprintf("%s:%d: the tar of a Mac packs the attributes of the files too; use git archive, or COPYFILE_DISABLE=1 tar --no-xattrs: %s", file, n+1, strings.TrimSpace(line)))
		}
		if part := allowed[file]; part != "" && strings.Contains(line, part) {
			continue
		}
		for _, l := range linuxOnly {
			if l.pattern.MatchString(line) {
				mistakes = append(mistakes, fmt.Sprintf("%s:%d: a Mac has no %s; use %s (portable.sh): %s", file, n+1, l.name, l.instead, strings.TrimSpace(line)))
			}
		}
	}
	return mistakes
}

// TestArchive: the flags that macArchive asks for give an archive with the files alone, on every
// system, also for a file with an attribute.
func TestArchive(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("tar"); err != nil {
		t.Skip("tar is not installed")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "d", "a")
	if err := os.Mkdir(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "darwin" {
		if out, err := exec.Command("xattr", "-w", "org.example.test", "1", file).CombinedOutput(); err != nil {
			t.Fatalf("xattr: %v\n%s", err, out)
		}
	}
	cmd := exec.Command("tar", "--no-xattrs", "-cf", "-", "d")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "COPYFILE_DISABLE=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for r := tar.NewReader(bytes.NewReader(out)); ; {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, h.Name)
		for key := range h.PAXRecords {
			if strings.Contains(key, "xattr") {
				t.Errorf("%s has the attribute %s", h.Name, key)
			}
		}
	}
	if want := []string{"d/", "d/a"}; !slices.Equal(names, want) {
		t.Errorf("the archive has %q, want %q", names, want)
	}
}

// TestPortableElsewhere holds the scripts that people run in the other
// directories (examples/kernel/run.sh) to the same rules. They stand alone and
// read no portable.sh, so the ones about it are not asked. The scripts below
// testdata are records of steps that were made on Linux.
func TestPortableElsewhere(t *testing.T) {
	t.Parallel()
	count := 0
	for _, dir := range []string{"../examples", "../tools", "../editors"} {
		files, err := scriptsBelow(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if filepath.Ext(file) != ".sh" {
				continue // such as the gradlew that Gradle writes
			}
			count++
			text := read(t, file)
			for _, mistake := range lacking(file, text) {
				t.Error(mistake)
			}
			if tools := unasked(text); len(tools) > 0 {
				t.Errorf("%s runs %q and does not ask for them with command -v", file, tools)
			}
			if names := emptyArrays(text); len(names) > 0 {
				t.Errorf("%s: a Mac ends the script at \"${a[@]}\" of an empty array: %q", file, names)
			}
			shell := "sh"
			if first, _, _ := strings.Cut(text, "\n"); strings.Contains(first, "bash") {
				shell = "bash"
			}
			if out, err := exec.Command(shell, "-n", file).CombinedOutput(); err != nil {
				t.Errorf("%s -n %s: %v\n%s", shell, file, err, out)
			}
		}
	}
	if count < 3 {
		t.Errorf("%d scripts were read, want those of the kernel and of the game at least", count)
	}
}

// TestKernelScripts: the scripts of the kernel end with 2 where QEMU is not
// installed, before they build anything, and run-c.sh links with $LD. The
// compiler, the linker and QEMU are stand-ins that write down how they are called.
func TestKernelScripts(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		script string
		qemu   bool
		code   int
		calls  string // the names of what was called, in order
	}{
		{"run.sh", false, 2, ""},
		{"run.sh", true, 0, "varemara qemu-system-x86_64"},
		{"run-c.sh", false, 2, ""},
		{"run-c.sh", true, 0, "varemara elf-ld qemu-system-x86_64"},
	} {
		t.Run(fmt.Sprintf("%s qemu=%v", tt.script, tt.qemu), func(t *testing.T) {
			t.Parallel()
			bin, log := t.TempDir(), filepath.Join(t.TempDir(), "calls")
			for _, tool := range []string{"bash", "env", "dirname", "mktemp", "rm", "cp", "timeout"} {
				path, err := exec.LookPath(tool)
				if err != nil {
					t.Skipf("no %s", tool)
				}
				if err := os.Symlink(path, filepath.Join(bin, tool)); err != nil {
					t.Fatal(err)
				}
			}
			tools := map[string]int{"varemara": 0, "elf-ld": 0}
			if tt.qemu {
				tools["qemu-system-x86_64"] = 33 // how the kernel ends it
			}
			for tool, code := range tools {
				text := fmt.Sprintf("#!/bin/sh\necho %s >>'%s'\nexit %d\n", tool, log, code)
				if err := os.WriteFile(filepath.Join(bin, tool), []byte(text), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "../examples/kernel/"+tt.script)
			cmd.Env = []string{"PATH=" + bin, "TMPDIR=" + t.TempDir(), "LD=elf-ld"}
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != tt.code {
				t.Errorf("exit code %d, want %d: %v\n%s", code, tt.code, err, out)
			}
			if !tt.qemu && !strings.Contains(string(out), "needs timeout and qemu-system-x86_64") {
				t.Errorf("the script does not name what is missing: %s", out)
			}
			calls := ""
			if _, err := os.Stat(log); err == nil {
				calls = strings.Join(strings.Fields(read(t, log)), " ")
			}
			if calls != tt.calls {
				t.Errorf("it ran %q, want %q", calls, tt.calls)
			}
		})
	}
}

// TestAsks: each script asks for the tools that a machine may lack.
func TestAsks(t *testing.T) {
	for _, file := range shellScripts(t) {
		if file == "portable.sh" {
			continue
		}
		if text := read(t, file); nanoseconds.MatchString(text) && !regexp.MustCompile(`(?m)^\s*need_clock$`).MatchString(text) {
			t.Errorf("%s counts nanoseconds with date and does not ask for them: need_clock (portable.sh)", file)
		}
		if tools := unasked(read(t, file)); len(tools) > 0 {
			t.Errorf("%s runs %q and does not ask for them: need %s (portable.sh)", file, tools, strings.Join(tools, " "))
		}
	}
}

// TestRules holds the two rules themselves to lines that they must find and to
// their neighbours that run on both systems.
func TestRules(t *testing.T) {
	for _, tt := range []struct {
		line string
		bad  bool
	}{
		{`sed 's/a\|b/x/' f`, true},
		{`limits[-1]=$limit commands[-1]=$command`, true},
		{`limits[${#limits[@]} - 1]=$limit`, false},
		{`sed -n 's/a\+/x/p' f`, true},
		{`sed -E 's/(a|b)+\|/x/' f`, false},
		{`grep -c 'a\|b' f`, false},
		{`sed -E 's/^\s+//' f`, true},
		{`sed -E 's/^[[:space:]]+//' f`, false},
		{`grep -oE '\b[0-9a-f]+\b' f`, false},
		{`awk '{ gsub(/\s/, "") }' f`, true},
		{`awk '{ gsub(/\t/, "") }' f`, false},
		{`sed '1a text' f`, true},
		{`sed -n -e 's/a/b/' -e '$a text' f`, true},
		{`sed -E 's/^ *//' f | grep -E 'call|^j'`, false},
		{`if test -v x; then y; fi`, true},
		{`[ ! -v x ] || y`, true},
		{`go test -v ./...`, false},
		{`"$varemara" test -v std/fmt`, false},
		{`sed -i 's/a/b/' f`, true},
		{`sed -z 's/a/b/' f`, true},
		{`sed 's/[ \t]*$//' f`, true},
		{`sed -E 's/^[^\n]+//' f`, true},
		{`sed 's/a\tb/c/' f`, false},
		{`sed 's/[ab]/c/' f | tr -d '[\n]'`, false},
		{`awk '{ sub(/[ \t]+$/, "") }' f`, false},
		{`sed -n '/a/{p}' f`, true},
		{`sed -n '1{s/a/b/;p}' f`, true},
		{`sed -n '1{p;}' f`, false},
		{`sed "s/a/${n}/" f`, false},
		{`sed -E 's/a{2}/b/' f`, false},
		{`sed -n '1~2p' f`, true},
		{`cp -R "$from/" "$to"`, true},
		{`cp -pR a/ b`, true},
		{`cp -R "$from/." "$to"`, false},
		{`cp -R "$from" "$to/"`, false},
		{`cp a "$to/" && echo b`, false},
		{`cp -R a "$to/" && echo b`, false},
		{`awk '{ print substr($1, 0, 3) }' f`, true},
		{`awk '{ print substr($1, 10, 3) }' f`, false},
		{`timeout -k 5 9 /bin/true`, true},
		{`/usr/bin/bash a.sh`, true},
		{`/bin/sh a.sh`, false},
		{`x=/usr/bin/env`, false},
		{`sed -n '/a/p' f`, false},
		{`sed 's/^/found here, not by: /' f`, false},
		{`echo "${a[-1]}"`, true},
		{`echo "${a[$((i - 1))]}"`, false},
		{`go test ./... |& tee log`, true},
		{`go test ./... >log 2>&1 &`, false},
		{`case $x in a) y ;;& esac`, true},
		{`wait -n`, true},
		{`wait "$pid"`, false},
		{`echo "${x@Q}"`, true},
		{`echo "${x[@]}"`, false},
		{`echo "${x:-1}"`, false},
		{`mktemp --suffix=.c`, true},
		{`mktemp -d`, false},
		{`cp -t dir f`, true},
		{`cp -R a b`, false},
		{`head -c 1M f`, true},
		{`head -c1`, false},
		{`ulimit -v 1000`, true},
		{`ulimit -n 1000`, false},
		{`realpath --relative-to=. f`, true},
		{`ls -A "$dir"`, false},
		{`f=$(mktemp a.XXXXXX.c)`, true},
		{`f=$(mktemp "$base/a.XXXXXX") || exit 2`, false},
		{`for i in $(seq "$n"); do`, true},
		{`seq -s, 3`, true},
		{`echo "the seq of it"`, false},
		{`date -u -Is`, true},
		{`date -u +%Y-%m-%dT%H:%M:%SZ`, false},
		{`eval set -- "$(getopt -o a --long b -- "$@")"`, true},
		{`while getopts ab o; do`, false},
		{`lscpu | grep name`, true},
		{`free -g`, true},
		{`rm -f "$dir/free"`, false},
		{`cat /sys/devices/system/cpu/present`, true},
		{`cd "$root/sys/amd64"`, false},
		{`if [[ -v name ]]; then`, true},
		{`echo "${x:0:-1}"`, true},
		{`echo "${x:0:1} ${x: -1}"`, false},
		{`kill "$BASHPID"`, true},
		{`echo $'\u00e9'`, true},
		{`printf %s $'\n\t'`, false},
		{`exec {fd}>file`, true},
		{`echo "${out}">file`, false},
		{`read -r -t 0.5 line`, true},
		{`read -r -t 5 line`, false},
		{`shopt -s lastpipe`, true},
		{`pgrep -af name`, true},
		{`pgrep -fl name`, false},
		{`timeout 60 "$program"`, true},
		{`if ! timeout "$limit" "$program"; then`, true},
		{`out=$(timeout -s INT 5 "$program")`, true},
		{`X=1 limited 2.5 "$program" &`, true},
		{`timeout -k 10 60 "$program"`, false},
		{`timeout --signal=INT -k 10 "$limit" "$program"`, false},
		{`limited 0 "$program"`, false},
		{`124) s=timeout ;;`, false},
		{`go test -timeout 600m ./...`, false},
		{`	[[ $a = b ]]`, true},
		{`((i++))`, true},
		{`[[ $a = b ]] || exit 1`, false},
		{`if [[ $a = b ]]; then`, false},
		{`way() { [[ $a = b ]] && [ "$c" = d ]; }`, false},
		{`echo "${x/a/"b"}"`, true},
		{`echo "${x//"$a"/$b}"`, false},
		{`name=${pkg//\//__}`, false},
		{`for i in {01..10}; do`, true},
		{`for i in {1..9..2}; do`, true},
		{`for i in {1..10}; do`, false},
		{`[[ $x =~ ^\w+$ ]] || exit 1`, true},
		{`[[ $x =~ ^[0-9]+$ ]] || exit 1`, false},
		{`date +%s%3N`, true},
		{`date +%s%N`, false},
		{`sed '0,/a/d' f`, true},
		{`sed ':a;N;$!ba;s/x/y/' f`, true},
		{`sed '10,/a/d' f`, false},
		{`grep -E 'a{,3}' f`, true},
		{`grep -E 'a{0,3}' f`, false},
		{`grep -E '\d+' f`, true},
		{`awk 'BEGIN { IGNORECASE = 1 }' f`, true},
		{`awk '{ print strtonum($1) }' f`, true},
		{`awk '{ print and($1, 1) }' f`, true},
		{`awk '/this and (that)/' f`, false},
		{`[ -v x ] || exit 1`, true},
		{`command -v x || exit 1`, false},
		{`fallocate -l 10 f`, true},
		{`chmod --reference=a b`, true},
		{`rm -rf "$a"`, false},
		{`ln -sT a b`, true},
		{`ln -sfn a b`, false},
		{`readlink -e f`, true},
		{`readlink -f f`, false},
		{`find -name x`, true},
		{`find . -perm /111`, true},
		{`find "$d" -name x -print`, false},
		{`expr length abc`, true},
		{`x=$(cat f | paste -sd '|')`, true},
		{`x=$(cat f | paste -sd '|' -)`, false},
		{`paste -sd, f`, false},
		{`mktemp -d -t a.XXXXXX`, true},
		{`mktemp -dt a.XXXXXX`, true},
		{`mktemp -d "$base/a-t.XXXXXX"`, false},
		{`cat f | sha256sum`, true},
		{`x=$(sha256sum)`, true},
		{`(cd "$dir" && sha256 -c SHA256SUMS)`, true},
		{`(cd "$dir" && sha256_check SHA256SUMS)`, false},
		{`sha256 main.c; clang -c main.c`, false},
		{`cat testdata/repro/linux.sha256`, false},
		{`varemara build -o /dev/full .`, true},
		{`work=/dev/shm/work`, true},
		{`cat f >/dev/null`, false},
		{`. /etc/os-release`, true},
		{`env --chdir=/ pwd`, true},
		{`env -C / pwd`, false},
		{`truncate --size=1K f`, true},
		{`truncate -s 1K f`, false},
		{`mkdir --parents a/b`, true},
		{`mkdir -p a/b`, false},
		{`cat f | tr --delete a`, true},
		{`cat -A f`, true},
		{`cat -v f`, false},
		{`cat -- "$f"`, false},
		{`head -q -n 1 a b`, true},
		{`df -B1 .`, true},
		{`df -k .`, false},
		{`ps -eo pid,etimes`, true},
		{`ps -eo pid,args --no-headers`, true},
		{`ps -o pid= -p 1`, false},
		{`pkill --signal KILL -f name`, true},
		{`pkill -TERM -P "$pid"`, false},
		{`touch -d 2020-01-01 f`, true},
		{`touch -d 2020-01-01T00:00:00 f`, false},
		{`dd if=a of=b oflag=append`, true},
		{`dd if=a of=b bs=1M count=1 status=none`, false},
		{`ar rcsD a.a b.o`, true},
		{`ar rcs a.a b.o`, false},
		{`tar --format=gnu -cf a.tar b`, true},
		{`setarch -R ./program`, true},
		{`kill "$(pidof name)"`, true},
		{`cp -n a b`, true},
		{`cp -R a-n b`, false},
		{`sleep infinity &`, true},
		{`sleep 1`, false},
		{`touch -d yesterday f`, true},
		{`touch -d 2020-01-01T00:00:00Z f`, false},
		{`head -c -1 f`, true},
		{`head -c 100 f`, false},
		{`tar -I zstd -xf a`, true},
		{`strip --strip-all f`, true},
		{`strip f`, false},
	} {
		found := false
		for _, l := range linuxOnly {
			found = found || l.pattern.MatchString(tt.line)
		}
		if found != tt.bad {
			t.Errorf("%s: found %v, want %v", tt.line, found, tt.bad)
		}
	}
	for _, tt := range []struct {
		line string
		want bool
	}{
		{`tar -czf a.tgz dir`, true},
		{`tar czf a.tgz dir`, true},
		{`(cd x && tar -C y --format=ustar -cf - .)`, true},
		{`COPYFILE_DISABLE=1 tar -cf a.tar dir`, true},
		{`COPYFILE_DISABLE=1 tar --no-xattrs -cf a.tar dir`, false},
		{`tar -xzf a.tgz -C dir`, false},
		{`tar -tf archive.tar`, false},
		{`git archive --format=tar HEAD >a.tar`, false},
	} {
		if got := macArchive(tt.line); got != tt.want {
			t.Errorf("%s: an archive with the attributes of a Mac is %v, want %v", tt.line, got, tt.want)
		}
	}
	for _, tt := range []struct {
		script string
		want   bool
	}{
		{"set -euo pipefail\ntrap 'rm -rf x' EXIT\n", true},
		{"set -eu\nif a; then\n\ttrap 'x' 0\nfi\n", true},
		{"set -u\ntrap 'rm -rf x' EXIT\n", false},
		{"set -eu\ntrap 'x' INT\n# trap 'x' EXIT\nat_exit 'x'\nfinish\n", false},
	} {
		if got := unsafeTrap(tt.script); got != tt.want {
			t.Errorf("%q: an unsafe trap is %v, want %v", tt.script, got, tt.want)
		}
	}
	for _, tt := range []struct{ script, want string }{
		{"set -u\na=()\nb \"${a[@]}\"\n", "a"},
		{"set -euo pipefail\nlocal x=1 a=()\nb \"${a[@]}\"\n", "a"},
		{"set -u\na=()\nb ${a[@]+\"${a[@]}\"}\n", ""},
		{"set -u\na=()\n[ ${#a[@]} -eq 0 ] || b \"${a[@]}\"\n", ""},
		{"set -u\na=(1)\nb \"${a[@]}\"\n", ""},
		{"set -e\na=()\nb \"${a[@]}\"\n", ""},
	} {
		if got := strings.Join(emptyArrays(tt.script), " "); got != tt.want {
			t.Errorf("%q: the empty arrays are %q, want %q", tt.script, got, tt.want)
		}
	}
	for _, tt := range []struct {
		line string
		want bool
	}{
		{`echo -n x`, true},
		{`echo -e 'a\tb'`, true},
		{`echo "$a -n x"`, false},
		{`echo - x`, false},
		{`echo 'a\tb'`, true},
		{`echo "$text" | sed 5q`, true},
		{`echo "\$ $command"`, false},
		{`echo "$text"; a | b`, false},
		{`echo a | sed 's/a/\n/'`, false},
	} {
		if got := shEcho.MatchString(tt.line); got != tt.want {
			t.Errorf("%s: a mistake with echo is %v, want %v", tt.line, got, tt.want)
		}
	}
	for _, tt := range []struct{ script, want string }{
		{"go build ./...", "go"},
		{"need go\ngo build ./...", ""},
		{"need git go timeout\ngo build ./...", ""},
		{"need gofmt\ngo build ./...", "go"},
		{"# go build ./...\necho go build", ""},
		{"top=$(git rev-parse HEAD)", "git"},
		{"if ! A=1 B=$c go test ./...; then exit 2; fi", "go"},
		{"(cd x && timeout -k 1 2 y)", "timeout"},
		{"x | shuf -n 1", "shuf"},
		{"if command -v shuf >/dev/null; then shuf f; fi", ""},
		{"if command -v clang-tidy; then clang-tidy f; fi; clang f.c", "clang"},
		{"if ! systemd-run --user true; then exit 2; fi\nsystemd-run --user x", ""},
		{"x86_64-w64-mingw32-gcc -o a.exe a.c", "x86_64-w64-mingw32-gcc"},
		{"need wasm-ld\nwasm-ld -o a.wasm a.o; wasmtime a.wasm", "wasmtime"},
		{"timeout 5 wasmtime a.wasm", "timeout wasmtime"},
		{"a | xz -9 >b", "xz"},
		{"need timeout\nlimited -k 1 5 qemu-riscv64-static a", "qemu-riscv64-static"},
	} {
		if got := strings.Join(unasked(tt.script), " "); got != tt.want {
			t.Errorf("%q: does not ask for %q, want %q", tt.script, got, tt.want)
		}
	}
}

// TestSyntax: the shell of the first line of each script reads it. On a Mac
// that is bash 3.2. Each Python script is read by every Python that is here: the
// one of Xcode is 3.9. Node reads each script of its own, where it is.
func TestSyntax(t *testing.T) {
	t.Parallel()
	for _, file := range shellScripts(t) {
		shell := "sh"
		if first, _, _ := strings.Cut(read(t, file), "\n"); strings.Contains(first, "bash") {
			shell = "bash"
		}
		if out, err := exec.Command(shell, "-n", file).CombinedOutput(); err != nil {
			t.Errorf("%s -n %s: %v\n%s", shell, file, err, out)
		}
	}
	if _, err := exec.LookPath("node"); err == nil {
		pages, err := filepath.Glob("*.mjs")
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range pages {
			if out, err := exec.Command("node", "--check", file).CombinedOutput(); err != nil {
				t.Errorf("node cannot read %s: %v\n%s", file, err, out)
			}
		}
	}
	files, err := filepath.Glob("*.py")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts in Python: %v", err)
	}
	for _, python := range pythons() {
		for _, file := range append(files, "gdb/varemara.py") {
			if out, err := exec.Command(python, "-I", "-c", "import sys; compile(open(sys.argv[1], encoding='utf-8').read(), sys.argv[1], 'exec')", file).CombinedOutput(); err != nil {
				t.Errorf("%s cannot read %s: %v\n%s", python, file, err, out)
			}
		}
	}
}

// TestExecutable: a script that is run by its name can be.
func TestExecutable(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.py")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts in Python: %v", err)
	}
	for _, file := range append(files, shellScripts(t)...) {
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(read(t, file), "#!") && info.Mode()&0o111 == 0 {
			t.Errorf("%s has the name of its shell in its first line and cannot be executed: chmod +x", file)
		}
	}
}

// TestUsage: a flag without its value, or with a wrong one, ends a script with 2
// and the way to call it, before it does any work.
func TestUsage(t *testing.T) {
	t.Parallel()
	for _, tt := range [][]string{
		{"audit-std.sh", "-out"},
		{"audit-std.sh", "-nothing", "x"},
		{"bench-compile.sh", "-runs"},
		{"bench-compile.sh", "-ways", "o3"},
		{"bench-routes.sh", "-runs"},
		{"bench-routes.sh", "-runs", "0"},
		{"bench-run.sh", "-warmup"},
		{"bench-simd.sh", "-count"},
		{"bench-simd.sh", "-count", "0"},
		{"bench-simd.sh", "-nothing"},
		{"coverage.sh", "-floor"},
		{"coverage-std.sh", "-runs"},
		{"mutants.sh", "internal/lower"},
		{"mutants.sh", "internal/asm", "-jobs"},
		{"play-page.sh", "-nothing"},
		{"proof.sh", "name"},
		{"repro-compare.sh", "-keep"},
		{"smith.sh", "-minutes"},
		{"smith.sh", "-minutes", "x"},
		{"smith-differs.sh", "native"},
		{"strict-c.sh", "-from"},
		{"trace.sh", "-from"},
	} {
		t.Run(strings.Join(tt, " "), func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("bash", tt...)
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != 2 || !strings.Contains(string(out), "scripts/"+tt[0]) {
				t.Errorf("exit code %d, want 2 and how to call the script: %v\n%s", code, err, out)
			}
		})
	}
}

// TestBenchRoutesFails: bench-routes.sh has no table for a compiler that cannot
// build the tests, as on a system without a runtime, and names a test that failed.
func TestBenchRoutesFails(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"go", "/usr/bin/time"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: bench-routes.sh cannot run", tool)
		}
	}
	for _, tt := range []struct {
		name, fails string // the command that fails, and how
		code        int
		want        string
		row         bool
	}{
		{"no program", "test) echo no linker >&2; exit 2", 2, "no linker\nbench-routes.sh: exit code 2, so nothing was measured: ", false},
		{"no report", "routes) echo no tool >&2; exit 2", 2, "no tool\nbench-routes.sh: exit code 2, so nothing was measured: ", false},
		{"a signal", "routes) kill -9 $$", 2, "bench-routes.sh: exit code 137, so nothing was measured: ", false},
		{"a test that fails", "test) exit 1", 0, "bench-routes.sh: exit code 1, measured as it is: ", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			compiler := filepath.Join(t.TempDir(), "varemara")
			text := "#!/bin/sh\nfor a in \"$@\"; do\n\tcase $prev in -json | -html | -evidence) echo report >\"$a\" ;; esac\n\tprev=$a\ndone\ncase $1 in " + tt.fails + " ;; esac\n"
			if err := os.WriteFile(compiler, []byte(text), 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", "bench-routes.sh", "-runs", "2", compiler, "p")
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != tt.code || !strings.Contains(string(out), tt.want) || strings.Contains(string(out), "| p |") != tt.row {
				t.Errorf("exit code %d, want %d, %q and a row %v: %v\n%s", code, tt.code, tt.want, tt.row, err, out)
			}
		})
	}
}

// TestNoBrowser: routes-html.mjs ends with 2 when the browser cannot be started,
// and with 1 only for a check that failed.
func TestNoBrowser(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed: routes-html.mjs cannot run")
	}
	cmd := exec.Command("node", "routes-html.mjs", "page.html", filepath.Join(t.TempDir(), "browser"))
	out, err := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 2 || !strings.HasPrefix(string(out), "no browser: ") {
		t.Errorf("exit code %d, want 2 and \"no browser: \": %v\n%s", code, err, out)
	}
}

// TestBrowserStopped: a routes-html.mjs that a signal ends, as that of timeout,
// or whose browser closes the connection ends with 2, and leaves neither the
// browser, which is in a process group of its own, nor its profile.
func TestBrowserStopped(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed: routes-html.mjs cannot run")
	}
	// Both write their number when they are up. The second one speaks as much of
	// the protocol as brings the script to its socket, and closes that.
	const silent = "#!/bin/sh\necho $$ >\"$STARTED.new\" && mv \"$STARTED.new\" \"$STARTED\"\nexec sleep 60\n"
	const closing = `#!/usr/bin/env node
const port = Number(process.argv.find((a) => a.startsWith("--remote-debugging-port=")).split("=")[1]);
const server = require("http").createServer((_, r) => r.end(JSON.stringify([{ type: "page", webSocketDebuggerUrl: "ws://127.0.0.1:" + port + "/" }])));
server.on("upgrade", (_, socket) => socket.destroy());
server.listen(port, "127.0.0.1", () => require("fs").writeFileSync(process.env.STARTED, process.pid + "\n"));
setTimeout(() => process.exit(), 60000);
`
	// A machine with much work: the browser is up long before the script goes on.
	const slow = `const child = require("child_process"), start = child.spawn;
child.spawn = (...args) => {
	const proc = start(...args);
	Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 1500);
	return proc;
};
require("module").syncBuiltinESMExports();
`
	for _, tt := range []struct {
		name, browser, before string
		signal                bool
		want                  string
	}{
		{"a signal", silent, "", true, "stopped by SIGTERM"},
		{"a signal at once", silent, slow, true, "stopped by SIGTERM"},
		{"a closed connection", closing, "", false, "no browser: it closed the connection"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			profiles, browser, started := filepath.Join(dir, "tmp"), filepath.Join(dir, "browser"), filepath.Join(dir, "started")
			if err := os.Mkdir(profiles, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(browser, []byte(tt.browser), 0o755); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
			defer cancel()
			before := filepath.Join(dir, "before.cjs")
			if err := os.WriteFile(before, []byte(tt.before), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(ctx, node, "--require", before, "routes-html.mjs", "page.html", browser)
			cmd.Env = append(os.Environ(), "TMPDIR="+profiles, "STARTED="+started)
			var out strings.Builder
			cmd.Stdout, cmd.Stderr = &out, &out
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			var pid int
			for pid == 0 && ctx.Err() == nil {
				if text, err := os.ReadFile(started); err == nil {
					pid, _ = strconv.Atoi(strings.TrimSpace(string(text)))
				}
				time.Sleep(20 * time.Millisecond)
			}
			if tt.signal {
				if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
					t.Error(err)
				}
			}
			err := cmd.Wait()
			if code := cmd.ProcessState.ExitCode(); code != 2 || !strings.Contains(out.String(), tt.want) {
				t.Errorf("exit code %d, want 2 and %q: %v\n%s", code, tt.want, err, out.String())
			}
			if pid == 0 {
				t.Fatal("the browser was not started")
			}
			// It is killed, and gone once the system has taken its exit code.
			process, err := os.FindProcess(pid)
			if err != nil {
				t.Fatal(err)
			}
			alive := true
			for i := 0; i < 250 && alive; i++ {
				if alive = process.Signal(syscall.Signal(0)) == nil; alive {
					time.Sleep(20 * time.Millisecond)
				}
			}
			if alive {
				t.Errorf("the browser still runs")
				if err := process.Kill(); err != nil {
					t.Error(err)
				}
			}
			left, err := os.ReadDir(profiles)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range left {
				if strings.HasPrefix(entry.Name(), "routes-html-") {
					t.Errorf("the profile %s stays", entry.Name())
				}
			}
		})
	}
}

// pythons are the Pythons of this machine: the first of PATH, and the one of the
// system when that is another. A Mac without Xcode has a /usr/bin/python3 that
// only asks for it.
func pythons() []string {
	var list []string
	for _, name := range []string{"python3", "/usr/bin/python3"} {
		path, err := exec.LookPath(name)
		if err != nil || len(list) > 0 && list[0] == path || exec.Command(path, "-c", "").Run() != nil {
			continue
		}
		list = append(list, path)
	}
	return list
}

// TestConvertFiat: without Go's source nothing was compared, which is not the
// exit code of a file that differs, and the script runs in any directory.
func TestConvertFiat(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: convert-fiat.py cannot run")
	}
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(repo, "scripts", "convert-fiat.py")
	if err := os.WriteFile(script, []byte(read(t, "convert-fiat.py")), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat("../reference/go/src/crypto/internal/fips140/nistec/fiat")
	fetched := err == nil
	for _, python := range list {
		for _, tt := range []struct {
			script string
			args   []string
			code   int
			want   string
		}{
			{script, []string{"--check"}, 2, "run scripts/fetch-reference.sh\n"},
			{script, nil, 2, "run scripts/fetch-reference.sh\n"},
			{script, []string{"--chek"}, 2, "usage: python3 scripts/convert-fiat.py [--check]\n"},
			{"convert-fiat.py", []string{"--check"}, 0, ""}, // from this directory, which is not the root
		} {
			if tt.code == 0 && !fetched {
				continue
			}
			cmd := exec.Command(python, append([]string{"-I", tt.script}, tt.args...)...)
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != tt.code || !strings.HasSuffix(string(out), tt.want) || strings.Contains(string(out), "Traceback") {
				t.Errorf("%s %s %q: exit code %d, want %d and %q: %v\n%s", python, tt.script, tt.args, code, tt.code, tt.want, err, out)
			}
		}
	}
}

// TestRenumberMutants runs renumber-mutants.py, with every Python that is here, in
// a small repository, whose cmd/mutants prints the lines of a file: a number moves
// with its line of code, among lines that are the same too, and one whose line has
// changed is named and stays.
func TestRenumberMutants(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: renumber-mutants.py cannot run")
	}
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	table := func(first, second, third int) string {
		return fmt.Sprintf("# Mutants\n\n## Results\n\n| `a/b.go#1` | 90%% |\n\n## Taken out of the count\n\n| Mutant | Change | Reason |\n|---|---|---|\n"+
			"| `a/b.go#%d` | `0 to 1` | one |\n| `a/b.go#%d` | `\\|\\| to &&` | two |\n| `a/c.go#%d` | `0 to 1` | three |\n", first, second, third)
	}
	const (
		old   = "a/b.go#1:3: 0 to 1: x = 0\na/b.go#2:4: 0 to 1: x = 0\na/b.go#3:9: || to &&: if a || b {\na/c.go#1:1: 0 to 1: y = 0\n"
		added = "a/b.go#1:3: 0 to 1: x = 0\na/b.go#2:4: 5 to 6: z = 5\na/b.go#3:5: 0 to 1: x = 0\na/b.go#4:11: || to &&: if a || b {\na/c.go#1:1: 0 to 1: y = 0\n"
		lost  = "a/b.go#1:3: 0 to 1: x = 0\na/b.go#2:4: 0 to 1: x = 0\na/b.go#3:9: || to &&: if a || c {\na/c.go#1:1: 0 to 1: y = 0\n"
	)
	for _, python := range list {
		for _, tt := range []struct {
			name, now  string
			args       []string
			code       int
			said, want string // want is the table afterwards
		}{
			{"nothing moved", old, []string{"HEAD"}, 0, "0 numbers changed\n", table(2, 3, 1)},
			{"a line above", added, []string{"HEAD"}, 0, "2 numbers changed\n", table(3, 4, 1)},
			{"a line above, -check", added, []string{"--check", "HEAD"}, 1, "2 numbers to change\n", table(2, 3, 1)},
			{"another line", lost, []string{"HEAD"}, 1, "a/b.go#3: its line is another one now, or is gone: look at it again\n0 numbers changed\n", table(2, 3, 1)},
			{"no commit", added, nil, 0, "2 numbers changed\n", table(3, 4, 1)},
			{"no commit, -check", added, []string{"--check"}, 1, "2 numbers to change\n", table(2, 3, 1)},
			{"no commit, another line", lost, nil, 1, "a/b.go#3: its line is another one now, or is gone: look at it again\n0 numbers changed\n", table(2, 3, 1)},
			{"two commits", old, []string{"HEAD", "HEAD"}, 2, "usage: python3 scripts/renumber-mutants.py [--check] [<commit>]\n", table(2, 3, 1)},
			{"no such commit", old, []string{"nothing"}, 2, "renumber-mutants.py: git rev-parse --verify nothing^{commit} ends with 128\n", table(2, 3, 1)},
			{"numbers that do not go up", "a/b.go#2:3: 0 to 1: x = 0\n", []string{"HEAD"}, 2, "renumber-mutants.py: the numbers of a/b.go do not go up one by one\n", table(2, 3, 1)},
		} {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				small := newMutantsRepo(t, old, table(2, 3, 1))
				small.write(t, mutantsList, tt.now)
				out, code := small.renumber(t, python, tt.args...)
				if code != tt.code || !strings.HasSuffix(out, tt.said) {
					t.Errorf("exit code %d, want %d; it said\n%swant\n%s", code, tt.code, out, tt.said)
				}
				if got := small.table(t); got != tt.want {
					t.Errorf("the table is\n%s\nwant\n%s", got, tt.want)
				}
			})
		}
	}
}

// TestRenumberMerged runs renumber-mutants.py without a commit after a merge of two
// branches that both have a new line in one file: one has it at the top, and the
// other in the middle with a review of its own. Each side wrote the numbers of its
// own tree, so no single commit has the numbers of all the rows, and git merges the
// row that both sides moved to the same number without a conflict.
func TestRenumberMerged(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: renumber-mutants.py cannot run")
	}
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	numbered := func(changes ...string) string {
		var b strings.Builder
		for i, change := range changes {
			fmt.Fprintf(&b, "a/b.go#%d:%d: %s\n", i+1, i+3, change)
		}
		return b.String()
	}
	table := func(rows ...string) string {
		return "# Mutants\n\n## Taken out of the count\n\n| Mutant | Change | Reason |\n|---|---|---|\n" + strings.Join(rows, "")
	}
	row := func(number int, reason string) string {
		return fmt.Sprintf("| `a/b.go#%d` | `0 to 1` | %s |\n", number, reason)
	}
	const x, last, top, middle = "0 to 1: x = 0", "0 to 1: y = 0", "5 to 6: z = 5", "0 to 1: w = 0"
	for _, python := range list {
		for _, committed := range []bool{false, true} {
			t.Run(fmt.Sprintf("committed=%v", committed), func(t *testing.T) {
				t.Parallel()
				small := newMutantsRepo(t, numbered(x, x, last), table(row(2, "x"), row(3, "last")))
				small.git(t, "branch", "other")
				small.write(t, mutantsList, numbered(top, x, x, last))
				small.write(t, mutantsTable, table(row(3, "x"), row(4, "last")))
				small.git(t, "commit", "-qam", "one side")
				small.git(t, "checkout", "-q", "other")
				small.write(t, mutantsList, numbered(x, x, middle, last))
				small.write(t, mutantsTable, table(row(2, "x"), row(4, "last"), row(3, "middle")))
				small.git(t, "commit", "-qam", "the other side")
				small.git(t, "checkout", "-q", "-")
				small.git(t, "merge", "-q", "--no-commit", "-s", "ours", "other")
				small.write(t, mutantsList, numbered(top, x, x, middle, last))
				small.write(t, mutantsTable, table(row(3, "x"), row(4, "last"), row(3, "middle")))
				if committed {
					small.git(t, "commit", "-qam", "merge")
				}
				out, code := small.renumber(t, python)
				if want := "2 numbers changed\n"; code != 0 || out != want {
					t.Errorf("exit code %d, it said\n%swant 0 and\n%s", code, out, want)
				}
				if got, want := small.table(t), table(row(3, "x"), row(5, "last"), row(4, "middle")); got != want {
					t.Errorf("the table is\n%s\nwant\n%s", got, want)
				}
			})
		}
	}
}

// TestRenumberTwice runs renumber-mutants.py again before its table is committed. Two
// rows say the same but for the number, so the new row of the first is the old one of the
// second, and git blame takes it for that: the second run has to leave it, and to move
// both when there is another line.
func TestRenumberTwice(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: renumber-mutants.py cannot run")
	}
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	numbered := func(changes ...string) string {
		var b strings.Builder
		for i, change := range changes {
			fmt.Fprintf(&b, "a/b.go#%d:%d: %s\n", i+1, i+3, change)
		}
		return b.String()
	}
	table := func(first, second int) string {
		return fmt.Sprintf("# Mutants\n\n## Taken out of the count\n\n| Mutant | Change | Reason |\n|---|---|---|\n"+
			"| `a/b.go#%d` | `0 to 1` | same |\n| `a/b.go#%d` | `0 to 1` | same |\n", first, second)
	}
	const x, y, z, w = "0 to 1: x = 0", "0 to 1: y = 0", "5 to 6: z = 5", "7 to 8: w = 7"
	small := newMutantsRepo(t, numbered(x, y), table(1, 2))
	for _, step := range []struct {
		name, list, table string // the list and, when it is set, the table before the run
		args              []string
		code              int
		said, want        string
	}{
		{"a line more", numbered(z, x, y), "", nil, 0, "2 numbers changed\n", table(2, 3)},
		{"again", numbered(z, x, y), "", nil, 0, "0 numbers changed\n", table(2, 3)},
		{"again, -check", numbered(z, x, y), "", []string{"--check"}, 0, "0 numbers to change\n", table(2, 3)},
		{"another line", numbered(w, z, x, y), "", nil, 0, "2 numbers changed\n", table(3, 4)},
		{"the table of the commit again", numbered(w, z, x, y), table(1, 2), nil, 0, "2 numbers changed\n", table(3, 4)},
	} {
		small.write(t, mutantsList, step.list)
		if step.table != "" {
			small.write(t, mutantsTable, step.table)
		}
		if out, code := small.renumber(t, list[0], step.args...); code != step.code || out != step.said {
			t.Errorf("%s: exit code %d, it said\n%swant %d and\n%s", step.name, code, out, step.code, step.said)
		}
		if got := small.table(t); got != step.want {
			t.Errorf("%s: the table is\n%s\nwant\n%s", step.name, got, step.want)
		}
	}
	small.git(t, "commit", "-qam", "new numbers")
	small.write(t, mutantsList, numbered(z, w, z, x, y))
	if out, code := small.renumber(t, list[0]); code != 0 || small.table(t) != table(4, 5) {
		t.Errorf("after a commit: exit code %d, it said\n%sand the table is\n%s", code, out, small.table(t))
	}
}

// TestRenumberWrong: a row whose number is another change in the tree of its
// commit, or in the one that it was not committed to yet, is named.
func TestRenumberWrong(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: renumber-mutants.py cannot run")
	}
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed", tool)
		}
	}
	const wrong = "## Taken out of the count\n\n| `a/b.go#2` | `0 to 1` | one |\n"
	for _, committed := range []bool{false, true} {
		t.Run(fmt.Sprintf("committed=%v", committed), func(t *testing.T) {
			t.Parallel()
			small := newMutantsRepo(t, "a/b.go#1:3: 0 to 1: x = 0\na/b.go#2:3: 5 to 6: x = 5\n", "# Mutants\n")
			small.write(t, mutantsTable, "# Mutants\n\n"+wrong)
			if committed {
				small.git(t, "commit", "-qam", "wrong")
			}
			out, code := small.renumber(t, list[0])
			if want := "a/b.go#2: its line is another one now, or is gone: look at it again\n0 numbers changed\n"; code != 1 || out != want {
				t.Errorf("exit code %d, it said\n%swant 1 and\n%s", code, out, want)
			}
		})
	}
}

// The files of a mutantsRepo that its tests change.
const (
	mutantsTable = "docs/qualification/MUTATION.md"
	mutantsList  = "cmd/mutants/list.txt"
)

// mutantsRepo is the directory of a small repository whose cmd/mutants prints
// the lines of mutantsList.
type mutantsRepo string

// newMutantsRepo makes one with a commit that has the list and the table.
func newMutantsRepo(t *testing.T, list, table string) mutantsRepo {
	t.Helper()
	repo := mutantsRepo(t.TempDir())
	repo.write(t, "go.mod", "module small\n\ngo 1.24\n")
	repo.write(t, "cmd/mutants/main.go", "package main\n\nimport (\n\t_ \"embed\"\n\t\"fmt\"\n)\n\n//go:embed list.txt\nvar list string\n\nfunc main() { fmt.Print(list) }\n")
	repo.write(t, mutantsList, list)
	repo.write(t, "a/b.go", "package a\n")
	repo.write(t, mutantsTable, table)
	repo.git(t, "init", "-q")
	repo.git(t, "add", ".")
	repo.git(t, "commit", "-qm", "old")
	return repo
}

func (r mutantsRepo) write(t *testing.T, name, text string) {
	t.Helper()
	path := filepath.Join(string(r), filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (r mutantsRepo) git(t *testing.T, args ...string) {
	t.Helper()
	args = append([]string{"-C", string(r), "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (r mutantsRepo) table(t *testing.T) string {
	t.Helper()
	return read(t, filepath.Join(string(r), filepath.FromSlash(mutantsTable)))
}

// renumber runs renumber-mutants.py in the repository, and returns what it
// said and its exit code.
func (r mutantsRepo) renumber(t *testing.T, python string, args ...string) (string, int) {
	t.Helper()
	script, err := filepath.Abs("renumber-mutants.py")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, append([]string{script}, args...)...)
	cmd.Dir = string(r)
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil {
		t.Fatalf("%s: %v", python, err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// reviewedRow is a change that docs/qualification/MUTATION.md takes out of the
// count: its name, and what it does, with a \| for each |.
var reviewedRow = regexp.MustCompile("(?m)^\\| `([^`#]+#[0-9]+)` \\| `(.*?)` \\|")

// staleReviews returns the reviewed changes of the table that are another change
// in the list of "cmd/mutants -list", or none, and how many the table has.
func staleReviews(table, list string) (stale []string, reviewed int) {
	now := map[string]string{}
	for line := range strings.Lines(list) {
		place, what, _ := strings.Cut(strings.TrimSpace(line), ": ")
		name, _, _ := strings.Cut(place, ":")
		now[name] = what
	}
	for _, row := range reviewedRow.FindAllStringSubmatch(table, -1) {
		reviewed++
		what := strings.ReplaceAll(row[2], `\|`, "|")
		if !strings.HasPrefix(now[row[1]], what+": ") {
			stale = append(stale, fmt.Sprintf("%s: reviewed %q, now %q", row[1], what, now[row[1]]))
		}
	}
	return stale, reviewed
}

func TestStaleReviews(t *testing.T) {
	t.Parallel()
	const list = "a/b.go#1:3: 0 to 1: x = 0\na/b.go#2:9: || to &&: if a || b {\n"
	for _, tt := range []struct {
		name, table string
		want        []string
	}{
		{"the same", "| `a/b.go#1` | `0 to 1` | one |\n| `a/b.go#2` | `\\|\\| to &&` | two |\n", nil},
		{"another change", "| `a/b.go#2` | `0 to 1` | one |\n", []string{`a/b.go#2: reviewed "0 to 1", now "|| to &&: if a || b {"`}},
		{"a number that is gone", "| `a/b.go#3` | `0 to 1` | one |\n", []string{`a/b.go#3: reviewed "0 to 1", now ""`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, reviewed := staleReviews(tt.table, list); !slices.Equal(got, tt.want) || reviewed != strings.Count(tt.table, "\n") {
				t.Errorf("%d reviewed, stale %q, want %q", reviewed, got, tt.want)
			}
		})
	}
}

// TestReviewedMutants: an edit of a backend moves the numbers of its reviewed
// changes, and mutants.sh, which takes hours and so runs seldom, is the first to
// refuse the table (OldReview). A number that is now another change of the same
// kind is found by renumber-mutants.py, which compares the lines of code with those
// of the commits that wrote the rows.
func TestReviewedMutants(t *testing.T) {
	t.Parallel()
	table := read(t, "../docs/qualification/MUTATION.md")
	var packages []string
	for _, row := range reviewedRow.FindAllStringSubmatch(table, -1) {
		if dir := row[1][:strings.LastIndex(row[1], "/")]; !slices.Contains(packages, dir) {
			packages = append(packages, dir)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	// The script looks at the commits while the numbers of this tree are listed.
	unchecked := ""
	list := pythons()
	if len(list) == 0 {
		unchecked = "python3 is not installed"
	} else if shallow, err := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); err != nil || strings.TrimSpace(string(shallow)) != "false" {
		unchecked = "this is no clone with all of its history"
	}
	var said []byte
	var differs error
	var check sync.WaitGroup
	if unchecked == "" {
		check.Go(func() {
			said, differs = exec.CommandContext(ctx, list[0], "renumber-mutants.py", "--check").CombinedOutput()
		})
	}
	cmd := exec.CommandContext(ctx, "go", append([]string{"run", "./cmd/mutants", "-list"}, packages...)...)
	cmd.Dir = ".."
	changes, err := cmd.Output()
	check.Wait()
	if err != nil {
		t.Fatalf("cmd/mutants -list: %v", err)
	}
	stale, reviewed := staleReviews(table, string(changes))
	if reviewed == 0 {
		t.Fatal("docs/qualification/MUTATION.md has no reviewed change")
	}
	if len(stale) > 0 {
		t.Fatalf("%d of %d reviewed changes have an old number: run python3 scripts/renumber-mutants.py\n%s", len(stale), reviewed, strings.Join(stale, "\n"))
	}
	if differs != nil {
		t.Errorf("python3 scripts/renumber-mutants.py --check: %v\n%s", differs, said)
	}
	if unchecked != "" {
		t.Skipf("the numbers were not compared with their commits: %s", unchecked)
	}
}

// TestAuditRoutes runs audit-routes.py, with every Python that is here, on the
// reports of two packages: an end that one of them checks and the other only
// runs, one that no test checks, and one that a test makes itself.
func TestAuditRoutes(t *testing.T) {
	t.Parallel()
	list := pythons()
	if len(list) == 0 {
		t.Skip("python3 is not installed: audit-routes.py cannot run")
	}
	dir := t.TempDir()
	const rest = `"openCalls": [], "summary": {"errors": {"checked": 1, "ran": 2, "notRun": 0, "unreached": 3}, "outcomes": {"checked": 0, "ran": 0, "notRun": 0, "unreached": 0}}, `
	for name, text := range map[string]string{
		"reports/a.json": `{"selection": {"packages": ["a"]}, "status": {"complete": true}, ` + rest + `"unmatched": [], "limitations": [], "routes": [
			{"kind": "error", "route": "F->G.Bad", "status": "checked", "declaredIn": {"package": "a", "function": "G"}},
			{"kind": "error", "route": "F->H.Lost", "status": "ran", "declaredIn": {"package": "a", "function": "H"}},
			{"kind": "error", "route": "F->fake.Own", "status": "ran", "declaredIn": {"package": "a", "function": "fake"}}]}`,
		"reports/b.json": `{"selection": {"packages": ["b"]}, "status": {"complete": false}, ` + rest + `"unmatched": [{"key": "error F -> F : Bad", "reason": "reduced"}], "limitations": [{"reason": "open", "kind": "call"}], "routes": [
			{"kind": "error", "route": "B->F->G.Bad", "status": "ran", "declaredIn": {"package": "a", "function": "G"}}]}`,
		"std/a/a_test.vare": "package a\n\nfunc fake() cant {\n}\n",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, python := range list {
		out, err := exec.Command(python, "audit-routes.py", "-list", "-std", filepath.Join(dir, "std"), filepath.Join(dir, "reports")).CombinedOutput()
		if err != nil {
			t.Errorf("%s: %v\n%s", python, err, out)
			continue
		}
		for _, want := range []string{
			"2 packages, 1 of them with partial evidence\n",
			"  routes: 2 checked, 4 ran and not checked, 0 not run, 6 of functions that no test reaches\n",
			"  ends:   1 checked, 1 ran and not checked, 0 not run, 1 that a test makes itself\n",
			"  routes that no test checks and whose end one does: 1\n",
			"    ran          1  a  F->H.Lost\n",
			"ran and not in the inventory: 1, 1 of them repeat a function\n",
			"limitations: 1 open (call)\n",
		} {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s: no %q in:\n%s", python, want, out)
			}
		}
	}
}

// TestFunctions runs the functions of portable.sh on this machine, with sh and
// with bash.
func TestFunctions(t *testing.T) {
	t.Parallel()
	const start = "set -eu; . ./portable.sh; "
	const failed = -1 // any exit code but 0: each shell has its own
	tests := []struct {
		name, script string
		code         int
		want         string // a regular expression of the whole output
	}{
		{"processors", "processors", 0, `[1-9][0-9]*\n`},
		{"memory_gb", "memory_gb", 0, `[1-9][0-9]*`},
		{"load_average", "load_average", 0, `[0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [0-9]+\.[0-9]+\n`},
		{"absolute", `cd /; absolute a/none; absolute '/b c'`, 0, `//?a/none\n/b c\n`},
		{"system_name", "system_name", 0, `([^\n]+\n)?`},
		{"processor_name", "processor_name", 0, `([^\n]+\n)?`},
		{"file_size", `printf 12345 >"$T/f"; file_size "$T/f"`, 0, `5\n`},
		{"count_lines", `printf '1\n2\n3\n' | count_lines`, 0, `3\n`},
		{"sha256", `printf abc >"$T/f"; cd "$T"; sha256 f`, 0, `ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  f\n`},
		// Check the English messages only here. GNU coreutils can quote a name with spaces.
		{"sha256_check", `cd "$T"; echo a >a; echo b >'b c'; sha256 a 'b c' >l; LC_ALL=C sha256_check l`, 0, `a: OK\n(b c|'b c'): OK\n`},
		{"sha256_check of another file", `cd "$T"; echo a >a; sha256 a >l; echo b >a; LC_ALL=C sha256_check l 2>/dev/null || echo "code $?"`, 0, `a: FAILED\ncode 1\n`},
		{"sha256_check of a file that is not there", `cd "$T"; echo a >a; sha256 a >l; rm a; sha256_check l >o 2>&1 || echo no`, 0, `no\n`},
		{"sha256_check of an empty list", `: >"$T/l"; sha256_check "$T/l"; echo on`, 1, `.*: not a list of SHA-256 hashes: .*/l\n`},
		{"sha256_check of what is no list", `echo '<html>' >"$T/l"; sha256_check "$T/l"; echo on`, 1, `.*: not a list of SHA-256 hashes: .*/l\n`},
		{"sha256_check of a list with a damaged line", `cd "$T"; echo a >a; sha256 a >l; echo "a  a" >>l; sha256_check l; echo on`, 1, `.*: not a list of SHA-256 hashes: l\n`},
		{"sha256_check of no list", `sha256_check "$T/none" 2>/dev/null; echo on`, 1, ``},
		{"need what is there", "need sh awk; echo on", 0, `on\n`},
		{"need what is not", "need sh no-such-tool awk no-other; echo on", 2, `.*: not installed: no-such-tool no-other\n`},
		{"need_clock", "need_clock; echo on", 0, `on\n`},
		{"is_clang of what is no compiler", "is_clang no-such-compiler || echo no", 0, `no\n`},
		{"has_native", hasNative("linux/none, $(go env GOHOSTOS)/$(go env GOHOSTARCH)"), 0, `yes\n`},
		{"has_native without it", hasNative("linux/none, freestanding/amd64"), 0, `no\n`},
		{"memory_limit of what takes less", `sh -c "$(memory_limit 1024); exec sh -c 'exec dd if=/dev/zero of=/dev/null bs=200000000 count=1 2>/dev/null'" && echo on`, 0, `on\n`},
		{"memory_limit of a process of a process", `sh -c "$(memory_limit 64); sh -c 'exec dd if=/dev/zero of=/dev/null bs=200000000 count=1 2>/dev/null'; echo \"code \$?\""`, 0, `code [1-9][0-9]*\n`},
		{"has_memory_limit retries a signal", `printf '#!/bin/sh\n[ "$3" = bs=1 ] && exit 0\n[ -f "$T/once" ] && exit 1\ntouch "$T/once"\nkill -TERM $$\n' >"$T/dd"; chmod +x "$T/dd"; PATH="$T:$PATH"; has_memory_limit && echo yes`, 0, `yes\n`},
		{"has_memory_limit rejects a broken control", `printf '#!/bin/sh\nexit 1\n' >"$T/dd"; chmod +x "$T/dd"; PATH="$T:$PATH"; has_memory_limit || echo no`, 0, `no\n`},
		{"has_memory_limit rejects a signal", `printf '#!/bin/sh\n[ "$3" = bs=1 ] || kill -TERM $$\n' >"$T/dd"; chmod +x "$T/dd"; PATH="$T:$PATH"; has_memory_limit || echo unknown`, 0, `unknown\n`},
		{"has_memory_limit rejects an unrestricted allocation", `printf '#!/bin/sh\nexit 0\n' >"$T/dd"; chmod +x "$T/dd"; PATH="$T:$PATH"; has_memory_limit || echo no`, 0, `no\n`},
		{"has_memory_limit", `has_memory_limit && echo yes`, 0, `yes\n`},
		{"way_lacks", `printf '#!/bin/sh\necho "  native: none/none"\n' >"$T/v"; chmod +x "$T/v"; way_lacks "$T/v" -backend native -checked; way_lacks "$T/v" -backend c -cc no-such-cc; way_lacks "$T/v" -backend c -cc sh`, 0, `a native backend for this machine\nno-such-cc\n`},
		{"at_exit and finish", `at_exit 'rm "$T/f"; echo removed'; : >"$T/f"; echo on; finish; echo no`, 0, `on\nremoved\n`},
		{"at_exit keeps the exit code", `at_exit 'echo removed'; exit 7`, 7, `removed\n`},
		{"at_exit after a command that fails", `at_exit 'echo removed'; (exit 5); echo no`, 5, `removed\n`},
		{"at_exit after need", `at_exit 'echo removed'; need no-such-tool; echo no`, 2, `.*: not installed: no-such-tool\nremoved\n`},
		{"at_exit after a variable without a value", `at_exit 'echo removed'; echo "$nothing"; finish`, failed, `.*\nremoved\n(.*: stopped before its end\n)?`},
		{"at_exit after a file that is not there", `at_exit 'echo removed'; . "$T/none"; finish`, failed, `.*\nremoved\n(.*: stopped before its end\n)?`},
		{"at_exit without finish", `at_exit 'echo removed'; echo on`, 2, `on\nremoved\n.*: stopped before its end\n`},
		{"numbers in every language", `awk 'BEGIN { printf "%.1f\n", "3.7" + 1 }'; printf '2.5\n2.45\n' | sort -n | tr '\n' ' '`, 0, `4\.7\n2\.45 2\.5 `},
		{"the order of bytes", `printf 'a-c\na/b\nB\n' | sort | tr '\n' ' '`, 0, `B a-c a/b `},
		{"own_cache", `own_cache "$T/own"; test -d "$cache"; case $cache in "$T"/own*) echo below ;; esac; go env GOMODCACHE`, 0, `below\n` + regexp.QuoteMeta(goEnv(t, "GOMODCACHE")) + `\n`},
	}
	if _, err := exec.LookPath("timeout"); err == nil {
		tests = append(tests, []struct {
			name, script string
			code         int
			want         string
		}{
			{"limited keeps the exit code", `limited 30 sh -c 'exit 7' || echo "code $?"`, 0, `code 7\n`},
			{"limited ends a command", `limited -k 5 1 sleep 30 || echo "code $?"`, 0, `code 124\n`},
			{"limited gives the input and the words as they are", `echo in | limited 30 sh -c 'cat; printf "%s|" "$@"' sh 'a b' '' '*'`, 0, `in\na b\|\|\*\|`},
			{"limited of a script that a signal ends", `(at_exit 'echo removed'; limited -k 5 30 sh -c 'echo $$ >"$T/new"; mv "$T/new" "$T/pid"; exec sleep 29'; finish) &
				script=$!; until [ -s "$T/pid" ]; do sleep 0.1; done
				kill "$script"; code=0; wait "$script" || code=$?
				kill -0 "$(cat "$T/pid")" 2>/dev/null || echo "gone, code $code"`, 0, `removed\ngone, code 143\n`},
		}...)
	}
	if _, err := os.Stat("/usr/bin/time"); err == nil {
		tests = append(tests, []struct {
			name, script string
			code         int
			want         string
		}{
			{"measured", `measured "$T/m" sh -c 'echo out'; cat "$T/m"`, 0, `out\n[0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [1-9][0-9]*\n`},
			{"measured keeps the exit code", `measured "$T/m" sh -c 'exit 7' || echo "code $?"; cat "$T/m"`, 0, `code 7\n[0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [0-9]+\.[0-9]+ [1-9][0-9]*\n`},
			{"measured of what a signal ends", `measured "$T/m" sh -c 'kill -9 $$' 2>"$T/err" || echo "code $?"; wc -l <"$T/m" | tr -d ' '`, 0, `code 137\n1\n`},
			{"measured gives the words as they are", `measured "$T/m" printf '%s|' 'a b' '' '$x' '*'`, 0, `a b\|\|\$x\|\*\|`},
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
				cmd.Env = append(os.Environ(), "T="+t.TempDir(), greek)
				out, err := cmd.CombinedOutput()
				if code := cmd.ProcessState.ExitCode(); code != tt.code && (tt.code != failed || code == 0) {
					t.Fatalf("exit code %d, want %d: %v\n%s", code, tt.code, err, out)
				}
				if !regexp.MustCompile(`^` + tt.want + `$`).Match(out) {
					t.Errorf("got %q, want %s", out, tt.want)
				}
			})
		}
	}
}

// TestOwnCache: after own_cache the compiler has its cache in $cache, which the benchmarks remove
// for a build from an empty one, also for a user who has an XDG_CACHE_HOME. It asks the function
// of the compiler, so it cannot run beside the other tests: the variables are those of the process.
func TestOwnCache(t *testing.T) {
	for _, user := range []string{"", t.TempDir()} {
		t.Setenv("XDG_CACHE_HOME", user)
		dir := filepath.Join(t.TempDir(), "own")
		out, err := exec.Command("sh", "-c", `. ./portable.sh; own_cache "$1"; printf '%s\n' "$cache" "$HOME"; env | sed -n 's/^XDG_CACHE_HOME=//p'`, "sh", dir).Output()
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(out), "\n")
		if len(lines) != 4 {
			t.Fatalf("XDG_CACHE_HOME=%q: the output is %q, want $cache, $HOME and $XDG_CACHE_HOME", user, out)
		}
		t.Setenv("HOME", lines[1])
		t.Setenv("XDG_CACHE_HOME", lines[2])
		if got := mod.UserCacheDir(); got != lines[0] || got != dir {
			t.Errorf("XDG_CACHE_HOME=%q: the compiler has its cache in %s, and $cache is %s, want %s", user, got, lines[0], dir)
		}
	}
}

// TestLinuxEvidence: on a system that is not Linux trace.sh leaves the TRACE.md
// of the repository, -write-floors asks for a file of its own, and strict-c.sh
// says that nothing was compared when no program ran. A uname of the test says
// which system it is, so that both are tested on each.
func TestLinuxEvidence(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: the scripts cannot run", tool)
		}
	}
	const (
		traceFile = "docs/qualification/TRACE.md"
		floors    = "docs/qualification/coverage-floor.tsv"
		strict    = `{"Action":"pass","Package":"e2e","Test":"TestRun/programs/a/clang-strict"}` + "\n" +
			`{"Action":"fail","Package":"e2e","Test":"TestRun/programs/b/clang-strict"}` + "\n" +
			`{"Action":"skip","Package":"e2e","Test":"TestRun/programs/c/clang-strict"}` + "\n"
		// What go test -json writes at the end of a test, at a panic in it and at a signal.
		ended    = `{"Action":"fail","Package":"e2e","Test":"TestRun","Elapsed":0}` + "\n"
		panicked = `{"Action":"output","Package":"e2e","Test":"TestRun","Output":"panic: x [recovered, repanicked]\n"}` + "\n"
		killed   = `{"Action":"output","Package":"e2e","Test":"TestRun/programs/d/clang-strict","Output":"signal: killed\n"}` + "\n"
		// A program that prints a panic, in the report of its test.
		reported = `{"Action":"output","Package":"e2e","Test":"TestRun/programs/b/clang-strict","Output":"        panic: x\n"}` + "\n"
	)
	for _, tt := range []struct {
		name, system string
		args         []string
		code         int
		want         string // a part of the output
		written      string // the file that the run changes, and no other
	}{
		{"trace on Linux", "Linux", []string{"trace.sh", "-from", "run.json"}, 0, "", traceFile},
		{"trace on a Mac", "Darwin", []string{"trace.sh", "-from", "run.json"}, 0, "stays as it is", ".git/trace/TRACE.md"},
		{"trace of a file that is not there", "Linux", []string{"trace.sh", "-from", "none.json"}, 2, "trace.sh: cannot read ", ""},
		{"trace of two files, one of them not there", "Linux", []string{"trace.sh", "-from", "run.json", "-from", "none.json"}, 2, "none.json\n", ""},
		{"floors of the compiler on a Mac", "Darwin", []string{"coverage.sh", "-write-floors"}, 2, "coverage.sh: the floors of the repository are of the tests on Linux", ""},
		{"floors of the library on a Mac", "Darwin", []string{"coverage-std.sh", "-write-floors", "-from", "runs"}, 2, "coverage-std.sh: the floors of the repository are of the tests on Linux", ""},
		{"floors of the library on Linux", "Linux", []string{"coverage-std.sh", "-write-floors", "-from", "runs"}, 0, "std/a ", floors},
		{"below the floors of Linux on a Mac", "Darwin", []string{"coverage-std.sh", "-from", "runs"}, 1, "and the floors are of the tests on Linux: on this machine that alone is no mistake", ""},
		{"below the floors on Linux", "Linux", []string{"coverage-std.sh", "-from", "runs"}, 1, "  no floor\n$", ""},
		{"below other floors on a Mac", "Darwin", []string{"coverage-std.sh", "-from", "runs", "-floor", "mine.tsv"}, 1, "  no floor\n$", ""},
		{"floors in another file on a Mac", "Darwin", []string{"coverage-std.sh", "-write-floors", "-from", "runs", "-floor", "mine.tsv"}, 0, "std/a ", "mine.tsv"},
		{"strict C", "Linux", []string{"strict-c.sh", "-from", "run.json"}, 1, "with -strict-c: 2 programs built and run, 1 differences\n", ""},
		{"what clang-tidy found, behind a backslash", "Linux", []string{"strict-c.sh", "-from", "run.json"}, 1, "\nclang-tidy 1.0: the C of 0 programs\n", ""},
		{"strict C of a file that is not there", "Linux", []string{"strict-c.sh", "-from", "none.json"}, 2, "strict-c.sh: cannot read none.json\n", ""},
		{"strict C with a test that does not run", "Linux", []string{"strict-c.sh"}, 2, "strict-c.sh: the test of the programs did not run\n", ""},
		{"strict C with a panic", "Linux", []string{"strict-c.sh", "-from", "panic.json"}, 2, "stopped before its end: panic: x [recovered, repanicked]\n", ""},
		{"strict C with a signal", "Linux", []string{"strict-c.sh", "-from", "killed.json"}, 2, "stopped before its end: signal: killed\n", ""},
		{"strict C of a file that is cut", "Linux", []string{"strict-c.sh", "-from", "cut.json"}, 2, "stopped before its end: no result of TestRun\n", ""},
		{"coverage of a directory without counters", "Linux", []string{"coverage.sh", "-from", "runs"}, 2, "coverage.sh: no counters in ", ""},
		{"strict C without a program", "Linux", []string{"strict-c.sh", "-from", "empty.json"}, 1, "with -strict-c: no program was built and run, so nothing was compared\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := t.TempDir()
			files := map[string]string{
				traceFile: "of Linux\n", floors: "package\tstatements\tdecisions\tconditions\n", ".git/trace/TRACE.md": "", "mine.tsv": "",
				"run.json": strict + reported + ended, "empty.json": "",
				"panic.json": strict + panicked + ended, "killed.json": strict + killed, "cut.json": strict, "runs/test-1.txt": "coverage: 90.0% of statements, 80.0% of decisions, 70.0% of conditions (MC/DC)\nok  \ta\t0.1s\n",
				"docs/qualification/strict-c/RULES.tsv": "id\tkind\n", "docs/qualification/strict-c/EXCEPTIONS.md": "",
				"go.mod":                    "module example.org/evidence\n\ngo 1.27\n",
				"cmd/reqtrace/main.go":      reqtrace,
				"bin/uname":                 "#!/bin/sh\necho " + tt.system + "\n",
				"bin/clang-tidy":            "#!/bin/sh\n",
				"internal/e2e/tidy_test.go": "package e2e\n\nimport \"testing\"\n\nfunc TestStrictTidy(t *testing.T) { t.Log(`a\\cb`); t.Log(\"clang-tidy 1.0: the C of 0 programs\") }\n",
			}
			for _, name := range []string{"portable.sh", "trace.sh", "coverage.sh", "coverage-std.sh", "strict-c.sh"} {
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
			if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			// By its first line: the echo of sh is not the one of bash.
			cmd := exec.Command(filepath.Join(repo, "scripts", tt.args[0]), tt.args[1:]...)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "PATH="+filepath.Join(repo, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"), "GOFLAGS=", "GOWORK=off")
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != tt.code {
				t.Errorf("exit code %d, want %d: %v", code, tt.code, err)
			}
			// A $ at the end of what is wanted stands for the end of the output.
			if want, last := strings.CutSuffix(tt.want, "$"); !strings.Contains(string(out), want) || last && !strings.HasSuffix(string(out), want) {
				t.Errorf("no %q in the output", tt.want)
			}
			for _, name := range []string{traceFile, floors, ".git/trace/TRACE.md", "mine.tsv"} {
				if changed := read(t, filepath.Join(repo, name)) != files[name]; changed != (name == tt.written) {
					t.Errorf("%s: changed is %v", name, changed)
				}
			}
			if t.Failed() {
				t.Logf("the output:\n%s", out)
			}
		})
	}
}

// reqtrace is a command in place of cmd/reqtrace: "report -json - -trace FILE" reads
// the standard input and writes the file, and ends with 2 when nothing comes in.
const reqtrace = `package main

import (
	"io"
	"os"
)

func main() {
	if in, err := io.ReadAll(os.Stdin); err != nil || len(in) == 0 || os.Args[3] != "-" {
		println("nothing to read")
		os.Exit(2)
	}
	if os.WriteFile(os.Args[5], []byte("written"), 0o644) != nil {
		os.Exit(3)
	}
}
`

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
	t.Parallel()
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
	second, other := strings.Repeat("0a", 32), strings.Repeat("1b", 32)
	write("scripts/portable.sh", read(t, "portable.sh"))
	write("scripts/repro-compare.sh", read(t, "repro-compare.sh"))
	write("scripts/repro-hashes.sh", "set -eu\n. scripts/portable.sh\nmkdir -p testdata/repro\n{ echo \"commit $(git rev-parse HEAD)\"; sha256 program; echo '"+second+"  second'; } >"+file+"\n")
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

	write("bad.sha256", strings.Replace(good, second, other, 1))
	write("nameless.sha256", strings.Replace(good, first, "unknown", 1))
	write("unknown.sha256", strings.Replace(good, first, strings.Repeat("ab", 20), 1))
	write("empty.sha256", "commit "+first+"\n")
	write("hashless.sha256", good+"FAILED third\n")
	// Remarks, as repro-hashes.sh writes them, and the programs of two targets, of which
	// this machine writes one.
	write("remarks.sha256", good+"# linux/arm64/third: some of its functions are in C\n")
	write("targets.sha256", "# commit "+first+"\n"+second+"  linux/arm64/p\n"+other+"  linux/amd64/p\n")
	write("targets.sh", "[ \"$*\" = linux/arm64 ] || { echo \"asked for '$*'\"; exit 3; }\nmkdir -p testdata/repro\n{ echo '# commit'; echo '"+second+"  linux/arm64/p'; echo '# linux/arm64/q: in C'; } >"+file+"\n")
	// A script whose second program cannot be built here, alone and with another
	// first program, and one that can build none.
	unbuilt := func(first string) string {
		return "set -eu\n. scripts/portable.sh\nmkdir -p testdata/repro\n{ echo; " + first + "; echo 'FAILED second'; } >" + file + "\n"
	}
	write("unbuilt.sh", unbuilt("sha256 program"))
	write("changed.sh", unbuilt("sha256 scripts/portable.sh"))
	write("none.sh", unbuilt("echo 'FAILED program'"))
	write("fails.sh", "echo it broke; exit 3\n")
	write("silent.sh", "exit 0\n")
	// A signal to the script alone ends the hashing too.
	hashing := filepath.Join(t.TempDir(), "pid")
	write("waits.sh", "echo $$ >'"+hashing+".new'; mv '"+hashing+".new' '"+hashing+"'; exec sleep 60\n")
	t.Run("a signal", func(t *testing.T) {
		t.Parallel()
		out, code := run("sh", "-c", `bash scripts/repro-compare.sh -script waits.sh & script=$!
			i=0; until [ -s "$0" ] || [ $i -ge 300 ]; do sleep 0.1; i=$((i + 1)); done
			kill "$script"; code=0; wait "$script" || code=$?
			kill -0 "$(cat "$0")" && echo "it still runs"; exit "$code"`, hashing)
		if code != 143 || strings.Contains(out, "it still runs") {
			t.Errorf("exit code %d, want 143 and no process:\n%s", code, out)
		}
	})
	// Each works in a clone of its own, and none changes the file of hashes.
	t.Cleanup(func() {
		if got := read(t, filepath.Join(repo, file)); got != good {
			t.Errorf("the file of hashes was changed:\n%s", got)
		}
	})
	for _, tt := range []struct {
		name string
		args []string
		code int
		want []string
	}{
		{"the same", nil, 0, []string{"commit " + first, "the same: 2 hashes"}},
		{"the commit given", []string{"-baseline", "nameless.sha256", "-commit", first}, 0, []string{"the same: 2 hashes"}},
		{"another commit", []string{"-commit", "HEAD"}, 1, []string{"on Linux: ", "here:     ", "not the same: 1 of 2"}},
		{"another hash", []string{"-baseline", "bad.sha256"}, 1, []string{"on Linux: " + other + "  second\n", "here:     " + second + "  second\n", "not the same: 1 of 2"}},
		{"no commit in the file", []string{"-baseline", "nameless.sha256"}, 2, []string{"names no commit"}},
		{"a commit that is not here", []string{"-baseline", "unknown.sha256"}, 2, []string{"has no commit"}},
		{"no hashes", []string{"-baseline", "empty.sha256"}, 2, []string{"has no hash"}},
		{"no file", []string{"-baseline", "none.sha256"}, 2, []string{"no hashes of Linux"}},
		{"a line without a hash in the file", []string{"-baseline", "hashless.sha256"}, 2, []string{"no hash: FAILED third\n", "has lines without a hash"}},
		{"a program not built here", []string{"-script", "unbuilt.sh"}, 2, []string{"no hash: FAILED second\n", "on Linux: " + second, "not the same: 1 of 2", "the same: 1 hashes\n", "1 programs could not be compared"}},
		{"a program not built and another that differs", []string{"-script", "changed.sh"}, 1, []string{"no hash: FAILED second\n", "here:     ", "not the same: 2 of 2"}},
		{"no program built here", []string{"-script", "none.sh"}, 2, []string{"not the same: 2 of 2", "the same: 0 hashes\n", "2 programs could not be compared"}},
		{"a script that fails", []string{"-script", "fails.sh"}, 2, []string{"it broke", "failed on this machine"}},
		{"a script that writes nothing", []string{"-script", "silent.sh"}, 2, []string{"wrote no " + file}},
		{"remarks in the file", []string{"-baseline", "remarks.sha256"}, 0, []string{"the same: 2 hashes"}},
		{"one target", []string{"-baseline", "targets.sha256", "-script", "targets.sh", "-target", "linux/arm64"}, 0, []string{"the same: 1 hashes"}},
		{"every target", []string{"-baseline", "targets.sha256", "-script", "targets.sh"}, 2, []string{"asked for ''", "failed on this machine"}},
		{"a target without a hash", []string{"-target", "linux/amd64"}, 2, []string{"has no hash for linux/amd64"}},
		{"no such target", []string{"-target", "windows/amd64"}, 2, []string{"scripts/repro-compare.sh [-baseline FILE]"}},
		{"no such flag", []string{"-x", "y"}, 2, []string{"scripts/repro-compare.sh [-baseline FILE]"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out, code := run("bash", append([]string{"scripts/repro-compare.sh"}, tt.args...)...)
			if code != tt.code {
				t.Errorf("exit code %d, want %d:\n%s", code, tt.code, out)
			}
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("no %q in:\n%s", want, out)
				}
			}
		})
	}
}

// stubGo is a go command that builds a stub in place of the compiler, or of each
// command when the output is a directory, and is the real one for everything else.
const stubGo = `#!/bin/sh
case "$1 $3" in
"build "*/)
	dir=$3
	shift 3
	for command; do cp "$STUB" "$dir${command##*/}" || exit; done
	exit ;;
"build "*) cp "$STUB" "$3"; exit ;;
esac
exec "$REAL_GO" "$@"
`

// stubCompiler is a compiler for the benchmarks: its programs print 42, it has
// times for one function with a SIMD version, and its native backend writes
// programs for $NATIVE. It cannot build the directory $FAILS. Each call goes to
// $CALLS.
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
[ "$1 $a" != "build ${FAILS:-}" ] || { echo "$a does not build" >&2; exit 1; }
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
	t.Parallel()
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
	// bench-run.sh builds every program of the repository above it: a small one,
	// where the program with flags of its own and the kernel are not built.
	small := t.TempDir()
	for _, name := range []string{"testdata/bench/values/main.vare", "testdata/run/a/main.vare", "testdata/run/b/main.vare", "testdata/run/c/flags", "examples/e/main.vare", "examples/applib/lib.vare", "examples/kernel/run.sh"} {
		path := filepath.Join(small, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		var contents []byte
		switch name {
		case "examples/e/main.vare":
			contents = []byte("package main\n\nfunc main() {}\n")
		case "examples/applib/lib.vare":
			contents = []byte("package applib\n")
		}
		if err := os.WriteFile(path, contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	benchRun := filepath.Join(small, "scripts", "bench-run.sh")
	if err := os.Mkdir(filepath.Dir(benchRun), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bench-run.sh", "portable.sh"} {
		if err := os.WriteFile(filepath.Join(small, "scripts", name), []byte(read(t, name)), 0o755); err != nil {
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
		{"run", host, []string{benchRun, "-warmup", "0"},
			`\| run time, ms \| native \| C, ` + "`" + gcc + " -O0`" + ` \| C, ` + "`" + gcc + " -O2`" + ` \|\n(?s:.*)\n` + "\\| the 2 programs of `testdata/run` (?s:.*)\n\\| the 1 examples (?s:.*)\n\\| `varemara test std/...`" + `, the tests included \|( [0-9]+\.[0-9] \|){3}\n`},
		{"run without native", "linux/none", []string{benchRun, "-warmup", "0"},
			`\| run time, ms \| C, ` + "`" + gcc + " -O0`" + ` \| C, ` + "`" + gcc + " -O2`" + ` \|\n(?s:.*)\n` + "\\| the 2 programs of `testdata/run` (?s:.*)\n\\| the 1 examples (?s:.*)\n\\| `varemara test std/...`" + `, the tests included \|( [0-9]+\.[0-9] \|){2}\n`},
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
			if tt.native != host {
				cmd.Env = append(cmd.Env, greek)
			}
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
	// The time of a build that failed is no time: there is no row with it.
	for _, dir := range []string{"testdata/run/b", "examples/e"} {
		t.Run(filepath.Base(dir)+" does not build", func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("bash", benchRun, "-warmup", "0")
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "STUB="+stub, "REAL_GO="+realGo, "NATIVE="+host, "FAILS="+dir, "CALLS="+filepath.Join(t.TempDir(), "calls"))
			out, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != 1 {
				t.Errorf("exit code %d, want 1: %v", code, err)
			}
			if !strings.Contains(string(out), dir+" does not build\n") || strings.Contains(string(out), "`varemara test std/...`") {
				t.Errorf("the program is not named, or the tables go on:\n%s", out)
			}
		})
	}
}

// auditCompiler is a compiler for audit-std.sh: the loader finds the packages
// a, fails, slow and none, the tests of fails fail and those of slow do not end.
const auditCompiler = `#!/bin/sh
for last in "$@"; do :; done
case $1:$last:${PWD##*/} in
version:*) echo "varemara 1"; echo "  native: $NATIVE" ;;
test:./...:*) printf 'ok  \tm/a\t0.1s\nFAIL\tm/fails\t0.1s\nok  \tm/slow\t0.1s\n?   \tm/none\t[no test files]\n' ;;
routes:*) while [ "$1" != -json ]; do shift; done; echo '{}' >"$2" ;;
test:*:fails) echo "f_test.vare:3: no"; exit 1 ;;
test:*:slow) exec sleep 60 ;;
esac
`

// TestAudit runs audit-std.sh without a limit on memory, as it runs where there
// is no systemd-run, with a gcc that is clang, for a machine that the native
// backend writes programs for and for one that it does not. The run with the
// limit is TestAuditScript of internal/e2e.
func TestAudit(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"clang", "timeout", "git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: audit-std.sh cannot run", tool)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "mod")
	compiler := filepath.Join(dir, "varemara")
	for path, text := range map[string]string{
		compiler:                                  auditCompiler,
		filepath.Join(root, "vare.mod"):           "module m\n",
		filepath.Join(root, "a/a.vare"):           "package a\n",
		filepath.Join(root, "a/a_sys.vare"):       "package a\n",
		filepath.Join(root, "a/a_darwin.vare"):    "package a\n",
		filepath.Join(root, "a/a_unix.vare"):      "package a\n", // the word unix chooses nothing
		filepath.Join(root, "a/a_test.vare"):      "package a\n\nimport \"thread\"\n",
		filepath.Join(root, "fails/f_test.vare"):  "package fails\n",
		filepath.Join(root, "slow/s_test.vare"):   "package slow\n",
		filepath.Join(root, "none/n.vare"):        "package none\n",
		filepath.Join(root, "a/testdata/no.vare"): "package no\n",
		filepath.Join(root, "other/vare.mod"):     "module other\n",
		filepath.Join(root, "other/pkg/pkg.vare"): "package pkg\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	host := goEnv(t, "GOHOSTOS") + "/" + goEnv(t, "GOHOSTARCH")
	const without = "unsupported\t-\t0\t-\tthe native backend writes no programs for this machine\n"
	for _, tt := range []struct {
		name, native string
		want         []string
		failed       string
	}{
		{"native", host, []string{"a\tnative\tpass\t0\t", "fails\tnative\tfail\t1\t", "slow\tnative\ttimeout\t124\t", "a\troutes-native\tpass\t0\t"}, "4 commands failed"},
		{"without native", "linux/none", []string{"a\tnative\t" + without, "slow\tnative\t" + without, "a\troutes-native\t" + without}, "2 commands failed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := filepath.Join(t.TempDir(), "out")
			cmd := exec.Command("bash", "audit-std.sh", "-root", root, "-out", out, "-varemara", compiler, "-gcc", "clang", "-memory", "0", "-jobs", "2", "-timeout", "3",
				"-modes", "native,gcc,clang,clang-tsan,vet,routes-native")
			cmd.Env = append(os.Environ(), "NATIVE="+tt.native)
			text, err := cmd.CombinedOutput()
			if code := cmd.ProcessState.ExitCode(); code != 1 || !strings.Contains(string(text), tt.failed) {
				t.Fatalf("exit code %d, want 1 and %q: %v\n%s", code, tt.failed, err, text)
			}
			index := read(t, filepath.Join(out, "index.tsv"))
			for _, want := range append(tt.want,
				"a\tgcc\tunsupported\t-\t0\t-\tgcc is clang on this machine\n",
				"a\tclang\tpass\t0\t", "fails\tclang\tfail\t1\t", "slow\tclang\ttimeout\t124\t",
				"none\tclang\tuntested\t", "slow\tclang-tsan\tskipped\t", "none\tvet\tpass\t0\t") {
				if !strings.Contains(index, want) {
					t.Errorf("index.tsv has no %q", want)
				}
			}
			if n := strings.Count(index, "\n"); n != 4*6 {
				t.Errorf("index.tsv has %d results, want 24 (4 packages, 6 modes)", n)
			}
			if t.Failed() {
				t.Logf("index.tsv:\n%s", index)
			}
			for file, want := range map[string]string{"sets.txt": "", "missing.txt": "", "packages.tsv": "a\tyes\tyes\timport\t5\ta_darwin.vare a_sys.vare\nfails\tyes\tno\t\t1\t\nnone\tno\tno\t\t1\t\nslow\tyes\tno\t\t1\t\n"} {
				if got := read(t, filepath.Join(out, file)); got != want {
					t.Errorf("%s: %q, want %q", file, got, want)
				}
			}
			if env := read(t, filepath.Join(out, "env.txt")); !strings.Contains(env, "memory no limit\n") {
				t.Errorf("env.txt does not say that there was no limit:\n%s", env)
			}
		})
	}
}

// TestAuditOnly: a run of some packages compares no sets, so it does not build
// the tests of every package to name them. It has no compilers of C, which vet does
// not need: TestAudit has the check of their sanitizers.
func TestAuditOnly(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"timeout", "git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not installed: audit-std.sh cannot run", tool)
		}
	}
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	compiler := filepath.Join(dir, "varemara")
	for path, text := range map[string]string{
		compiler:                          "#!/bin/sh\necho \"$*\" >>\"$CALLS\"\n",
		filepath.Join(dir, "vare.mod"):    "module m\n",
		filepath.Join(dir, "a", "a.vare"): "package a\n",
		filepath.Join(dir, "b", "b.vare"): "package b\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "audit-std.sh", "-root", dir, "-out", filepath.Join(dir, "out"), "-varemara", compiler, "-gcc", "no-gcc", "-clang", "no-clang", "-memory", "0", "-jobs", "1", "-modes", "vet", "-only", "^a$")
	cmd.Env = append(os.Environ(), "CALLS="+calls)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := read(t, calls); strings.Contains(got, "./...") || !strings.Contains(got, "vet .\n") {
		t.Errorf("the compiler was called with:\n%s\nwant vet and no ./...", got)
	}
	// No package at all is a mistake of the call, and not an audit that passed.
	none := filepath.Join(dir, "none")
	cmd = exec.Command("bash", "audit-std.sh", "-root", dir, "-out", none, "-varemara", compiler, "-gcc", "no-gcc", "-clang", "no-clang", "-memory", "0", "-jobs", "1", "-modes", "vet", "-only", "^c$")
	cmd.Env = append(os.Environ(), "CALLS="+calls)
	out, err := cmd.CombinedOutput()
	if code := cmd.ProcessState.ExitCode(); code != 2 || !strings.Contains(string(out), "no package whose name matches ^c$ below ") {
		t.Errorf("without a package: exit code %d, want 2: %v\n%s", code, err, out)
	}
	if _, err := os.Stat(none); err == nil {
		t.Errorf("without a package: %s stays, and the next run would refuse it", none)
	}
}

// TestAuditTableOwnership: an audit of the ownership that found something is
// counted, and one that could not be made has "?" and not 0, and the table fails.
// The table itself is tested by TestAuditTable of internal/e2e.
func TestAuditTableOwnership(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, state, log, cell string
		code                   int
	}{
		{"nothing found", "pass\t0", "", "| 0 |", 0},
		{"a finding", "fail\t1", "a.vare:1:2: vet(missingownership): x\n", "| 1 |", 0},
		{"vet did not build", "fail\t2", "varemara: exit status 1\n", "| ? |", 1},
		{"it took too long", "timeout\t124", "", "| ? |", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for path, text := range map[string]string{
				"packages.tsv":           "a\tno\tno\t\t1\t\n",
				"index.tsv":              "a\tvet\tpass\t0\t1\t-\tc\na\tvet-ownership\t" + tt.state + "\t1\t-\tc\n",
				"vet-ownership/a.log":    tt.log,
				"routes-native/a.status": "a\troutes-native\tuntested\t-\t0\t-\tc\n",
			} {
				path = filepath.Join(dir, path)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "audit-table.sh", dir)
			out, err := cmd.CombinedOutput()
			if want := "| `a` | 1 | none | - | pass " + tt.cell; cmd.ProcessState.ExitCode() != tt.code || !strings.Contains(string(out), want) {
				t.Errorf("exit code %d, want %d and %q: %v\n%s", cmd.ProcessState.ExitCode(), tt.code, want, err, out)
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

// TestReleaseNotesFlags guards release creation against incompatible gh options.
func TestReleaseNotesFlags(t *testing.T) {
	workflow, err := os.ReadFile("../.github/workflows/compile.yml")
	if err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(string(workflow), "\\\n", " ")
	_, args, found := strings.Cut(script, "gh release create ")
	if !found {
		t.Fatal("missing release creation command")
	}
	line, _, _ := strings.Cut(args, "\n")
	if strings.Contains(line, "--repo") && strings.Contains(line, "--notes-from-tag") {
		t.Fatal("gh release create rejects --notes-from-tag with --repo")
	}
}
