package claude

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/jsonlog"
)

// planUse apunta qué registros nombran cada plan que existe (slug → registro).
type planUse map[string]map[string]bool

// keepSharedPlans quita de files los planes que nombra otro registro de la
// cuenta (una conversación y su rama comparten el plan). Si no se puede
// mirar, se quitan todos.
func keepSharedPlans(ctx context.Context, home string, files []app.ChatFiles) error {
	use := planUse{}
	for _, f := range files {
		for _, path := range f.Owned.Paths {
			if filepath.Dir(path) == plansDir(home) && exist(path) {
				use[planSlug(path)] = map[string]bool{}
			}
		}
	}
	known := len(use) == 0 || use.scan(ctx, home) == nil
	if err := ctx.Err(); err != nil {
		return err
	}
	for i := range files {
		own := strings.TrimSuffix(files[i].Log, ".jsonl")
		files[i].Owned = withoutPlans(files[i].Owned, plansDir(home), func(slug string) bool {
			return known && use.only(slug, own)
		})
	}
	return nil
}

func exist(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func planSlug(path string) string { return strings.TrimSuffix(filepath.Base(path), ".md") }

// withoutPlans es p solo con los planes (de dir) que deja mine.
func withoutPlans(p app.SessionPurge, dir string, mine func(slug string) bool) app.SessionPurge {
	var paths []string
	for _, path := range p.Paths {
		if filepath.Dir(path) != dir || mine(planSlug(path)) {
			paths = append(paths, path)
		}
	}
	var match []app.PurgeMatch
	for _, m := range p.Match {
		if m.Dir != dir || mine(strings.TrimSuffix(m.Prefix, "-agent-")) {
			match = append(match, m)
		}
	}
	p.Paths, p.Match = paths, match
	return p
}

// only dice si el plan slug existe y solo lo nombra la conversación own (su
// registro o los de su carpeta hermana).
func (u planUse) only(slug, own string) bool {
	logs, ok := u[slug]
	for log := range logs {
		if log != own+".jsonl" && !strings.HasPrefix(log, own+string(filepath.Separator)) {
			return false
		}
	}
	return ok
}

// scan mira una vez todos los registros de la cuenta.
func (u planUse) scan(ctx context.Context, home string) error {
	err := filepath.WalkDir(projectsDir(home), func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() || !strings.HasSuffix(p, ".jsonl") {
			return err
		}
		return u.grep(ctx, p)
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// slugKey va delante del nombre del plan en cada línea.
var slugKey = []byte(`"slug":"`)

// grep apunta los planes que nombra el registro p, sin descodificarlo. Una
// línea demasiado larga para leerla es un error: no se sabe qué nombra.
func (u planUse) grep(ctx context.Context, p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	long, err := jsonlog.Each(ctx, f, jsonlog.MaxLine, func(line []byte) error {
		for {
			i := bytes.Index(line, slugKey)
			if i < 0 {
				return nil
			}
			line = line[i+len(slugKey):]
			end := bytes.IndexByte(line, '"')
			if end < 0 {
				return nil
			}
			if logs, ok := u[string(line[:end])]; ok {
				logs[p] = true
			}
		}
	})
	if err == nil && long > 0 {
		err = errors.New("una línea es demasiado larga")
	}
	return err
}
