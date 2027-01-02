#!/usr/bin/env bash
# Builds the Go core as a C library for one target.
#
#   ports/native/build.sh <target> <file> [build tags]
#   ports/native/build.sh --check <target> <file> [build tags]   # builds nothing, and fails if it would
#
# The target is ios, ios-simulator, macos or android. The first three give a static library and android a shared
# one. It does nothing when <file> is already built from the same sources, by what <file>.stamp says.
#
# For Apple it takes the Xcode of DEVELOPER_DIR, and for Android the NDK of ANDROID_NDK_HOME. ports/apple/core.sh
# and the Gradle build of ports/android-native call it.
set -euo pipefail
check=0
if [ "${1:-}" = --check ]; then check=1; shift; fi
target=${1:?usage: build.sh <target> <file> [build tags]}
file=${2:?usage: build.sh <target> <file> [build tags]}
tags=${3:-}
mkdir -p "$(dirname "$file")"
file="$(cd "$(dirname "$file")" && pwd)/$(basename "$file")"
cd "$(dirname "$0")/../.."

# An IDE that was opened from the desktop does not have the shell's path.
command -v go > /dev/null || PATH="$PATH:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin"

# The oldest systems of the apps. ports/apple/project.yml, ports/apple/Core/Package.swift and
# ports/android-native/app/build.gradle.kts say the same.
MIN_IOS=17.0
MIN_MACOS=14.0
MIN_ANDROID=26

export CGO_ENABLED=1
mode=c-archive
ldflags='-s -w'
archs=(arm64)
case "$target" in
    ios) export GOOS=ios; sdk=iphoneos ;;
    ios-simulator) export GOOS=ios; sdk=iphonesimulator ;;
    macos) export GOOS=darwin; sdk=macosx; archs=(arm64 amd64) ;;
    android)
        export GOOS=android
        mode=c-shared
        # Android 15 and newer can have memory pages of 16 KB. The name is what the library is loaded by.
        ldflags="$ldflags -extldflags '-Wl,-z,max-page-size=16384 -Wl,-soname,$(basename "$file")'"
        : "${ANDROID_NDK_HOME:?set ANDROID_NDK_HOME to the folder of the NDK}"
        ;;
    *) echo "unknown target: $target" >&2; exit 2 ;;
esac

# compiler <arch>: the C compiler with the system and its oldest version.
compiler() {
    if [ "$target" = android ]; then
        local host
        for host in "$ANDROID_NDK_HOME"/toolchains/llvm/prebuilt/*/; do
            echo "${host}bin/aarch64-linux-android$MIN_ANDROID-clang"
            return
        done
    fi
    local arch=${1/amd64/x86_64} triple
    case "$target" in
        ios) triple="$arch-apple-ios$MIN_IOS" ;;
        ios-simulator) triple="$arch-apple-ios$MIN_IOS-simulator" ;;
        macos) triple="$arch-apple-macos$MIN_MACOS" ;;
    esac
    echo "$(xcrun --sdk "$sdk" -f clang) -target $triple -isysroot $(xcrun --sdk "$sdk" --show-sdk-path)"
}

# Everything that decides the result: the sources of this module, the versions of the other ones, and the tools.
stamp() {
    local arch
    echo "$target $mode $ldflags $tags $(go version)"
    cat ports/native/build.sh go.mod go.sum
    for arch in "${archs[@]}"; do
        compiler "$arch"
        GOARCH=$arch go list -deps -tags "$tags" -f '{{if .Module}}{{if .Module.Main}}{{$dir := .Dir}}
            {{- range .GoFiles}}{{$dir}}/{{.}}{{"\n"}}{{end}}{{range .CgoFiles}}{{$dir}}/{{.}}{{"\n"}}{{end}}
            {{- range .EmbedFiles}}{{$dir}}/{{.}}{{"\n"}}{{end}}{{end}}{{end}}' ./ports/native
    done | sort -u | while read -r source; do
        if [ -f "$source" ]; then echo "${source#"$PWD"/}"; cat "$source"; else echo "$source"; fi
    done
    cat ports/native/include/*
}
new="$(stamp | shasum -a 256 | cut -d ' ' -f 1)"
if [ -f "$file" ] && [ "$(cat "$file.stamp" 2> /dev/null)" = "$new" ]; then
    [ "$check" = 1 ] || echo "the core for $target is up to date"
    exit 0
fi
[ "$check" = 0 ] || exit 1
rm -f "$file" "$file.stamp"

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
for arch in "${archs[@]}"; do
    echo "building the core for $target ($arch)"
    CC="$(compiler "$arch")" GOARCH=$arch \
        go build -buildmode="$mode" -trimpath -tags "$tags" -ldflags="$ldflags" -o "$work/$arch/core" ./ports/native
done
if [ "${#archs[@]}" -gt 1 ]; then
    xcrun lipo -create "$work"/*/core -output "$file"
else
    mv "$work/${archs[0]}/core" "$file"
fi
echo "$new" > "$file.stamp"
