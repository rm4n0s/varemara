#!/usr/bin/env bash
# coverage-runtime.sh: what the programs of the tests and the tests of the library
# reach of the package runtime, by statements, decisions and conditions (MC/DC),
# and whether what they do not reach is in the list (SPEC §22.8, step 31.9).
#
#   scripts/coverage-runtime.sh [-keep DIR] [-from DIR] [-jobs N] [-list FILE] [-write] [-only REGEXP] [WAY]...
#
# The ways are the backends and the layers of the runtime, one after the other:
#
#   native    the native backend over the calls of Linux
#   libc      the native backend over the C library
#   gcc       the C backend, with gcc
#   sanitize  the C backend with the address sanitizer, for the code that only it runs
#   kernel    a program without an operating system, with both backends, in QEMU
#
# Each program of testdata/run, each package of tests of std, testdata/vtest and
# testdata/coverage (those of testdata/coverage with evidence too), and the
# programs of testdata/deny under the tool that refuses system calls are built with
# -covermode mcdc -coverpkg runtime and run. The profiles are kept in DIR/WAY with -keep, and a
# program whose profiles are there is not run again: take the ones away that a
# change touched. -from DIR runs nothing. -jobs N runs N at a time (2 without it), -only
# REGEXP the ones alone whose line "WAY KIND NAME" has it: then nothing is compared.
#
# The profiles are added up. What is not covered has to be in FILE
# (docs/qualification/uncovered.tsv without -list): a line for each statement, decision,
# case and condition, with its place, what "varemara cover -uncovered" says of it,
# "never" or "sometimes", and the reason. "never": no test can reach it. "sometimes": whether a run
# reaches it is a matter of time (two threads that meet). The two backends have to reach the same
# over the C library, but for the lines with "sometimes". -write writes FILE anew: it keeps
# the lines with "sometimes" and the reasons of the others that are there, and gives the others the reason "?".
#
# The compiler is the one in $VAREMARA, or one built from the repository.
#
# On a system that is not Linux nothing runs, since those are the layers of Linux, and the exit
# code is 77; -from works there, and -write with a -list of its own.
#
# Exit code: 0; 1 when something is not covered and not in the list, is in the list and
# covered, has no reason, or is reached by one backend alone; 2 when the measure could
# not be made (a program that does not build, a test of the library that fails).
set -u
. "$(dirname "$0")/portable.sh"
repo=$(cd "$(dirname "$0")/.." && pwd) || exit 2
usage() { sed -n '6p' "$0" | sed 's/^# *//' >&2; exit 2; }

counters="-covermode mcdc -coverpkg runtime"
san="allocator_may_return_null=1:halt_on_error=0:detect_leaks=0"

# keep_runtime NAME FILE...: the lines of the package runtime (not those of runtime/pprof) of the profiles, each into a file of its own.
keep_runtime() {
	local name=$1 n=0 f
	shift
	for f in "$@"; do
		[ -s "$f" ] || continue
		n=$((n + 1))
		{ head -n 1 "$f"; grep '^std/runtime/[^/]*:' "$f"; } > "$out/$name.$n.prof"
	done
	[ "$n" -gt 0 ]
}

# cases FILE LAYER: the lines "PROGRAM RULES -- ARGUMENTS" of cases.txt for the layer, PROGRAM "." for the first.
cases() {
	grep '^[a-z]' "$1" | while read -r where rest; do
		case ${where%%/*} in all | "$2") ;; *) continue ;; esac
		case $where in */*) printf '%s %s\n' "${where#*/}" "$rest" ;; *) printf '. %s\n' "$rest" ;; esac
	done
}

