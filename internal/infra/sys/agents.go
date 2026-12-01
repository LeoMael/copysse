package sys

import (
	"context"
	"os"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Processes lista los procesos de este usuario (app.ProcessLister): en Linux
// y macOS con su carpeta y sus archivos abiertos; en Windows, solo el
// ejecutable y cuándo empezó. Nunca los de otros usuarios ni este mismo.
type Processes struct{}

var _ app.ProcessLister = Processes{}

// Processes (app.ProcessLister).
func (Processes) Processes(ctx context.Context, match func(domain.Process) bool) ([]domain.Process, error) {
	all, err := userProcesses(ctx)
	if err != nil {
		return nil, err
	}
	var out []domain.Process
	for _, p := range all {
		if p.PID != os.Getpid() && match(p) {
			out = append(out, p)
		}
	}
	return describeProcesses(ctx, out), ctx.Err()
}

// interpreters ejecutan un programa que va en su primer argumento.
var interpreters = map[string]bool{"node": true, "nodejs": true, "bun": true, "deno": true}

// RunsCommand dice si p es la orden name (p. ej. «claude»): por su nombre,
// por su ejecutable o como un script de node cuya ruta lo lleva o contiene
// pkg. Ante la duda (una orden partida por espacios), lo es.
func RunsCommand(p domain.Process, name, pkg string) bool {
	if len(p.Argv) == 0 {
		return false
	}
	first := commandName(p.Argv[0])
	if first == name || commandName(p.Exe) == name {
		return true
	}
	if !interpreters[first] && !interpreters[commandName(p.Exe)] {
		return false
	}
	for i, a := range p.Argv[1:] {
		if strings.HasPrefix(a, "-") {
			continue
		}
		for _, script := range scripts(p, i+1) {
			if commandName(script) == name || strings.Contains(strings.ReplaceAll(script, `\`, "/"), pkg) {
				return true
			}
		}
		return false
	}
	return false
}

// scripts es el argumento i, y si la orden está partida por espacios, también
// junto con las palabras siguientes que pueden ser de la misma ruta.
func scripts(p domain.Process, i int) []string {
	out := []string{p.Argv[i]}
	if !p.Split || !strings.HasPrefix(p.Argv[i], "/") {
		return out
	}
	for _, next := range p.Argv[i+1:] {
		if strings.HasPrefix(next, "-") || strings.HasPrefix(next, "/") {
			break
		}
		out = append(out, out[len(out)-1]+" "+next)
	}
	return out
}

// commandName es el nombre de una orden, sin carpeta ni extensión.
func commandName(p string) string {
	p = p[strings.LastIndexAny(p, `/\`)+1:]
	for _, ext := range []string{".exe", ".js", ".cmd"} {
		p = strings.TrimSuffix(p, ext)
	}
	return p
}
