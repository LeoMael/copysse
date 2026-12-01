package claude

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// ChatFiles (app.ChatOwner): el registro, su carpeta hermana y los restos
// por id de la limpieza de un traspaso (addLeftovers). La memoria del
// proyecto nunca entra; los restos, solo si el id no está también en otro
// proyecto, y un plan, solo si ninguna otra conversación lo nombra. Lo
// escrito (history.jsonl) se queda: es de la cuenta.
func (t *Tool) ChatFiles(ctx context.Context, acc domain.Account, cs []domain.Chat) ([]app.ChatFiles, error) {
	var out []app.ChatFiles
	for _, c := range cs {
		f, err := ownFiles(acc.Home, c)
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, keepSharedPlans(ctx, acc.Home, out)
}

func ownFiles(home string, c domain.Chat) (*app.ChatFiles, error) {
	enc := c.Extra[ExtraProjectDir]
	want := filepath.Join(projectsDir(home), enc, c.ID+".jsonl")
	if !isSessionID(c.ID) || enc == "" || filepath.Base(enc) != enc || filepath.Clean(c.Log) != want {
		return nil, fmt.Errorf("conversación no válida: %s", short(c.ID))
	}
	out := &app.ChatFiles{Log: want, IDs: []string{c.ID}, Owned: app.SessionPurge{Paths: logPaths(want)}}
	if !inOtherProject(home, enc, c.ID) {
		addLeftovers(&out.Owned, home, want, c.ID)
	}
	return out, nil
}

// logPaths son el registro y su carpeta hermana (subagentes, resultados…).
func logPaths(log string) []string { return []string{log, strings.TrimSuffix(log, ".jsonl")} }

// noLog no se puede abrir: addLeftovers no lee el registro entero para buscar
// sus planes (ya se conocen).
const noLog = "\x00"

// owns es lo que le pertenece a s para medirlo (ChatFiles sin buscar quién
// más nombra sus planes); shared: el id está también en otro proyecto.
func (s *summary) owns(home string, shared bool) app.SessionPurge {
	p := app.SessionPurge{Paths: logPaths(s.Path)}
	if shared {
		return p
	}
	addLeftovers(&p, home, noLog, s.ID)
	for _, slug := range s.Slugs {
		if len(slug) <= 200 && slugRe.MatchString(slug) {
			p.Paths = append(p.Paths, filepath.Join(plansDir(home), slug+".md"))
		}
	}
	return p
}

// idCopies cuenta en cuántos proyectos está cada id.
func idCopies(home string) map[string]int {
	out := map[string]int{}
	dirs, _ := projectDirs(home, "")
	for _, d := range dirs {
		paths, _ := sessionFiles(d)
		for _, p := range paths {
			out[filepath.Base(p)]++
		}
	}
	return out
}

func plansDir(home string) string { return filepath.Join(home, "plans") }
