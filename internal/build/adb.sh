#!/bin/sh
# Starts a program on a device of Android and gives back what it did (SPEC §23.5,
# adb.go): "sh -c <this text> sh <adb> <serial> <program> [argument...]".
#
# The program, and what it needs of this machine, go into a directory of their own
# under /data/local/tmp, which is removed at the end, also after a signal. It gets
# the variables of the environment that start with VAREMARA_, the standard input,
# and both outputs; the exit code is its own, or 128 and the number of the signal
# that ended it. The variables for this script:
#
#   VAREMARA_ADB_DIR    the directory that the program runs in: it is copied, and
#                       with it the directories testdata of those above it, up to
#                       the one of the module
#   VAREMARA_ADB_FILES  files that the program writes, a path on each line: an
#                       argument or a variable that is such a path gets another one
#                       on the device, and the file is copied back
#   VAREMARA_ADB_FD3    the program writes into its descriptor 3, which this one has
adb=$1 serial=$2 program=$3
shift 3
there=/data/local/tmp/vare-$$-$(date +%s)
newline='
'

device() { "$adb" -s "$serial" shell "$1" </dev/null; }

# quote writes its argument as one word of a shell.
quote() {
    quoted=$(printf '%s_' "$1" | sed "s/'/'\\\\''/g")
    printf "'%s'" "${quoted%_}"
}

push() {
    said=$("$adb" -s "$serial" push "$1" "$2" 2>&1 </dev/null) && return
    printf '%s\n' "cannot copy $1 to the device $serial: $said" >&2
    clean
    exit 125
}

clean() { device "rm -rf $there" >/dev/null 2>&1; }

# stopped ends the program after a signal: the shell of the device started it as the
# first of a group of its own.
stopped() {
    trap '' HUP INT TERM
    device "kill -9 -\$(cat $there/pid)" >/dev/null 2>&1
    clean
    exit "$1"
}
trap 'stopped 129' HUP
trap 'stopped 130' INT
trap 'stopped 143' TERM

# file writes the path on the device for the path $1: another one for the files of
# VAREMARA_ADB_FILES, and the same for any other text.
file() {
    n=0
    rest=$VAREMARA_ADB_FILES
    while [ -n "$rest" ]; do
        first=${rest%%"$newline"*}
        case $rest in *"$newline"*) rest=${rest#*"$newline"} ;; *) rest= ;; esac
        if [ "$first" = "$1" ]; then
            printf '%s' "$there/out$n/${1##*/}"
            return
        fi
        n=$((n + 1))
    done
    printf '%s' "$1"
}

name=${program##*/}
make="mkdir -p $there/tmp $there/run"
n=0
rest=$VAREMARA_ADB_FILES
while [ -n "$rest" ]; do
    make="$make $there/out$n"
    case $rest in *"$newline"*) rest=${rest#*"$newline"} ;; *) rest= ;; esac
    n=$((n + 1))
done
if ! said=$(device "$make" 2>&1); then
    printf '%s\n' "cannot write to the device $serial: $said" >&2
    exit 125
fi
push "$program" "$there/$name"

at=$there/run
if [ -n "$VAREMARA_ADB_DIR" ]; then
    # From the directory of the module to that of the program.
    module=$VAREMARA_ADB_DIR
    while [ ! -f "$module/vare.mod" ] && [ "$module" != / ]; do module=$(dirname "$module"); done
    [ -f "$module/vare.mod" ] || module=$VAREMARA_ADB_DIR
    below=${VAREMARA_ADB_DIR#"$module"}
    at=$there/run$below
    from=$module
    to=$there/run
    # (adb puts what is in testdata into a directory that is not there yet.)
    device "mkdir -p $(quote "$at")" >/dev/null
    while [ "$from" != "$VAREMARA_ADB_DIR" ]; do
        [ -d "$from/testdata" ] && push "$from/testdata" "$to/"
        next=${below#/}
        next=${next%%/*}
        below=${below#/"$next"}
        from=$from/$next
        to=$to/$next
    done
    push "$VAREMARA_ADB_DIR/." "$at/"
fi

line="cd $(quote "$at") && echo \$\$ >$there/pid && exec env TMPDIR=$there/tmp"
for variable in $(env | sed -n 's/^\(VAREMARA_[A-Za-z0-9_]*\)=.*/\1/p'); do
    eval "value=\$$variable"
    case $variable in
    VAREMARA_ADB_*) continue ;;
    VAREMARA_STD)
        # The library, for a program that reads it.
        grep -q VAREMARA_STD "$program" || continue
        push "$value/." "$there/std/"
        value=$there/std
        ;;
    *) value=$(file "$value") ;;
    esac
    line="$line $variable=$(quote "$value")"
done
line="$line $(quote "$there/$name")"
for argument in "$@"; do
    line="$line $(quote "$(file "$argument")")"
done
if [ -n "$VAREMARA_ADB_FD3" ]; then
    line="$line 3>$there/fd3"
elif [ "$VAREMARA_EMULATOR" = android-translator ] && [ -n "$VAREMARA_ADB_DIR" ]; then
    # The translator can take descriptor 3 for its mappings. Reserve it before
    # startup so a child of a test can replace it with its first extra file.
    line="$line 3</dev/null"
fi

# In the background, so that a signal is heard while the program runs.
exec 4<&0
"$adb" -s "$serial" shell "$line" <&4 &
wait $!
code=$?

n=0
rest=$VAREMARA_ADB_FILES
while [ -n "$rest" ]; do
    first=${rest%%"$newline"*}
    case $rest in *"$newline"*) rest=${rest#*"$newline"} ;; *) rest= ;; esac
    "$adb" -s "$serial" pull "$there/out$n/." "$(dirname "$first")/" >/dev/null 2>&1 </dev/null
    n=$((n + 1))
done
[ -n "$VAREMARA_ADB_FD3" ] && "$adb" -s "$serial" exec-out "cat $there/fd3" >&3 </dev/null
clean
exit $code
