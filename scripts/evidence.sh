#!/usr/bin/env bash
# evidence.sh: runs every check of SPEC §22 on this machine, for the version in front
# of it, and keeps what each one said (SPEC §22.14).
#
#   scripts/evidence.sh [-full | -quick] [-only "name name"] [-o DIR] [-list]
#
# It writes evidence/<version>-<commit>/ (or DIR, which must not be there):
#
#   SUMMARY.md   a row for each check: passed, failed, or not done with the reason.
#                What was not done stands first
#   TOOLS.txt    the system, the compiler with its hash, and the version of every tool
#   <check>.txt  the command, what it printed, its exit code and its time
#
# "Not done" is a check whose command ends with 77 (a tool is missing), whose script,
# test or tool is not there, or a Go test that skipped all of its cases; the reason is
# the last line that it wrote. A Go test that skipped some of its cases passes, and
# those are listed with what was not done.
#
# The exit code is 0 when nothing failed, 1 when a check failed, and 2 when the script
# could not do its work; "not done" fails nothing. A signal stops the check that runs,
# and the summary says that the rest was not done.
#
# It takes hours. -full gives the random programs and the changes of the backends their
# full length, which takes days. -quick runs the checks over the thirty programs of
# cmd/mutants/programs.txt and with short times, to see that everything runs: its
# result is no evidence, and the names of its directory and of its summary say so.
# Coverage and trace exercise the tools on small examples in quick mode.
# -only runs the checks that it names, and the
# others count as not done. -list prints the table and what is missing for each line,
# and runs nothing.
#
# A second Go toolchain for ddc.sh is the one in $VAREMARA_GO2, or a go1.* in the path.
# How many tests run at once is for Go to say: GOFLAGS='-p=4 -parallel=6' spares the
# memory. EVIDENCE_TEST_FAIL=<check> makes that check fail, and EVIDENCE_TEST_TABLE=<file>
# takes another table: both are for the test of this script (internal/e2e).

