package claude

import (
	"os"
	"path/filepath"

	"copysse/internal/domain"
)

// ResumeArgs (app.Resumer) es `<lanzador> --resume ID`. Con el lanzador sin
// función de shell ("claude") y CLAUDE_CONFIG_DIR definida, la carpeta va
// delante (CLAUDE_CONFIG_DIR=<carpeta>); las funciones de shell de las
// cuentas ya fijan su carpeta y su token. present cita la línea.
func (t *Tool) ResumeArgs(acc domain.Account, id string) ([]string, []string) {
	launcher := acc.Launcher()
	if launcher == "" {
		launcher = string(domain.ToolClaude)
	}
	argv := []string{launcher, "--resume", id}
	if d := defaultConfigEnv(launcher); d != "" {
		return argv, []string{EnvConfigDir + "=" + d}
	}
	return argv, nil
}

// defaultConfigEnv es la carpeta que hay que exportar en CLAUDE_CONFIG_DIR
// al reanudar: solo con el lanzador sin función de shell ("claude") y si la
// variable ya estaba definida.
func defaultConfigEnv(launcher string) string {
	if launcher != string(domain.ToolClaude) {
		return ""
	}
	if d := os.Getenv(EnvConfigDir); d != "" {
		return filepath.Clean(d)
	}
	return ""
}