# one WAY KIND NAME: builds and runs one program or package. What it says is a line for the reader; "FAILED" makes the measure none.
one() {
	local way=$1 kind=$2 name=$3 flags layer=libc work key extra="" status=0
	key=$kind-${name//\//__}
	out=$keep/$way
	[ -e "$out/$key.done" ] && return 0
	case $way in
	native) flags="-backend native" layer=linux ;;
	libc) flags="-backend native -layer libc" ;;
	gcc) flags="-backend c -cc gcc" ;;
	sanitize) flags="-backend c -cc $keep/gcc-recover -sanitize" ;;
	esac
	# The path of a Unix socket has room for 108 bytes, so the directory has a short name.
	work=$(mktemp -d "$short/r.XXXXXX") || { echo "FAILED $way $kind $name: cannot create work directory"; return 1; }
	export TMPDIR=$work XDG_CACHE_HOME=$work/cache VAREMARA_TEST_DENY=$keep/deny
	case $kind in
	run)
		local dir=$repo/testdata/run/$name
		[ -f "$dir/flags" ] && extra=$(cat "$dir/flags")
		if ! $VAREMARA build -no-debug -no-cache $counters $flags $extra -o "$work/p" "$dir" > "$work/log" 2>&1; then
			echo "FAILED $way $kind $name: $(head -n 2 "$work/log" | tr '\n' ' ')"
		else
			(cd "$work" && VAREMARA_PRINT_FD=1 VAREMARA_COVER_FILE="$work/prof.%p" timeout -k 5 300 ./p < /dev/null > /dev/null 2>&1)
			keep_runtime "$key" "$work"/prof.* || echo "$way $kind $name: no profile"
		fi
		;;
	std | tests | evidence)
		local dir=$repo/$name
		[ -f "$dir/flags" ] && extra=$(cat "$dir/flags")
		[ $kind = evidence ] && extra="$extra -evidence $work/stream $([ -f "$dir/evidence-flags" ] && cat "$dir/evidence-flags")"
		[ $way = sanitize ] && export ASAN_OPTIONS=$san
		(cd "$dir" && timeout -k 5 3000 $VAREMARA test $counters $flags $extra -coverprofile "$work/prof.%p" . > "$work/log" 2>&1) || status=$?
		[ $kind != std ] || [ $status = 0 ] || echo "FAILED $way $kind $name: $(grep -E '^(--- FAIL|panic)|vare:[0-9]' "$work/log" | head -n 3 | tr '\n' ' ')"
		keep_runtime "$key" "$work"/prof.* || echo "$way $kind $name: no profile: $(tail -n 1 "$work/log")"
		;;
	denied)
		local n=0 program rest
		set -f
		cases "$repo/testdata/deny/cases.txt" $layer > "$work/cases"
		while read -r program rest; do
			n=$((n + 1))
			if [ ! -e "$work/p-$program" ] && ! $VAREMARA build $counters $flags -o "$work/p-$program" "$repo/testdata/deny/$program" > "$work/log" 2>&1; then
				echo "FAILED $way $kind $program: $(head -n 2 "$work/log" | tr '\n' ' ')"
				break
			fi
			: > "$work/file"
			rm -f "$work/file.link"
			VAREMARA_COVER_FILE="$work/prof-$n.%p" timeout -k 5 60 "$keep/deny" ${rest%%-- *}-- "$work/p-$program" \
				$(printf '%s\n' "${rest#*-- }" | sed "s|NOFILE|$work/none|; s|FILE|$work/file|") < /dev/null > /dev/null 2>&1
		done < "$work/cases"
		set +f
		keep_runtime "$key" "$work"/prof-* || echo "FAILED $way $kind $name: no profile"
		;;
	asan)
		# The cases of the program are the texts of its main function that are names. After a
		# report it goes on (gcc-recover), so that it writes its counters.
		local dir=$repo/testdata/asan/$name c
		if ! $VAREMARA build $counters $flags -o "$work/p" "$dir" > "$work/log" 2>&1; then
			echo "FAILED $way $kind $name: $(head -n 2 "$work/log" | tr '\n' ' ')"
		fi
		for c in $(grep -ohE '^	*(case |\{)?"[a-z][a-z0-9-]*"' "$dir/main.vare" | tr -d '	{"' | sed 's/^case //' | sort -u); do
			ASAN_OPTIONS=$san VAREMARA_COVER_FILE="$work/prof-$c.%p" timeout -k 5 60 "$work/p" "$c" < /dev/null > /dev/null 2>&1
		done
		# And without a case, which is all that some of them have.
		ASAN_OPTIONS=$san VAREMARA_COVER_FILE="$work/prof-none.%p" timeout -k 5 60 "$work/p" < /dev/null > /dev/null 2>&1
		keep_runtime "$key" "$work"/prof-* || echo "FAILED $way $kind $name: no profile"
		;;
	asantest)
		local dir=$repo/testdata/asan/${name%/*}
		ASAN_OPTIONS=$san timeout -k 5 600 $VAREMARA test $counters $flags -mem-history 4 -run "${name#*/}" -coverprofile "$work/prof.%p" "$dir" > "$work/log" 2>&1
		keep_runtime "$key" "$work"/prof.* || echo "$way $kind $name: no profile"
		;;
	kernel)
		# NAME is run.sh or run-c.sh, and the kernel: the one of the examples or of testdata/freestanding.
		local script=${name%% *} dir=$work/kernel bytes head line
		cp -r "$repo/examples/kernel" "$dir"
		if [ "${name#* }" = freestanding ]; then
			rm "$dir"/kernel.vare "$dir"/shell.vare "$dir"/vfs.vare
			cp "$repo"/testdata/freestanding/*.vare "$dir"
		fi
		if ! KERNEL_ELF=$work/elf CC=gcc "$dir/$script" $counters > "$work/said" 2> "$work/log"; then
			echo "FAILED $way $kind $name: $(head -n 2 "$work/log" | tr '\n' ' ')"
		else
			head=$(grep -a -m 1 -b '^--- cover [0-9]* bytes ---$' "$work/said")
			bytes=${head#*cover }
			line=${head#*:} # letters of one byte alone, with the end of the line behind them
			tail -c +$((${head%%:*} + ${#line} + 2)) "$work/said" | head -c "${bytes%% *}" > "$work/raw"
			$VAREMARA cover -raw "$work/raw" "$work/elf" > "$work/prof" 2> "$work/log"
			keep_runtime "${key// /-}" "$work/prof" || echo "FAILED $way $kind $name: $(head -n 1 "$work/log")"
		fi
		;;
	esac
	rm -rf "$work"
}

if [ "${1:-}" = -one ]; then
	# A failed or interrupted case must never create a reusable checkpoint.
	key=$3-${4//\//__}
	marker=$keep/$2/$key.done
	[ ! -f "$marker" ] || exit 0
	rm -f "$keep/$2/${key// /-}."*.prof
	result=$(one "$2" "$3" "$4")
	code=$?
	[ -z "$result" ] || printf '%s\n' "$result"
	if [ "$code" = 0 ] && [[ $result != *FAILED* && $result != *"no profile"* ]]; then
		: > "$marker" || exit 1
	fi
	exit "$code"
fi

keep="" from=0 jobs=2 list=$repo/docs/qualification/uncovered.tsv write=0 only=""
while [ $# -gt 0 ]; do
	case $1 in
	-keep) [ $# -ge 2 ] || usage; keep=$(absolute "$2"); shift 2 ;;
	-from) [ $# -ge 2 ] || usage; keep=$(absolute "$2"); from=1; shift 2 ;;
	-jobs) [ $# -ge 2 ] || usage; jobs=$2; shift 2 ;;
	-list) [ $# -ge 2 ] || usage; list=$(absolute "$2"); shift 2 ;;
	-write) write=1; shift ;;
	-only) [ $# -ge 2 ] || usage; only=$2; shift 2 ;;
	-*) usage ;;
	*) break ;;
	esac
done
ways=${*:-native libc gcc sanitize kernel}
for way in $ways; do case $way in native | libc | gcc | sanitize | kernel) ;; *) usage ;; esac; done

need git
if ! on_linux; then
	if [ $from = 0 ]; then
		echo "coverage-runtime.sh: not done: the ways, and the list of what is not covered, are of the runtime on Linux; -from reads the profiles of a run there" >&2
		exit 77
	fi
	if [ $write = 1 ] && [ "$list" = "$repo/docs/qualification/uncovered.tsv" ]; then
		echo "coverage-runtime.sh: the list of the repository is of runs on Linux: name another one with -list" >&2
		exit 2
	fi
fi
[ $from = 1 ] || need gcc timeout
base=$(git -C "$repo" rev-parse --absolute-git-dir 2>/dev/null) || base=${TMPDIR:-/tmp}
work=$(mktemp -d "$base/coverage-runtime.XXXXXX") || exit 2
short=$(mktemp -d "${TMPDIR:-/tmp}/r.XXXX") || exit 2
trap 'rm -rf "$work" "$short"' EXIT
if [ -z "${VAREMARA:-}" ]; then
	VAREMARA=$work/varemara
	need go
	(cd "$repo" && go build -buildvcs=false -o "$VAREMARA" ./cmd/varemara) || exit 2
fi
[ -n "$keep" ] || keep=$work/profiles
mkdir -p "$keep" || exit 2
if [ $from = 0 ]; then
	gcc -std=gnu11 -O1 -Wall -Wextra -Werror -o "$keep/deny" "$repo/testdata/deny/tool/deny.c" || exit 2
	printf '#!/bin/sh\nexec gcc "$@" -fsanitize-recover=address\n' > "$keep/gcc-recover"
	chmod +x "$keep/gcc-recover"
fi
export VAREMARA keep short

# packages DIR...: the directories below with tests in Varemara, from the repository.
packages() { (cd "$repo" && find "$@" -name '*_test.vare' -not -path '*/testdata/gotests/*' | xargs -n 1 dirname | sort -u); }

# plan WAY: a line "WAY KIND NAME" for each program and package of the way.
plan() {
	local way=$1 d
	if [ "$way" = kernel ]; then
		for d in "run.sh examples" "run-c.sh examples" "run.sh freestanding" "run-c.sh freestanding"; do echo "$way kernel $d"; done
		return
	fi
	if [ "$way" = sanitize ]; then
		(cd "$repo/testdata/asan" && for d in */main.vare; do echo "$way asan ${d%/*}"; done)
		(cd "$repo/testdata/asan" && grep -oE '^func Test[A-Za-z0-9]*' ./*/*_test.vare | sed -E "s|^\./([^/]*)/.*:func (.*)|$way asantest \1/\2|")
		for d in runtime mem; do echo "$way std std/$d"; done
		return
	fi
	# A program whose own flags ask for counters has those.
	(cd "$repo/testdata/run" && for d in */; do [ -f "$d/flags" ] && grep -q '^-cover' "$d/flags" || echo "$way run ${d%/}"; done)
	(cd "$repo/std" && find . -name testdata -prune -o -name '*_test.vare' -print | xargs -n 1 dirname | sort -u | sed "s|^\.|$way std std|")
	packages testdata/vtest testdata/coverage | while read -r d; do
		[ -f "$repo/$d/flags" ] && grep -q '^-cover' "$repo/$d/flags" && continue
		echo "$way tests $d"
	done
	packages testdata/coverage testdata/deny testdata/vtest/10.* testdata/vtest/9.* | sed "s|^|$way evidence |"
	echo "$way denied cases"
}

