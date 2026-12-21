# Empaquetado de la app de escritorio

Cómo se generan los instalables y portables de la app de escritorio (`copysse-desktop`, Wails v2) y qué lleva cada uno. **Todos llevan la CLI `copysse` al lado**: la app la busca junto a su ejecutable y desde Diagnóstico la instala en la carpeta de binarios del usuario. **Y todos llevan la licencia** (MIT, `LICENSE` en la raíz del repo).

Fecha: 2026-11-24.

## 1. Resumen

| Comando | Dónde corre | Resultado en `dist/desktop/` |
|---|---|---|
| `make package-linux` | Linux amd64 | `copysse-<v>-linux-amd64.tar.gz`, `copysse-<v>-x86_64.AppImage`, `copysse_<v>-1_amd64.deb`, `copysse-<v>-1.x86_64.rpm` |
| `make package-windows` | Linux (cruzado) o Windows | `copysse-<v>-windows-amd64.zip`, `copysse-<v>-windows-amd64-setup.exe` (si hay makensis, podman o docker) |
| `make package` | Linux | los dos anteriores, en serie |
| `make package-macos` | solo macOS (CI) | `copysse-<v>-macos-universal.zip` y `.dmg` |
| `make package-clean` | | borra `dist/desktop/` |
| `make icons` | con Inkscape (o rsvg-convert) | regenera los iconos (§5) |

Cada script reescribe `dist/desktop/SHA256SUMS` con todo lo que haya en la carpeta. `dist/desktop/.work/` es temporal.

Requisitos de compilación (los mismos que `make desktop-build`): Go, Node/npm con `make desktop-deps` hecho, la CLI de Wails v2.17.0 y, en Linux, `webkit2gtk4.1-devel` y `gtk3-devel` (Fedora) o `libwebkit2gtk-4.1-dev` y `libgtk-3-dev` (Debian/Ubuntu). Para el AppImage, además `mksquashfs` (`squashfs-tools`).

## 2. Versión

`VERSION` es la de `git describe --tags --always --dirty`, como en el resto del Makefile, y es la que imprimen `copysse version` y `copysse-desktop --version`. En los nombres de archivo y en deb/rpm/AppImage se normaliza (`pkg_version` en `scripts/package-common.sh`):

| git describe | paquete |
|---|---|
| `v1.2.3` | `1.2.3` |
| `v1.2.3-4-gabc1234` | `1.2.3+4.gabc1234` |
| `v1.2.3-rc1` | `1.2.3~rc1` (en deb y rpm ordena antes que 1.2.3) |
| `abc1234-dirty` (sin etiquetas) | `0.4.0~gabc1234+dirty` (0.4.0 = `info.productVersion` de `desktop/wails.json`) |

El instalador de Windows solo admite `X.Y.Z` numérico: lo toma de esa misma versión (`version.nsh`). La versión del recurso del `.exe` y del `Info.plist` de macOS es la fija de `wails.json`.

## 3. Qué lleva cada paquete

**Linux** (binario dinámico contra WebKitGTK 4.1 y GTK 3 del sistema; ningún formato los incluye):

- **tar.gz portable**: carpeta `copysse-<v>-linux-amd64/` con `copysse-desktop`, `copysse`, `copysse.desktop`, `icons/hicolor/` (16–512 px y SVG, los mismos que la AppImage y los paquetes), `install-menu.sh`, `uninstall-menu.sh`, `README.txt` y `LICENSE`. `install-menu.sh` (POSIX `sh`, sin root) copia el `.desktop` y los iconos a `${XDG_DATA_HOME:-~/.local/share}`, con `Exec=` e `Icon=` en rutas absolutas (el icono sale aunque falte la caché del tema), copia `index.theme` del sistema si falta y ejecuta, si existen, `gtk-update-icon-cache` y `update-desktop-database`; `uninstall-menu.sh` lo deshace.
- **AppImage**: `usr/bin/copysse-desktop` y `usr/bin/copysse`, `.desktop`, iconos `hicolor` (16–512 px y SVG) y `usr/share/licenses/copysse/LICENSE`; `AppRun` enlaza a la app. Usa el runtime estático de AppImage (no necesita libfuse2). Se construye igual que appimagetool: runtime + squashfs (zstd) del AppDir.
- **.deb / .rpm** (nfpm, `packaging/linux/nfpm.yaml`): `/usr/bin/copysse-desktop`, `/usr/bin/copysse`, `/usr/share/applications/copysse.desktop`, iconos en `hicolor` (16–512 px y SVG) y la licencia donde la busca cada formato: `/usr/share/doc/copysse/copyright` (deb) y `/usr/share/licenses/copysse/LICENSE` (rpm, `%license`). Dependencias:
  - deb: `libwebkit2gtk-4.1-0`, `libgtk-3-0t64 | libgtk-3-0`.
  - rpm: por soname, `libwebkit2gtk-4.1.so.0()(64bit)` y `libgtk-3.so.0()(64bit)`: valen en Fedora/RHEL (`webkit2gtk4.1`, `gtk3`) y en openSUSE (`libwebkit2gtk-4_1-0`, `libgtk-3-0`).

