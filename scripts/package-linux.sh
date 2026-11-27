#!/usr/bin/env bash
# package-linux.sh: empaqueta la app de escritorio para Linux amd64 a partir
# de desktop/build/bin (copysse-desktop y copysse; los compila
# `make desktop-build`). Deja en dist/desktop/:
#   copysse-<versión>-linux-amd64.tar.gz   portable
#   copysse-<versión>-x86_64.AppImage      AppImage (usa WebKitGTK del sistema)
#   copysse_<versión>_amd64.deb / copysse-<versión>-1.x86_64.rpm  (nfpm)
# Lo usa `make package-linux`. Herramientas: mksquashfs (squashfs-tools); el
# runtime de AppImage y nfpm se descargan a la caché con versión fija.
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

# Runtime de AppImage (type2-runtime, estático: no necesita libfuse2).
APPIMAGE_RUNTIME_TAG=20251108
APPIMAGE_RUNTIME_SHA256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d
APPIMAGE_RUNTIME_URL="https://github.com/AppImage/type2-runtime/releases/download/$APPIMAGE_RUNTIME_TAG/runtime-x86_64"
NFPM_MODULE=github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.48.0

PKG_VERSION=$(pkg_version "$VERSION")
LINUX_WORK="$WORK_DIR/linux"
HICOLOR="$PACKAGING/icon/hicolor"
ICON_256="$HICOLOR/256x256/apps/copysse.png"
ICON_SVG="$PACKAGING/icon/copysse.svg"

# check_inputs: binarios compilados y archivos de empaquetado presentes.
check_inputs() {
	need_file "$BIN_DIR/copysse-desktop" "make desktop-build"
	need_file "$BIN_DIR/copysse" "make desktop-build"
	need_file "$PACKAGING/linux/copysse.desktop"
	need_file "$PACKAGING/linux/install-menu.sh"
	need_file "$PACKAGING/linux/uninstall-menu.sh"
	need_file "$ICON_256" "make icons"
	need_file "$ROOT/LICENSE" "es la licencia"
}

# clean_previous: borra solo lo que genera este script (no lo de Windows).
clean_previous() {
	rm -f "$OUT_DIR"/copysse-*-linux-amd64.tar.gz "$OUT_DIR"/copysse-*.AppImage \
		"$OUT_DIR"/copysse_*.deb "$OUT_DIR"/copysse-*.rpm
	fresh_dir "$LINUX_WORK"
}

# install_hicolor DIR: deja en DIR/hicolor los iconos de todos los tamaños
# (los de `make icons`) y el SVG en scalable/ si existe. Es la misma fuente
# para el tar.gz, la AppImage y los paquetes (nfpm.yaml).
install_hicolor() {
	mkdir -p "$1"
	cp -R "$HICOLOR" "$1/"
	if [[ -f "$ICON_SVG" ]]; then
		install -D -m 0644 "$ICON_SVG" "$1/hicolor/scalable/apps/copysse.svg"
	fi
}

# build_tarball: carpeta portable con los dos programas, .desktop, iconos
# (icons/hicolor), los scripts del menú, README y LICENSE.
build_tarball() {
	local name="copysse-$PKG_VERSION-linux-amd64"
	local dir="$LINUX_WORK/$name"
	mkdir -p "$dir"
	install -m 0755 "$BIN_DIR/copysse-desktop" "$BIN_DIR/copysse" \
		"$PACKAGING/linux/install-menu.sh" "$PACKAGING/linux/uninstall-menu.sh" "$dir/"
	install -m 0644 "$PACKAGING/linux/copysse.desktop" "$ROOT/LICENSE" "$dir/"
	install_hicolor "$dir/icons"
	cat "$PACKAGING/README-portable.txt" "$PACKAGING/linux/README-extra.txt" >"$dir/README.txt"
	tar -C "$LINUX_WORK" --owner=0 --group=0 -czf "$OUT_DIR/$name.tar.gz" "$name"
	log "portable: $name.tar.gz"
}

# make_appdir DIR: estructura de AppDir (AppRun -> usr/bin/copysse-desktop).
make_appdir() {
	local dir=$1
	mkdir -p "$dir/usr/bin" "$dir/usr/share/applications" "$dir/usr/share/icons" \
		"$dir/usr/share/licenses/copysse"
	install -m 0755 "$BIN_DIR/copysse-desktop" "$BIN_DIR/copysse" "$dir/usr/bin/"
	install -m 0644 "$PACKAGING/linux/copysse.desktop" "$dir/usr/share/applications/"
	install -m 0644 "$ROOT/LICENSE" "$dir/usr/share/licenses/copysse/"
	install_hicolor "$dir/usr/share/icons"
	ln -s usr/share/applications/copysse.desktop "$dir/copysse.desktop"
	ln -s usr/share/icons/hicolor/256x256/apps/copysse.png "$dir/copysse.png"
	ln -s copysse.png "$dir/.DirIcon"
	ln -s usr/bin/copysse-desktop "$dir/AppRun"
}

# build_appimage: runtime + squashfs del AppDir (lo mismo que hace appimagetool).
build_appimage() {
	command -v mksquashfs >/dev/null 2>&1 || die "falta mksquashfs (paquete squashfs-tools)"
	local runtime="$CACHE_DIR/appimage-runtime-$APPIMAGE_RUNTIME_TAG/runtime-x86_64"
	fetch_verified "$APPIMAGE_RUNTIME_URL" "$APPIMAGE_RUNTIME_SHA256" "$runtime"
	local appdir="$LINUX_WORK/AppDir" fs="$LINUX_WORK/AppDir.squashfs"
	local out="$OUT_DIR/copysse-$PKG_VERSION-x86_64.AppImage"
	make_appdir "$appdir"
	mksquashfs "$appdir" "$fs" -root-owned -noappend -comp zstd -quiet -no-progress
	cat "$runtime" "$fs" >"$out"
	chmod 0755 "$out"
	log "AppImage: $(basename "$out")"
}

# build_native_packages: .deb y .rpm con nfpm (packaging/linux/nfpm.yaml).
build_native_packages() {
	local nfpm
	nfpm=$(go_tool nfpm "$NFPM_MODULE")
	for fmt in deb rpm; do
		(cd "$ROOT" && PKG_VERSION="$PKG_VERSION" "$nfpm" package \
			--config packaging/linux/nfpm.yaml --packager "$fmt" --target "$OUT_DIR/")
	done
}

main() {
	check_inputs
	mkdir -p "$OUT_DIR"
	clean_previous
	log "versión de paquete: $PKG_VERSION (git: $VERSION)"
	build_tarball
	build_appimage
	build_native_packages
	write_sums
}

main "$@"