: > "$work/said"
[ $from = 1 ] || for way in $ways; do
	mkdir -p "$keep/$way"
	plan "$way" | grep -E -- "${only:-.}" > "$work/plan"
	echo "== $way: $(count_lines < "$work/plan") programs and packages"
	while read -r a b c; do printf '%s\0%s\0%s\0' "$a" "$b" "$c"; done < "$work/plan" |
		xargs -0 -n 3 -P "$jobs" "$0" -one |
		tee -a "$work/said"
	[[ "${PIPESTATUS[*]}" = "0 0 0" ]] || exit 2
done
broken=0
! grep -q '^FAILED ' "$work/said" || broken=1

# profiles WAY...: the names of the profiles.
profiles() { local w; for w in "$@"; do find "$keep/$w" -name '*.prof' | sort; done; }
# All profiles go to one call: two calls would each say what their own half does not cover. xargs ends (-x) when they do not fit.
cover() { (cd "$repo/std" && xargs -x -n 100000 -s 1900000 "$VAREMARA" cover "$@"); }
shares() { profiles "$@" | cover | sed -n 's/^total: */  /p'; }

echo
echo "The package runtime:"
for way in $ways; do printf '%-9s' "$way"; shares $way; done
printf '%-9s' "all"
shares $ways
[ -z "$only" ] || exit $((broken * 2))
profiles $ways | cover -uncovered | sed -nE 's/^(std\/runtime\/[^:/]*):([0-9]+):([0-9]+): (.*)$/\1\t\2\t\3\t\4/p' > "$work/open"

