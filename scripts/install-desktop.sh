#!/usr/bin/env sh
# Install GoPad .desktop and icon to ~/.local so the app appears in the menu with the correct icon.
set -e
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/build/bin/GoPad"
ICON="$ROOT/build/bin/GoPad.png"
DESKTOP="$ROOT/build/bin/GoPad.desktop"

if [ ! -f "$BIN" ] || [ ! -f "$ICON" ] || [ ! -f "$DESKTOP" ]; then
  echo "Run ./scripts/build-with-icon.sh first."
  exit 1
fi

APPS="$HOME/.local/share/applications"
ICONS="$HOME/.local/share/icons/hicolor/256x256/apps"
mkdir -p "$APPS" "$ICONS"

cp "$ICON" "$ICONS/GoPad.png"
# Use Icon=GoPad so the menu uses the icon from the theme (we just installed it)
cat > "$APPS/GoPad.desktop" << DESKTOP
[Desktop Entry]
Type=Application
Name=GoPad
Comment=Turn a USB Numpad into a macro pad
Exec=$BIN
Icon=GoPad
Categories=Utility;
DESKTOP

if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -f -t "$HOME/.local/share/icons/hicolor" 2>/dev/null || true
fi

echo "Installed: $APPS/GoPad.desktop and $ICONS/GoPad.png"
echo "GoPad should now appear in your app menu with the correct icon. Log out and back in (or reboot) if the icon does not update."
