#!/bin/sh
# install-menu.sh: añade copysse al menú de aplicaciones de este usuario,
# apuntando a los programas de esta carpeta (versión portable). No necesita
# root: todo va a ${XDG_DATA_HOME:-~/.local/share}. Lo quita
# uninstall-menu.sh. Si mueves la carpeta, vuelve a ejecutarlo.
#
# Pone:
#   applications/copysse.desktop               con Exec e Icon en rutas absolutas
#   icons/hicolor/<tamaño>/apps/copysse.png    16-512 px (y scalable/copysse.svg)
#   icons/hicolor/index.theme                  copia del sistema, si faltaba
# y actualiza, si están, la caché de iconos (gtk-update-icon-cache) y la de
# .desktop (update-desktop-database).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
data=${XDG_DATA_HOME:-$HOME/.local/share}
apps=$data/applications
theme=$data/icons/hicolor
src=$here/icons/hicolor
system_index=/usr/share/icons/hicolor/index.theme

# desktop_string TEXTO: TEXTO como valor de cadena de un .desktop (escapa \).
desktop_string() {
	printf '%s' "$1" | sed 's/\\/\\\\/g'
}

# desktop_exec RUTA: RUTA entre comillas como pide Exec= (escapa \ " ` $ y
# luego, como cadena, cada \: la especificación aplica las dos reglas).
desktop_exec() {
	desktop_string "\"$(printf '%s' "$1" | sed 's/[\\"`$]/\\&/g')\""
}

# sed_replacement TEXTO: TEXTO seguro como reemplazo de sed s|...|...|.
sed_replacement() {
	printf '%s' "$1" | sed 's/[\\|&]/\\&/g'
}

# install_icons: copia cada tamaño de icons/hicolor al tema del usuario.
install_icons() {
	for dir in "$src"/*/apps; do
		[ -d "$dir" ] || continue
		size=$(basename "$(dirname "$dir")")
		for icon in "$dir"/copysse.png "$dir"/copysse.svg; do
			[ -f "$icon" ] || continue
			mkdir -p "$theme/$size/apps"
			cp "$icon" "$theme/$size/apps/"
		done
	done
}

# refresh_caches: index.theme si falta y cachés de iconos y de .desktop. Si
# falta una herramienta o falla, el menú funciona igual (Icon= es absoluto).
refresh_caches() {
	if [ ! -f "$theme/index.theme" ] && [ -f "$system_index" ]; then
		cp "$system_index" "$theme/index.theme"
	fi
	if [ -f "$theme/index.theme" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; then
		gtk-update-icon-cache -q -f -t "$theme" || true
	fi
	if command -v update-desktop-database >/dev/null 2>&1; then
		update-desktop-database -q "$apps" || true
	fi
}

if [ ! -f "$src/256x256/apps/copysse.png" ]; then
	echo "falta $src/256x256/apps/copysse.png: descomprime el paquete completo" >&2
	exit 1
fi

mkdir -p "$apps" "$theme"
install_icons
exec_line="Exec=$(desktop_exec "$here/copysse-desktop")"
icon_line="Icon=$(desktop_string "$theme/256x256/apps/copysse.png")"
sed -e "s|^Exec=.*|$(sed_replacement "$exec_line")|" \
	-e "s|^Icon=.*|$(sed_replacement "$icon_line")|" \
	"$here/copysse.desktop" >"$apps/copysse.desktop"
chmod 0644 "$apps/copysse.desktop"
refresh_caches
echo "listo: $apps/copysse.desktop y los iconos en $theme (para quitarlo: $here/uninstall-menu.sh)"
