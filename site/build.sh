#!/usr/bin/env bash
# Assembles the project page into a directory: the files here, plus the
# screenshots and icons that live elsewhere in the repository.
#
#   ./site/build.sh [OUTPUT]     # default: dist/site
set -euo pipefail

cd "$(dirname "$0")/.."
out=${1:-dist/site}

mkdir -p "$out/pt-br" "$out/screenshots"
cp site/index.html site/style.css site/site.js "$out/"
cp site/pt-br/index.html "$out/pt-br/"
cp docs/screenshots/*.png "$out/screenshots/"
cp assets/icon/icon.svg webui/static/icon-180.png "$out/"
cp ports/android/play/feature-graphic.png "$out/social.png"
echo "built $out"
