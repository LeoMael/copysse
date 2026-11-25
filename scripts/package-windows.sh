#!/usr/bin/env bash
# package-windows.sh: compila y empaqueta la app de escritorio para
# Windows amd64. Deja en dist/desktop/:
#   copysse-<versión>-windows-amd64.zip         portable (los dos .exe + README y LICENSE)
#   copysse-<versión>-windows-amd64-setup.exe   instalador NSIS (si hay makensis)
# Lo usa `make package-windows`, en Linux (compilación cruzada) o en Windows
# (CI). A diferencia de package-linux.sh, compila él mismo (make
# desktop-windows) porque antes tiene que decidir si hay makensis: nativo o,
# en Linux, el contenedor de scripts/makensis.sh. COPYSSE_NSIS=0 lo salta.
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

PKG_VERSION=$(pkg_version "$VERSION")
WIN_WORK="$WORK_DIR/windows"
INSTALLER_DIR="$ROOT/desktop/build/windows/installer"

# Carpeta del makensis del contenedor ("" = makensis nativo o ninguno).
NSIS_SHIM_DIR=""

# want_installer: 0 si hay con qué crear el instalador NSIS.
want_installer() {
	[[ ${COPYSSE_NSIS:-1} != 0 ]] || return 1
	command -v makensis >/dev/null 2>&1 && return 0
	NSIS_SHIM_DIR=$("$ROOT/scripts/makensis.sh") || return 1
}

# write_version_nsh: versión X.Y.Z del instalador (la lee project.nsi).
write_version_nsh() {
	printf '!define INFO_PRODUCTVERSION "%s"\n' "$(numeric_version "$VERSION")" \
		>"$INSTALLER_DIR/version.nsh"
}

# build: make desktop-windows, con -nsis y el makensis del contenedor en el
# PATH si toca.
build() {
	local nsis=""
	rm -f "$BIN_DIR"/*-installer.exe
	if want_installer; then
		nsis=-nsis
		write_version_nsh
	else
		warn "sin makensis: solo el zip portable (el instalador se crea en CI)"
	fi
	PATH="${NSIS_SHIM_DIR:+$NSIS_SHIM_DIR:}$PATH" \
		"${MAKE:-make}" -C "$ROOT" --no-print-directory desktop-windows NSIS="$nsis"
}

# zip_dir DIR ZIP: zip, 7z o PowerShell (lo que haya; en Windows no hay zip).
zip_dir() {
	local parent name
	parent=$(dirname "$1")
	name=$(basename "$1")
	if command -v zip >/dev/null 2>&1; then
		(cd "$parent" && zip -qr -X "$2" "$name")
	elif command -v 7z >/dev/null 2>&1; then
		(cd "$parent" && 7z a -tzip -bd "$2" "$name" >/dev/null)
	else
		powershell -NoProfile -Command \
			"Compress-Archive -Path '$(cygpath -w "$1")' -DestinationPath '$(cygpath -w "$2")'"
	fi
}

# build_zip: carpeta portable con copysse-desktop.exe, copysse.exe, README y
# LICENSE (los .txt con CRLF).
build_zip() {
	local name="copysse-$PKG_VERSION-windows-amd64"
	local dir="$WIN_WORK/$name"
	fresh_dir "$dir"
	cp "$BIN_DIR/copysse-desktop.exe" "$BIN_DIR/copysse.exe" "$dir/"
	cat "$PACKAGING/README-portable.txt" "$PACKAGING/windows/README-extra.txt" |
		sed 's/$/\r/' >"$dir/README.txt"
	sed 's/$/\r/' "$ROOT/LICENSE" >"$dir/LICENSE.txt"
	zip_dir "$dir" "$OUT_DIR/$name.zip"
	log "portable: $name.zip"
}

# copy_installer: el instalador de Wails (bin/copysse-amd64-installer.exe)
# con el nombre de la versión.
copy_installer() {
	local src="$BIN_DIR/copysse-amd64-installer.exe"
	[[ -f $src ]] || return 0
	cp "$src" "$OUT_DIR/copysse-$PKG_VERSION-windows-amd64-setup.exe"
	log "instalador: copysse-$PKG_VERSION-windows-amd64-setup.exe"
}

main() {
	mkdir -p "$OUT_DIR"
	rm -f "$OUT_DIR"/copysse-*-windows-amd64.zip "$OUT_DIR"/copysse-*-windows-amd64-setup.exe
	log "versión de paquete: $PKG_VERSION (git: $VERSION)"
	build
	need_file "$BIN_DIR/copysse-desktop.exe" "falló make desktop-windows"
	need_file "$BIN_DIR/copysse.exe" "falló make desktop-windows"
	build_zip
	copy_installer
	write_sums
}

main "$@"
