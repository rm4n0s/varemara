#!/usr/bin/env bash
# audit-std.sh: run the matrix of the audit of the standard library (step
# 64.1, SPEC §28.8) and keep every result, one file for each package and mode.
#
#   scripts/audit-std.sh [-root std] [-out DIR] [-modes LIST] [-timeout S]
#                        [-memory GB] [-jobs N] [-varemara BIN] [-gcc CC]
#                        [-clang CC] [-only REGEXP] [-reconcile-only]
#
# The packages are found here, from the files, and not by the runner of the
# tests: a package is a directory below the root with a file that ends in
# .vare, out of a directory testdata, one whose name starts with "." or "_",
# and a module of its own. The set is then compared with the packages that
# "varemara test root/..." names (the loader) and, for the library, with the
# directories of std/embed_gen.go (the embedded library; any root with such a
# file).
#
# Each mode of each package is one command, under timeout -k, whose output is
# kept in OUT/<mode>/<package>.log and whose result is one line in
# OUT/<mode>/<package>.status: the package, the mode, the state, the exit code,
# the seconds, the peak of its memory in MB and the command. The states are
# pass, fail, timeout, memory (it went past its limit), untested
# (a mode of tests and a package without them), skipped (the mode does not
# apply, with the reason) and unsupported (the machine lacks what it needs,
# with the reason). A failure does not stop the other commands.
#
# Each command, with everything that it starts, has a limit on its memory
# (-memory, 6 GB), in a control group of its own without swap (systemd-run
# --user --scope): one that needs more is ended by the system and recorded as
# such, and neither the others nor the session around them are touched. The
# number of commands at a time (-jobs) is at most half of the processors, and
# the sum of their limits stays 8 GB below the memory of the machine; a -jobs
# that asks for more is refused. A machine without systemd-run needs
# -memory 0, which is no limit, and says so in OUT/env.txt: a Mac is one.
#
# A machine whose gcc is clang by another name, as on a Mac, has no gcc: its
# modes are unsupported, unless -gcc names a real one, and so are the native modes on a
# machine that the native backend writes no programs for.
#
# The default OUT is <git dir>/audit-std/<revision>, outside std; a run never
# writes into a directory that holds results: give another -out. At the end
# the reconciliation checks that every package has a result for every mode,
# writes OUT/index.tsv, OUT/counts.txt and OUT/issues.tsv, and the exit code is
# 3 when a result is missing or the sets disagree, 1 when a command failed,
# timed out or went past its memory, and 0 otherwise. -reconcile-only does only that, on an OUT that
# a run wrote.
#
# The modes (all by default):
#   native, gcc, clang                 varemara test, each backend
#   native-history                     varemara test -backend native -mem-history 1024
#   gcc-asan, clang-asan               varemara test -sanitize
#   gcc-asan-history, clang-asan-history  the same with -mem-history 1024
#   gcc-tsan, clang-tsan               varemara test -sanitize-threads, for the
#                                      packages that use threads
#   vet, vet-ownership                 varemara vet, and -checks missingownership,ownership
#   routes-native, routes-gcc, routes-clang,
#   routes-gcc-asan, routes-clang-asan
#                                      varemara routes -json, the JSON kept
#                                      next to the log
set -u
. "$(dirname "$0")/portable.sh"

root=std
out=
modes=native,gcc,clang,native-history,gcc-asan,clang-asan,gcc-asan-history,clang-asan-history,gcc-tsan,clang-tsan,vet,vet-ownership,routes-native,routes-gcc,routes-clang,routes-gcc-asan,routes-clang-asan
limit=1800
memory=6
jobs=
varemara=
gcc=gcc
clang=clang
only=
reconcile_only=

usage() {
	sed -n '4,8p' "$0" | sed 's/^# \{0,1\}//' >&2
	exit 2
}

while [ $# -gt 0 ]; do
	case $1 in
	-reconcile-only | -run-one) ;;
	-*) [ $# -ge 2 ] || usage ;;
	esac
	case $1 in
	-root) root=$2; shift 2 ;;
	-out) out=$2; shift 2 ;;
	-modes) modes=$2; shift 2 ;;
	-timeout) limit=$2; shift 2 ;;
	-memory) memory=$2; shift 2 ;;
	-jobs) jobs=$2; shift 2 ;;
	-varemara) varemara=$2; shift 2 ;;
	-gcc) gcc=$2; shift 2 ;;
	-clang) clang=$2; shift 2 ;;
	-only) only=$2; shift 2 ;;
	-reconcile-only) reconcile_only=1; shift ;;
	-run-one) shift; break ;; # internal: the command of one package and mode
	*) usage ;;
	esac
