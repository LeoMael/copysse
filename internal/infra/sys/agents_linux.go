//go:build linux

package sys

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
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
		if err != nil || !OwnedByMe("/proc/"+e.Name()) {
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
	p := domain.Process{PID: pid, PPID: ppid, Started: startedAt(dir, boot)}
	p.Exe, _ = os.Readlink(dir + "/exe")
	// Entera, por larga que sea: un agente puede llevar todo su encargo en un
	// argumento. Vacía y sin ejecutable es un hilo del núcleo o un zombi.
	data, _ := os.ReadFile(dir + "/cmdline")
	if data = bytes.TrimRight(data, "\x00"); len(data) > 0 {
		for _, a := range bytes.Split(data, []byte{0}) {
			p.Argv = append(p.Argv, string(a))
		}
	} else if p.Exe != "" {
		p.Argv = []string{p.Exe}
	}
	return p, len(p.Argv) > 0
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

// describeProcesses añade la carpeta y los archivos abiertos, y quita los
// que ya terminaron.
func describeProcesses(_ context.Context, ps []domain.Process) []domain.Process {
	var out []domain.Process
	for _, p := range ps {
		dir := "/proc/" + strconv.Itoa(p.PID)
		p.Cwd, _ = os.Readlink(dir + "/cwd")
		p.Files, p.FilesKnown = openFiles(filepath.Join(dir, "fd"))
		if hasEnded(dir) {
			continue // mientras se miraba: no tiene nada abierto
		}
		out = append(out, p)
	}
	return out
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
		case err != nil && !endedErr(err):
			return nil, false
		case err == nil && strings.HasPrefix(target, "/"):
			out = append(out, strings.TrimSuffix(target, " (deleted)"))
		}
	}
	return out, true
}

// hasEnded dice si el proceso de dir terminó (también si es un zombi).
func hasEnded(dir string) bool {
	data, err := os.ReadFile(dir + "/stat")
	if err != nil {
		return endedErr(err)
	}
	f := strings.Fields(string(data[bytes.LastIndexByte(data, ')')+1:]))
	return len(f) > 0 && (f[0] == "Z" || f[0] == "X")
}

// endedErr dice si err es porque el proceso (o ese archivo suyo) ya no está.
func endedErr(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH)
}
