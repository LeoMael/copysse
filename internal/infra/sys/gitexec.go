package sys

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"copysse/internal/infra/text"
)

// GitCmd es una llamada a git endurecida (gitHardening, filtros anulados,
// sin hooks ni paginador) para quien maneja repositorios: infra/gitsnap.
type GitCmd struct {
	Args   []string
	Env    []string  // KEY=VALUE además del entorno de git (p. ej. GIT_INDEX_FILE)
	Stdin  io.Reader // nil = vacía
	Stdout io.Writer // nil = se captura (con tope)
	// Timeout de esta llamada (0 = el de Runner).
	Timeout time.Duration
	// OK son los códigos de salida que no son un error (además de 0): p.
	// ej. 1 en `merge-tree`, que indica conflictos.
	OK []int
}

// GitRepo ejecuta git en una carpeta con las protecciones de gitrun.go.
// Se construye con NewGitRepo, que lee (sin ejecutar nada) qué filtros
// define su configuración para anularlos.
type GitRepo struct{ g gitRunner }

// NewGitRepo prepara git en dir.
func NewGitRepo(ctx context.Context, dir string) GitRepo { return GitRepo{g: newGitRunner(ctx, dir)} }

// Dir es la carpeta del repositorio.
func (r GitRepo) Dir() string { return r.g.dir }

// Run ejecuta c y devuelve stdout (sin espacios a los lados) y el código
// de salida. Un código que no es 0 ni está en c.OK es un error con el
// final de stderr (saneado).
func (r GitRepo) Run(c GitCmd) (string, int, error) {
	full := append(gitHardening(), "-C", r.g.dir)
	run := Runner{Environ: func() []string { return gitEnv(r.g.overrides) }}
	var stderr strings.Builder
	out, err := run.Run(r.g.ctx, Cmd{Bin: "git", Args: append(full, c.Args...), Env: c.Env, Stdin: c.Stdin,
		Stdout: c.Stdout, Stderr: &limited{b: &stderr, max: 8 << 10}, Timeout: c.Timeout})
	if err != nil {
		return "", 0, err
	}
	if out.ExitCode != 0 && !containsInt(c.OK, out.ExitCode) {
		return "", out.ExitCode, fmt.Errorf("git %s terminó con código %d: %s", firstArg(c.Args), out.ExitCode,
			gitLastLine(stderr.String()))
	}
	return strings.TrimSpace(string(out.Stdout)), out.ExitCode, nil
}

// Out es Run de args sin más opciones: la salida, o el error.
func (r GitRepo) Out(args ...string) (string, error) {
	s, _, err := r.Run(GitCmd{Args: args})
	return s, err
}

func containsInt(list []int, n int) bool {
	for _, v := range list {
		if v == n {
			return true
		}
	}
	return false
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func gitLastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	l := strings.TrimSpace(lines[len(lines)-1])
	if len(l) > 200 {
		l = l[:200]
	}
	return text.Sanitize(l)
}

// limited guarda como mucho max bytes de stderr.
type limited struct {
	b   *strings.Builder
	max int
}

func (l *limited) Write(p []byte) (int, error) {
	if room := l.max - l.b.Len(); room > 0 {
		if len(p) < room {
			room = len(p)
		}
		l.b.Write(p[:room])
	}
	return len(p), nil
}