done

# --- One package in one mode (called by the run below through xargs). ---

# state writes the line of the result.
state() { # file package mode state exit seconds peak command...
	local file=$1
	shift
	printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "$5" "$6" "$7" >"$file.tmp" && mv "$file.tmp" "$file"
}

if [ -n "${AUDIT_RUN_ONE:-}" ]; then
	pkg=$1 mode=$2
	name=${pkg//\//__}
	dir=$AUDIT_OUT/$mode
	log=$dir/$name.log
	st=$dir/$name.status
	pkgdir=$AUDIT_ROOT/$pkg
	[ "$pkg" = . ] && pkgdir=$AUDIT_ROOT
	tested=$(awk -F'\t' -v p="$pkg" '$1 == p { print $2 }' "$AUDIT_OUT/packages.tsv")
	threaded=$(awk -F'\t' -v p="$pkg" '$1 == p { print $3 }' "$AUDIT_OUT/packages.tsv")
	cmd=()
	case $mode in
	routes-native) cmd=(routes -backend native -json "$dir/$name.json") ;;
	routes-gcc | routes-clang) cmd=(routes -backend c -cc "${mode#routes-}" -json "$dir/$name.json") ;;
	routes-*-asan) m=${mode#routes-}; cmd=(routes -backend c -cc "${m%-asan}" -sanitize -json "$dir/$name.json") ;;
	native) cmd=(test -backend native) ;;
	gcc | clang) cmd=(test -backend c -cc "$mode") ;;
	native-history) cmd=(test -backend native -mem-history 1024) ;;
	*-asan) cmd=(test -backend c -cc "${mode%-asan}" -sanitize) ;;
	*-asan-history) cmd=(test -backend c -cc "${mode%-asan-history}" -sanitize -mem-history 1024) ;;
	*-tsan) cmd=(test -backend c -cc "${mode%-tsan}" -sanitize-threads) ;;
	vet) cmd=(vet) ;;
	vet-ownership) cmd=(vet -checks missingownership,ownership) ;;
	*) state "$st" "$pkg" "$mode" fail - 0 - "no mode $mode"; exit 0 ;;
	esac
	# The compilers by their names in the mode: the command gets the one of -gcc
	# or -clang.
	for i in "${!cmd[@]}"; do
		[ "${cmd[$i]}" = gcc ] && [ "${cmd[$((i - 1))]}" = -cc ] && cmd[$i]=$AUDIT_GCC
		[ "${cmd[$i]}" = clang ] && [ "${cmd[$((i - 1))]}" = -cc ] && cmd[$i]=$AUDIT_CLANG
	done
	shown="varemara ${cmd[*]} $pkg"
	case $mode in
	gcc* | routes-gcc*) cc=gcc ;;
	clang* | routes-clang*) cc=clang ;;
	*) cc= ;;
	esac
	if [ -n "$cc" ]; then
		case $(sed -n "s/^cc $cc //p" "$AUDIT_OUT/sanitizers.txt") in
		yes) ;;
		clang) state "$st" "$pkg" "$mode" unsupported - 0 - "$cc is clang on this machine"; exit 0 ;;
		*) state "$st" "$pkg" "$mode" unsupported - 0 - "$cc is not on this machine"; exit 0 ;;
		esac
	fi
	case $mode in
	native* | routes-native) if [ "$(sed -n 's/^native //p' "$AUDIT_OUT/sanitizers.txt")" != yes ]; then
		state "$st" "$pkg" "$mode" unsupported - 0 - "the native backend writes no programs for this machine"
		exit 0
	fi ;;
	esac
	case $mode in
	*-asan*) if [ "$(sed -n "s/^asan $cc //p" "$AUDIT_OUT/sanitizers.txt")" != yes ]; then
		state "$st" "$pkg" "$mode" unsupported - 0 - "$cc cannot build and run -fsanitize=address,undefined"
		exit 0
	fi ;;
	*-tsan) if [ "$threaded" != yes ]; then
		state "$st" "$pkg" "$mode" skipped - 0 - "the package uses no threads"
		exit 0
	elif [ "$(sed -n "s/^tsan $cc //p" "$AUDIT_OUT/sanitizers.txt")" != yes ]; then
		state "$st" "$pkg" "$mode" unsupported - 0 - "$cc cannot build and run -fsanitize=thread"
		exit 0
	fi ;;
	esac
	case $mode in
	vet*) ;;
	*) if [ "$tested" != yes ]; then
		state "$st" "$pkg" "$mode" untested - 0 - "the package has no file _test.vare"
		exit 0
	fi ;;
	esac
	start=$(date +%s.%N)
	used=$dir/$name.memory
	if [ "$AUDIT_MEMORY" = 0 ]; then
		(cd "$pkgdir" && limited -k 10 "$AUDIT_LIMIT" "$AUDIT_VAREMARA" "${cmd[@]}" .) >"$log" 2>&1
		code=$?
		killed=0 peak=-
	else
		# The shell in the group outlives what the system ends there, the process
		# with the most memory first, and says what the group counted.
		(cd "$pkgdir" && exec systemd-run --user --scope --quiet --collect -p MemoryMax="${AUDIT_MEMORY}G" -p MemorySwapMax=0 -p OOMPolicy=continue -- \
			bash -c 'used=$1; shift; "$@"; code=$?; g=/sys/fs/cgroup$(sed -n "s/^0:://p" /proc/self/cgroup); { sed -n "s/^oom_kill //p" "$g/memory.events"; cat "$g/memory.peak" 2>/dev/null || echo 0; } >"$used"; exit $code' bash "$used" \
			timeout -k 10 "$AUDIT_LIMIT" "$AUDIT_VAREMARA" "${cmd[@]}" .) >"$log" 2>&1
		code=$?
		killed=$(sed -n 1p "$used" 2>/dev/null)
		peak=$(sed -n 2p "$used" 2>/dev/null | awk '{ printf "%d", $1 / 1048576 }')
		rm -f "$used"
		# Without the numbers the shell of the group was ended itself.
		[ -z "$killed" ] && killed=1 && peak=-
	fi
	secs=$(awk -v a="$start" -v b="$(date +%s.%N)" 'BEGIN { printf "%.1f", b - a }')
	case $code in
	0) s=pass ;;
	124 | 137) s=timeout ;;
	*) s=fail ;;
	esac
	[ "$killed" != 0 ] && s=memory
	state "$st" "$pkg" "$mode" "$s" "$code" "$secs" "${peak:--}" "$shown"
	exit 0