# The table: the name of a check, its limit in minutes, what it needs (tools in the path,
# and files of the repository, "-" for nothing else) and its command. A line "quick:" below
# it has the command of -quick, and "full:" the limit and the command of -full, where they
# are others. In a command $programs is a pattern for the names of the thirty programs,
# $out the directory of the evidence, $work one for temporary files, and $GO2 the second
# toolchain.
table() {
	cat <<'TABLE'
format             30  gofmt                             files=$(git ls-files -co --exclude-standard '*.go' | xargs -r gofmt -l) && echo "files that gofmt changes: ${files:-none}" && [ -z "$files" ]
vet                30  -                                 go vet ./...
lint               30  golangci-lint                     golangci-lint run
tests            1920  -                                 go test -race -v -count=1 -timeout 0 ./...
	quick: go test -race -v -count=1 -timeout 0 ./internal/source ./internal/token ./internal/lexer ./internal/parser
coverage         1920  -                                 scripts/coverage.sh -json "$work/go-test.json"
	quick: go test -count=1 -v ./internal/e2e -run '^TestCoverageScript$'
trace            1920  -                                 if [ -s "$work/go-test.json" ]; then for p in "arm64 aarch64" "riscv64 riscv64"; do if command -v "qemu-${p#* }-static" >/dev/null; then go test -count=1 -json -timeout 0 ./internal/e2e -run '^TestVaremaraTests$' "-${p% *}-only"; fi >"$work/go-test-${p% *}.json"; done; scripts/trace.sh -o "$out/TRACE.md" -from "$work/go-test.json" -from "$work/go-test-arm64.json" -from "$work/go-test-riscv64.json"; else scripts/trace.sh -o "$out/TRACE.md"; fi
	quick: go test -count=1 -v ./cmd/reqtrace -run '^Test(Report|TheList|EveryItemHasAMark)$'
coverage-std      720  -                                 scripts/coverage-std.sh
	quick: scripts/coverage-std.sh -root std/unicode
coverage-runtime 1440  gcc,qemu-system-x86_64            scripts/coverage-runtime.sh
	quick: scripts/coverage-runtime.sh -only '^native run 3[.]4-hello$' native
encodings          60  -                                 go test -v -count=1 -timeout 0 ./internal/native/amd64 -random 200 && go test -v -count=1 -timeout 0 ./internal/asm ./internal/native/arm64 ./internal/native/riscv64 ./check/x86
	quick: go test -v -count=1 -timeout 0 ./internal/native/amd64 ./internal/asm ./internal/native/arm64 ./internal/native/riscv64 ./check/x86
rewrites           30  -                                 go test -v -count=1 -timeout 0 ./internal/rewrite
smith              60  -                                 scripts/smith.sh -minutes 30 -keep "$out/smith"
	quick: scripts/smith.sh -minutes 1 -keep "$out/smith"
	full: 300 scripts/smith.sh -minutes 240 -keep "$out/smith"
smith-arm64        60  qemu-aarch64-static               scripts/smith.sh -minutes 15 -ways "native native-arm64" -keep "$out/smith-arm64"
	quick: scripts/smith.sh -minutes 1 -ways "native native-arm64" -keep "$out/smith-arm64"
	full: 300 scripts/smith.sh -minutes 240 -ways "native native-arm64" -keep "$out/smith-arm64"
smith-riscv64      60  qemu-riscv64-static               scripts/smith.sh -minutes 15 -ways "native native-riscv64" -keep "$out/smith-riscv64"
	quick: scripts/smith.sh -minutes 1 -ways "native native-riscv64" -keep "$out/smith-riscv64"
	full: 300 scripts/smith.sh -minutes 240 -ways "native native-riscv64" -keep "$out/smith-riscv64"
smith-windows      60  wine                              scripts/smith.sh -minutes 30 -ways "native native-windows" -keep "$out/smith-windows"
	quick: scripts/smith.sh -minutes 1 -ways "native native-windows" -keep "$out/smith-windows"
	full: 300 scripts/smith.sh -minutes 240 -ways "native native-windows" -keep "$out/smith-windows"
mutants-arm64     600  memory-limit,arm64-runner          scripts/mutants.sh internal/native/arm64 -sample 50
	quick: scripts/mutants.sh internal/native/arm64 -sample 500
	full: 6000 scripts/mutants.sh internal/native/arm64
android           600  adb                               go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestRun|TestVaremaraTests|TestLibraryAndroid|TestLibrariesAndroid|TestAndroidLayer|TestExampleAndroid)$' -args -android-only
	quick: go test -v -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$" -args -android-only
smith-android      60  adb                               scripts/smith.sh -minutes 30 -android -ways "native android android-release android-strict android-checked" -keep "$out/smith-android"
	quick: scripts/smith.sh -minutes 1 -android -ways "native android" -keep "$out/smith-android"
linux-arm64       600  qemu-aarch64-static               go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestRun|TestVaremaraTests)$' -args -arm64-only
	quick: go test -v -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$" -args -arm64-only
mutants-riscv64   600  memory-limit,qemu-riscv64-static   scripts/mutants.sh internal/native/riscv64 -sample 50
	quick: scripts/mutants.sh internal/native/riscv64 -sample 500
	full: 6000 scripts/mutants.sh internal/native/riscv64
mutants-native    600  memory-limit                       scripts/mutants.sh internal/native -sample 50
	quick: scripts/mutants.sh internal/native -sample 500
	full: 6000 scripts/mutants.sh internal/native
mutants-asm       300  memory-limit                      scripts/mutants.sh internal/asm -sample 50
	quick: scripts/mutants.sh internal/asm -sample 500
	full: 6000 scripts/mutants.sh internal/asm
mutants-obj       300  memory-limit                      scripts/mutants.sh internal/obj -sample 50
	quick: scripts/mutants.sh internal/obj -sample 500
	full: 6000 scripts/mutants.sh internal/obj
mutants-cgen      600  systemd-run                       scripts/mutants.sh internal/cgen -sample 50
	quick: scripts/mutants.sh internal/cgen -sample 500
	full: 6000 scripts/mutants.sh internal/cgen
