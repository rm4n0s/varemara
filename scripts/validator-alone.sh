#!/usr/bin/env bash
# validator-alone.sh native|c [-log FILE] [-right DIR]
#
# Whether varecheck alone notices what is wrong with a backend (SPEC §22.5, step 30.9). It builds
# the compiler and varecheck of this tree and compiles the thirty test programs of
# cmd/mutants/programs.txt with -checked, natively or through C. No program runs and no C compiler
# starts: varecheck compares what the backend wrote, and nothing else is asked.
#
# It ends with 1 when varecheck reports a program, and with 0 when it reports none. It ends with 0
# as well when the compiler itself failed (a panic, an error, two minutes without an end) and wrote
# nothing that could be compared: that is not to the credit of the validator. It ends with 2 when
# the run could not be made.
#
# -right keeps the sum of what the backend writes for each program in DIR. The first run with an
# empty DIR has to be one of a compiler that is right. From then on a file that is the same is not
# compared again, and one that is not the same and that varecheck reports nothing of is said.
#
# -log adds a line to FILE: "reported", or "failed" for the compiler, or "changed" for another
# output of which varecheck reports nothing, with the first program and message. No line stands for
# a compiler that writes the same as the right one. The numbers of
# docs/qualification/VALIDATION.md are from
#
#   scripts/mutants.sh internal/native -sample 80 \
#       -test 'scripts/validator-alone.sh native -log FILE -right DIR'
set -u
. "$(dirname "$0")/portable.sh"
usage() {
	sed -n '2s/^# */usage: scripts\//p' "$0" >&2
	exit 2
}
case ${1:-} in
native) flags='-backend native' ;;
c) flags='-backend c -cc gcc' ;;
*) usage ;;
esac
shift
log=/dev/null right=
while [ $# -gt 0 ]; do
	[ $# -ge 2 ] || usage
	case $1 in
	-log) log=$(absolute "$2") ;;
	-right) right=$(absolute "$2") && mkdir -p "$right" || exit 2 ;;
	*) usage ;;
	esac
	shift 2
done
cd "$(dirname "$0")/.." || exit 2
need go timeout
work=$(mktemp -d) || exit 2
trap 'rm -rf "$work"' EXIT
go build -o "$work/varemara" ./cmd/varemara && go build -o "$work/real" ./cmd/varecheck || exit 2
# The compiler starts this in place of varecheck. It keeps what varecheck said, and fails, so that
# the build ends there: no C compiler is asked to do anything.
export PORTABLE=$PWD/scripts/portable.sh
cat >"$work/varecheck" <<'Y'
#!/bin/sh
. "$PORTABLE"
[ "$1" != -version ] || exec "$(dirname "$0")/real" -version
if [ -n "$RIGHT" ]; then
	for file; do :; done
	sum=$(sha256 <"$file")
	if [ ! -e "$RIGHT" ]; then
		echo "$sum" >"$RIGHT"
	elif [ "$sum" = "$(cat "$RIGHT")" ]; then
		echo 0 >"$SAID/code"
		exit 9
	else
		touch "$SAID/other"
	fi
fi
"$(dirname "$0")/real" "$@" >"$SAID/said" 2>&1
echo $? >"$SAID/code"
exit 9
Y
chmod +x "$work/varecheck"
export work right flags
# one builds one program. 255 ends xargs: varecheck has reported something.
one() {
	local dir=testdata/run/$1 more=()
	shift
	SAID=$(mktemp -d "$work/one.XXXXXX") || exit 255
	export SAID
	export RIGHT=${right:+$right/${dir##*/}}
	[ ! -f "$dir/flags" ] || read -r -d '' -a more <"$dir/flags"
	timeout -k 5 120 "$work/varemara" build -checked "$@" ${more[@]+"${more[@]}"} -o "$SAID/program" "$dir" >"$SAID/out" 2>&1
	if [ ! -s "$SAID/code" ]; then
		echo "${dir##*/}: $(grep -m 1 . "$SAID/out" | cut -c1-200)" >"$SAID/failed"
	elif [ "$(cat "$SAID/code")" != 0 ]; then
		echo "${dir##*/}: $(head -n 1 "$SAID/said" | cut -c1-200)" >"$SAID/reported"
		exit 255
	elif [ -e "$SAID/other" ]; then
		echo "${dir##*/}" >"$SAID/changed"
	fi
}
export -f one
# Four at once: they are small, and the first one that varecheck reports ends all.
xargs -P 4 -n 1 bash -c 'one "$1" $flags' one <cmd/mutants/programs.txt 2>/dev/null
for what in reported failed changed; do
	if said=$(cat "$work"/*/$what 2>/dev/null | head -n 1) && [ -n "$said" ]; then
		echo "$what	$said" | tee -a "$log"
		[ $what != reported ] || exit 1
		exit 0
	fi
done
exit 0
