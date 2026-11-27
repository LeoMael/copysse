//go:build desktop || dev || bindings

// Command copysse-desktop es la app de escritorio de copysse (Wails v2): una
// ventana sobre los mismos casos de uso que la CLI (internal/compose +
// internal/app), con el puente de internal/desktop enlazado como
// window.go.desktop.API.
//
// Este directorio es la raíz del proyecto Wails (wails.json); el frontend
// está en frontend/ y su compilación (frontend/dist) va embebida en el
// binario. Compilar siempre con la CLI de Wails (make desktop-build), que
// añade las etiquetas que el runtime necesita:
//
//   - desktop + production (wails build) o dev (wails dev); bindings cuando
//     genera frontend/wailsjs. Sin ninguna de ellas este paquete no se compila
//     (así `go build ./...` y `go vet ./...` no necesitan frontend/dist ni cgo).
//   - En Linux, además, webkit2_41: Fedora y las distribuciones actuales traen
//     WebKitGTK 4.1 (webkit2gtk4.1-devel), no la 4.0 que Wails usa sin ella.
//
// `copysse-desktop --version` imprime la versión y sale sin abrir ventana.
package main

import (
	"context"
	"embed"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"copysse/internal/compose"
	"copysse/internal/desktop"
)

// Version es la versión de copysse (la fija el Makefile con -ldflags -X).
var Version = "0.1.0-dev"

//go:embed all:frontend/dist
var assets embed.FS

// windowIcon es el icono de la ventana en Linux (256 px; lo genera `make
// icons`). En Windows la ventana usa el del .exe (build/windows/icon.ico) y
// en macOS el del .app (Wails lo crea desde build/appicon.png).
//
//go:embed build/linux/icon.png
var windowIcon []byte

// programName es la clase de ventana en Linux (WM_CLASS en X11, app_id en
// Wayland). Debe coincidir con StartupWMClass de
// packaging/linux/copysse.desktop: así GNOME asocia la ventana a su entrada
// del menú y el dock enseña el logo en vez de un icono genérico.
const programName = "copysse-desktop"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println("copysse-desktop", Version)
		return
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	compose.SweepHubScratch()
	// Batch: el ssh del servidor propio nunca pregunta (no hay terminal; las
	// frases de paso llegan del puente, nunca del Prompt de la terminal).
	g, err := compose.New(compose.Options{Version: Version, CLIBeside: true, Batch: true})
	if err != nil {
		return err
	}
	rt := &wailsRuntime{}
	api, err := desktop.New(desktop.FromGraph(g, rt, rt))
	if err != nil {
		return err
	}
	quitOnSignal(api, rt)
	setProgramName(programName)
	return wails.Run(&options.App{
		Title:       "copysse",
		Width:       1440,
		Height:      920,
		MinWidth:    960,
		MinHeight:   640,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup:   rt.startup,
		OnShutdown:  func(context.Context) { desktop.Shutdown(api) },
		Bind:        []interface{}{api},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Linux:       &linux.Options{Icon: windowIcon, ProgramName: programName},
		// Los mensajes del runtime pueden llevar los argumentos de una
		// llamada (un token, una frase de paso): no se registran.
		Logger:             quietLogger{},
		LogLevel:           logger.ERROR,
		LogLevelProduction: logger.ERROR,
	})
}

// quitOnSignal cierra la app con SIGTERM o SIGHUP (la sesión se cierra, un
// kill) como si se cerrara la ventana: cancela las operaciones, espera a que
// borren sus carpetas temporales (los paquetes en claro del servidor) y
// sale. Las señales siguientes también se capturan, para no cortar esa
// limpieza.
func quitOnSignal(api *desktop.API, rt *wailsRuntime) {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-sig
		desktop.Shutdown(api)
		rt.quit()
	}()
}
