package shell

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"copysse/internal/infra/sys"
)

// ShellForRC deduce el shell a partir del nombre del archivo de arranque
// (un .ps1 es el perfil de PowerShell).
func ShellForRC(rc string) string {
	base := filepath.Base(rc)
	if strings.HasSuffix(strings.ToLower(base), ".ps1") {
		return PowerShell
	}
	if strings.Contains(base, "zsh") {
		return "zsh"
	}
	return "bash"
}

// DefaultRC elige el archivo de arranque según $SHELL. En Windows es siempre
// el $PROFILE de PowerShell (para Git Bash, indícalo con --rc ~/.bashrc).
func DefaultRC() (string, error) {
	return defaultRC(runtime.GOOS, exec.LookPath)
}

// defaultRC es DefaultRC con el sistema y la búsqueda en el PATH inyectados.
func defaultRC(goos string, lookPath func(string) (string, error)) (string, error) {
	if goos == "windows" {
		return powerShellProfile(goos, lookPath)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	sh := filepath.Base(os.Getenv("SHELL"))
	switch sh {
	case "pwsh":
		return powerShellProfile(goos, lookPath)
	case "zsh":
		if d := os.Getenv("ZDOTDIR"); d != "" && filepath.IsAbs(d) {
			return filepath.Join(d, ".zshrc"), nil
		}
		return filepath.Join(home, ".zshrc"), nil
	case "bash":
		// En macOS Terminal abre shells de login, que leen ~/.bash_profile
		// (y no ~/.bashrc).
		if goos == "darwin" {
			return filepath.Join(home, ".bash_profile"), nil
		}
		return filepath.Join(home, ".bashrc"), nil
	case "", ".":
		return "", errors.New("no sé qué shell usas ($SHELL vacío); indica el archivo con --rc")
	}
	return "", fmt.Errorf("shell %s no soportado todavía (solo zsh, bash y PowerShell); indica el archivo con --rc", sh)
}

// Perfiles de PowerShell del usuario: CurrentUserAllHosts (lo carga
// cualquier programa de esa edición: consola, Windows Terminal, VS Code) y
// CurrentUserCurrentHost (solo la consola; el que usaban versiones
// anteriores de copysse).
const (
	psAllHosts    = "profile.ps1"
	psCurrentHost = "Microsoft.PowerShell_profile.ps1"
)

// psEdition es una edición de PowerShell en Windows y la carpeta de su perfil.
type psEdition struct {
	dir     string // <Documentos>\PowerShell (pwsh 7) o <Documentos>\WindowsPowerShell (5.1)
	present bool   // su ejecutable está en el PATH
}

// windowsEditions son las dos ediciones de PowerShell de Windows, pwsh 7
// primero, con la carpeta Documentos real (puede estar en OneDrive).
func windowsEditions(lookPath func(string) (string, error)) ([]psEdition, error) {
	docs, err := sys.DocumentsDir()
	if err != nil {
		return nil, err
	}
	_, e7 := lookPath("pwsh")
	_, e5 := lookPath("powershell")
	return []psEdition{
		{dir: filepath.Join(docs, "PowerShell"), present: e7 == nil},
		{dir: filepath.Join(docs, "WindowsPowerShell"), present: e5 == nil},
	}, nil
}

// PowerShellProfile es el perfil de PowerShell que se muestra como archivo
// de arranque:
//   - Windows: <Documentos>\PowerShell\profile.ps1 (CurrentUserAllHosts de
//     pwsh 7) o, si solo está Windows PowerShell 5.1, el de
//     <Documentos>\WindowsPowerShell. La instalación escribe en los dos
//     (Integration.PlanRC).
//   - Linux y macOS (pwsh): $XDG_CONFIG_HOME/powershell/... o
//     ~/.config/powershell/Microsoft.PowerShell_profile.ps1.
func PowerShellProfile() (string, error) {
	return powerShellProfile(runtime.GOOS, exec.LookPath)
}

// powerShellProfile es PowerShellProfile con el sistema y la búsqueda en el
// PATH inyectados.
func powerShellProfile(goos string, lookPath func(string) (string, error)) (string, error) {
	if goos == "windows" {
		eds, err := windowsEditions(lookPath)
		if err != nil {
			return "", err
		}
		ed := eds[0]
		if !eds[0].present && eds[1].present {
			ed = eds[1]
		}
		return filepath.Join(ed.dir, psAllHosts), nil
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "powershell", psCurrentHost), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "powershell", psCurrentHost), nil
}
