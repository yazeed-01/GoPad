#!/usr/bin/env sh
# Build GoPad with app icon: copies appicon.png into build/, runs wails build, then (on Linux) adds GoPad.png + .desktop next to the binary.
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

# 1. Ensure build/ has the icon for Wails
go run ./scripts/sync-icon.go

# 2. Build
wails build "$@"
BIN="$ROOT/build/bin/GoPad"

# 3. On Linux, add icon and .desktop next to the binary
if [ -f "$BIN" ] && [ -f "build/appicon.png" ]; then
  BINDIR="$(dirname "$BIN")"
  cp build/appicon.png "$BINDIR/GoPad.png"
  cat > "$BINDIR/GoPad.desktop" << DESKTOP
[Desktop Entry]
Type=Application
Name=GoPad
Comment=Turn a USB Numpad into a macro pad
Exec=$BIN
Icon=$BINDIR/GoPad.png
Categories=Utility;
DESKTOP
  echo "Created $BINDIR/GoPad.png and GoPad.desktop"
fi
