package shell

import (
	"path/filepath"

	"copysse/internal/infra/sys"
)

// Marker identifica la línea que copysse añade al archivo de arranque.
const Marker = "# copysse shell-init"

// PowerShell es el nombre de shell de PowerShell (pwsh 7 y Windows
// PowerShell 5.1). Su archivo de funciones es shell.ps1.
const PowerShell = "pwsh"

// Shells para los que se generan funciones (siempre todos, en cualquier
// sistema).
var Shells = []string{"zsh", "bash", PowerShell}

// utf8BOM va al principio de shell.ps1: Windows PowerShell 5.1 lee los
// scripts sin BOM con la página de códigos ANSI y rompería rutas con tildes
// (C:\Users\José\...). pwsh 7 lo acepta igual.
const utf8BOM = "\ufeff"

// ShellFile es la ruta del archivo de funciones de un shell ("zsh", "bash" o
// "pwsh", cuyo archivo es shell.ps1) dentro de sys.ConfigDir().
func ShellFile(sh string) (string, error) {
	d, err := sys.ConfigDir()
	if err != nil {
		return "", err
	}
	ext := sh
	if sh == PowerShell {
		ext = "ps1"
	}
	return filepath.Join(d, "shell."+ext), nil
}
