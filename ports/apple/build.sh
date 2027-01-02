#!/usr/bin/env bash
# Generates the Xcode project of the native apps and compiles CK Karaoke and CK Queue Remote, for iOS and macOS.
#
#   ports/apple/build.sh                  # the simulator and the Mac, debug
#   ports/apple/build.sh --device         # ...and the device, unsigned
#   ports/apple/build.sh --sim-only       # the simulator alone; --device-only and --mac-only likewise
#   ports/apple/build.sh --release        # release builds
#   ports/apple/build.sh --no-app         # stop at the project
#
# Nothing here signs with a certificate. Xcode signs when somebody presses Run on a device, with the team in
# Local.xcconfig or in the environment variable CK_DEVELOPMENT_TEAM; see README.md.
#
# It needs Xcode with the iOS platform, and `brew install xcodegen`.
set -euo pipefail
cd "$(dirname "$0")/../.."

PORT=ports/apple
slices=(sim mac)
configuration=Debug
app=1
for arg in "$@"; do
    case "$arg" in
        --device) slices=(sim device mac) ;;
        --device-only) slices=(device) ;;
        --sim-only) slices=(sim) ;;
        --mac-only) slices=(mac) ;;
        --release) configuration=Release ;;
        --no-app) app=0 ;;
        *) echo "unknown argument: $arg" >&2; exit 2 ;;
    esac
done

# xcode-select often names the Command Line Tools, which have no xcodebuild.
XCODE="${XCODE:-/Applications/Xcode.app}"
export DEVELOPER_DIR="${DEVELOPER_DIR:-$XCODE/Contents/Developer}"
if [ ! -d "$DEVELOPER_DIR" ]; then
    echo "no Xcode at $DEVELOPER_DIR; set XCODE to its path" >&2
    exit 1
fi
XCODEGEN="${XCODEGEN:-$(command -v xcodegen || true)}"
: "${XCODEGEN:?no xcodegen found; run brew install xcodegen, or set XCODEGEN}"

# The Go core goes here: a script core.sh that builds ports/native for the slices above, for iOS 17.0 and macOS
# 14.0, into $PORT/Frameworks. project.yml says where the apps link it.

echo "generating the Xcode project"
# The build number is the Android version code, as in ports/ios.
CK_VERSION=$(tr -d '[:space:]' < version/VERSION)
CK_VERSION=${CK_VERSION%%-*}
IFS=. read -r major minor patch <<< "$CK_VERSION"
CK_BUILD=$(( major * 10000 + minor * 100 + patch ))
export CK_VERSION CK_BUILD
(cd "$PORT" && "$XCODEGEN" generate --quiet)
[ "$app" = 1 ] || exit 0

mkdir -p "$PORT/build"

# compile <scheme> <destination> [setting...]
compile() {
    local scheme=$1 destination=$2 log="$PORT/build/$1.log"
    shift 2
    echo "compiling $scheme for $destination ($configuration)"
    if ! xcodebuild -project "$PORT/CKNative.xcodeproj" -scheme "$scheme" -configuration "$configuration" \
            -destination "$destination" -derivedDataPath "$PORT/build/dd" "$@" build > "$log" 2>&1; then
        grep -E 'error:' "$log" >&2 || tail -30 "$log" >&2
        echo "the whole output is in $log" >&2
        exit 1
    fi
}

for slice in "${slices[@]}"; do
    case "$slice" in
        sim)
            compile CKKaraoke 'generic/platform=iOS Simulator'
            compile CKQueueRemote 'generic/platform=iOS Simulator'
            ;;
        device)
            compile CKKaraoke 'generic/platform=iOS' CODE_SIGNING_ALLOWED=NO
            compile CKQueueRemote 'generic/platform=iOS' CODE_SIGNING_ALLOWED=NO
            ;;
        mac)
            # A debug build is for this Mac alone, which halves its time.
            mac='platform=macOS'
            [ "$configuration" = Debug ] || mac='generic/platform=macOS'
            compile CKKaraokeMac "$mac"
            compile CKQueueRemoteMac "$mac"
            ;;
    esac
done
echo "the apps are in $PORT/build/dd/Build/Products"
