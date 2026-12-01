package domain

import (
	"strings"
	"time"
)

// Chat es una conversación de este equipo con lo que hace falta para
// gestionarla. Size es el total de lo que le pertenece (registro y restos).
type Chat struct {
	Session
	// Created y LastUsed son las fechas del primer y del último registro.
	Created  time.Time
	LastUsed time.Time
	// Messages son los mensajes con texto, tuyos y del agente.
	Messages int
	// Approx son los campos que no son exactos (ApproxMessages…): el
	// registro era grande y no se leyó entero, o no lleva fechas.
	Approx   []string
	Models   []string
	Branch   string // rama de git del último registro que la dice
	BadLines int    // líneas ilegibles de lo leído
	Log      string // registro principal (ruta absoluta; "" si no es un archivo)
	LogSize  int64
}

// Campos que pueden no ser exactos (Chat.Approx).
const (
	ApproxMessages = "messages"  // estimado con el principio y el final
	ApproxLastUsed = "last_used" // la fecha del archivo
	ApproxCreated  = "created"   // sin dato
	ApproxSize     = "size"      // sin los restos
)

// Estados de una conversación en este equipo.
const (
	ChatOpen      = "open"
	ChatHandedOff = "handed_off"
	ChatIdle      = "idle"
)

// Used es la fecha con la que se ordena y se filtra (la del archivo si el
// registro no tiene ninguna).
func (c Chat) Used() time.Time {
	if c.LastUsed.IsZero() {
		return c.ModTime
	}
	return c.LastUsed
}

// ProjectName es el nombre de la carpeta cwd (Unix o Windows).
func ProjectName(cwd string) string {
	cwd = strings.TrimRight(cwd, `/\`)
	return cwd[strings.LastIndexAny(cwd, `/\`)+1:]
}

// OpenChat es una conversación abierta ahora por un proceso.
type OpenChat struct {
	ID  string
	PID int // 0 = no se sabe con certeza
	Cwd string
	// Started es cuándo empezó ese proceso (cero = no se sabe).
	Started time.Time
}

// Process es un proceso de este usuario, candidato a ser un agente.
type Process struct {
	PID, PPID int
	Argv      []string // en Windows, solo el ejecutable
	Split     bool     // Argv está partido por espacios: un argumento puede salir en varios (macOS)
	Exe       string   // ruta del ejecutable ("" = no se sabe)
	Cwd       string   // "" = no se sabe
	Started   time.Time
	// Files son los archivos que tiene abiertos, si FilesKnown.
	Files      []string
	FilesKnown bool
}
