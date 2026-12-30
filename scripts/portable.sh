# portable.sh: what the scripts of this directory need from the system and what Linux and macOS
# give in different ways (step 50.1). It is read by the others:
#
#   . "$(dirname "$0")/portable.sh"
#
# It is written for sh, since some of the scripts are, and for the bash 3.2 of macOS. On Linux
# each function runs the command that the scripts ran before there was this file.

# Numbers have a point and names the order of their bytes, whatever the language of the user. In
# one that writes 2,5 the awk of macOS reads the number 2.5 as 2 and nothing fails, and sort -n,
# GNU's too, puts 2.45 behind 2.5. The language of the messages and the letters stay.
if [ -n "${LC_ALL:-}" ]; then
	LANG=$LC_ALL
	export LANG
	unset LC_ALL LC_CTYPE LC_MESSAGES
fi
LC_NUMERIC=C LC_COLLATE=C
export LC_NUMERIC LC_COLLATE

# need <tool>...: ends the script with 2 when a tool is missing, and names every one that is.
need() {
	need_missing=
	for need_tool in "$@"; do
		command -v "$need_tool" >/dev/null 2>&1 || need_missing="$need_missing $need_tool"
	done
	[ -n "$need_missing" ] || return 0
	echo "$(basename "$0"): not installed:$need_missing" >&2
	case "$(uname -s):$need_missing " in
	Darwin:*" timeout "*) echo "$(basename "$0"): an older macOS has no timeout: brew install coreutils, and put \$(brew --prefix coreutils)/libexec/gnubin first in PATH" >&2 ;;
	esac
	exit 2
}

# at_exit <command>: runs the command, one that removes what the script made, when the script ends.
# It takes the place of "trap ... EXIT" in a script with set -e, which then ends with finish: the
# bash of macOS gives 0 for a script with both set -eu and such a trap that stops at a variable
# without a value, so one that did not come to its end would pass. This one ends with 2.
at_exit() {
	at_exit_command=$1
	finished=
	trap '
		at_exit_code=$?
		eval "$at_exit_command"
		if [ "$at_exit_code$finished" = 0 ]; then
			echo "$(basename "$0"): stopped before its end" >&2
			at_exit_code=2
		fi
		exit "$at_exit_code"' EXIT
}

# finish: ends the script, which has done its work, with 0.
finish() {
	finished=yes
	exit 0
}

# processors: how many the machine has.
processors() { nproc 2>/dev/null || getconf _NPROCESSORS_ONLN; }

# memory_gb: the memory of the machine in whole GB.
memory_gb() {
	if [ -r /proc/meminfo ]; then
		awk '/^MemTotal:/ { printf "%d", $2 / 1048576 }' /proc/meminfo
	else
		sysctl -n hw.memsize | awk '{ printf "%d", $1 / 1073741824 }'
	fi
}

# load_average: the load of the last one, five and fifteen minutes, or "unknown".
load_average() {
	if [ -r /proc/loadavg ]; then
		cut -d' ' -f1-3 /proc/loadavg
	else
		# "{ 1.50 2.00 2.50 }"
		sysctl -n vm.loadavg 2>/dev/null | awk '{ print $2, $3, $4; n = 1 } END { if (!n) print "unknown" }'
	fi
}

# file_size <file>: its bytes.
file_size() { wc -c <"$1" | tr -d ' '; }

# count_lines: the number of lines of the standard input. The wc of macOS writes blanks before it.
count_lines() { wc -l | tr -d ' '; }

# absolute <path>: the path from the root of the disk, also of a file that is not there yet, for a
# script that goes to another directory. The realpath of macOS has no -m.
absolute() { case $1 in /*) printf '%s\n' "$1" ;; *) printf '%s\n' "$PWD/$1" ;; esac; }

# system_name: the distribution of a Linux or the version of macOS, as its maker writes it, and
# nothing when the system does not say it.
system_name() {
	if [ -r /etc/os-release ]; then
		sed -n 's/^PRETTY_NAME="\{0,1\}\([^"]*\).*/\1/p' /etc/os-release
	elif command -v sw_vers >/dev/null 2>&1; then
		echo "$(sw_vers -productName) $(sw_vers -productVersion) ($(sw_vers -buildVersion))"
	fi
}

