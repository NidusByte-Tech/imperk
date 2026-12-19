#!/bin/sh
# Installs Imperk for the current user, with its icon and a menu entry.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
bin="$HOME/.local/bin"
data="${XDG_DATA_HOME:-$HOME/.local/share}"
apps="$data/applications"
icons="$data/icons/hicolor/512x512/apps"

mkdir -p "$bin" "$apps" "$icons"
install -m 755 "$here/imperk" "$bin/imperk"
install -m 644 "$here/imperk.png" "$icons/imperk.png"
sed "s|^Exec=.*|Exec=$bin/imperk|" "$here/imperk.desktop" > "$apps/imperk.desktop"
chmod 644 "$apps/imperk.desktop"
# Imperk was called PC Closer; remove the old menu entry, icon, and program.
rm -f "$apps/pc-closer.desktop" "$icons/pc-closer.png" "$bin/pc-closer"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$apps" || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -q "$data/icons/hicolor" || true
echo "Imperk is installed. Open it from your applications menu."