mutants-check     300  memory-limit                      scripts/mutants.sh check -sample 50
	quick: scripts/mutants.sh check -sample 500
	full: 6000 scripts/mutants.sh check
checked           240  -                                 go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestRun$' -args -checked-only
	quick: go test -v -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$" -args -checked-only
validation        180  -                                 scripts/validation.sh
	quick: go test -v -count=1 -timeout 0 ./check -run "^TestEvery(Program|C)\$/^($programs)\$"
check-faults     1200  -                                 scripts/check-faults.sh
	quick: scripts/check-faults.sh -sample 500
strict-c          660  -                                 scripts/strict-c.sh
	quick: go test -json -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$" -args -strict-only > "$work/strict.json"; scripts/strict-c.sh -from "$work/strict.json"
wasm              600  clang,wasm-ld,node                go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestRun$|TestVaremaraTests$|TestWasm|TestSkipWasm|TestPage|TestWebExample)' -args -wasm-only && go test -v -count=1 -timeout 0 ./internal/build ./internal/cgen ./internal/lower ./check/c ./check/lowered -run '^(TestWasm|TestWord|TestLayouts|TestHost|TestModule)'
	quick: go test -v -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$|^TestWasm" -args -wasm-only
strict-rules      240  -                                 go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestStrictC|TestCheckedC)$'
target-linux-amd64            10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^linux-amd64$'
target-linux-arm64            10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^linux-arm64$'
target-android-arm64          10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^android-arm64$'
target-android-amd64          10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^android-amd64$'
target-darwin-arm64           10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^darwin-arm64$'
target-darwin-amd64           10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^darwin-amd64$'
target-ios-arm64              10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^ios-arm64$'
target-ios-simulator-arm64    10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^ios-simulator-arm64$'
target-linux-riscv64          10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^linux-riscv64$'
target-windows-amd64          10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestTargetSmoke$/^windows-amd64$'
target-wasip1-wasm32          10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestWasm$'
target-js-wasm32              10  -      go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestPage$'
target-freestanding-amd64     10  -      go test -count=1 -timeout 0 ./internal/e2e -run '^TestKernelBuild$' && go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestKernel$/^native$'

macos-native      180  apple-silicon,xcrun               go test -v -count=1 -timeout 0 ./cmd/varemara ./internal/obj -run '^Test(WithoutCCompiler|DefaultBackend|MacExecutable|LinkMachOARM64)$' && "$work/bin/varemara" test -backend native std/...
	quick: go test -v -count=1 -timeout 0 ./cmd/varemara ./internal/obj -run '^Test(WithoutCCompiler|MacExecutable)$' && "$work/bin/varemara" test -backend native std/net/http/httptest
macos-c           180  macos,clang                       go test -v -count=1 -timeout 0 ./internal/cgen -run '^TestSystem(Functions|Names|Numbers|Structs)$' && go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestLibraries|TestTwoLibrariesOnMac|TestLibraryOfBothProcessors|TestStrictRelease|TestCheckedRelease)$' && "$work/bin/varemara" test -backend c std/...
	quick: go test -v -count=1 -timeout 0 ./internal/cgen -run '^TestSystem(Functions|Names|Numbers|Structs)$' && "$work/bin/varemara" test -backend c std/net/http/httptest
macos-intel        60  macos,clang                       go test -v -count=1 -timeout 0 ./internal/build -run '^TestBothProcessorsOfMac$' && go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestLibrariesIntelMac$'
	quick: go test -v -count=1 -timeout 0 ./internal/build -run '^TestBothProcessorsOfMac$'

windows           600  x86_64-w64-mingw32-gcc,wine       go test -v -count=1 -timeout 0 ./internal/e2e -run '^TestRun$/^programs$/./^cc-windows' && go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestWindows|TestLibrariesWindows$|TestLoadLibraryWindows$|TestSkip)'
	quick: go test -v -count=1 -timeout 0 ./internal/e2e -run "^TestRun\$/^programs\$/^($programs)\$/^cc-windows"
