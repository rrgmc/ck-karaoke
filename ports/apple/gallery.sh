#!/usr/bin/env bash
# Saves a picture of every page of the gallery, in light, in dark and with the largest text.
#
#   ports/apple/gallery.sh <folder> [simulator...]
#   APP=CKQueueRemote ports/apple/gallery.sh <folder>     # the other app, which has another accent
#
# The pictures go to <folder>/<simulator>/. The default is one iPhone and one iPad. A simulator that was off is
# turned off again. It installs the debug app that `build.sh --sim-only` made, so build first.
set -euo pipefail

if [ $# -lt 1 ]; then
    echo "usage: ${0##*/} <folder> [simulator...]" >&2
    exit 2
fi
mkdir -p "$1"
out="$(cd "$1" && pwd)"
shift
[ $# -gt 0 ] || set -- 'iPhone 17' 'iPad (A16)'
cd "$(dirname "$0")"

XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"

app="build/dd/Build/Products/Debug-iphonesimulator/${APP:-CKKaraoke}.app"
if [ ! -d "$app" ]; then
    echo "no debug app for the simulator; run ports/apple/build.sh --sim-only" >&2
    exit 1
fi
bundle="$(plutil -extract CFBundleIdentifier raw "$app/Info.plist")"

for name in "$@"; do
    . ./simulator.sh "$name"
    xcrun simctl install "$id" "$app"
    echo "== $name"
    # --console waits for the app, which ends itself after the last picture.
    failed=0
    xcrun simctl launch --console --terminate-running-process "$id" "$bundle" \
        -gallery-pictures "$out/$name" || failed=1
    [ "$was_off" = 0 ] || xcrun simctl shutdown "$id"
    [ "$failed" = 0 ] || exit 1
    echo "$(find "$out/$name" -name '*.png' | wc -l | xargs) pictures"
done
