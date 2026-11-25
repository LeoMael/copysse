#!/usr/bin/env bash
# makensis.sh: prepara un makensis que corre en un contenedor (podman o
# docker, sin sudo) para crear el instalador de Windows en un Linux sin NSIS.
# Construye una vez la imagen de packaging/windows/nsis.Containerfile, deja
# en la caché un ejecutable "makensis" que la llama e imprime su carpeta
# (para ponerla delante en el PATH). Sale con error si no hay contenedores.
# Lo usa scripts/package-windows.sh.
set -euo pipefail

# shellcheck source=scripts/package-common.sh
source "$(dirname "$0")/package-common.sh"

CONTAINERFILE="$PACKAGING/windows/nsis.Containerfile"
SHIM_DIR="$CACHE_DIR/nsis-shim"

# engine: podman (preferido: sin root) o docker.
engine() {
	if command -v podman >/dev/null 2>&1; then
		echo podman
	elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
		echo docker
	else
		return 1
	fi
}

# image_tag: la etiqueta cambia con el Containerfile (así se reconstruye).
image_tag() {
	echo "localhost/copysse-nsis:$(sha256_of "$CONTAINERFILE" | cut -c1-12)"
}

# ensure_image ENGINE TAG: construye la imagen si no existe.
ensure_image() {
	if "$1" image inspect "$2" >/dev/null 2>&1; then
		return 0
	fi
	log "construyendo la imagen de NSIS ($2) con $1"
	"$1" build -q -t "$2" -f "$CONTAINERFILE" "$PACKAGING/windows" >&2
}

# user_flags ENGINE: que los archivos creados sean del usuario, no de root.
user_flags() {
	if [[ $1 == podman ]]; then
		echo "--userns=keep-id"
	else
		echo "--user $(id -u):$(id -g)"
	fi
}

# write_shim ENGINE TAG: el "makensis" del PATH. Monta el repo en la misma
# ruta, porque Wails le pasa rutas absolutas a los binarios. Con locale UTF-8:
# en el locale C, makensis revienta (SIGSEGV) al leer una carpeta con nombres
# de archivo no ASCII (p. ej. "Presentación….png" junto a LICENSE).
write_shim() {
	mkdir -p "$SHIM_DIR"
	cat >"$SHIM_DIR/makensis" <<EOF
#!/bin/sh
# Generado por scripts/makensis.sh: makensis dentro de un contenedor.
exec $1 run --rm --security-opt label=disable $(user_flags "$1") \\
	-e LC_ALL=C.UTF-8 -v "$ROOT:$ROOT" -w "\$PWD" "$2" "\$@"
EOF
	chmod 0755 "$SHIM_DIR/makensis"
}

main() {
	local eng tag
	eng=$(engine) || {
		warn "no hay podman ni docker para ejecutar makensis"
		return 1
	}
	tag=$(image_tag)
	ensure_image "$eng" "$tag" || {
		warn "no se pudo construir la imagen de NSIS"
		return 1
	}
	write_shim "$eng" "$tag"
	echo "$SHIM_DIR"
}

main "$@"