profile-std       120  -                                 scripts/profile-std.sh -check
stack              60  -                                 go test -v -count=1 -timeout 0 ./internal/profile ./internal/build ./internal/e2e ./cmd/varemara -run 'Stack'
flow               30  -                                 go test -v -count=1 -timeout 0 ./internal/build ./cmd/varemara -run '^TestFlow'
repro             120  -                                 go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestReproNative|TestReproC|TestReproHashes|TestBuildScript)$'
ddc               120  -                                 scripts/ddc.sh go $GO2
	quick: scripts/ddc.sh -programs cmd/mutants/programs.txt go $GO2
anomalies          60  -                                 go test -v -count=1 -timeout 0 ./internal/e2e -run '^(TestAnomalies|TestDamagedCache|TestSignalsOfARun)$'
TABLE
}

set -uo pipefail
. "$(dirname "$0")/portable.sh"
# Xcode has LLVM's objdump, but not in the path. Behind the rest, so nothing else changes.
if ! command -v llvm-objdump >/dev/null && command -v xcrun >/dev/null && tool=$(xcrun -f llvm-objdump 2>/dev/null); then
	PATH=$PATH:$(dirname "$tool")
	export PATH
fi
usage() {
	sed -n '5s/^#  *//p' "$0" >&2
	exit 2
}
die() {
	echo "evidence.sh: $*" >&2
	exit 2
}

way='' only='' out='' list=''
while [ $# -gt 0 ]; do
	case $1 in
	-full | -quick)
		[ -z "$way" ] || usage
		way=${1#-}
		shift
		;;
	-only | -o)
		[ $# -ge 2 ] && [ -n "$2" ] || usage
		if [ "$1" = -only ]; then only=$2; else out=$2; fi
		shift 2
		;;
	-list)
		list=1
		shift
		;;
	*) usage ;;
	esac
done
[ -z "$out" ] || case $out in /*) ;; *) out=$PWD/$out ;; esac
self=$(realpath "$0") && cd "$(dirname "$self")/.." || exit 2
root=$PWD

# The lines of the table for this way: names, limits, needs, commands.
names=() limits=() needs=() commands=()
while IFS= read -r line; do
	case $line in
	'' | '#'*) ;;
	$'\t'quick:*) [ "$way" != quick ] || commands[${#commands[@]} - 1]=${line#*: } ;;
	$'\t'full:*)
		if [ "$way" = full ]; then
			read -r _ limit command <<<"$line"
			limits[${#limits[@]} - 1]=$limit commands[${#commands[@]} - 1]=$command
		fi
		;;
	*)
		read -r name limit need command <<<"$line"
		[[ $limit =~ ^[0-9.]+$ ]] && [ -n "$command" ] || die "a line of the table is wrong: $line"
		names+=("$name") limits+=("$limit") needs+=("$need") commands+=("$command")
		;;
	esac
done < <(if [ -n "${EVIDENCE_TEST_TABLE:-}" ]; then cat "$EVIDENCE_TEST_TABLE"; else table; fi)
# Compare the same standard library sources and CPU paths as the milestone.
if [ "$(host_target)" = darwin/arm64 ]; then
	for i in "${!names[@]}"; do
		if [ "${names[i]}" = coverage-std ]; then
			commands[i]="${commands[i]} -floor docs/qualification/coverage-floor-darwin-arm64.tsv"
		fi
	done
fi
for name in $only ${EVIDENCE_TEST_FAIL:-}; do
	[[ " ${names[*]} " == *" $name "* ]] || die "there is no check $name (evidence.sh -list has them)"
done

# missing <needs>: prints the first tool or file that is not there.
missing() {
	local need
	for need in ${1//,/ }; do
		case $need in
		-) ;;
		macos) [ "$(uname -s)" = Darwin ] || { echo "needs macOS and the Apple SDK" && return; } ;;
		apple-silicon) [ "$(host_target)" = darwin/arm64 ] || { echo "needs macOS on Apple silicon" && return; } ;;
		arm64-runner) [ "$(host_target)" = darwin/arm64 ] || command -v qemu-aarch64-static >/dev/null || { echo "qemu-aarch64-static is not installed" && return; } ;;
		memory-limit)
			# What mutants.sh holds a change to: a control group on Linux, ulimit on a Mac.
			if on_linux; then
				command -v systemd-run >/dev/null || { echo "systemd-run is not installed" && return; }
			else
				has_memory_limit || { echo "nothing limits the memory of a program here" && return; }
			fi
			;;
		*/*) [ -e "$need" ] || { echo "$need is not in this version" && return; } ;;
		*) command -v "$need" >/dev/null || { echo "$need is not installed" && return; } ;;
		esac
	done
}

