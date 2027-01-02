# Sourced by the other scripts: . simulator.sh <name>
#
# Starts the simulator of that name, and sets id to its ID and was_off to 1 if it was off.

# The ID is what is in brackets before the state, because a name can hold brackets of its own.
line="$(xcrun simctl list devices available | grep -F "    $1 (" | head -1 || true)"
id="$(sed -nE 's/.*\(([0-9A-F-]{36})\) \(.*/\1/p' <<< "$line")"
if [ -z "$id" ]; then
    echo "no simulator called $1; see xcrun simctl list devices available" >&2
    exit 1
fi
was_off=1
[[ "$line" != *"(Booted)"* ]] || was_off=0
echo "starting $1"
# The first start of a new simulator takes minutes, because it moves its data first. This shows how far it is.
xcrun simctl bootstatus "$id" -b | awk '/^\t/ && $0 != last { print; fflush(); last = $0 }'
