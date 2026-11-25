#!/usr/bin/env bash
# package-macos.sh: empaqueta la app de escritorio para macOS (solo corre en
# macOS: Wails no compila para darwin desde Linux; lo hace CI). Parte de
# `make desktop-macos` (copysse.app universal y la CLI por arquitectura) y
# deja en dist/desktop/:
#   copysse-<versión>-macos-universal.zip   copysse.app (ditto)
#   copysse-<versión>-macos-universal.dmg   copysse.app + enlace a Aplicaciones
# El .app lleva la licencia en Contents/Resources/LICENSE.
# Sin firma de Apple ni notarización: solo firma ad hoc (la exige arm64).
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

PKG_VERSION=$(pkg_version "$VERSION")
APP="$BIN_DIR/copysse.app"
MAC_WORK="$WORK_DIR/macos"

# check_inputs: macOS y lo que compila make desktop-macos.
check_inputs() {
	[[ $(uname -s) == Darwin ]] || die "package-macos solo funciona en macOS"
	[[ -d $APP ]] || die "falta $APP (make desktop-macos)"
	need_file "$BIN_DIR/copysse-darwin-amd64" "make desktop-macos"
	need_file "$BIN_DIR/copysse-darwin-arm64" "make desktop-macos"
}

# add_cli: la CLI universal junto al ejecutable de la app (la busca ahí).
add_cli() {
	lipo -create -output "$APP/Contents/MacOS/copysse" \
		"$BIN_DIR/copysse-darwin-amd64" "$BIN_DIR/copysse-darwin-arm64"
	chmod 0755 "$APP/Contents/MacOS/copysse"
}

# add_license: LICENSE en Contents/Resources (va en el zip y en el dmg).
add_license() {
	install -m 0644 "$ROOT/LICENSE" "$APP/Contents/Resources/LICENSE"
}

# sign_adhoc: firma ad hoc del paquete entero tras añadir la CLI.
sign_adhoc() {
	codesign --force --deep --sign - "$APP"
}

# build_zip: ditto conserva permisos, enlaces y atributos del .app.
build_zip() {
	local out="$OUT_DIR/copysse-$PKG_VERSION-macos-universal.zip"
	ditto -c -k --keepParent "$APP" "$out"
	log "zip: $(basename "$out")"
}

# build_dmg: imagen comprimida con el .app y un enlace a /Applications.
build_dmg() {
	local stage="$MAC_WORK/dmg" out="$OUT_DIR/copysse-$PKG_VERSION-macos-universal.dmg"
	fresh_dir "$stage"
	cp -R "$APP" "$stage/"
	ln -s /Applications "$stage/Applications"
	hdiutil create -quiet -volname copysse -srcfolder "$stage" -ov -format UDZO "$out"
	log "dmg: $(basename "$out")"
}

main() {
	check_inputs
	mkdir -p "$OUT_DIR"
	rm -f "$OUT_DIR"/copysse-*-macos-universal.*
	log "versión de paquete: $PKG_VERSION (git: $VERSION)"
	add_cli
	add_license
	sign_adhoc
	build_zip
	build_dmg
	write_sums
}

main "$@"
