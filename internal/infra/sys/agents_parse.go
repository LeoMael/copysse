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

// parsePS lee `ps -o pid=,ppid=,lstart=,command=`: dos números, los cinco
// campos de la fecha y la orden.
func parsePS(out string) []domain.Process {
	var ps []domain.Process
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		p := domain.Process{PID: pid, PPID: ppid, Argv: f[7:], Exe: f[7]}
		if t, err := time.ParseInLocation(psStart, strings.Join(f[2:7], " "), time.Local); err == nil {
			p.Started = t
		}
		ps = append(ps, p)
	}
	return ps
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
			seen[pid] = domain.Process{PID: pid}
		case 'f':
			fd = v
		case 'n':
			p := seen[pid]
			if fd == "cwd" {
				p.Cwd = v
			} else if strings.HasPrefix(v, "/") {
				p.Files = append(p.Files, v)
			}
			seen[pid] = p
		}
	}
	return seen
}
