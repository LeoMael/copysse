//go:build desktop || dev || bindings

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"copysse/internal/desktop"
)

// wailsRuntime implementa desktop.Events y desktop.Dialogs con el runtime
// de Wails, que necesita el contexto que llega en OnStartup.
type wailsRuntime struct {
	mu  sync.RWMutex
	ctx context.Context
}

var (
	_ desktop.Events  = (*wailsRuntime)(nil)
	_ desktop.Dialogs = (*wailsRuntime)(nil)
)

func (r *wailsRuntime) startup(ctx context.Context) {
	r.mu.Lock()
	r.ctx = ctx
	r.mu.Unlock()
}

func (r *wailsRuntime) context() (context.Context, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.ctx == nil {
		return nil, fmt.Errorf("la ventana aún no está lista")
	}
	return r.ctx, nil
}

// quit cierra la ventana (Wails llama entonces a OnShutdown) o, si aún no
// se abrió, sale.
func (r *wailsRuntime) quit() {
	if ctx, err := r.context(); err == nil {
		runtime.Quit(ctx)
		return
	}
	os.Exit(1)
}

// Emit envía un evento al frontend (antes de abrir la ventana no hay a quién).
func (r *wailsRuntime) Emit(name string, payload any) {
	if ctx, err := r.context(); err == nil {
		runtime.EventsEmit(ctx, name, payload)
	}
}

// OpenFile abre un archivo; pattern ("*.copysse", "" = todos) filtra la lista.
func (r *wailsRuntime) OpenFile(title, pattern string) (string, error) {
	return r.OpenFileIn(title, "", pattern)
}

// OpenFileIn es OpenFile empezando en dir, si existe. ~/.ssh está oculta:
// con ShowHiddenFiles se ven sus archivos.
func (r *wailsRuntime) OpenFileIn(title, dir, pattern string) (string, error) {
	ctx, err := r.context()
	if err != nil {
		return "", err
	}
	opts := runtime.OpenDialogOptions{Title: title, ShowHiddenFiles: dir != ""}
	if isDir(dir) {
		opts.DefaultDirectory = dir
	}
	if pattern != "" {
		opts.Filters = []runtime.FileFilter{{DisplayName: pattern, Pattern: pattern}}
	}
	return runtime.OpenFileDialog(ctx, opts)
}

// OpenDir elige una carpeta.
func (r *wailsRuntime) OpenDir(title string) (string, error) {
	ctx, err := r.context()
	if err != nil {
		return "", err
	}
	return runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{Title: title, CanCreateDirectories: true})
}

// SaveFile elige dónde guardar; defaultName puede ser una ruta completa.
func (r *wailsRuntime) SaveFile(title, defaultName string) (string, error) {
	ctx, err := r.context()
	if err != nil {
		return "", err
	}
	opts := runtime.SaveDialogOptions{Title: title, DefaultFilename: filepath.Base(defaultName), CanCreateDirectories: true}
	if dir := filepath.Dir(defaultName); filepath.IsAbs(defaultName) && isDir(dir) {
		opts.DefaultDirectory = dir
	}
	return runtime.SaveFileDialog(ctx, opts)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// quietLogger descarta los mensajes del runtime de Wails, que pueden llevar
// los argumentos de una llamada del frontend (un token, una frase de paso).
// Los errores y los fatales solo dejan constancia de que ocurrieron.
// Un error fatal de Wails sale del proceso: antes se limpia.
type quietLogger struct{ clean func() }

func (quietLogger) Print(string)   {}
func (quietLogger) Trace(string)   {}
func (quietLogger) Debug(string)   {}
func (quietLogger) Info(string)    {}
func (quietLogger) Warning(string) {}

func (quietLogger) Error(string) {
	fmt.Fprintln(os.Stderr, "copysse-desktop: error interno de la ventana (detalle omitido)")
}

func (l quietLogger) Fatal(string) {
	fmt.Fprintln(os.Stderr, "copysse-desktop: error fatal de la ventana (detalle omitido)")
	l.clean()
	os.Exit(1)
}