if [ -n "$list" ]; then
	for i in "${!names[@]}"; do
		why=$(missing "${needs[i]}")
		printf '%s\t%s\t%s\t%s\n' "${names[i]}" "${limits[i]}" "${why:-ready}" "${commands[i]}"
	done
	exit 0
fi

need git go timeout
commit=$(git rev-parse HEAD 2>/dev/null) || die "the tree is no git repository: the evidence belongs to a commit"
changes=$(git status --porcelain)
work=$(mktemp -d) && work=$(cd "$work" && pwd -P) || exit 2 # a Mac's is behind a link
trap 'rm -rf "$work"' EXIT

# The compiler that the evidence is about, with the validator beside it. The scripts
# take it from $VAREMARA; the tests in Go build their own from the same source.
mkdir "$work/bin"
for name in varemara varecheck; do
	scripts/build.sh -o "$work/bin/$name" "./cmd/$name" || die "cannot build $name"
done
version=$("$work/bin/varemara" version | sed -n '1s/^varemara //p')
[ -n "$version" ] || die "the compiler does not say its version"
[ -n "$out" ] || out=$root/evidence/$version-${commit:0:12}${changes:+-changed}${way:+-$way}
[ ! -e "$out" ] || die "${out#"$root"/} is there already: move it away, or name another place with -o"
mkdir -p "$out" || exit 2
out=$(realpath "$out")

# secondgo: a Go command with another version than the first one.
secondgo() {
	local first command found
	first=$(GOTOOLCHAIN=local go env GOVERSION)
	while read -r command; do
		found=$(GOTOOLCHAIN=local "$command" env GOVERSION 2>/dev/null) || continue
		[ "$found" = "$first" ] || { echo "$command" && return; }
	done < <([ -z "${VAREMARA_GO2:-}" ] || echo "$VAREMARA_GO2"; compgen -c go1. | sort -u)
}
GO2=$(secondgo)
programs=$(sed 's/\./\\./g' cmd/mutants/programs.txt | paste -sd '|' -)
VAREMARA=$work/bin/varemara
# The test of this script does not run inside of it.
VAREMARA_EVIDENCE=1
export GO2 programs VAREMARA VAREMARA_EVIDENCE out work

# private: takes the directories of the user out of what is kept.
private() {
	LC_ALL=C sed -e "s|$work|<work>|g" -e "s|$root|.|g" -e "s|${HOME:-/nonexistent}|~|g" "$1" >"$work/private" &&
		cat "$work/private" >"$1"
}

{
	date -u '+date: %Y-%m-%d %H:%M UTC'
	uname -srm | sed 's/^/system: /'
	system_name | sed 's/^/distribution: /'
	processor_name | sed 's/^/processor: /'
	echo "processors: $(processors)"
	echo "memory: $(memory_gb) GB"
	echo
	echo "The compiler:"
	"$work/bin/varemara" version -v
	echo
	echo "The validator:"
	"$work/bin/varecheck" -version 2>&1
	echo "sha256 $(sha256 "$work/bin/varecheck" | cut -d ' ' -f 1)"
	echo
	echo "The tools:"
	# tool <name> <command that prints the version>
	tool() {
		if command -v "$2" >/dev/null; then
			printf '%s: %s (%s)\n' "$1" "$("${@:2}" 2>&1 | grep -m1 '[0-9]\.[0-9]')" "$(command -v "$2")"
		else
			echo "$1: not installed"
		fi
	}
	tool go go version
	if [ -n "$GO2" ]; then GOTOOLCHAIN=local tool 'second go' "$GO2" version; else echo "second go: not installed"; fi
	for name in golangci-lint gcc clang clang-tidy as ld objdump llvm-mc llvm-objdump z3 gdb lldb qemu-system-x86_64 qemu-aarch64-static qemu-riscv64-static systemd-run git bash; do
		if [ "$name" = ld ] && ! on_linux; then
			# Apple's linker refuses --version, and has a number without a point.
			echo "ld: $(ld -v 2>&1 | sed -n '1s/.*PROJECT://p') ($(command -v ld))"
			continue
		fi
		tool "$name" "$name" --version
	done
} >"$out/TOOLS.txt"
private "$out/TOOLS.txt"

