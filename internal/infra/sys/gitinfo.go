package sys

import (
	"context"
	"path/filepath"
	"strconv"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Git resume el repositorio que contiene dir para avisar antes de mover una
// sesión. Devuelve nil si dir no está en un repo o git no está instalado.
// Root es la raíz que usa la memoria (la del repo principal, compartida entre
// worktrees); TopLevel, la del worktree. Unpushed es -1 sin rama remota.
// Dirty solo mira archivos seguidos (ver gitRunner.isDirty). Todas las
// llamadas a git van endurecidas contra configuración hostil (gitrun.go).
func Git(ctx context.Context, dir string) *domain.GitInfo {
	g := newGitRunner(ctx, dir)
	top, err := g.run("rev-parse", "--show-toplevel")
	if err != nil || top == "" {
		return nil
	}
	info := &domain.GitInfo{TopLevel: filepath.Clean(top), Root: filepath.Clean(top)}
	if common, err := g.run("rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil &&
		filepath.Base(common) == ".git" {
		info.Root = filepath.Dir(filepath.Clean(common))
	}
	// El remoto nunca lleva credenciales (https://token@host/…): viaja en el
	// manifiesto de cada paquete (auditoría M1 de la fase 2).
	remote, _ := g.run("remote", "get-url", "origin")
	info.Remote = text.StripRemoteCredentials(remote)
	info.Branch, _ = g.run("rev-parse", "--abbrev-ref", "HEAD")
	info.Head, _ = g.run("rev-parse", "HEAD")
	info.Dirty = g.isDirty()
	info.Unpushed = -1
	if n, err := g.run("rev-list", "--count", "@{u}..HEAD"); err == nil {
		info.Unpushed, _ = strconv.Atoi(n)
	}
	return info
}
