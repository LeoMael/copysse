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
	"sync"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"copysse/internal/compose"
	"copysse/internal/desktop"
	"copysse/internal/infra/askpass"
	"copysse/internal/infra/sys"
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
	// Lo primero: si lo lanzó ssh para pedir la contraseña, solo contesta.
	if code, ok := askpass.Main(os.Args, os.Getenv, os.Stdout); ok {
		os.Exit(code)
	}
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
	compose.SweepScratch()
	// Batch: el ssh del servidor propio nunca pregunta (no hay terminal; las
	// frases de paso llegan del puente, nunca del Prompt de la terminal).
	g, err := compose.New(compose.Options{Version: Version, CLIBeside: true, Batch: true,
		SSHPersist: 30 * time.Minute})
	if err != nil {
		return err
	}
	rt := &wailsRuntime{}
	api, err := desktop.New(desktop.FromGraph(g, rt, rt))
	if err != nil {
		return err
	}
	clean := sync.OnceFunc(func() { shutdown(api, g) })
	quitOnSignal(clean, rt)
	setProgramName(programName)
	return wails.Run(&options.App{
		Title:       "copysse",
		Width:       1440,
		Height:      920,
		MinWidth:    720,
		MinHeight:   520,
		AssetServer: &assetserver.Options{Assets: assets},
		OnStartup: func(ctx context.Context) {
			rt.startup(ctx)
			desktop.SweepTrash(api)
		},
		OnDomReady:  func(context.Context) { desktop.CancelAll(api) },
		OnShutdown:  func(context.Context) { clean() },
		Bind:        []interface{}{api},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true},
		Linux:       &linux.Options{Icon: windowIcon, ProgramName: programName},
		// Los mensajes del runtime pueden llevar los argumentos de una
		// llamada (un token, una frase de paso): no se registran.
		Logger:             quietLogger{clean: clean},
		LogLevel:           logger.ERROR,
		LogLevelProduction: logger.ERROR,
	})
}

// shutdown cancela las operaciones, espera a que terminen (con un tope: una
// colgada no impide cerrar) y no deja ningún programa, carpeta temporal ni
// conexión de este proceso.
func shutdown(api *desktop.API, g *compose.Graph) {
	if !desktop.Shutdown(api) {
		fmt.Fprintln(os.Stderr, "copysse-desktop: se cierra con una operación que no termina")
	}
	g.Close()
}

// quitOnSignal cierra la app con SIGTERM, SIGHUP, SIGQUIT o SIGINT (la sesión
// se cierra, un kill, Ctrl-C) como si se cerrara la ventana: cancela las operaciones, espera a que
// borren sus carpetas temporales (los paquetes en claro del servidor) y
// sale. Las señales siguientes también se capturan, para no cortar esa
// limpieza. La que ya llegó ignorada (nohup) no la cierra, y siempre queda
// dicho por qué se cerró. SIGPIPE se captura y no hace nada: sin ello, un mensaje a una
// salida de error que ya cerraron (la terminal o la orden que la abrió) o una
// tubería rota en un hilo de GTK o WebKit cerraba la app en silencio, sin
// limpiar.
func quitOnSignal(clean func(), rt *wailsRuntime) {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, sys.NotIgnored(os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)...)
	go func() {
		fmt.Fprintln(os.Stderr, "copysse-desktop: se cierra por la señal:", <-sig)
		clean()
		rt.quit()
	}()
}
