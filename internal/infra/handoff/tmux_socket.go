package handoff

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// socketPath es donde tmux pone el socket de -L name: en $TMUX_TMPDIR (o
// /tmp), dentro de tmux-<uid>.
func socketPath(name string) string {
	dir := os.Getenv("TMUX_TMPDIR")
	if dir == "" {
		dir = "/tmp"
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	return filepath.Join(dir, fmt.Sprintf("tmux-%d", os.Getuid()), name)
}

// removeStaleSocket borra el socket p si nadie escucha en él (la conexión
// se rechaza). Un servidor que está cerrándose puede aceptar todavía un
// momento: se mira unas veces. Si otro traspaso arrancara su tmux justo
// entre la última mirada y el borrado, perdería el socket; la ventana es
// de microsegundos y tmux, al no poder conectar, arranca otro servidor.
func removeStaleSocket(p string) {
	for try := 0; try < 10; try++ {
		fi, err := os.Lstat(p)
		if err != nil || fi.Mode().Type() != fs.ModeSocket {
			return
		}
		c, err := net.DialTimeout("unix", p, time.Second)
		if err == nil {
			_ = c.Close()
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if errors.Is(err, syscall.ECONNREFUSED) {
			_ = os.Remove(p)
		}
		return
	}
}
