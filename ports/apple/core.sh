#!/usr/bin/env bash
# Builds the Go core for the native apps: Core/Frameworks/CKCoreC.xcframework, which the Swift package in Core
# links. build.sh calls it.
#
#   ports/apple/core.sh [sim] [device] [mac]     # all three without an argument
#   ports/apple/core.sh --test                   # builds for the Mac, and runs the Swift tests there
#
# Each slice is built again only when its sources changed. A slice that is there and up to date stays in the
# framework when another one is asked for.
set -euo pipefail
cd "$(dirname "$0")"

XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"
if [ "${1:-}" = --test ]; then
    "./$(basename "$0")" mac
    exec xcrun swift test --package-path Core
fi
[ $# -gt 0 ] || set -- sim device mac
for slice in "$@"; do
    [[ " sim device mac " == *" $slice "* ]] || { echo "unknown slice: $slice" >&2; exit 2; }
done

LIBRARIES=build/core
OUT=Core/Frameworks/CKCoreC.xcframework
slices=()
for slice in sim device mac; do
    case "$slice" in
        sim) target=ios-simulator ;;
        device) target=ios ;;
        mac) target=macos ;;
    esac
    library="$LIBRARIES/$slice/libckcore.a"
    if [[ " $* " == *" $slice "* ]]; then
        ../native/build.sh "$target" "$library"
    elif [ ! -f "$library" ] || ! ../native/build.sh --check "$target" "$library"; then
        continue
    fi
    slices+=("$slice")
done

# A new framework makes Xcode link the apps again.
made="$(for slice in "${slices[@]}"; do echo "$slice"; cat "$LIBRARIES/$slice/libckcore.a.stamp"; done)"
if [ -d "$OUT" ] && [ "$(cat "$LIBRARIES/made" 2> /dev/null)" = "$made" ]; then exit 0; fi

rm -rf "$OUT" "$LIBRARIES/made"
libraries=()
for slice in "${slices[@]}"; do
    libraries+=(-library "$LIBRARIES/$slice/libckcore.a" -headers ../native/include)
done
xcodebuild -create-xcframework "${libraries[@]}" -output "$OUT" > /dev/null
echo "$made" > "$LIBRARIES/made"