# cases <file>: of the output of "go test -v", a line "<passed> <skipped>" with the numbers
# of the cases (a test without cases is one itself), and then for each reason why some were
# skipped: how many, the first of them, and the reason, with tabs between them.
cases() {
	awk '
		function count(next_name) {
			if (name == "" || index(next_name, name "/") == 1) return
			if (verdict == "PASS:") passed++
			if (verdict == "SKIP:") {
				skipped++
				why = (name in said) ? said[name] : "it does not say why"
				if (!(why in many)) { order[++n] = why; first[why] = name }
				many[why]++
			}
		}
		/^=== (RUN|NAME|CONT|PAUSE) / { at = $3; next }
		/^ *--- (PASS|FAIL|SKIP): / { count($3); name = $3; verdict = $2; next }
		/^ *[A-Za-z0-9_]+\.go:[0-9]+: / { line = $0; sub(/^ *[A-Za-z0-9_]+\.go:[0-9]+: /, "", line); if (line != "") said[at] = line }
		END {
			count("")
			print passed + 0, skipped + 0
			for (i = 1; i <= n; i++) printf "%d\t%s\t%s\n", many[order[i]], first[order[i]], order[i]
		}
	' "$1"
}

# judge <name> <exit code> <limit in minutes>: sets result and reason, and adds
# to left what was not done.
judge() {
	local file=$out/$1.txt code=$2 last passed many first why
	# (Behind its numbers mutants.sh says where it has the list of the changes.)
	last=$(sed '1,2d' "$file" | grep -v '^[[:space:]]*$\|^the ones that are alive: ' | tail -n 1)
	result=failed reason=${last:-it wrote nothing}
	if [ "$code" -eq 77 ]; then
		result='not done'
	elif [ "$code" -eq 124 ]; then
		reason="it did not end within $3 minutes"
	elif [ "$code" -eq 137 ]; then
		reason="it was killed: it had no memory, or did not end after its $3 minutes"
	elif [ "$code" -ne 0 ]; then
		why=$(sed -n 's/^--- FAIL: \([^ ]*\).*/\1/p' "$file" | head -n 5 | paste -sd ' ' -)
		reason="exit code $code: ${why:-$reason}"
	elif grep -q '^=== RUN\|^testing: warning: no tests to run' "$file"; then
		{
			read -r passed _
			if [ "$passed" -eq 0 ]; then
				IFS=$'\t' read -r many first why
				result='not done' reason=${why:-there is no such test}
			else
				result=passed reason="cases that passed: $passed"
				while IFS=$'\t' read -r many first why; do
					if [ "$many" -eq 1 ]; then many="\`$first\`"; else many="$many cases, \`$first\` the first"; fi
					left+=("| $1 | $many | $(cell "$why") |")
				done
			fi
		} < <(cases "$file")
	else
		result=passed
	fi
	[ "$result" != 'not done' ] || left+=("| $1 | all of it | $(cell "$reason") |")
}

# cell <text>: the text as it stands in a table of Markdown.
cell() { printf '%s' "$1" | cut -c 1-300 | sed 's/[|]/\\&/g'; }

rows=() left=() failed=0 passed=0 undone=0 stopped='' child=''
# note <name> <result> <reason> <time>
note() {
	rows+=("| $1 | $2 | $(cell "$3") | $4 |")
	case $2 in passed) passed=$((passed + 1)) ;; failed) failed=$((failed + 1)) ;; *) undone=$((undone + 1)) ;; esac
	echo "$1: $2${3:+: $3}"
}
# shellcheck disable=SC2329 # the traps call it
stop() {
	stopped=$1
	[ -z "$child" ] || kill -TERM "$child" 2>/dev/null
}
trap 'stop 2' INT
trap 'stop 15' TERM
trap 'stop 1' HUP

