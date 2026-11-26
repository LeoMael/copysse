package gitsnap

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
)

// maxListed es cuántos ignorados sensibles se nombran como mucho.
const maxListed = 20

// sensitive dice si el nombre de un archivo suele llevar secretos: nunca
// viaja sin --with-file (ni con git, donde suele estar ignorado, ni con el
// árbol entero).
func sensitive(name string) bool {
	n := strings.ToLower(path.Base(name))
	switch {
	case n == ".env" || strings.HasPrefix(n, ".env."), n == ".envrc", n == ".npmrc", n == ".pypirc", n == ".netrc":
		return true
	case strings.HasSuffix(n, ".pem"), strings.HasSuffix(n, ".key"), strings.HasSuffix(n, ".p12"),
		strings.HasSuffix(n, ".pfx"), strings.HasPrefix(n, "id_rsa"), strings.HasPrefix(n, "id_ed25519"):
		return true
	}
	return strings.HasPrefix(n, "credentials") || strings.HasPrefix(n, "secrets.")
}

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
		files, err := walkTree(root)
		if err != nil {
			return nil, err
		}
		f.Ignored, f.Size, f.Dirty = files.sensitive, files.size, len(files.list)
		return f, nil
	}
	return f, inspectGit(open(ctx, root), f)
}

// inspectGit cuenta lo que no tiene commit y busca ignorados sensibles.
func inspectGit(r repo, f *domain.ProjectFacts) error {
	st, err := r.out("status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignore-submodules=all")
	if err != nil {
		return err
	}
	f.Dirty = countLines(st)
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