if [ $write = 1 ]; then
	{
		grep '^#' "$list" 2>/dev/null
		# The reason of a line is the one of its place, or, when lines above it came or went, the one of the only
		# line of the file that says the same.
		awk -F'\t' -v OFS='\t' '
			FILENAME == ARGV[1] {
				if ($0 ~ /^#/) next
				at[$1 FS $2 FS $3 FS $4] = why[$1 FS $4] = $5 OFS $6
				n[$1 FS $4]++
				next
			}
			($0 in at) { print $0, at[$0]; next }
			n[$1 FS $4] == 1 { print $0, why[$1 FS $4]; next }
			{ print $0, "never", "?" }
		' "$list" "$work/open"
		# What was covered this time and is not always.
		awk -F'\t' 'FILENAME == ARGV[1] { open[$1 FS $2 FS $3 FS $4] = 1; next } $5 == "sometimes" && !($1 FS $2 FS $3 FS $4 in open)' "$work/open" "$list"
	} | LC_ALL=C sort -t "$(printf '\t')" -k1,1 -k2,2n -k3,3n -k4,4 > "$work/list" && cp "$work/list" "$list"
fi

code=0
awk -F'\t' '
	FILENAME == ARGV[1] {
		if ($0 ~ /^#/ || $0 == "") next
		key = $1 ":" $2 ":" $3 ": " $4
		when[key] = $5
		if ($5 != "never" && $5 != "sometimes" || $6 == "" || $6 == "?") { print "no reason: " key; bad = 1 }
		lines++
		next
	}
	{
		key = $1 ":" $2 ":" $3 ": " $4
		open[key] = 1
		n++
		if (!(key in when)) { print "not covered, and not in the list: " key; bad = 1 }
	}
	END {
		for (key in when) if (when[key] == "never" && !(key in open)) { print "in the list, and covered: " key; bad = 1 }
		printf "\n%d are not covered; the list has %d lines\n", n, lines
		exit bad
	}
' "$list" "$work/open" | sort || code=1
[ "${PIPESTATUS[0]}" = 0 ] || code=1

# The two backends over the C library.
if [ "$(printf '%s\n' $ways | sort -u | grep -cxE 'libc|gcc')" = 2 ]; then
	for way in libc gcc; do profiles $way | cover -uncovered | grep '^std/runtime/[^/]*:' | sort > "$work/$way"; done
	awk -F'\t' '$5 == "sometimes" { print $1 ":" $2 ":" $3 ": " $4 }' "$list" | sort > "$work/sometimes"
	echo
	comm -3 "$work/libc" "$work/gcc" | sed 's/^\t//' | sort | comm -23 - "$work/sometimes" > "$work/apart"
	if [ -s "$work/apart" ]; then
		echo "reached by one of the two backends alone:"
		cat "$work/apart"
		code=1
	else
		echo "the two backends reach the same over the C library"
	fi
fi
[ $broken = 0 ] || code=2
exit $code
