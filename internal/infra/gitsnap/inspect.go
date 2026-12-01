package gitsnap

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/secretname"
	"copysse/internal/infra/sys"
)

// maxListed es cuántos ignorados sensibles se nombran como mucho.
const maxListed = 20

// sensitive dice si el nombre de un archivo suele llevar secretos: nunca
// viaja sin --with-file (ni con git, donde suele estar ignorado, ni con el
// árbol entero) ni se escribe al volver.
func sensitive(name string) bool { return secretname.Sensitive(name) }

// runtimeFiles: el archivo del proyecto que pide cada entorno (§5.4).
var runtimeFiles = []struct{ file, runtime string }{
	{"package.json", "node"}, {".nvmrc", "node"}, {"go.mod", "go"}, {"pyproject.toml", "python3"},
	{"requirements.txt", "python3"}, {"Cargo.toml", "cargo"}, {"Gemfile", "ruby"},
}

// inspect describe la carpeta del proyecto sin cambiar nada.
func inspect(ctx context.Context, root string) (*domain.ProjectFacts, error) {
	f := &domain.ProjectFacts{Git: isGitRoot(ctx, root)}
	for _, rf := range runtimeFiles {
		if fileExists(filepath.Join(root, rf.file)) && !contains(f.Runtimes, rf.runtime) {
			f.Runtimes = append(f.Runtimes, rf.runtime)
		}
	}
	f.Submodules = fileExists(filepath.Join(root, ".gitmodules"))
	if data, err := os.ReadFile(filepath.Join(root, ".gitattributes")); err == nil {
		f.LFS = strings.Contains(string(data), "filter=lfs")
	}
	if !f.Git {
		files, err := walkLocal(ctx, root, nil)
		if err != nil {
			return nil, err
		}
		f.Ignored, f.Size, f.Dirty = files.sensitive, files.size, len(files.list)
		return f, nil
	}
	return f, inspectGit(open(ctx, root), f)
}

// inspectGit cuenta lo que no tiene commit y busca ignorados sensibles. Un
// repositorio con filtros de cifrado se rechaza ya aquí, antes de preguntar
// nada (filters.go).
func inspectGit(r repo, f *domain.ProjectFacts) error {
	lfs, err := r.checkFilters()
	if err != nil {
		return err
	}
	f.LFS = f.LFS || len(lfs) > 0
	st, err := r.raw(sys.GitCmd{Args: []string{"status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all",
		"--ignore-submodules=all"}})
	if err != nil {
		return err
	}
	f.Dirty = travelling(st)
	if f.Ignored, err = r.sensitiveLeft(); err != nil {
		return err
	}
	files, err := r.out("ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return err
	}
	for _, p := range strings.Split(files, "\x00") {
		if fi, err := os.Lstat(filepath.Join(r.git.Dir(), filepath.FromSlash(p))); p != "" && err == nil && fi.Mode().IsRegular() {
			f.Size += fi.Size()
		}
	}
	return nil
}

// travelling cuenta las entradas de `git status --porcelain=v1 -z
// --no-renames` que viajan en la foto: los sin seguimiento que suelen
// llevar secretos no entran sin --with-file (untrackedSensitive), así que
// no cuentan, como con el árbol entero.
func travelling(status string) int {
	n := 0
	for _, e := range strings.Split(status, "\x00") {
		if len(e) > 3 && !(e[:2] == "??" && sensitive(e[3:])) {
			n++
		}
	}
	return n
}

// sensitiveLeft son los archivos sensibles que no viajan: los ignorados y
// los sin seguimiento que la foto deja fuera.
func (r repo) sensitiveLeft() ([]string, error) {
	ign, err := r.out("ls-files", "-z", "--others", "--ignored", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	loose, err := r.untrackedSensitive()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range append(loose, strings.Split(ign, "\x00")...) {
		if p != "" && sensitive(p) && len(out) < maxListed {
			out = append(out, p)
		}
	}
	return out, nil
}

func fileExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
