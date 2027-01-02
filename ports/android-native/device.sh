#!/usr/bin/env bash
# Runs something on one Android device. It builds nothing: run build.sh first.
#
#   ./ports/android-native/device.sh pictures <serial> <folder> [unit|queue]
#   ./ports/android-native/device.sh test <serial> [unit|queue] [Gradle options...]
#
# "pictures" saves every page of the gallery in every look. "test" builds and runs the tests that need a device.
# **The serial has no default**, so that no phone that happens to be connected is taken. `adb devices` lists them.
set -euo pipefail

usage() {
    sed -n '4,5s/^# *//p' "$0" >&2
    exit 2
}

what="${1:-}"
serial="${2:-}"
[ -n "$serial" ] || usage
shift 2
case "$what" in
pictures)
    [ $# -ge 1 ] || usage
    mkdir -p "$1"
    folder="$(cd "$1" && pwd)"
    shift
    ;;
test) ;;
*) usage ;;
esac
flavor="${1:-unit}"
[ $# = 0 ] || shift
case "$flavor" in
unit) id=com.rrgmc.ckkaraoke.trial ;;
queue) id=com.rrgmc.ckqueueremote.trial ;;
*) usage ;;
esac

cd "$(dirname "$0")"
on() { adb -s "$serial" "$@"; }

# Awake and unlocked, or nothing is drawn.
on shell "input keyevent KEYCODE_WAKEUP; wm dismiss-keyguard"

if [ "$what" = test ]; then
    F="$(tr '[:lower:]' '[:upper:]' <<<"${flavor:0:1}")${flavor:1}"
    arguments=()
    # The tests of the service talk to a small karaoke unit on this computer. An emulator reaches it as 10.0.2.2, and
    # on a phone they are skipped.
    if [ "$flavor" = unit ] && [[ "$serial" == emulator-* ]]; then
        unit="$(mktemp -d)"
        go build -o "$unit/fakeunit" ../../internal/cmd/fakeunit
        "$unit/fakeunit" -port 19510 &
        trap 'kill %1; rm -rf "$unit"' EXIT
        arguments=(-Pandroid.testInstrumentationRunnerArguments.fakeunit=10.0.2.2:19510)
    fi
    # Gradle takes every connected device without this.
    ANDROID_SERIAL="$serial" ./gradlew "connected${F}DebugAndroidTest" ${arguments[@]+"${arguments[@]}"} "$@"
    exit
fi

on install -r "app/build/outputs/apk/$flavor/debug/app-$flavor-debug.apk" >/dev/null
on shell "run-as $id rm -rf files/pictures"
on shell "am start -W -S -n $id/com.rrgmc.ckkaraoke.gallery.GalleryActivity --ez pictures true" >/dev/null
tries=0
until on shell "run-as $id ls files/pictures/done" >/dev/null 2>&1; do
    tries=$((tries + 1))
    if [ "$tries" -gt 180 ]; then
        echo "device.sh: the pictures were not finished in three minutes" >&2
        exit 1
    fi
    sleep 1
done
on exec-out "run-as $id tar -c -C files/pictures ." | tar -x -C "$folder"
rm -f "$folder/done"
echo "$(find "$folder" -name '*.png' | wc -l | tr -d ' ') pictures in $folder"
