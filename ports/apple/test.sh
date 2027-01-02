#!/usr/bin/env bash
# Runs the tests of the native apps. Generate the project first: build.sh --no-app.
#
#   ports/apple/test.sh                       # the unit tests, on an iPhone simulator
#   ports/apple/test.sh 'iPad (A16)'          # ...on the simulator named
#   ports/apple/test.sh --all [simulator]     # and the tests that use the app and open the gallery
#   ports/apple/test.sh --pictures <folder> [simulator]   # that test alone, and its pictures
#   ports/apple/test.sh --mac                 # the unit tests on this Mac, without those of the long list
#
# A simulator that was off is turned off again. The whole output is in ports/apple/build/test.log. A test that
# takes longer than two minutes fails, and its result says what the app was doing. scrolling.sh measures the long
# list on a device.
set -euo pipefail

tests=(-only-testing:UnitTests)
name=''
pictures=''
mac=0
unit=''
while [ $# -gt 0 ]; do
    case "$1" in
        --all) tests=(); unit=127.0.0.1:19511 ;;
        --mac) mac=1 ;;
        --pictures)
            [ $# -gt 1 ] || { echo "--pictures needs a folder" >&2; exit 2; }
            mkdir -p "$2"
            pictures="$(cd "$2" && pwd)"
            tests=(-only-testing:UITests)
            shift
            ;;
        -*) echo "unknown argument: $1" >&2; exit 2 ;;
        *) name=$1 ;;
    esac
    shift
done
cd "$(dirname "$0")"

XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"
if [ ! -d CKNative.xcodeproj ]; then
    echo "no project; run ports/apple/build.sh --no-app" >&2
    exit 1
fi
# The first iPhone of the list, whatever its name is.
if [ "$mac" = 0 ] && [ -z "$name" ]; then
    name="$(xcrun simctl list devices available | sed -nE 's/^ +(iPhone [0-9][^(]*[^( ]) \(.*/\1/p' | head -1)"
fi
if [ "$mac" = 1 ]; then
    name='this Mac'
    scheme=CKKaraokeMac
    destination='platform=macOS'
    tests=(-only-testing:MacUnitTests)
else
    . ./simulator.sh "$name"
    scheme=CKKaraoke
    destination="id=$id"
    [ "$was_off" = 0 ] || trap 'xcrun simctl shutdown "$id" 2> /dev/null || true' EXIT
fi
# The tests of the connection talk to a small karaoke unit on this computer, which a simulator reaches as its own.
if [ -n "$unit" ] && [ "$mac" = 0 ]; then
    go build -o build/fakeunit ../../internal/cmd/fakeunit
    build/fakeunit -port "${unit#*:}" 2> build/fakeunit.log &
    unit_process=$!
    trap 'kill "$unit_process"; [ "$was_off" = 0 ] || xcrun simctl shutdown "$id" 2> /dev/null || true' EXIT
    export TEST_RUNNER_CK_FAKE_UNIT="$unit"
fi

result="build/tests.xcresult"
rm -rf "$result"
mkdir -p build
echo "testing on $name"
# The gallery's one test opens every page twice.
limit=120
case "${tests[*]-}" in *UnitTests) ;; *) limit=900 ;; esac
# One simulator and no clones of it. Each would take as much memory again.
xcodebuild test -project CKNative.xcodeproj -scheme "$scheme" -destination "$destination" \
    -derivedDataPath build/dd -resultBundlePath "$result" -parallel-testing-enabled NO \
    -test-timeouts-enabled YES -maximum-test-execution-time-allowance "$limit" \
    -default-test-execution-time-allowance "$limit" ${tests[@]+"${tests[@]}"} 2>&1 \
    | tee build/test.log \
    | { grep --line-buffered -E "^Test (Case|Suite).*(started|passed|failed)|error:|Restarting after|\*\* TEST" || true; }
xcrun xcresulttool get test-results summary --path "$result" \
    | grep -E '"(passedTests|failedTests|skippedTests)"' | sed -n '1,3p' | tr -d ' ,' | tr '\n' ' '
echo

if [ -n "$pictures" ]; then
    export_dir="$(mktemp -d)"
    xcrun xcresulttool export attachments --path "$result" --output-path "$export_dir" > /dev/null
    # The manifest has the name that the test gave to each picture.
    python3 - "$export_dir" "$pictures/$name" <<'PY'
import json, os, re, shutil, sys
source, target = sys.argv[1:]
os.makedirs(target, exist_ok=True)
for test in json.load(open(os.path.join(source, "manifest.json"))):
    for one in test["attachments"]:
        name = re.sub(r"_\d+_[0-9A-F-]{36}", "", one["suggestedHumanReadableName"])
        shutil.copy(os.path.join(source, one["exportedFileName"]), os.path.join(target, name))
print(len(os.listdir(target)), "pictures in", target)
PY
    rm -rf "$export_dir"
fi
