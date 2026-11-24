# shellcheck shell=bash
# package-common.sh: funciones compartidas por los scripts de empaquetado
# de la app de escritorio (package-linux.sh, package-windows.sh,
# package-macos.sh, makensis.sh). Se carga con `source`; no se ejecuta solo.
# docs/EMPAQUETADO.md explica qué genera cada uno.

# Las variables en mayúsculas las usan los scripts que cargan este.
# shellcheck disable=SC2034
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BIN_DIR="$ROOT/desktop/build/bin"
OUT_DIR="$ROOT/dist/desktop"
WORK_DIR="$OUT_DIR/.work"
PACKAGING="$ROOT/packaging"
# Caché de herramientas descargadas (fuera del repo; se puede cambiar).
CACHE_DIR=${COPYSSE_BUILD_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/copysse-build}
# VERSION la pasa el Makefile (git describe); sin ella se calcula igual.
VERSION=${VERSION:-$(git -C "$ROOT" describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev)}

log() { printf '==> %s\n' "$*" >&2; }
warn() { printf 'aviso: %s\n' "$*" >&2; }
die() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

# need_file: falla con un mensaje claro si falta un archivo de entrada.
need_file() {
	[[ -f $1 ]] || die "falta $1 (${2:-compílalo antes})"
}

# base_version: la versión X.Y.Z de wails.json (info.productVersion); es la
# que se usa cuando git describe no parte de una etiqueta vX.Y.Z.
base_version() {
	sed -n 's/.*"productVersion": *"\([0-9][0-9.]*\)".*/\1/p' "$ROOT/desktop/wails.json"
}

# sanitize: deja solo letras, dígitos y puntos (lo que admiten deb y rpm).
sanitize() {
	printf '%s' "$1" | tr -c 'A-Za-z0-9.' '.'
}

# split_base: separa "X.Y.Z<resto>" en BASE y PRE (sin el guion inicial).
# Sin X.Y.Z delante (p. ej. solo el hash de un repo sin etiquetas), BASE es
# la de wails.json y PRE es la versión entera (con "g" si es un hash).
split_base() {
	local v=$1
	if [[ $v =~ ^([0-9]+\.[0-9]+\.[0-9]+)[-.]?(.*)$ ]]; then
		BASE=${BASH_REMATCH[1]}
		PRE=${BASH_REMATCH[2]}
	elif [[ $v =~ ^[0-9a-f]{4,}$ ]]; then
		BASE=$(base_version)
		PRE="g$v"
	else
		BASE=$(base_version)
		PRE=$v
	fi
}

# pkg_version: VERSION (git describe) normalizada para deb, rpm y AppImage.
#   v1.2.3              -> 1.2.3
#   v1.2.3-4-gabc123    -> 1.2.3+4.gabc123   (commits después de la etiqueta)
#   v1.2.3-rc1          -> 1.2.3~rc1         (prerrelease: ordena antes)
#   abc123-dirty        -> 0.1.0~gabc123+dirty (sin etiquetas)
pkg_version() {
	local v=${1#v} post="" dirty=""
	if [[ $v == *-dirty ]]; then
		v=${v%-dirty}
		dirty=dirty
	fi
	if [[ $v =~ ^(.+)-([0-9]+)-g([0-9a-f]+)$ ]]; then
		v=${BASH_REMATCH[1]}
		post="${BASH_REMATCH[2]}.g${BASH_REMATCH[3]}"
	fi
	split_base "$v"
	local out=$BASE
	[[ -z $PRE ]] || out+="~$(sanitize "$PRE")"
	[[ -z $post ]] || out+="+$post"
	if [[ -n $dirty ]]; then
		[[ -n $post ]] && out+=".dirty" || out+="+dirty"
	fi
	printf '%s\n' "$out"
}

# numeric_version: solo X.Y.Z (para la versión de archivo de Windows y macOS).
numeric_version() {
	local v=${1#v}
	split_base "${v%-dirty}"
	printf '%s\n' "$BASE"
}

# sha256_of: suma SHA-256 de un archivo (sha256sum en Linux, shasum en macOS).
sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	else
		shasum -a 256 "$1" | cut -d' ' -f1
	fi
}

# fetch_verified URL SHA256 DESTINO: descarga a la caché solo si falta o no
# coincide la suma; nunca deja en DESTINO un archivo sin verificar.
fetch_verified() {
	local url=$1 sum=$2 dest=$3
	if [[ -f $dest && $(sha256_of "$dest") == "$sum" ]]; then
		return 0
	fi
	mkdir -p "$(dirname "$dest")"
	log "descargando $url"
	curl -fsSL --retry 3 -o "$dest.part" "$url"
	if [[ $(sha256_of "$dest.part") != "$sum" ]]; then
		rm -f "$dest.part"
		die "la suma SHA-256 de $url no coincide"
	fi
	mv "$dest.part" "$dest"
}

# go_tool NOMBRE MÓDULO@VERSIÓN: instala (una vez) una herramienta Go con
# versión exacta en la caché e imprime su ruta. go install verifica el
# módulo contra go.sum / sumdb, así que no hace falta otra suma.
go_tool() {
	local name=$1 mod=$2 bin="$CACHE_DIR/bin"
	local stamp="$bin/.$name.version"
	if [[ ! -x $bin/$name || $(cat "$stamp" 2>/dev/null) != "$mod" ]]; then
		log "instalando $mod en $bin"
		mkdir -p "$bin"
		(cd "$CACHE_DIR" && GOBIN="$bin" GOFLAGS=-mod=mod "${GO:-go}" install "$mod")
		printf '%s\n' "$mod" >"$stamp"
	fi
	printf '%s\n' "$bin/$name"
}

# fresh_dir: crea (o vacía) un directorio de trabajo.
fresh_dir() {
	rm -rf "$1"
	mkdir -p "$1"
}

# write_sums: SHA256SUMS de todo lo que hay en dist/desktop (menos .work).
write_sums() {
	(
		cd "$OUT_DIR" || exit 1
		local files=()
		for f in *; do
			[[ -f $f && $f != SHA256SUMS ]] && files+=("$f")
		done
		((${#files[@]})) || return 0
		if command -v sha256sum >/dev/null 2>&1; then
			sha256sum "${files[@]}" >SHA256SUMS
		else
			shasum -a 256 "${files[@]}" >SHA256SUMS
		fi
	)
	log "sumas en ${OUT_DIR#"$ROOT"/}/SHA256SUMS"
}
