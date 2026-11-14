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

// PowerShellProfile es el $PROFILE de PowerShell (CurrentUserCurrentHost):
//   - Windows: <Documentos>\PowerShell\Microsoft.PowerShell_profile.ps1, con la
//     carpeta Documentos real (puede estar redirigida a OneDrive). Si solo está
//     Windows PowerShell 5.1 (powershell.exe, sin pwsh), se usa
//     <Documentos>\WindowsPowerShell\... que es el que lee esa versión.
//   - Linux y macOS (pwsh): $XDG_CONFIG_HOME/powershell/... o
//     ~/.config/powershell/Microsoft.PowerShell_profile.ps1.
func PowerShellProfile() (string, error) {
	return powerShellProfile(runtime.GOOS, exec.LookPath)
}

// powerShellProfile es PowerShellProfile con el sistema y la búsqueda en el
// PATH inyectados.
func powerShellProfile(goos string, lookPath func(string) (string, error)) (string, error) {
	const name = "Microsoft.PowerShell_profile.ps1"
	if goos == "windows" {
		docs, err := sys.DocumentsDir()
		if err != nil {
			return "", err
		}
		dir := "PowerShell"
		if _, err := lookPath("pwsh"); err != nil {
			if _, err := lookPath("powershell"); err == nil {
				dir = "WindowsPowerShell"
			}
		}
		return filepath.Join(docs, dir, name), nil
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Join(d, "powershell", name), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "powershell", name), nil
}
