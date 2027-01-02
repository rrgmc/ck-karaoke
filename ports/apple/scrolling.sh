#!/usr/bin/env bash
# Measures how the long list scrolls on a connected device, in a Release build of the trial app.
#
#   ports/apple/scrolling.sh <device>          # its ID, from: xcrun xctrace list devices
#
# It signs with the team in Local.xcconfig or CK_DEVELOPMENT_TEAM, and Xcode may make a profile for the trial app.
# The device must be unlocked. Frame rates and hitches stand in the output, one line for each measure.
set -euo pipefail

: "${1:?usage: scrolling.sh <device>}"
"$(dirname "$0")/build.sh" --no-app
cd "$(dirname "$0")"
XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"

rm -rf build/scrolling.xcresult
xcodebuild test -project CKNative.xcodeproj -scheme Scrolling -destination "id=$1" \
    -derivedDataPath build/dd -resultBundlePath build/scrolling.xcresult -allowProvisioningUpdates \
    | tee build/scrolling.log | grep -E 'measured \[|Test Case|error:'
