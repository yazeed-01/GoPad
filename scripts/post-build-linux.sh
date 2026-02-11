#!/usr/bin/env sh
# Copy app icon next to the binary and create a .desktop file so the app shows our icon on Linux.
set -e
BIN="$1"
if [ -z "$BIN" ] || [ ! -f "$BIN" ]; then
  exit 0
fi
# Project root is 3 levels up from build/bin/GoPad (works regardless of hook cwd)
ROOT="$(dirname "$(dirname "$(dirname "$BIN")")")"
cd "$ROOT" || exit 0
BINDIR="$(dirname "$BIN")"
ICON_SRC="build/appicon.png"
if [ -f "$ICON_SRC" ]; then
  cp "$ICON_SRC" "$BINDIR/GoPad.png"
fi
cat > "$BINDIR/GoPad.desktop" << DESKTOP
[Desktop Entry]
Type=Application
Name=GoPad
Comment=Turn a USB Numpad into a macro pad
Exec=$BIN
Icon=$BINDIR/GoPad.png
Categories=Utility;
DESKTOP
