//go:build !windows

package sys

import (
	"strconv"
	"strings"
	"time"

	"copysse/internal/domain"
)

// psStart es la forma de lstart de ps con LC_ALL=C (hora local).
const psStart = "Mon Jan 2 15:04:05 2006"

// parsePS lee `ps -o pid=,ppid=,lstart=,command=` (dos números, los cinco
// campos de la fecha y la orden) y `ps -o pid=,comm=` (el ejecutable). La
// orden sale partida por espacios, salvo el ejecutable si se sabe.
func parsePS(full, exes string) []domain.Process {
	exe := parseComm(exes)
	var ps []domain.Process
	for _, line := range strings.Split(full, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		p := domain.Process{PID: pid, PPID: ppid, Argv: f[7:], Exe: f[7], Split: true}
		if e := exe[pid]; e != "" {
			p.Exe, p.Argv = e, splitAfter(f[7:], e)
		}
		if t, err := time.ParseInLocation(psStart, strings.Join(f[2:7], " "), time.Local); err == nil {
			p.Started = t
		}
		ps = append(ps, p)
	}
	return ps
}

// parseComm es el ejecutable de cada proceso.
func parseComm(out string) map[int]string {
	exe := map[int]string{}
	for _, line := range strings.Split(out, "\n") {
		n, rest, ok := strings.Cut(strings.TrimSpace(line), " ")
		if pid, err := strconv.Atoi(n); ok && err == nil {
			exe[pid] = strings.TrimSpace(rest)
		}
	}
	return exe
}

// splitAfter junta las primeras palabras si forman exe.
func splitAfter(words []string, exe string) []string {
	n := len(strings.Fields(exe))
	if n > len(words) || strings.Join(words[:n], " ") != strings.Join(strings.Fields(exe), " ") {
		return words
	}
	return append([]string{exe}, words[n:]...)
}

// parseLsof lee `lsof -Fpfn`: la carpeta y los archivos de cada proceso.
func parseLsof(out string) map[int]domain.Process {
	seen := map[int]domain.Process{}
	pid, fd := 0, ""
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		v := line[1:]
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(v)
			seen[pid] = domain.Process{PID: pid, FilesKnown: true}
		case 'f':
			fd = v
			if fd == "NOFD" { // no se pudieron leer sus archivos
				p := seen[pid]
				p.FilesKnown = false
				seen[pid] = p
			}
		case 'n':
			p := seen[pid]
			switch {
			case fd == "cwd":
				p.Cwd = v
			case strings.HasPrefix(v, "/"):
				p.Files = append(p.Files, v)
			}
			seen[pid] = p
		}
	}
	return seen
}
