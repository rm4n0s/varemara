# android-device.sh: for smith.sh and smith-differs.sh, which read this file (SPEC
# §22.7, §23.5): the device of Android that runs a program.
#
# androidDevice finds the first device of "adb devices" that is ready, or the one of
# ANDROID_SERIAL, and sets androidRunner, the command that starts a program there
# (internal/build/adb.sh), and androidProcessor, amd64 or arm64. It fails with a line
# on the standard error output when there is none.
# shellcheck shell=bash disable=SC2034 # the scripts that read this file use both
androidDevice() {
	local adb serial abi id state rest
	adb=$(command -v adb) || adb=${ANDROID_HOME:+$ANDROID_HOME/platform-tools/adb}
	if [ ! -x "$adb" ]; then
		echo "$1: adb is not installed: it starts a program on a device of Android" >&2
		return 1
	fi
	serial=${ANDROID_SERIAL:-$("$adb" devices | while read -r id state rest; do
		if [ "$state" = device ]; then
			printf '%s\n' "$id"
			break
		fi
	done)}
	abi=$([ -z "$serial" ] || "$adb" -s "$serial" shell getprop ro.product.cpu.abi </dev/null)
	case $abi in
	arm64-v8a) androidProcessor=arm64 ;;
	x86_64) androidProcessor=amd64 ;;
	*)
		echo "$1: there is no device in adb devices that runs programs for android/arm64 or android/amd64" >&2
		return 1
		;;
	esac
	androidRunner=(sh "$2/internal/build/adb.sh" "$adb" "$serial")
}
