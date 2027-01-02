#!/usr/bin/env bash
# Measures how the long list scrolls on a connected device, in a Release build of the trial app.
#
#   ports/apple/scrolling.sh <device>          # its ID, from: xcrun xctrace list devices
#   CK_SONGS=song.db ports/apple/scrolling.sh <device>
#   CK_SONGS=song.db ports/apple/scrolling.sh <device> testTheSongScreen   # that test alone
#
# testFromTheCore and testTheSongScreen take their songs from the Go core: from the song list file of that name in the
# app's data folder, or from the demo when none is named. The second one is the screen of the app.
#
# It signs with the team in Local.xcconfig or CK_DEVELOPMENT_TEAM, and Xcode may make a profile for the trial app.
# The device must be unlocked. Frame rates and hitches stand in the output, one line for each measure.
set -euo pipefail

: "${1:?usage: scrolling.sh <device> [test]}"
"$(dirname "$0")/build.sh" --device-only --no-app
cd "$(dirname "$0")"
XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"

# xcodebuild hands the test what has this prefix, without it.
export TEST_RUNNER_CK_SONGS="${CK_SONGS:-demo}"
rm -rf build/scrolling.xcresult
xcodebuild test -project CKNative.xcodeproj -scheme Scrolling -destination "id=$1" \
    -derivedDataPath build/dd -resultBundlePath build/scrolling.xcresult -allowProvisioningUpdates \
    "-only-testing:ScrollingTests${2:+/ScrollingTests/$2}" \
    | tee build/scrolling.log | grep -E 'measured \[|Test Case|error:'
