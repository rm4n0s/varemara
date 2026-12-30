#!/usr/bin/env bash
# Build and test a private copy. Never replace a developer's installed app.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd -P)
top=$(cd "$here/../.." && pwd -P)
. "$top/scripts/portable.sh"
need xcodebuild xcrun timeout
work=$(mktemp -d "${TMPDIR:-/tmp}/varemara-ios.XXXXXX")
id=org.varemara.example.test$$
installed=
booted=
cleanup() {
    if [ -n "$installed" ]; then
        timeout -k 5 30 xcrun simctl uninstall "$phone" "$id" >&2 || echo "could not remove $id" >&2
    fi
    if [ -n "$booted" ]; then
        timeout -k 5 60 xcrun simctl shutdown "$phone" >&2 || echo "could not stop $phone" >&2
    fi
    rm -rf "$work"
}
at_exit cleanup
cd "$work"
timeout -k 5 30 xcrun simctl list devices available > devices
phone=$(awk -F '[()]' '/^[[:space:]]*iPhone/ && !seen {print $2; seen=1}' devices)
if [ -z "$phone" ]; then
    echo "Install an iPhone simulator in Xcode." >&2
    exit 2
fi
if grep -F "$phone" devices | grep -q '(Shutdown)'; then
    timeout -k 5 90 xcrun simctl boot "$phone"
    booted=yes
fi
timeout -k 5 180 xcrun simctl bootstatus "$phone"
mkdir Varemara.xcodeproj
cp "$here/Varemara.xcodeproj/project.pbxproj" Varemara.xcodeproj/
cp "$here/Varemara.swift" .
"$top/scripts/xcframework.sh" "$top/examples/applib" applib
timeout -k 5 600 xcodebuild -quiet -project Varemara.xcodeproj -scheme Varemara \
    -configuration Debug -sdk iphonesimulator -destination "id=$phone" -derivedDataPath "$work/DerivedData" \
    -jobs 4 CODE_SIGNING_ALLOWED=NO CODE_SIGNING_REQUIRED=NO PRODUCT_BUNDLE_IDENTIFIER="$id" build
timeout -k 5 90 xcrun simctl install "$phone" "$work/DerivedData/Build/Products/Debug-iphonesimulator/Varemara.app"
installed=yes
timeout -k 5 60 xcrun simctl launch --console-pty "$phone" "$id" --screen-test | tee console
tr -d '\r' < console | grep '^screen:' > actual
diff -u "$here/want.txt" actual
finish