Clase de ventana: la app fija el nombre de programa de GLib a `copysse-desktop` antes de iniciar GTK (`desktop/prgname_linux.go`) y en `linux.Options.ProgramName`, así que `WM_CLASS` (X11) y el `app_id` (Wayland) son `copysse-desktop` aunque se lance desde `AppRun` o con otro nombre. Coincide con `StartupWMClass` de `copysse.desktop`: GNOME asocia la ventana a su entrada y el dock enseña el logo. Si cambia uno, hay que cambiar el otro.

**Windows** (WebView2):

- **zip portable**: carpeta con `copysse-desktop.exe`, `copysse.exe`, `README.txt` y `LICENSE.txt`.
- **Instalador NSIS** (`desktop/build/windows/installer/project.nsi`, plantilla de Wails adaptada): instala los dos `.exe` y `LICENSE.txt` en `Archivos de programa\copysse`, accesos directos en el menú Inicio y el escritorio, desinstalador, y el runtime WebView2 si falta. Sin firmar.

**macOS** (solo CI): `copysse.app` universal (amd64 + arm64) con la CLI universal en `Contents/MacOS/copysse` y la licencia en `Contents/Resources/LICENSE`, firmado solo ad hoc; en `.zip` (ditto) y `.dmg` (con enlace a Aplicaciones). Sin notarizar: Gatekeeper lo bloquea la primera vez (clic derecho > Abrir, o `xattr -dr com.apple.quarantine`).

## 4. Herramientas que no trae el sistema

Nada pide sudo. Se guardan fuera del repo, en `~/.cache/copysse-build` (`COPYSSE_BUILD_CACHE` para cambiarla), con versión fija:

| Herramienta | Para | Cómo |
|---|---|---|
| nfpm v2.48.0 | deb y rpm | `go install …@v2.48.0` (verificado por la sumdb de Go) |
| runtime de AppImage `20251108` (AppImage/type2-runtime) | AppImage | descarga con SHA-256 fijado en `scripts/package-linux.sh` |
| makensis (NSIS de Debian trixie) | instalador de Windows desde Linux | imagen local `packaging/windows/nsis.Containerfile` (Debian fijado por digest) con podman o docker; `scripts/makensis.sh` deja un `makensis` en la caché que la llama |

Si hay un `makensis` nativo en el `PATH`, se usa ese. Sin makensis ni contenedores, `make package-windows` genera solo el zip y avisa; `COPYSSE_NSIS=0` lo fuerza.

## 5. Iconos

El isotipo es la **"C de capas"** (rediseñada el 2026-12-14 según la lámina de marca, el logo de la esquina superior izquierda): cintas isométricas, con los bordes a 30°, 150° o en vertical y las esquinas redondeadas. Arriba, una cinta violeta en forma de tejado (`#9466FF` → `#7A49FB`). Abajo, una C azul de dos capas: la de detrás, doblada en forma de < (cara de abajo `#1C4CEE` → `#3A9DFF` y, sobre el pliegue, la de arriba, más oscura, `#1235D6` → `#2152F1`), cuyo final asoma como una media luna sobre el gancho (`#2556F2` → `#121E66`); y la de delante, clara (`#2B69F6` → `#3DA4FF`), que se enrosca en el gancho de la C, deja un hueco oscuro sobre la otra y le echa una sombra suave. Todas las versiones comparten la rejilla de 100 del isotipo. Fuentes en `packaging/icon/`:

