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

// userProcesses pregunta a ps los procesos de este usuario.
func userProcesses(ctx context.Context) ([]domain.Process, error) {
	ctx, cancel := context.WithTimeout(ctx, psTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ps", "-U", strconv.Itoa(os.Geteuid()), "-o", "pid=,ppid=,lstart=,command=")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parsePS(string(out)), nil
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
	// lsof sale con error si algo no se pudo leer: lo que dijo sigue valiendo.
	out, _ := exec.CommandContext(ctx, "lsof", "-nPw", "-a", "-p", strings.Join(pids, ","), "-Fpfn").Output()
	seen := parseLsof(string(out))
	for i := range ps {
		if o, ok := seen[ps[i].PID]; ok {
			ps[i].Cwd, ps[i].Files, ps[i].FilesKnown = o.Cwd, o.Files, true
		}
	}
	return ps
}
