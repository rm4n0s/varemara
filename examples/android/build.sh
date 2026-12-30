#!/bin/sh
# Builds the example app: the library in Varemara (examples/applib) for both
# processors, jni.c beside it, and, where Gradle and Android's SDK are, a debug build
# of the app, which Android's tools sign with a key that they make for this alone.
#
# VAREMARA names the compiler, "varemara" when it is not set. The NDK is found as
# the compiler finds it: ANDROID_NDK_HOME, or the newest one of ANDROID_HOME.
set -eu
cd "$(dirname "$0")"
varemara=${VAREMARA:-varemara}
# The arm64 library can use the native backend. x86-64 always uses NDK Clang.
case ${VAREMARA_ANDROID_ARM64:-c} in
    c|native) ;;
    *) echo "build.sh: VAREMARA_ANDROID_ARM64 must be c or native" >&2; exit 2 ;;
esac

ndk=${ANDROID_NDK_HOME:-}
if [ -z "$ndk" ] && [ -n "${ANDROID_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
    ndk=$ANDROID_HOME/ndk/$(ls "$ANDROID_HOME/ndk" | sort -t. -k1,1n -k2,2n -k3,3n | tail -1)
fi
clang=
if [ -n "$ndk" ]; then
    for compiler in "$ndk"/toolchains/llvm/prebuilt/*/bin/clang; do
        if [ -x "$compiler" ]; then
            clang=$compiler
            break
        fi
    done
fi
if [ -z "$clang" ]; then
    echo "build.sh: there is no NDK: set ANDROID_NDK_HOME, or ANDROID_HOME to the SDK that has one" >&2
    exit 1
fi

for processor in arm64:arm64-v8a:aarch64 amd64:x86_64:x86_64; do
    target=${processor%%:*}
    triple=${processor##*:}
    abi=${processor#*:}
    abi=${abi%:*}
    out=app/src/main/jniLibs/$abi
    header=build/$target
    mkdir -p "$out" "$header"
    # The header is written beside the library, and does not belong into the app.
    if [ "$target" = arm64 ] && [ "${VAREMARA_ANDROID_ARM64:-c}" = native ]; then
        set -- -backend native
    else
        set -- -backend c -release
    fi
    "$varemara" build -ndk "$ndk" -lib shared "$@" -target "android/$target" -o "$header/libapplib.so" ../applib
    cp "$header/libapplib.so" "$out/"
    "$clang" --target="$triple-linux-android28" -std=c11 -O2 -Wall -Wextra -Werror -fPIC -shared \
        -Wl,-soname,libapplibjni.so -Wl,-z,max-page-size=16384 -Wl,--as-needed -I "$header" \
        -o "$out/libapplibjni.so" jni.c -L"$out" -lapplib
    echo "$out: libapplib.so libapplibjni.so"
done

gradle=
if [ -x ./gradlew ]; then
    gradle=./gradlew
elif command -v gradle >/dev/null 2>&1; then
    gradle=gradle
fi
if [ -z "$gradle" ] || [ -z "${ANDROID_HOME:-}" ] || [ ! -d "$ANDROID_HOME/platforms" ]; then
    echo "build.sh: the libraries are built. The app is not: that needs Gradle, and Android's SDK in ANDROID_HOME; or open this directory in Android Studio"
    exit 0
fi
"$gradle" :app:assembleDebug
echo "app/build/outputs/apk/debug/app-debug.apk"