for i in "${!names[@]}"; do
	name=${names[i]} limit=${limits[i]} command=${commands[i]}
	if [ -n "$stopped" ]; then
		reason='the run was stopped'
	elif [ -n "$only" ] && [[ " $only " != *" $name "* ]]; then
		reason='left out with -only'
	else
		reason=$(missing "${needs[i]}")
	fi
	if [ "${EVIDENCE_TEST_FAIL:-}" = "$name" ] && [ -z "$reason" ]; then
		command='echo "EVIDENCE_TEST_FAIL is set: the check was not run"; exit 1'
	fi
	if [ -n "$reason" ]; then
		left+=("| $name | all of it | $(cell "$reason") |")
		note "$name" 'not done' "$reason" ''
		continue
	fi
	printf '$ %s\n\n' "$command" >"$out/$name.txt"
	began=$SECONDS code=0
	# timeout has a process group of its own, and ends all of it.
	timeout -k 30 "${limit}m" bash -o pipefail -c "$command" >>"$out/$name.txt" 2>&1 </dev/null &
	child=$!
	wait "$child" || code=$?
	while kill -0 "$child" 2>/dev/null; do # a signal ends the first wait
		wait "$child"
		code=$?
	done
	child=''
	took=$((SECONDS - began))
	private "$out/$name.txt"
	if [ -n "$stopped" ]; then
		result='not done' reason='the run was stopped'
		left+=("| $name | all of it | $reason |")
	else
		judge "$name" "$code" "$limit"
	fi
	printf '\nexit code %s, %s seconds\n' "$code" "$took" >>"$out/$name.txt"
	note "$name" "$result" "$reason" "$((took / 60)):$(printf %02d $((took % 60)))"
done

{
	echo "# The evidence for varemara $version"
	echo
	[ "$way" != quick ] || printf '**This is no evidence:** it was made with `-quick`, which looks whether the checks run.\n\n'
	[ -z "${EVIDENCE_TEST_FAIL:-}${EVIDENCE_TEST_TABLE:-}" ] || printf '**This is no evidence:** a variable for the test of the script was set.\n\n'
	echo "- Commit: \`$commit\`"
	[ -z "$changes" ] || echo "- **The tree had changes:** $(count_lines <<<"$changes") files are not those of the commit"
	echo "- Made on $(date -u '+%Y-%m-%d %H:%M UTC') with \`scripts/evidence.sh${way:+ -$way}${only:+ -only \"$only\"}\`"
	echo "- The compiler: sha256 \`$(sha256 "$work/bin/varemara" | cut -d ' ' -f 1)\`"
	echo "- The machine and the tools: \`TOOLS.txt\`; what each check printed: \`<check>.txt\`"
	echo "- Checks: ${#names[@]}; passed: $passed; failed: $failed; not done: $undone"
	echo
	echo "## Not done"
	echo
	if [ ${#left[@]} -eq 0 ]; then
		echo "Nothing: every check ran, and no test left a case out."
	else
		echo "What stands here was not checked, on this machine and by this run. It did not pass."
		echo
		echo "| Check | What | Why |"
		echo "|---|---|---|"
		printf '%s\n' "${left[@]}"
	fi
	echo
	echo "## Every check"
	echo
	echo "| Check | Result | What it says | Minutes |"
	echo "|---|---|---|---|"
	printf '%s\n' ${rows[@]+"${rows[@]}"}
} >"$out/SUMMARY.md"
private "$out/SUMMARY.md"

echo "checks: ${#names[@]}   passed: $passed   failed: $failed   not done: $undone"
shown=${out#"$root"/}
echo "the summary: $shown/SUMMARY.md"
[ -z "$stopped" ] || exit $((128 + stopped))
[ "$failed" -eq 0 ] || exit 1
