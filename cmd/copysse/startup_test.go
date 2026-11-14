package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// startupLimit es lo que puede tardar un comando que no hace nada pesado.
// Con Bubble Tea v1 cada comando esperaba hasta 5 s a que la terminal
// contestara la consulta del color de fondo (la hacía un init del paquete).
const startupLimit = time.Second

// startupCmds son comandos que no abren la TUI: nunca deben consultar la
// terminal (ni escribir OSC/CSI de consulta) y deben acabar al momento.
var startupCmds = [][]string{
	{"version"},
	{"session", "list"},
}

// TestStartupIsInstantAndQuiet compila copysse y ejecuta comandos sin TUI con
// la salida a tuberías y, en Linux, en una pseudoterminal que nunca contesta.
func TestStartupIsInstantAndQuiet(t *testing.T) {
	if testing.Short() {
		t.Skip("compila el binario")
	}
	bin := buildCopysse(t)
	for _, args := range startupCmds {
		name := strings.Join(args, "-")
		t.Run("pipe/"+name, func(t *testing.T) {
			cmd := startupCmd(t, bin, args)
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			start := time.Now()
			if err := cmd.Run(); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out.String())
			}
			checkStartup(t, time.Since(start), out.Bytes())
		})
		t.Run("pty/"+name, func(t *testing.T) {
			elapsed, out := runInPTY(t, startupCmd(t, bin, args))
			checkStartup(t, elapsed, out)
		})
	}
}

// buildCopysse compila el paquete en una carpeta temporal.
func buildCopysse(t *testing.T) string {
	t.Helper()
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no hay go en el PATH")
	}
	bin := filepath.Join(t.TempDir(), "copysse")
	if filepath.Ext(os.Args[0]) == ".exe" {
		bin += ".exe"
	}
	out, err := exec.Command(gobin, "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// startupCmd prepara el comando con HOME y las carpetas de las herramientas
// aisladas en temporales, una TERM que admite consultas y como carpeta de
// trabajo un proyecto vacío.
func startupCmd(t *testing.T, bin string, args []string) *exec.Cmd {
	t.Helper()
	home := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, args...)
	drop := map[string]bool{"HOME": true, "USERPROFILE": true, "APPDATA": true, "LOCALAPPDATA": true,
		"XDG_CONFIG_HOME": true, "XDG_STATE_HOME": true, "XDG_DATA_HOME": true, "XDG_CACHE_HOME": true,
		"CLAUDE_CONFIG_DIR": true, "CODEX_HOME": true, "TERM": true, "NO_COLOR": true}
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); !drop[strings.ToUpper(k)] {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "HOME="+home, "USERPROFILE="+home,
		"APPDATA="+filepath.Join(home, "AppData", "Roaming"), "LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"),
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "XDG_STATE_HOME="+filepath.Join(home, ".local", "state"),
		"XDG_DATA_HOME="+filepath.Join(home, ".local", "share"), "XDG_CACHE_HOME="+filepath.Join(home, ".cache"),
		"TERM=xterm-256color")
	cmd.Dir = filepath.Join(home, "proj")
	if err := os.Mkdir(cmd.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return cmd
}

// checkStartup exige que el comando acabe en menos de startupLimit y que no
// escriba ninguna secuencia de escape (estos comandos solo escriben texto;
// así se detecta cualquier consulta OSC, CSI o DCS a la terminal).
func checkStartup(t *testing.T, elapsed time.Duration, out []byte) {
	t.Helper()
	if elapsed >= startupLimit {
		t.Errorf("tardó %v (límite %v): ¿consulta a la terminal al arrancar?", elapsed, startupLimit)
	}
	if i := bytes.IndexByte(out, 0x1b); i >= 0 {
		t.Errorf("escribió una secuencia de escape: %q", out[i:min(len(out), i+16)])
	}
}
