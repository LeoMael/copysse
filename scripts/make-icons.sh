#!/usr/bin/env bash
# make-icons.sh: regenera todos los iconos de la app a partir de los SVG de
# packaging/icon/. Lo usa `make icons`; el resultado se versiona (en CI no
# hay Inkscape):
#   desktop/build/appicon.png             1024 px (Wails: .icns del .app de macOS)
#   desktop/build/windows/icon.ico        16-256, PNG dentro (exe, ventana e instalador)
#   desktop/build/linux/icon.png          256 px (icono de la ventana en Linux, go:embed)
#   packaging/icon/hicolor/NxN/apps/copysse.png   16-512 (.desktop, AppImage, deb, rpm)
#   desktop/frontend/public/favicon.svg   favicon del frontend
# Fuentes: copysse.svg (icono de app) y copysse-16.svg (el mismo logo
# dibujado a mano para 16 px, que es el que se usa a ese tamaño). La salida
# es reproducible: mismas fuentes, mismos bytes.
# Necesita inkscape (o rsvg-convert); el .ico se arma aquí, sin ImageMagick.
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

ICON_DIR="$PACKAGING/icon"
SVG="$ICON_DIR/copysse.svg"
SVG_16="$ICON_DIR/copysse-16.svg"
HICOLOR_SIZES=(16 24 32 48 64 128 256 512)
ICO_SIZES=(16 24 32 48 64 128 256)
TMP_DIR=""

# source_for SIZE: el SVG que se usa para ese tamaño.
source_for() {
	if (($1 == 16)); then
		printf '%s\n' "$SVG_16"
	else
		printf '%s\n' "$SVG"
	fi
}

# render SIZE DESTINO: SVG -> PNG RGBA cuadrado del tamaño pedido.
render() {
	local src
	src=$(source_for "$1")
	mkdir -p "$(dirname "$2")"
	if command -v inkscape >/dev/null 2>&1; then
		inkscape "$src" -o "$2" -w "$1" -h "$1" 2>/dev/null
	elif command -v rsvg-convert >/dev/null 2>&1; then
		rsvg-convert -w "$1" -h "$1" -o "$2" "$src"
	else
		die "hace falta inkscape o rsvg-convert"
	fi
}

# Escritura binaria little-endian (formato ICO).
put_byte() { printf '%b' "\\0$(printf '%03o' "$1")"; }
put_le16() {
	put_byte $(($1 & 255))
	put_byte $((($1 >> 8) & 255))
}
put_le32() {
	put_le16 $(($1 & 65535))
	put_le16 $((($1 >> 16) & 65535))
}

# make_ico DESTINO PNG...: .ico con un PNG por tamaño (Windows Vista o
# posterior; ocupa mucho menos que los mapas de bits). Cada PNG se llama
# <tamaño>.png.
make_ico() {
	local dest=$1 png size bytes
	shift
	local offset=$((6 + 16 * $#))
	{
		put_le16 0
		put_le16 1
		put_le16 $#
		for png in "$@"; do
			size=$(basename "$png" .png)
			bytes=$(wc -c <"$png")
			put_byte $((size % 256)) # 0 = 256
			put_byte $((size % 256))
			put_byte 0 # sin paleta
			put_byte 0
			put_le16 1  # planos
			put_le16 32 # bits por píxel
			put_le32 "$bytes"
			put_le32 "$offset"
			offset=$((offset + bytes))
		done
		cat "$@"
	} >"$dest"
}

main() {
	need_file "$SVG" "es la fuente del icono"
	need_file "$SVG_16" "es la fuente del icono a 16 px"
	local size pngs=()
	TMP_DIR=$(mktemp -d)
	trap 'rm -rf "$TMP_DIR"' EXIT

	render 1024 "$ROOT/desktop/build/appicon.png"
	render 256 "$ROOT/desktop/build/linux/icon.png"
	rm -rf "$ICON_DIR/hicolor"
	for size in "${HICOLOR_SIZES[@]}"; do
		render "$size" "$ICON_DIR/hicolor/${size}x$size/apps/copysse.png"
	done
	for size in "${ICO_SIZES[@]}"; do
		render "$size" "$TMP_DIR/$size.png"
		pngs+=("$TMP_DIR/$size.png")
	done
	make_ico "$ROOT/desktop/build/windows/icon.ico" "${pngs[@]}"
	mkdir -p "$ROOT/desktop/frontend/public"
	cp "$SVG" "$ROOT/desktop/frontend/public/favicon.svg"
	log "iconos regenerados desde ${ICON_DIR#"$ROOT"/}"
}

main "$@"
