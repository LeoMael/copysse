#!/usr/bin/env bash
# make-icons.sh: regenera los iconos de la app a partir de
# packaging/icon/copysse.svg. Lo usa `make icons`; el resultado se versiona
# (en CI no hay Inkscape ni ImageMagick):
#   desktop/build/appicon.png         1024x1024 (Wails: .app de macOS y ventana)
#   desktop/build/windows/icon.ico    16-256 (exe e instalador de Windows)
#   packaging/icon/copysse-256.png    Linux (.desktop, AppImage, deb, rpm)
# Necesita inkscape (o rsvg-convert) y ImageMagick (magick o convert).
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

SVG="$PACKAGING/icon/copysse.svg"

# render SIZE DESTINO: SVG -> PNG cuadrado del tamaño pedido.
render() {
	if command -v inkscape >/dev/null 2>&1; then
		inkscape "$SVG" -o "$2" -w "$1" -h "$1" 2>/dev/null
	elif command -v rsvg-convert >/dev/null 2>&1; then
		rsvg-convert -w "$1" -h "$1" -o "$2" "$SVG"
	else
		die "hace falta inkscape o rsvg-convert"
	fi
}

# magick_cmd: ImageMagick 7 (magick) o 6 (convert).
magick_cmd() {
	if command -v magick >/dev/null 2>&1; then
		echo magick
	elif command -v convert >/dev/null 2>&1; then
		echo convert
	else
		die "hace falta ImageMagick (magick o convert)"
	fi
}

# make_ico DESTINO: .ico con varios tamaños a partir del PNG grande.
make_ico() {
	"$(magick_cmd)" "$ROOT/desktop/build/appicon.png" \
		-define icon:auto-resize=256,128,64,48,32,24,16 "$1"
}

main() {
	need_file "$SVG" "es la fuente del icono"
	render 1024 "$ROOT/desktop/build/appicon.png"
	render 256 "$PACKAGING/icon/copysse-256.png"
	make_ico "$ROOT/desktop/build/windows/icon.ico"
	log "iconos regenerados desde ${SVG#"$ROOT"/}"
}

main "$@"