- `copysse.svg`: icono de app. Superelipse azul noche (`#1A1846` → `#0B0B24`) con un filo blanco al 10 % y el isotipo con una sombra suave; margen del 10 % según la rejilla de macOS (cuerpo de 824 px en 1024; el isotipo, a escala 7 y centrado). Es también el favicon. Solo usa degradados, `clipPath` y filtros con primitivas básicas (`feGaussianBlur`, `feOffset`, `feFlood`, `feComposite`, `feMerge`), que Inkscape y rsvg-convert pintan igual.
- `copysse-16.svg`: para 16 px: el mismo dibujo casi sin margen y con colores planos (`#A27DFF`; `#2F5FF2`, su pliegue `#1E3FD9`, y `#4AA0FF`), sin degradados, media luna ni sombra. Solo se usa a 16 px.
- `copysse-mark.svg`: isotipo plano en `currentColor`, para usar sobre cualquier fondo; la cinta de delante deja un hueco sobre la de detrás (y la media luna no sale, porque sola quedaría suelta).
- `copysse-mark-color.svg`: isotipo a color (con el pliegue, la media luna y la sombra), sin fondo.

En la app lo pinta `desktop/frontend/src/components/brand/Logo.tsx`: la variante `mark` en `currentColor` y la `badge` (barra lateral) como el icono de la app, el isotipo a color sobre el cuadrado azul noche, igual en claro y en oscuro (el filo claro lo separa de la barra oscura). El primario de la interfaz (`--primary` en `styles/globals.css`) es el violeta-azul de la marca, `oklch(0.5 0.23 276)` en claro y `oklch(0.55 0.22 276)` en oscuro.

`make icons` (`scripts/make-icons.sh`) genera, de forma reproducible (mismas fuentes, mismos bytes), y se versionan porque en CI no hay Inkscape:

- `desktop/build/appicon.png` (1024 px): Wails crea con él el `.icns` del `.app` de macOS.
- `desktop/build/windows/icon.ico` (16–256 px, cada tamaño como PNG dentro del `.ico`): icono del `.exe` (y de su ventana) e instalador.
- `desktop/build/linux/icon.png` (256 px): icono de la ventana en Linux (`desktop/main.go` lo embebe y lo pasa en `options.Linux.Icon`).
- `packaging/icon/hicolor/<N>x<N>/apps/copysse.png` (16–512 px): Linux (tar.gz, AppImage, deb, rpm).
- `desktop/frontend/public/favicon.svg`: copia de `copysse.svg`.

Si cambia el dibujo, se cambia en los cuatro SVG y en `Logo.tsx` (comparten la rejilla de 100 y los mismos trazados).

## 6. Release en GitHub (`.github/workflows/release.yml`)

Al empujar una etiqueta `v*`:

1. **checks** (ubuntu-24.04): `make fmt-check vet lint-strict test-full` (con `-race` y las pruebas del servidor en un contenedor), y en `desktop/frontend` `npm ci`, `npm run lint`, `npm test`, `npm run build`; después `make desktop-vet`. Si falla, no se compila nada más.
2. En paralelo, en runners nativos: **linux** (ubuntu-24.04, `make package-linux`), **windows** (windows-2025, `make package-windows` con NSIS nativo) y **macos** (macos-15, `make package-macos`). Cada uno comprueba sus paquetes y los sube como artefacto.
3. **release**: junta los artefactos, calcula `SHA256SUMS` y crea un release **en borrador** con notas que avisan de que nada está firmado.

Lanzado a mano (`workflow_dispatch`) hace lo mismo salvo el release. Versiones fijadas: acciones por versión mayor, Go la de `go.mod`, Node 24.18.0, Wails v2.17.0. El binario de Linux se compila en Ubuntu 24.04, así que pide glibc 2.39 o posterior.

Para comprobar el workflow en local:

```
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 .github/workflows/release.yml
```

## 7. Pendiente

- Firma de código (Authenticode en Windows; Developer ID y notarización en macOS).
- Linux arm64 y Windows arm64 (Wails y NSIS lo admiten; falta un runner o compilación cruzada con cgo).
