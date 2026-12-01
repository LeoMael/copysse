//go:build !windows && !linux

package sys

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"copysse/internal/domain"
)

// psTimeout limita ps y lsof.
const psTimeout = 5 * time.Second

// userProcesses pregunta a ps los procesos de este usuario. La orden y el
// ejecutable van por separado: juntos no se sabe dónde acaba una ruta con
// espacios. -ww: sin recortar.
func userProcesses(ctx context.Context) ([]domain.Process, error) {
	full, err := ps(ctx, "pid=,ppid=,lstart=,command=")
	if err != nil {
		return nil, err
	}
	// Sin los ejecutables se sigue con la orden partida por espacios.
	exes, _ := ps(ctx, "pid=,comm=")
	return parsePS(full, exes), nil
}

func ps(ctx context.Context, columns string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, psTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ps", "-ww", "-U", strconv.Itoa(os.Geteuid()), "-o", columns)
	cmd.Env, cmd.WaitDelay = append(os.Environ(), "LC_ALL=C"), time.Second
	out, err := cmd.Output()
	return string(out), err
}

// describeProcesses pregunta a lsof la carpeta y los archivos abiertos.
func describeProcesses(ctx context.Context, ps []domain.Process) []domain.Process {
	if len(ps) == 0 {
		return ps
	}
	pids := make([]string, len(ps))
	for i, p := range ps {
		pids[i] = strconv.Itoa(p.PID)
	}
	ctx, cancel := context.WithTimeout(ctx, psTimeout)
	defer cancel()
	// lsof sale con error si algo no se pudo leer: lo que dijo sigue valiendo,
	// salvo que se quedara a medias (entonces faltan archivos).
	cmd := exec.CommandContext(ctx, "lsof", "-nPw", "-a", "-p", strings.Join(pids, ","), "-Fpfn")
	cmd.WaitDelay = time.Second
	out, _ := cmd.Output()
	cut := ctx.Err() != nil
	seen := parseLsof(string(out))
	for i := range ps {
		if o, ok := seen[ps[i].PID]; ok {
			ps[i].Cwd, ps[i].Files, ps[i].FilesKnown = o.Cwd, o.Files, o.FilesKnown && !cut
		}
	}
	return ps
}