# processor_name: the model of the processor, and nothing when the system does not say it, as Linux
# on arm64.
processor_name() {
	if [ -r /proc/cpuinfo ]; then
		sed -n '/^model name/{s/^model name[^:]*: *//p;q;}' /proc/cpuinfo
	else
		sysctl -n machdep.cpu.brand_string 2>/dev/null || true
	fi
}

# sha256 <file>...: "<hash>  <file>" for each file, as sha256sum writes it.
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$@"
	else
		shasum -a 256 "$@"
	fi
}

# sha256_check <file>: whether the files that a list of sha256 names have their hashes, a line for
# each. Every line has to be one of a hash and a name, and there has to be one: the sha256sum of
# macOS ends with 0 for a list that is empty or is no list, so nothing checked would pass there.
sha256_check() {
	if ! grep -q . "$1" || grep -qvE '^[0-9a-f]{64} [ *].' "$1"; then
		echo "$(basename "$0"): not a list of SHA-256 hashes: $1" >&2
		return 1
	fi
	sha256 -c "$1"
}

# measured <file> <command...>: runs the command, writes "<wall> <user> <system> <peak>" to the
# file (seconds, and the peak of memory in KB), and gives the exit code of the command. The
# caller sends the output of the command where it wants.
measured() {
	measured_file=$1
	shift
	if [ "$(uname -s)" != Darwin ]; then
		measured_code=0
		/usr/bin/time -f '%e %U %S %M' -o "$measured_file.all" "$@" || measured_code=$?
		# GNU's writes a line about a command that failed before the one with the numbers.
		sed -n '$p' "$measured_file.all" >"$measured_file"
		rm -f "$measured_file.all"
		return "$measured_code"
	fi
	# The time of macOS has no format: -l writes the peak in bytes, among other lines. It ends
	# with 1 for a command that a signal ended, where a shell gives 128 and the number.
	measured_code=0
	/usr/bin/time -l -p -o "$measured_file.all" sh -c '"$@"; exit $?' sh "$@" || measured_code=$?
	awk '
		$1 == "real" { w = $2 } $1 == "user" { u = $2 } $1 == "sys" { s = $2 }
		/maximum resident set size/ { p = $1 }
		END { printf "%s %s %s %d\n", w, u, s, p / 1024 }' "$measured_file.all" >"$measured_file"
	rm -f "$measured_file.all"
	return "$measured_code"
}

# limited <flags and seconds of timeout> <command...>: timeout, whose command ends too when a
# signal ends the script. It runs in a process group of its own, which neither Ctrl-C nor the
# signal of a timeout around the script reaches, and a shell first waits for it: without this the
# command goes on until its own limit, and what at_exit removes stays that long or for good. In a
# subshell, "( )" or "$( )", it hears what the whole group gets, as from Ctrl-C and timeout, and
# not a kill of the script alone.
limited() {
	limited_pid=
	trap '
		trap "" HUP INT TERM
		if [ -n "$limited_pid" ]; then
			kill "$limited_pid" 2>/dev/null
			wait "$limited_pid" 2>/dev/null
		fi
		exit 143' HUP INT TERM
	# The input of a command with a "&" behind it is empty, and in dash "<&0" is that one too.
	{ timeout "$@" <&3 3<&- & } 3<&0
	limited_pid=$!
	limited_code=0
	wait "$limited_pid" || limited_code=$?
	trap - HUP INT TERM
	return "$limited_code"
}

# memory_limit <MB>: prints the command after which a shell, and each process that it starts,
# gets no more than so much memory. It is for a Mac, which has no systemd-run: "ulimit -v" counts
# addresses, a process there has more than 400 GB of them when it starts, and a limit below those
# is refused, so this one counts from there. The limit is of each process and not of all of them;
# a program for x86-64 that Apple's translator runs goes past it; and one with the address or the
# thread sanitizer cannot start, since it takes terabytes of addresses.
memory_limit() { echo "ulimit -v \$((\$(ps -o vsz= -p \$\$) + $1 * 1024)) || exit 1"; }

