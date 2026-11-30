package hub

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Probe observa el servidor en una sola llamada ssh: sistema, órdenes
// básicas, versiones (tmux, git, copysse y agentes con la shell de login),
// espacio libre y permisos del almacén. Los textos vienen saneados.
func (c Client) Probe(ctx context.Context, s domain.Server) (*app.ServerFacts, error) {
	out, err := c.small(ctx, s, "probe", nil, nil, maxSmall)
	if err != nil {
		return nil, err
	}
	return parseProbe(string(out)), nil
}

func parseProbe(out string) *app.ServerFacts {
	f := &app.ServerFacts{Tools: map[string]bool{}, Versions: map[string]string{}}
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = text.Trunc(text.Sanitize(strings.TrimSpace(v)), 200)
		probeField(f, k, v)
	}
	return f
}

// probeSetters guardan cada clave de `probe` en ServerFacts.
var probeSetters = map[string]func(*app.ServerFacts, string){
	"os":        func(f *app.ServerFacts, v string) { f.OS = v },
	"arch":      func(f *app.ServerFacts, v string) { f.Arch = v },
	"df":        func(f *app.ServerFacts, v string) { f.FreeKB = dfAvail(v) },
	"hub":       func(f *app.ServerFacts, v string) { f.HubExists = v == "1" },
	"mode":      func(f *app.ServerFacts, v string) { f.HubMode = lsMode(v) },
	"user":      func(f *app.ServerFacts, v string) { f.User = v },
	"uid":       func(f *app.ServerFacts, v string) { f.UID = v },
	"groups":    func(f *app.ServerFacts, v string) { f.Groups = strings.Fields(v) },
	"sudo":      func(f *app.ServerFacts, v string) { f.Sudo = v == "1" },
	"dedicated": func(f *app.ServerFacts, v string) { f.Dedicated = v == "1" },
	"gate":      func(f *app.ServerFacts, v string) { f.Gate = v == "1" },
	"open":      func(f *app.ServerFacts, v string) { f.OpenPerms, _ = strconv.Atoi(strings.TrimSpace(v)) },
	"path.copysse": func(f *app.ServerFacts, v string) {
		if binPathRe.MatchString(v) {
			f.CopyssePath = v
		}
	},
}

// binPathRe: una ruta absoluta sin nada que una shell interprete.
var binPathRe = regexp.MustCompile(`^/[A-Za-z0-9/._+-]+$`)

func probeField(f *app.ServerFacts, k, v string) {
	switch {
	case strings.HasPrefix(k, "tool."):
		f.Tools[strings.TrimPrefix(k, "tool.")] = v == "1"
	case strings.HasPrefix(k, "ver."):
		f.Versions[strings.TrimPrefix(k, "ver.")] = v
	case probeSetters[k] != nil:
		probeSetters[k](f, v)
	}
}

// lsMode son los 10 primeros caracteres de `ls -ld` (sin el "." o "+" de
// SELinux o de las ACL que algunos sistemas añaden).
func lsMode(v string) string {
	m, _, _ := strings.Cut(v, " ")
	if len(m) > 10 {
		m = m[:10]
	}
	return m
}

// dfAvail es la cuarta columna de `df -Pk` (KiB disponibles); -1 si no se sabe.
func dfAvail(line string) int64 {
	fields := strings.Fields(line)
	if len(fields) < 4 {
		return -1
	}
	n, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return -1
	}
	return n
}
