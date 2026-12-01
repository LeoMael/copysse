//go:build linux

package sys

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"copysse/internal/domain"
)

// userHZ son las unidades de /proc/<pid>/stat por segundo: 100 en todas las
// arquitecturas para las que se publica copysse.
const userHZ = 100

// maxCmdline es lo que se lee de la línea de órdenes.
const maxCmdline = 64 << 10

// userProcesses lee /proc: los procesos cuyo dueño es este usuario. Uno que
// termina mientras tanto se omite.
func userProcesses(ctx context.Context) ([]domain.Process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	boot := bootTime()
	var out []domain.Process
	for _, e := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pid, err := strconv.Atoi(e.Name())
		if err != nil || !ownedByMe("/proc/"+e.Name()) {
			continue
		}
		if p, ok := readProcess(pid, boot); ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func readProcess(pid int, boot time.Time) (domain.Process, bool) {
	dir := "/proc/" + strconv.Itoa(pid)
	ppid, ok := procParent(pid)
	if !ok {
		return domain.Process{}, false
	}
	data, err := os.ReadFile(dir + "/cmdline")
	if err != nil || len(data) == 0 || len(data) > maxCmdline {
		return domain.Process{}, false // un hilo del núcleo, un zombi o uno enorme
	}
	p := domain.Process{PID: pid, PPID: ppid, Started: startedAt(dir, boot)}
	for _, a := range bytes.Split(bytes.TrimRight(data, "\x00"), []byte{0}) {
		p.Argv = append(p.Argv, string(a))
	}
	p.Exe, _ = os.Readlink(dir + "/exe")
	return p, true
}

// startedAt es cuándo empezó: el campo 22 de stat, desde el arranque.
func startedAt(dir string, boot time.Time) time.Time {
	data, err := os.ReadFile(dir + "/stat")
	i := bytes.LastIndexByte(data, ')')
	if err != nil || i < 0 || boot.IsZero() {
		return time.Time{}
	}
	f := strings.Fields(string(data[i+1:]))
	if len(f) < 20 {
		return time.Time{}
	}
	ticks, err := strconv.ParseInt(f[19], 10, 64)
	if err != nil {
		return time.Time{}
	}
	return boot.Add(time.Duration(ticks) * time.Second / userHZ)
}

// bootTime es cuándo arrancó el equipo (btime de /proc/stat).
func bootTime() time.Time {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}
	}
	for _, l := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(l, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				return time.Unix(n, 0)
			}
		}
	}
	return time.Time{}
}

// describeProcesses añade la carpeta y los archivos abiertos.
func describeProcesses(_ context.Context, ps []domain.Process) []domain.Process {
	for i := range ps {
		dir := "/proc/" + strconv.Itoa(ps[i].PID)
		ps[i].Cwd, _ = os.Readlink(dir + "/cwd")
		ps[i].Files, ps[i].FilesKnown = openFiles(filepath.Join(dir, "fd"))
	}
	return ps
}

// openFiles son los archivos del disco que tiene abiertos un proceso.
func openFiles(fdDir string) ([]string, bool) {
	fds, err := os.ReadDir(fdDir)
	if err != nil {
		return nil, false
	}
	var out []string
	for _, fd := range fds {
		target, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
		switch {
		case err != nil && !os.IsNotExist(err) && err != syscall.ESRCH:
			return nil, false
		case err == nil && strings.HasPrefix(target, "/"):
			out = append(out, strings.TrimSuffix(target, " (deleted)"))
		}
	}
	return out, true
}
