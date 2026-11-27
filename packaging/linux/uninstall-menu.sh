#!/bin/sh
# uninstall-menu.sh: quita del menú de este usuario lo que puso
# install-menu.sh (el .desktop y los iconos de copysse en
# ${XDG_DATA_HOME:-~/.local/share}). No toca los programas de esta carpeta.
# index.theme y la caché de iconos del tema (y mimeinfo.cache de
# applications/) se borran solo si ya no queda ningún otro icono (o .desktop);
# si quedan, se actualizan las cachés.
set -eu

data=${XDG_DATA_HOME:-$HOME/.local/share}
apps=$data/applications
theme=$data/icons/hicolor

# remove_icons: borra copysse.png/svg de cada tamaño y las carpetas vacías.
remove_icons() {
	for icon in "$theme"/*/apps/copysse.png "$theme"/*/apps/copysse.svg; do
		[ -f "$icon" ] || continue
		rm -f "$icon"
		rmdir "$(dirname "$icon")" 2>/dev/null || true
		rmdir "$(dirname "$(dirname "$icon")")" 2>/dev/null || true
	done
}

# theme_has_other_icons: si en el tema queda algo además de index.theme y la caché.
theme_has_other_icons() {
	[ -n "$(find "$theme" -type f ! -name index.theme ! -name icon-theme.cache 2>/dev/null | head -n 1)" ]
}

# refresh_caches: limpia o actualiza la caché de iconos y la de .desktop.
refresh_caches() {
	if [ -d "$theme" ]; then
		if theme_has_other_icons; then
			if [ -f "$theme/index.theme" ] && command -v gtk-update-icon-cache >/dev/null 2>&1; then
				gtk-update-icon-cache -q -f -t "$theme" || true
			fi
		else
			rm -f "$theme/index.theme" "$theme/icon-theme.cache"
			rmdir "$theme" 2>/dev/null || true
		fi
	fi
	if [ -n "$(find "$apps" -name '*.desktop' 2>/dev/null | head -n 1)" ]; then
		if command -v update-desktop-database >/dev/null 2>&1; then
			update-desktop-database -q "$apps" || true
		fi
	else
		rm -f "$apps/mimeinfo.cache"
	fi
}

rm -f "$apps/copysse.desktop"
remove_icons
refresh_caches
echo "quitado: $apps/copysse.desktop y los iconos de copysse en $theme"
