package gitsnap

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"copysse/internal/infra/scratch"
	"copysse/internal/infra/sys"
)

// El árbol entero (rsync) respeta .gitignore si lo hay (auditoría B3): sin
// él viajaban node_modules, los entornos virtuales y lo que el proyecto
// ignora a propósito. Con un repositorio se usa el suyo (lo seguido viaja
// aunque coincida con un patrón); sin él (la carpeta de trabajo del
// servidor, o un proyecto sin git), un repositorio vacío temporal con el
// árbol como carpeta de trabajo, que lee los mismos .gitignore. Sin git
// instalado no se filtra nada.

// ignoreSet son las rutas ignoradas: archivos («a.log») y carpetas enteras
// («node_modules/», con «/» al final), como las da git.
type ignoreSet map[string]bool

// has dice si rel (una carpeta con dir) está ignorada. Un archivo lo está
// también si lo está alguna carpeta de las que lo contienen.
func (s ignoreSet) has(rel string, dir bool) bool {
	if len(s) == 0 {
		return false
	}
	if dir {
		return s[rel+"/"]
	}
	for i := strings.IndexByte(rel, '/'); i >= 0; i = next(rel, i) {
		if s[rel[:i+1]] {
			return true
		}
	}
	return s[rel]
}

// next es la posición de la siguiente «/» de rel después de i (-1 si no hay).
func next(rel string, i int) int {
	j := strings.IndexByte(rel[i+1:], '/')
	if j < 0 {
		return -1
	}
	return i + 1 + j
}

// ignoredTree lista lo que .gitignore deja fuera de root.
func ignoredTree(ctx context.Context, root string) (ignoreSet, error) {
	r, done, ok, err := ignoreRepo(ctx, root)
	if !ok || err != nil {
		return nil, err
	}
	defer done()
	out, err := r.raw(sys.GitCmd{Args: []string{"ls-files", "-z", "--others", "--ignored", "--exclude-standard",
		"--directory"}, Timeout: timeoutBig})
	if err != nil {
		return nil, fmt.Errorf("leer .gitignore: %w", err)
	}
	set := ignoreSet{}
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			set[p] = true
		}
	}
	return set, nil
}

// ignoreRepo es un git que lee los .gitignore de root: su repositorio, si
// es la raíz de uno, o uno vacío temporal con root como carpeta de trabajo
// (done lo borra). ok es false sin git instalado: no se filtra nada.
func ignoreRepo(ctx context.Context, root string) (r repo, done func(), ok bool, err error) {
	if _, err := exec.LookPath("git"); err != nil {
		return repo{}, nil, false, nil
	}
	r = openWork(ctx, root)
	if isGitRoot(ctx, root) {
		return r, func() {}, true, nil
	}
	tmp, clean, err := scratch.New("", "copysse-ignorados-")
	if err != nil {
		return repo{}, nil, false, err
	}
	if _, err := r.out("init", "-q", "--bare", tmp); err != nil {
		_ = clean()
		return repo{}, nil, false, fmt.Errorf("leer .gitignore: %w", err)
	}
	r.env = append(r.env, "GIT_DIR="+tmp, "GIT_WORK_TREE="+root)
	return r, func() { _ = clean() }, true, nil
}
