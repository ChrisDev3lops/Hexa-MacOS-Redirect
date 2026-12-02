#!/bin/sh
set -e

here="$(cd "$(dirname "$0")" && pwd)"

[ $# -eq 1 ] || { echo "usage: $0 <Fortnite build folder or .app>"; exit 1; }
target="$1"
[ -e "$target" ] || { echo "$target does not exist"; exit 1; }

echo "This clears the macOS download flag from your Fortnite build and ad-hoc"
echo "signs its libraries so they load. Use it on your own copy of the build."
printf "Continue? [y/N] "
read -r answer
[ "$answer" = "y" ] || [ "$answer" = "Y" ] || exit 1

echo "Clearing quarantine from $target"
xattr -dr com.apple.quarantine "$target" 2>/dev/null || true

echo "Signing libraries"
find "$target" -type f \( -name '*.dylib' -o -name '*.so' \) -print0 2>/dev/null |
    while IFS= read -r -d '' library; do
        codesign --force --sign - "$library" 2>/dev/null || true
    done

if [ -d "$target" ] && printf '%s' "$target" | grep -q '\.app$'; then
    codesign --force --deep --sign - --entitlements "$here/entitlements.plist" "$target" 2>/dev/null || true
fi

echo "Done. Start the game from the Evora launcher, or with:"
echo "  $here/launch.sh \"$target\""