# has_memory_limit: a small read must work and the large allocation
# must fail normally. A signal can also end dd on a Mac. Retry that
# launch, keeping the diagnostic of the waiting shell inside the probe.
has_memory_limit() (
	for attempt in 1 2 3; do
		code=0
		sh -c "$(memory_limit 64)"'
			status=0
			dd if=/dev/zero of=/dev/null bs=1 count=1 || status=$?
			[ "$status" -le 128 ] || exit 125
			[ "$status" -eq 0 ] || exit 1
			dd if=/dev/zero of=/dev/null bs=400000000 count=1 || status=$?
			[ "$status" -le 128 ] || exit 125
			[ "$status" -eq 1 ]
		' || code=$?
		[ "$code" -eq 125 ] || exit "$code"
	done
	exit 1
) 2>/dev/null

# on_linux: whether this is Linux, whose tests are the ones that the committed evidence in
# docs/qualification is of. On another system some are skipped, and what is measured is less.
on_linux() { [ "$(uname -s)" = Linux ]; }

# is_clang <compiler>: whether it is clang by whatever name: on a Mac, gcc is.
is_clang() { "$1" -dM -E -x c /dev/null 2>/dev/null | grep '__clang__' >/dev/null; }

# host_target: the operating system and processor of the Go toolchain's host.
host_target() { echo "$(go env GOHOSTOS)/$(go env GOHOSTARCH)"; }

# has_native <varemara>: whether its native backend writes programs for this machine.
has_native() {
	"$1" version | sed -n 's/^ *native: *//p' | tr -d ' ' | tr ',' '\n' |
		grep -x "$(host_target)" >/dev/null
}

# way_runner <flags of a build...>: prints the command that starts the program of such a build, an
# emulator, and nothing when this machine runs it by itself.
way_runner() {
	case " $* " in
	*' -target linux/arm64 '*) echo qemu-aarch64-static ;;
	*' -target linux/riscv64 '*) echo qemu-riscv64-static ;;
	esac
}

# way_lacks <varemara> <flags of a build...>: prints what this machine lacks for a build with the
# flags and for running its program, the native backend, a compiler of C or an emulator, and
# nothing when it has all.
way_lacks() {
	way_compiler=$1 way_previous=
	shift
	way_emulator=$(way_runner "$@")
	[ -z "$way_emulator" ] || command -v "$way_emulator" >/dev/null 2>&1 || echo "$way_emulator"
	for way_flag in "$@"; do
		case "$way_previous $way_flag" in
		"-backend native")
			if [ -z "$way_emulator" ] && ! has_native "$way_compiler"; then
				echo "a native backend for this machine"
			elif [ "$(host_target)" != linux/amd64 ]; then
				case " $* " in *" -checked "*) echo "the native validator for linux/amd64" ;; esac
			fi
			;;
		"-cc "*) command -v "$way_flag" >/dev/null 2>&1 || echo "$way_flag" ;;
		esac
		way_previous=$way_flag
	done
}

# own_cache <dir>: from here on varemara keeps its cache below the directory; $cache is what to
# remove for a build from an empty one. The compiler has it where XDG_CACHE_HOME says, on a Mac
# too (SPEC §16.2); Go keeps its own there on Linux alone.
own_cache() {
	XDG_CACHE_HOME=$1
	export XDG_CACHE_HOME
	cache=$XDG_CACHE_HOME
	mkdir -p "$cache"
}

# need_clock: ends the script with 2 when date cannot count below a second (an older macOS).
need_clock() {
	case "$(date +%N)" in
	*[!0-9]* | '')
		echo "$(basename "$0"): this date has no %N, the nanoseconds: put the one of GNU coreutils first in PATH" >&2
		exit 2
		;;
	esac
}
