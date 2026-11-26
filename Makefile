# Makefile de copysse. Requiere Go en el PATH (p. ej. ~/.local/go/bin).

GO      ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo 0.1.0-dev)
PKG     := ./cmd/copysse
LDFLAGS := -s -w -X main.Version=$(VERSION)

# Plataformas de vet-all y dist (GOOS/GOARCH).
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

.PHONY: build test test-full test-ssh vet vet-all fmt-check lint lint-strict dist clean \
	desktop-deps desktop-frontend desktop-dev desktop-build desktop-windows desktop-macos \
	desktop-vet desktop-clean icons package package-linux package-windows package-macos package-clean

## build: compila copysse para este sistema en ./copysse (copysse.exe en Windows)
build:
	$(GO) build -trimpath -ldflags "-X main.Version=$(VERSION)" -o copysse$(shell $(GO) env GOEXE) $(PKG)

## test: pruebas rápidas para iterar (< 1 min): sin el detector de carreras y como mucho 3 paquetes a la vez
## (scrypt ya es barato en las pruebas: secret.CheapScryptForTests)
test:
	$(GO) test -p 3 -count=1 ./...

## test-full: todas las pruebas con el detector de carreras (necesita cgo; sin él, make test-full RACE=)
## y después las de punta a punta del servidor (test-ssh); es lo que ejecuta CI
RACE ?= -race
test-full:
	$(GO) test $(RACE) -count=1 ./...
	$(MAKE) --no-print-directory test-ssh

## test-ssh: pruebas de punta a punta del servidor propio contra un contenedor
## openssh-server con podman (etiqueta sshit; sin podman se saltan)
test-ssh:
	$(GO) test -tags sshit -count=1 -timeout 20m -v ./internal/sshit/

## vet: go vet para este sistema
vet:
	$(GO) vet ./...

## vet-all: go vet para linux, darwin y windows (amd64 y arm64)
vet-all:
	@set -e; for p in $(PLATFORMS); do \
		echo "go vet GOOS=$${p%/*} GOARCH=$${p#*/}"; \
		GOOS=$${p%/*} GOARCH=$${p#*/} $(GO) vet ./...; \
	done

## fmt-check: falla si hay archivos sin gofmt
fmt-check:
	@out=$$(find . -name node_modules -prune -o -name '*.go' -print | xargs gofmt -l); if [ -n "$$out" ]; then echo "sin gofmt:"; echo "$$out"; exit 1; fi

## lint: gofmt, go vet y archcheck en modo informe (las violaciones de arquitectura no fallan)
lint: fmt-check vet
	$(GO) run ./internal/devtools/archcheck

## lint-strict: archcheck en modo estricto (falla si hay violaciones de arquitectura)
lint-strict:
	$(GO) run ./internal/devtools/archcheck -strict

## dist: binarios estáticos en dist/copysse-<os>-<arch>[.exe] y dist/SHA256SUMS
dist:
	GO="$(GO)" VERSION="$(VERSION)" LDFLAGS="$(LDFLAGS)" PKG="$(PKG)" \
		./scripts/dist.sh $(PLATFORMS)

## clean: borra el binario local y lo generado por dist
clean:
	rm -f copysse copysse.exe dist/copysse-* dist/SHA256SUMS

# --- App de escritorio (Wails v2; docs/ARQUITECTURA.md §7) -------------------
# La raíz del proyecto Wails es desktop/ (wails.json); el frontend, desktop/frontend.
# La CLI de Wails tiene que ser de la misma versión que go.mod (go install … @$(WAILS_VERSION)).
# Siempre con -m (sin go mod tidy) y -nosyncgomod: go.mod no lo toca Wails.
# En Linux, webkit2_41 elige WebKitGTK 4.1 (webkit2gtk4.1-devel en Fedora); en
# Windows y macOS la etiqueta no tiene efecto.
WAILS_VERSION := v2.17.0
WAILS         ?= $(shell command -v wails 2>/dev/null || echo $(HOME)/go/bin/wails)
FRONTEND      := desktop/frontend
WAILS_FLAGS   := -m -nosyncgomod -trimpath -ldflags "-X main.Version=$(VERSION)"

