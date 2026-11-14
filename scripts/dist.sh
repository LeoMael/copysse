#!/bin/sh
# dist.sh: compila copysse para cada plataforma "os/arch" recibida como
# argumento y deja en dist/ los binarios (copysse-<os>-<arch>[.exe]) y
# SHA256SUMS. Lo usa `make dist`; GO, VERSION, LDFLAGS y PKG vienen del
# Makefile (o del entorno).
set -eu

GO=${GO:-go}
VERSION=${VERSION:-0.1.0-dev}
PKG=${PKG:-./cmd/copysse}
LDFLAGS=${LDFLAGS:-"-s -w -X main.Version=$VERSION"}

if [ "$#" -eq 0 ]; then
	set -- linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64
fi

cd "$(dirname "$0")/.."
mkdir -p dist
# Solo lo que genera este script; nada más de dist/ se toca.
rm -f dist/copysse-* dist/SHA256SUMS

for p in "$@"; do
	os=${p%/*}
	arch=${p#*/}
	ext=""
	if [ "$os" = windows ]; then
		ext=".exe"
	fi
	out="dist/copysse-$os-$arch$ext"
	echo "compilando $out ($VERSION)"
	CGO_ENABLED=0 GOOS=$os GOARCH=$arch "$GO" build -trimpath -ldflags "$LDFLAGS" -o "$out" "$PKG"
done

cd dist
if command -v sha256sum >/dev/null 2>&1; then
	sha256sum copysse-* > SHA256SUMS
else
	shasum -a 256 copysse-* > SHA256SUMS
fi
echo "listo: dist/SHA256SUMS"
cat SHA256SUMS
