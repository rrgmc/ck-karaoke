#!/usr/bin/env bash
# Prints the two brochures to PDF with Google Chrome, on a Mac.
set -euo pipefail
cd "$(dirname "$0")"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
profile=$(mktemp -d)
trap 'rm -rf "$profile"' EXIT
for name in commercial-brochure technical-brochure; do
    "$CHROME" --headless --disable-gpu --user-data-dir="$profile" --no-first-run \
        --no-pdf-header-footer --print-to-pdf="$PWD/$name.pdf" "file://$PWD/$name.html" 2>/dev/null
done
