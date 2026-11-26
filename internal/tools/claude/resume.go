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

// ForkArgs (app.ForkResumer) es `<lanzador> --resume ID --fork-session`:
// sigue la conversación de otra persona como rama nueva (Claude Code elige
// el id) y la original no cambia. Mismo entorno que ResumeArgs.
func (t *Tool) ForkArgs(acc domain.Account, id string) ([]string, []string) {
	argv, env := t.ResumeArgs(acc, id)
	return append(argv, "--fork-session"), env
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
