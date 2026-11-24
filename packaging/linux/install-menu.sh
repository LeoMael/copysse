#!/bin/sh
# install-menu.sh: añade copysse al menú de aplicaciones de este usuario,
# apuntando a los programas de esta carpeta (versión portable). Para
# quitarlo: borra los dos archivos que indica al terminar.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
icons="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/256x256/apps"

mkdir -p "$apps" "$icons"
cp "$here/copysse.png" "$icons/copysse.png"
sed "s|^Exec=.*|Exec=\"$here/copysse-desktop\"|" "$here/copysse.desktop" >"$apps/copysse.desktop"
echo "listo: $apps/copysse.desktop y $icons/copysse.png"
