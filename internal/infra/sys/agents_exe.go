package sys

import (
	"strings"

	"copysse/internal/domain"
)

// IsCommand es RunsCommand sin la duda: además, el ejecutable de verdad, si se
// sabe, concuerda. El nombre (argv[0]) lo elige quien arranca el proceso, así
// que no basta para pedirle que termine.
func IsCommand(p domain.Process, name, pkg string) bool {
	return RunsCommand(p, name, pkg) && exeFits(p.Exe, name, pkg)
}

// exeFits dice si el ejecutable exe puede ser la orden name: lo lleva en su
// nombre, está en una carpeta que se llama así (~/.local/share/claude/versions),
// en el paquete, o es un intérprete (una orden de node puede cambiarse el
// argv[0]). "" = no se sabe.
func exeFits(exe, name, pkg string) bool {
	exe = strings.ToLower(slashed(strings.TrimSuffix(exe, " (deleted)")))
	base := exe[strings.LastIndexByte(exe, '/')+1:]
	name, pkg = strings.ToLower(name), strings.ToLower(pkg)
	return exe == "" || strings.Contains(base, name) || strings.Contains(exe, "/"+name+"/") || strings.Contains(exe, pkg) ||
		interpreters[commandName(base)]
}

// CommandArgs son los argumentos de p para su orden: los de después del
// programa o del script de node.
func CommandArgs(p domain.Process) []string {
	if len(p.Argv) == 0 {
		return nil
	}
	if interpreters[commandName(p.Argv[0])] {
		for i, a := range p.Argv[1:] {
			if !strings.HasPrefix(a, "-") {
				return p.Argv[i+2:]
			}
		}
	}
	return p.Argv[1:]
}

func slashed(p string) string { return strings.ReplaceAll(p, `\`, "/") }