## desktop-deps: instala las dependencias del frontend (npm ci) y la CLI de Wails si falta
desktop-deps:
	npm --prefix $(FRONTEND) ci
	@test -x "$(WAILS)" || $(GO) install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION)

## desktop-frontend: compila el frontend en desktop/frontend/dist (lo embebe el binario)
desktop-frontend:
	npm --prefix $(FRONTEND) run build

## desktop-dev: wails dev (recarga en caliente con el servidor de Vite)
desktop-dev:
	cd desktop && "$(WAILS)" dev -m -nosyncgomod -tags webkit2_41

## desktop-build: frontend + desktop/build/bin/copysse-desktop, con la CLI copysse al lado (Diagnóstico la instala)
desktop-build: desktop-frontend
	cd desktop && "$(WAILS)" build -s $(WAILS_FLAGS) -tags webkit2_41
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o desktop/build/bin/copysse$(shell $(GO) env GOEXE) $(PKG)

## desktop-windows: windows/amd64 (WebView2; sin cgo, también desde Linux); NSIS=-nsis añade el instalador
# La CLI va primero: el instalador NSIS (desktop/build/windows/installer) la incluye.
NSIS ?=
desktop-windows: desktop-frontend
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
		-o desktop/build/bin/copysse.exe $(PKG)
	cd desktop && "$(WAILS)" build -s $(WAILS_FLAGS) -platform windows/amd64 -o copysse-desktop.exe $(NSIS)

## desktop-macos: desktop/build/bin/copysse.app universal y la CLI por arquitectura (solo en macOS)
desktop-macos: desktop-frontend
	cd desktop && "$(WAILS)" build -s $(WAILS_FLAGS) -platform darwin/universal
	@set -e; for arch in amd64 arm64; do \
		CGO_ENABLED=0 GOOS=darwin GOARCH=$$arch $(GO) build -trimpath -ldflags "$(LDFLAGS)" \
			-o desktop/build/bin/copysse-darwin-$$arch $(PKG); \
	done

## desktop-vet: go vet del main de Wails (necesita desktop/frontend/dist; el resto ya lo cubre vet)
desktop-vet:
	$(GO) vet -tags desktop,production,webkit2_41 ./desktop/

## desktop-clean: borra los binarios de la app de escritorio
desktop-clean:
	rm -rf desktop/build/bin

# --- Empaquetado de la app de escritorio (docs/EMPAQUETADO.md) ---------------
# Todo sale en dist/desktop/ con su SHA256SUMS. La lógica está en scripts/;
# las herramientas que no trae el sistema (nfpm, runtime de AppImage, imagen
# de NSIS) se descargan con versión fija a ~/.cache/copysse-build.
PACKAGE_ENV := GO="$(GO)" VERSION="$(VERSION)" MAKE="$(MAKE)"

## icons: regenera appicon.png, icon.ico, los PNG de Linux (hicolor y ventana) y el favicon desde packaging/icon/
icons:
	./scripts/make-icons.sh

## package: paquetes de Linux y de Windows (lo que se puede generar desde Linux)
# En serie (no como prerrequisitos): con -j compilarían el frontend a la vez.
package:
	$(MAKE) --no-print-directory package-linux
	$(MAKE) --no-print-directory package-windows

## package-linux: tar.gz portable, AppImage, .deb y .rpm (linux/amd64)
package-linux: desktop-build
	$(PACKAGE_ENV) ./scripts/package-linux.sh

## package-windows: zip portable e instalador NSIS (este, si hay makensis, podman o docker)
package-windows:
	$(PACKAGE_ENV) ./scripts/package-windows.sh

## package-macos: .app universal en .zip y .dmg, sin firmar (solo en macOS; lo hace CI)
package-macos: desktop-macos
	$(PACKAGE_ENV) ./scripts/package-macos.sh

## package-clean: borra dist/desktop
package-clean:
	rm -rf dist/desktop
