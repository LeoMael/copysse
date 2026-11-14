package apptest

import (
	"os"
	"path/filepath"
	"time"

	"copysse/internal/domain"
)

// T0 es la hora fija de las pruebas.
var T0 = time.Date(2026, 11, 13, 10, 30, 0, 0, time.UTC)

// Clock devuelve siempre T0.
func Clock() time.Time { return T0 }

// Layout es un app.AccountLayout en memoria: la cuenta principal vive en Dir
// y la cuenta n en Dir+"-"+n (con Dir vacío, todas en ""). Con FollowEnv,
// la principal sigue a la variable Env si está definida, como Claude y Codex.
type Layout struct {
	Dir       string // carpeta de la cuenta principal
	Env       string // EnvVar()
	FollowEnv bool   // Home(principal) = $Env si está definida
	Main      string // MainHome(); "" = Dir
}

// Home devuelve la carpeta de la cuenta name.
func (l Layout) Home(name string) (string, error) {
	if name == domain.DefaultAccount {
		if d := os.Getenv(l.Env); l.FollowEnv && l.Env != "" && d != "" {
			return filepath.Clean(d), nil
		}
		return l.Dir, nil
	}
	if l.Dir == "" {
		return "", nil
	}
	return l.Dir + "-" + name, nil
}

// EnvVar es la variable de la carpeta de la principal.
func (l Layout) EnvVar() string { return l.Env }

// MainHome es la carpeta principal sin mirar la variable.
func (l Layout) MainHome() (string, error) {
	if l.Main != "" {
		return l.Main, nil
	}
	return l.Dir, nil
}

// Source es un app.ToolSource en memoria y en orden fijo; con T = app.Tool
// cumple la interfaz (apptest no importa app, ver el paquete).
type Source[T interface{ ID() domain.ToolID }] []T

// Get busca la herramienta id.
func (s Source[T]) Get(id domain.ToolID) (T, bool) {
	for _, t := range s {
		if t.ID() == id {
			return t, true
		}
	}
	var zero T
	return zero, false
}

// All devuelve todas, en el orden dado.
func (s Source[T]) All() []T { return s }