fi

# --- The run. ---

set -o pipefail
need git
top=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "audit-std.sh: run it in the repository" >&2; exit 2; }
root=$(cd "$root" 2>/dev/null && pwd) || { echo "audit-std.sh: no directory $root" >&2; exit 2; }
rev=$(git -C "$top" rev-parse --short=12 HEAD)
dirty=$(git -C "$top" status --porcelain --untracked-files=no | head -c1)
[ -n "$dirty" ] && rev=$rev-dirty
[ -z "$out" ] && out=$(git -C "$top" rev-parse --path-format=absolute --git-common-dir)/audit-std/$rev
module=$(sed -n 's/^module[[:space:]]\{1,\}//p' "$root/vare.mod" 2>/dev/null | head -1)
[ -z "$module" ] && { echo "audit-std.sh: $root has no vare.mod with a module" >&2; exit 2; }
IFS=, read -r -a mode_list <<<"$modes"

# discover lists the packages below the root: the directory, relative to it. It
# starts no program for a file: the library has some thousands.
discover() {
	(cd "$root" && find . \( -type d \( -name testdata -o -name '.?*' -o -name '_*' \) -prune \) -o -type f -name '*.vare' -print) |
		sed 's,/[^/]*$,,' | sort -u |
		while read -r d; do
			# A module of its own below the root is not one of its packages.
			p=$d
			inner=
			while [ "$p" != . ]; do
				[ -f "$root/$p/vare.mod" ] && inner=1
				p=${p%/*}
			done
			[ -z "$inner" ] && echo "${d#./}"
		done | sort -u
}

# importpath is the path that the runner prints for a package.
importpath() {
	if [ "$1" = . ]; then
		echo "$module"
	elif [ "$module" = std ]; then
		echo "$1"
	else
		echo "$module/$1"
	fi
}

# compare_sets writes OUT/sets.txt: the packages found here that the loader
# does not name and the other way round, and for the library those with
# sources that are not embedded and the other way round (a root with a file
# embed_gen.go, as the library has). A run of some
# packages (-only) compares nothing. No grep -q reads a pipe here: it ends at
# the first line, the command that writes gets SIGPIPE, and pipefail makes
# the test false.
compare_sets() {
	: >"$out/sets.txt"
	grep -qx 'only every package' "$out/env.txt" || return 0
	comm -23 "$out/found.txt" "$out/loader.txt" | sed 's/^/found here, not by the loader: /' >>"$out/sets.txt"
	comm -13 "$out/found.txt" "$out/loader.txt" | sed 's/^/named by the loader, not found here: /' >>"$out/sets.txt"
	if [ -f "$root/embed_gen.go" ]; then
		grep -oE '^//go:embed .*' "$root/embed_gen.go" | tr ' ' '\n' | grep '\.vare$' | xargs -r -n1 dirname | sort -u >"$out/embedded.txt"
		# Every package with a file that is not a test is carried.
		cut -f1 "$out/packages.tsv" | while read -r p; do
			[ -n "$(find "$root/$p" -maxdepth 1 -name '*.vare' ! -name '*_test.vare' -print -quit)" ] && echo "$p"
		done | sort >"$out/sources.txt"
		comm -23 "$out/sources.txt" "$out/embedded.txt" | sed 's/^/a package with sources that is not embedded: /' >>"$out/sets.txt"
		comm -13 "$out/sources.txt" "$out/embedded.txt" | sed 's/^/embedded, not a package found here: /' >>"$out/sets.txt"
	fi
	return 0
}

reconcile() {
	local bad=0 failed=0
	compare_sets
	: >"$out/index.tsv"
	: >"$out/missing.txt"
	while IFS=$'\t' read -r pkg _; do
		for m in "${mode_list[@]}"; do
			st=$out/$m/${pkg//\//__}.status
			if [ -f "$st" ]; then
				cat "$st" >>"$out/index.tsv"
			else
				echo "$pkg $m" >>"$out/missing.txt"
			fi
		done
	done <"$out/packages.tsv"
	# A result of a package that was not found is as wrong as one that lacks.
	for m in "${mode_list[@]}"; do
		[ -d "$out/$m" ] || continue
		for st in "$out/$m"/*.status; do
			[ -f "$st" ] || continue
			pkg=$(cut -f1 "$st")
			awk -F'\t' -v p="$pkg" '$1 == p { f = 1 } END { exit !f }' "$out/packages.tsv" || echo "$pkg $m: a result of a package that was not found" >>"$out/missing.txt"
		done
	done
	{
		echo "revision $rev"
		echo "packages $(count_lines <"$out/packages.tsv")"
		echo "with tests $(awk -F'\t' '$2 == "yes"' "$out/packages.tsv" | count_lines)"
		echo "without tests $(awk -F'\t' '$2 != "yes"' "$out/packages.tsv" | count_lines)"
		echo "using threads $(awk -F'\t' '$3 == "yes"' "$out/packages.tsv" | count_lines)"
		for m in "${mode_list[@]}"; do
			printf '%-20s' "$m"
			for s in pass fail timeout memory untested skipped unsupported; do
				printf ' %s %d' "$s" "$(awk -F'\t' -v m="$m" -v s="$s" '$2 == m && $3 == s' "$out/index.tsv" | count_lines)"
			done
			printf ' missing %d\n' "$(awk -v m="$m" '$2 == m' "$out/missing.txt" | count_lines)"
		done
	} >"$out/counts.txt"
	# The issues: every failure, timeout and command past its memory, with the first line of its log that
	# names a place, for the record of the audit to give a layer and a state.
	awk -F'\t' '$3 == "fail" || $3 == "timeout" || $3 == "memory"' "$out/index.tsv" | while IFS=$'\t' read -r pkg m s _; do
		log=$m/${pkg//\//__}.log
		where=$(grep -m1 -oE '[A-Za-z0-9_./-]+\.(vare|c|h):[0-9]+(:[0-9]+)?' "$out/$log" 2>/dev/null)
		printf '%s\t%s\t%s\t%s\t%s\n' "$pkg" "$m" "$s" "${where:--}" "$log"
	done >"$out/issues.tsv"
	failed=$(count_lines <"$out/issues.tsv")
	cat "$out/counts.txt"
	if [ -s "$out/missing.txt" ]; then
		echo "reconciliation: $(count_lines <"$out/missing.txt") results missing or unknown:"
		head -20 "$out/missing.txt"
		bad=1
	fi
	if [ -s "$out/sets.txt" ]; then
		echo "reconciliation: the sets of packages disagree:"
		cat "$out/sets.txt"
		bad=1
	fi
	[ "$bad" = 1 ] && return 3
	[ "$failed" -gt 0 ] && { echo "$failed commands failed, timed out or went past their memory: $out/issues.tsv"; return 1; }
	return 0
}

if [ -n "$reconcile_only" ]; then
	[ -f "$out/packages.tsv" ] || { echo "audit-std.sh: no run in $out" >&2; exit 2; }
	reconcile
	exit $?
fi

# The limits: the sum of what the commands may take at one time stays 8 GB below
# the memory of the machine.
need go timeout
need_clock
[[ "$memory" =~ ^[0-9]+$ ]] || { echo "audit-std.sh: -memory is a number of GB, not $memory" >&2; exit 2; }
total=$(memory_gb)
half=$(($(processors) / 2))
[ "$half" -lt 1 ] && half=1
if [ "$memory" -gt 0 ]; then
	most=$(((total - 8) / memory))
	if [ "$most" -lt 1 ] || [ "${jobs:-1}" -gt "$most" ]; then
		echo "audit-std.sh: ${jobs:-1} commands of $memory GB at a time are more than the $total GB of the machine less 8: give a smaller -memory or -jobs" >&2
		exit 2
	fi
	if ! systemd-run --user --scope --quiet --collect -p MemoryMax=64M true 2>/dev/null; then
		echo "audit-std.sh: systemd-run cannot limit the memory of a command here: -memory 0 runs without a limit" >&2
		exit 2
	fi
	[ "$half" -gt "$most" ] && half=$most
fi
[ -z "$jobs" ] && jobs=$half

# A run of no package has nothing that fails. It is said before anything is built.
found=$(discover | { if [ -n "$only" ]; then grep -E -- "$only"; else cat; fi; })
if [ -z "$found" ]; then
	echo "audit-std.sh: no package${only:+ whose name matches $only} below $root" >&2
	exit 2
fi

if [ -e "$out" ]; then
	echo "audit-std.sh: $out exists: a baseline is never written over; give another -out" >&2
	exit 2
fi
mkdir -p "$out" || exit 2
# The commands run in the directories of the packages: the results are written
# by an absolute name.
out=$(cd "$out" && pwd)

if [ -z "$varemara" ]; then
	varemara=$out/varemara
	(cd "$top" && go build -o "$varemara" ./cmd/varemara) || { echo "audit-std.sh: the compiler does not build" >&2; exit 2; }
fi
varemara=$(cd "$(dirname "$varemara")" && pwd)/$(basename "$varemara")

# The machine: what the results hold for.
probe() { # cc flags... : yes when cc builds and runs a program with them
	local dir
	dir=$(mktemp -d)
	echo 'int main(void) { return 0; }' >"$dir/p.c"
	if "$@" -o "$dir/p" "$dir/p.c" >/dev/null 2>&1 && timeout -k 5 30 "$dir/p" >/dev/null 2>&1; then echo yes; else echo no; fi
	rm -rf "$dir"
}
{
	if has_native "$varemara"; then echo "native yes"; else echo "native no"; fi
	for c in gcc clang; do
		cc=$gcc
		[ $c = clang ] && cc=$clang
		if [ $c = gcc ] && is_clang "$cc"; then
			echo "cc gcc clang"
			echo "asan gcc no"
			echo "tsan gcc no"
		elif command -v "$cc" >/dev/null 2>&1; then
			echo "cc $c yes"
			echo "asan $c $(probe "$cc" -fsanitize=address,undefined)"
			echo "tsan $c $(probe "$cc" -fsanitize=thread -pthread)"
		else
			echo "cc $c no"
			echo "asan $c no"
			echo "tsan $c no"
		fi
	done
} >"$out/sanitizers.txt"
{
	echo "revision $rev"
	echo "date $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "root ${root#"$top"/}"
	echo "module $module"
	echo "compiler $("$varemara" version 2>&1 | head -1)"
	echo "host $(uname -srm)"
	echo "processors $(processors)"
	echo "gcc $($gcc --version 2>/dev/null | head -1)"
	echo "clang $($clang --version 2>/dev/null | head -1)"
	sed 's/^/sanitizer /' "$out/sanitizers.txt"
	echo "modes $modes"
	echo "timeout $limit s for each command (timeout -k 10)"
	if [ "$memory" = 0 ]; then echo "memory no limit"; else echo "memory $memory GB for each command, of $total"; fi
	echo "jobs $jobs"
	echo "only ${only:-every package}"
} >"$out/env.txt"

# The packages: the directory, whether it has tests, whether it uses threads,
# its files, and those of one target only, by the ends of the names of SPEC §23.2.
threadlist=
if [ "$module" = std ] && [ -f "$top/internal/e2e/vtest_test.go" ]; then
	threadlist=$(sed -n '/^var threadPackages/,/^}/p' "$top/internal/e2e/vtest_test.go" | grep -oE '"std/[^"]+"' | tr -d '"' | sed 's#^std/##')
fi
while read -r pkg; do
	d=$root/$pkg
	[ "$pkg" = . ] && d=$root
	tests=no
	ls "$d"/*_test.vare >/dev/null 2>&1 && tests=yes
	threads=no
	why=
	[ -f "$d/tsan" ] && why="${why}marker,"
	grep -x -- "$pkg" <<<"$threadlist" >/dev/null && why="${why}list,"
	grep -lqE '^[[:space:]]*"thread"$|^import "thread"$' "$d"/*.vare 2>/dev/null && why="${why}import,"
	[ -n "$why" ] && threads=yes
	files=$(ls "$d"/*.vare | count_lines)
	target=$(ls "$d"/*.vare | sed 's#.*/##' | grep -E '_(libc|sys|freestanding|hosted|linux|android|darwin|ios|wasip1|js|windows|amd64|arm64|wasm32|riscv64)(_test)?\.vare$' | tr '\n' ' ')
	printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$pkg" "$tests" "$threads" "${why%,}" "$files" "${target% }"
done <<<"$found" >"$out/packages.tsv"

# The sets: the packages found here, those that the runner of the tests names
# (the loader), and the directories of the embedded library. The runner builds
# every package to name them, so it is not asked for a run of some, which
# compares nothing.
cut -f1 "$out/packages.tsv" | while read -r p; do importpath "$p"; done | sort >"$out/found.txt"
if [ -z "$only" ]; then
	loader=native
	[ "$(sed -n 's/^native //p' "$out/sanitizers.txt")" = yes ] || loader=c
	(cd "$root" && limited -k 10 "$limit" "$varemara" test -backend "$loader" -run AuditListsNoTest ./... 2>&1) | awk -F'\t' '/^(ok|\?|FAIL)[ \t]/ { print $2 }' | sed 's/[[:space:]].*//' | sort -u >"$out/loader.txt"
fi

export AUDIT_RUN_ONE=1 AUDIT_OUT=$out AUDIT_ROOT=$root AUDIT_LIMIT=$limit AUDIT_MEMORY=$memory AUDIT_VAREMARA=$varemara AUDIT_GCC=$gcc AUDIT_CLANG=$clang
for m in "${mode_list[@]}"; do mkdir -p "$out/$m"; done
# With bash before the name: "bash audit-std.sh" in this directory gives a name
# without a slash, which a shell looks for in PATH.
cut -f1 "$out/packages.tsv" | while read -r p; do
	for m in "${mode_list[@]}"; do printf '%s\t%s\n' "$p" "$m"; done
done | tr '\n' '\0' | xargs -0 -n 1 -P "$jobs" bash -c 'IFS=$'"'"'\t'"'"' read -r p m <<<"$1"; bash "$0" -run-one "$p" "$m"' "$0"

reconcile
exit $?
