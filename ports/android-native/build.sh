#!/usr/bin/env bash
# Builds the native Android apps.
#
#   ./ports/android-native/build.sh [debug|release|check] [unit|queue] [Gradle options...]
#
# "debug" is the default. "release" builds the small APKs, signed with the release key when CK_KEYSTORE_FILE is
# set; see README.md. "check" builds both kinds, and runs the unit tests and lint, as CI does.
# Gradle builds the Go core first, which needs Go and the NDK. `-Pstore` leaves out the check for updates, for an app
# store.
# "unit" is CK Karaoke and "queue" is CK Queue Remote. Without one of them, both are built.
set -euo pipefail
cd "$(dirname "$0")"

: "${JAVA_HOME:?set JAVA_HOME to a JDK 17 or 21, see ports/android-native/README.md}"

kind=debug
case "${1:-}" in
debug | release | check)
    kind=$1
    shift
    ;;
esac
flavors="unit queue"
case "${1:-}" in
unit | queue)
    flavors=$1
    shift
    ;;
esac

tasks=()
outs=()
for f in $flavors; do
    F="$(tr '[:lower:]' '[:upper:]' <<<"${f:0:1}")${f:1}"
    if [ "$kind" != release ]; then
        tasks+=("assemble${F}Debug")
        outs+=("apk/$f/debug/app-$f-debug.apk")
    fi
    if [ "$kind" != debug ]; then
        tasks+=("assemble${F}Release")
        outs+=("apk/$f/release/app-$f-release.apk")
    fi
    if [ "$kind" = check ]; then
        tasks+=("test${F}DebugUnitTest" "lint${F}Debug" "lint${F}Release" "compile${F}DebugAndroidTestKotlin")
    fi
done

./gradlew "${tasks[@]}" "$@"

# CK Queue Remote keeps no session, so it asks for nothing that a service needs.
if [ "$kind" = check ] && [[ " $flavors " == *" queue "* ]]; then
    aapt2="$(printf '%s\n' "${ANDROID_HOME:?set ANDROID_HOME to the Android SDK}"/build-tools/*/aapt2 | sort -V | tail -1)"
    permissions="$("$aapt2" dump permissions app/build/outputs/apk/queue/release/app-queue-release.apk)"
    if grep -E 'FOREGROUND_SERVICE|POST_NOTIFICATIONS|CHANGE_WIFI_MULTICAST_STATE' <<<"$permissions"; then
        echo "build.sh: CK Queue Remote asks for a permission of CK Karaoke's service" >&2
        exit 1
    fi
fi

echo
for out in "${outs[@]}"; do
    echo "output: ports/android-native/app/build/outputs/$out"
done
