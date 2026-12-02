#!/bin/sh
set -e

here="$(cd "$(dirname "$0")" && pwd)"
dylib="$here/libEvoraRedirect.dylib"

usage() {
    echo "usage: $0 <FortniteClient.app or binary> [-backend=http://127.0.0.1:443] [game arguments...]"
    exit 1
}

[ $# -ge 1 ] || usage
target="$1"
shift

if [ -d "$target" ]; then
    binary="$(find "$target/Contents/MacOS" -maxdepth 1 -type f -perm -u+x | head -n 1)"
else
    binary="$target"
fi
[ -n "$binary" ] && [ -x "$binary" ] || { echo "no executable found in $target"; exit 1; }

if [ ! -f "$dylib" ]; then
    make -C "$here"
fi

if codesign -dv "$binary" 2>&1 | grep -q "flags=.*runtime"; then
    echo "$binary uses the hardened runtime, which ignores injected libraries."
    echo "Run: $here/prepare.sh \"$target\""
    exit 1
fi

echo "Launching $(basename "$binary") with Evora redirect"
cd "$(dirname "$binary")"
DYLD_INSERT_LIBRARIES="$dylib" exec "$binary" \
    -epicapp=Fortnite -epicenv=Prod -epiclocale=en-us -epicportal -skippatchcheck "$@"
