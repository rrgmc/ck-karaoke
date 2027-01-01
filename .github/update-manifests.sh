#!/usr/bin/env bash
# Writes the manifests that tell installed apps about a release, one per
# application, into <dist-dir>. Run it from the repository root. Needs jq.
#
#   .github/update-manifests.sh <dist-dir> <version> <owner/repo> <tag> <prerelease>
#
# The format is update.json of github.com/RangelReale/personal-ai-rules. The
# apps read the files of the latest release; updates/updates.go has their names.
# Every download a manifest names must be in <dist-dir>, so a renamed build
# output fails the release. The iOS files are left out, because the iOS apps do
# not check.
set -euo pipefail

if [ $# -ne 5 ]; then
    echo "usage: $0 <dist-dir> <version> <owner/repo> <tag> <prerelease>" >&2
    exit 2
fi
dist=$1 version=$2 repo=$3 tag=$4 prerelease=$5
published=$(date -u +%Y-%m-%dT%H:%M:%SZ)

# The lines between this version's heading and the next one's.
notes=$(awk -v heading="## [$version]" '
    index($0, "## [") == 1 { inside = index($0, heading) == 1; next }
    inside { print }
' CHANGELOG.md)

sha256() {
    if command -v sha256sum > /dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1
}

# manifest <output> [<platform key> <file>]...
manifest() {
    local out=$1 assets='{}' key file sum size
    shift
    while [ $# -gt 0 ]; do
        key=$1 file=$2
        shift 2
        if [ ! -f "$dist/$file" ]; then
            echo "update-manifests: $dist/$file is missing" >&2
            exit 1
        fi
        sum=$(sha256 "$dist/$file")
        size=$(wc -c < "$dist/$file")
        assets=$(jq -n --argjson assets "$assets" --arg key "$key" --arg name "$file" \
            --arg url "https://github.com/$repo/releases/download/$tag/$file" \
            --arg sha256 "$sum" --argjson size "$size" \
            '$assets + {($key): {name: $name, url: $url, sha256: $sha256, size: $size}}')
    done
    jq -n --arg version "$version" --arg tag "$tag" --arg published "$published" \
        --argjson prerelease "$prerelease" --arg notes "$notes" \
        --arg url "https://github.com/$repo/releases/tag/$tag" --argjson assets "$assets" \
        '{schema: 1, version: $version, tag: $tag, published: $published, prerelease: $prerelease,
          notes: $notes, url: $url, assets: $assets}' > "$dist/$out"
}

manifest update.json \
    android "ck-karaoke-$version-android.apk" \
    windows-x86_64 "ck-karaoke-$version-windows-amd64-setup.exe" \
    macos-universal "ck-karaoke-$version-macos-universal.dmg" \
    linux-x86_64 "ck-karaoke-$version-linux-amd64.deb"

manifest update-ck-queue-remote.json \
    android "ck-queue-remote-$version-android.apk" \
    windows-x86_64 "ck-queue-remote-$version-windows-amd64-setup.exe" \
    macos-universal "ck-queue-remote-$version-macos-universal.dmg"

manifest update-ck-queue-manager.json \
    windows-x86_64 "ck-queue-manager-$version-windows-amd64-setup.exe" \
    macos-universal "ck-queue-manager-$version-macos-universal.dmg" \
    linux-x86_64 "ck-queue-manager-$version-linux-amd64.deb"
