package codex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
	"copysse/internal/infra/owned"
	"copysse/internal/infra/sys"
)

var (
	_ app.ChatCatalog      = (*Tool)(nil)
	_ app.ChatInspector    = (*Tool)(nil)
	_ app.ChatOwner        = (*Tool)(nil)
	_ app.AgentTracker     = (*Tool)(nil)
	_ app.TranscriptReader = (*Tool)(nil)
)

// minIDPrefix es lo más corto que vale como principio de un id.
const minIDPrefix = 8

// ListChats (app.ChatCatalog) lista como ListSessions; de cada rollout solo
// lee la cabecera, el primer mensaje y, si es grande, sus dos puntas.
func (t *Tool) ListChats(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Chat, []domain.Warning, error) {
	all, warns, err := scanHome(acc.Home)
	if err != nil {
		return nil, nil, err
	}
	cwd := ""
	if !q.All && q.Cwd != "" {
		if cwd, err = sys.RealPath(q.Cwd); err != nil {
			return nil, nil, err
		}
	}
	var out []domain.Chat
	sizes := owned.New(acc.Home)
	for _, r := range all {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if !wanted(r, q, cwd) {
			continue
		}
		s := &summary{rollout: r}
		if err := s.sample(); err != nil {
			warns = append(warns, warning(domain.WarnPartial, "se omite %s: %v", r.Path, err))
			continue
		}
		out = append(out, s.chat(acc.Home, all, sizes))
	}
	return out, warns, nil
}

// FindChats (app.ChatCatalog), también entre las archivadas. Un subagente no
// es una conversación suelta: va con la suya.
func (t *Tool) FindChats(ctx context.Context, acc domain.Account, ref string) ([]domain.Chat, error) {
	all, _, err := scanHome(acc.Home)
	if err != nil {
		return nil, err
	}
	var out []domain.Chat
	sizes, ref := owned.New(acc.Home), strings.ToLower(ref)
	for _, r := range all {
		id := strings.ToLower(r.ID)
		if r.isSubagent() || id != ref && (len(ref) < minIDPrefix || !strings.HasPrefix(id, ref)) {
			continue
		}
		s := &summary{rollout: r}
		if err := s.sample(); err != nil {
			return nil, err
		}
		out = append(out, s.chat(acc.Home, all, sizes))
	}
	return out, ctx.Err()
}

// InspectChat (app.ChatInspector) lee el rollout entero.
func (t *Tool) InspectChat(ctx context.Context, acc domain.Account, c domain.Chat) (domain.Chat, error) {
	all, _, err := scanHome(acc.Home)
	if err != nil {
		return c, err
	}
	r, err := rolloutOf(all, c)
	if err != nil {
		return c, err
	}
	f, err := os.Open(r.Path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	s := &summary{rollout: r}
	r.BadLines = 0
	bad, err := jsonlog.Each(ctx, f, jsonlog.MaxLine, func(line []byte) error { s.line(line); return nil })
	if err != nil {
		return c, fmt.Errorf("leer la conversación %s: %w", short(c.ID), err)
	}
	r.BadLines += bad
	out := s.chat(acc.Home, all, owned.New(acc.Home))
	out.Running = c.Running
	return out, nil
}

// rolloutOf es el rollout de c entre los de la cuenta.
func rolloutOf(all []*rollout, c domain.Chat) (*rollout, error) {
	i := slices.IndexFunc(all, func(r *rollout) bool { return r.Path == c.Log && strings.EqualFold(r.ID, c.ID) })
	if i < 0 {
		return nil, errors.New("no encuentro la conversación de Codex " + short(c.ID))
	}
	return all[i], nil
}

// ChatFiles (app.ChatOwner): el rollout y los de sus subagentes de la misma
// carpeta, sus restos por id (addLeftovers, como la limpieza de un traspaso)
// y sus líneas de session_index.jsonl y history.jsonl. Los restos y las
// líneas de un id que tiene también otro rollout no entran. Las bases sqlite
// no se tocan.
func (t *Tool) ChatFiles(ctx context.Context, acc domain.Account, cs []domain.Chat) ([]app.ChatFiles, error) {
	if err := CheckAccountHome(acc); err != nil {
		return nil, err
	}
	all, _, err := scanHome(acc.Home)
	if err != nil {
		return nil, err
	}
	var out []app.ChatFiles
	for _, c := range cs {
		r, err := rolloutOf(all, c)
		if err != nil {
			return nil, err
		}
		files := app.ChatFiles{Log: r.Path, Owned: owns(acc.Home, r, all)}
		fam := family(all, r)
		for _, m := range fam {
			files.IDs = append(files.IDs, m.ID)
		}
		files.Subagents = files.IDs[1:]
		for _, m := range subagentsOf(all, r.ID) {
			if !slices.Contains(fam, m) {
				files.Apart = append(files.Apart, m.ID)
			}
		}
		out = append(out, files)
	}
	return out, ctx.Err()
}

// family son el rollout r y los de sus subagentes. De quién es un subagente
// lo dice su propio registro, que puede venir de otro equipo: uno de otra
// carpeta no es de la familia.
func family(all []*rollout, r *rollout) []*rollout {
	near := slices.DeleteFunc(slices.Clone(all), func(m *rollout) bool {
		return m.ID == r.ID || m.Cwd == "" || filepath.Clean(m.Cwd) != filepath.Clean(r.Cwd)
	})
	return append([]*rollout{r}, subagentsOf(near, r.ID)...)
}

// leftoverDirs son las carpetas de los restos por id.
var leftoverDirs = []string{shellSnapshots, "generated_images", "tui-thread-reference-capabilities"}

// OwnsPath (app.ChatOwner).
func (t *Tool) OwnsPath(rel string, shared bool) bool {
	if shared {
		return rel == IndexFile || rel == historyFile
	}
	if !filepath.IsLocal(filepath.FromSlash(rel)) || path.Clean(rel) != rel {
		return false
	}
	dir, rest, _ := strings.Cut(rel, "/")
	if dir == SessionsDir || dir == ArchivedDir {
		return rolloutRe.MatchString(path.Base(rest))
	}
	id, _, _ := strings.Cut(rest, ".")
	return slices.Contains(leftoverDirs, dir) && IsSessionID(id) && !strings.Contains(rest, "/")
}

// owns es lo que le pertenece a r.
func owns(home string, r *rollout, all []*rollout) app.SessionPurge {
	fam := family(all, r)
	others := map[string]bool{}
	for _, o := range all {
		if !slices.Contains(fam, o) {
			others[strings.ToLower(o.ID)], others[strings.ToLower(o.MetaID)] = true, true
		}
	}
	var p app.SessionPurge
	var ids []string
	for _, m := range fam {
		p.Paths = append(p.Paths, m.Path)
		if others[strings.ToLower(m.ID)] {
			continue
		}
		addLeftovers(&p, home, m.ID)
		ids = append(ids, m.ID, strings.ToLower(m.ID))
		if m.MetaID != "" && !others[strings.ToLower(m.MetaID)] {
			ids = append(ids, m.MetaID)
		}
	}
	if len(ids) > 0 {
		p.Lines = []app.PurgeLines{{Path: filepath.Join(home, IndexFile), Key: []string{"id"}, Values: ids},
			{Path: filepath.Join(home, historyFile), Key: []string{"session_id"}, Values: ids}}
	}
	return p
}

// notAgent son los modos de `codex` que no llevan ninguna conversación.
// mcp-server y app-server sí las llevan (las de otro programa).
var notAgent = map[string]bool{"mcp": true, "login": true, "logout": true, "completion": true, "features": true, "--version": true,
	"-V": true, "--help": true, "-h": true}

// AgentProcess (app.AgentTracker).
func (t *Tool) AgentProcess(p domain.Process) bool {
	args := sys.CommandArgs(p)
	return sys.RunsCommand(p, filepath.Base(t.bin()), "@openai/codex") && (len(args) == 0 || !notAgent[args[0]])
}

// GenuineAgent (app.AgentProver).
func (t *Tool) GenuineAgent(p domain.Process) bool {
	return t.AgentProcess(p) && sys.IsCommand(p, filepath.Base(t.bin()), "@openai/codex")
}

// OpenChats (app.AgentTracker): Codex no apunta en ningún sitio qué tiene
// abierto, pero mantiene abierto el rollout: se mira qué archivos tiene cada
// proceso. Donde eso no se puede saber (Windows), no hay ninguna; la app no
// borra entonces conversaciones mientras haya un Codex abierto.
func (t *Tool) OpenChats(ctx context.Context, acc domain.Account, procs []domain.Process) ([]domain.OpenChat, error) {
	real, err := sys.RealPath(acc.Home)
	if err != nil {
		return nil, err
	}
	var out []domain.OpenChat
	for _, p := range procs {
		for _, f := range p.Files {
			// Dentro de la cuenta, o en la papelera (que conserva la ruta
			// entera) mientras se está moviendo.
			id, _, ok := ParseRolloutName(filepath.Base(f))
			if ok && (contains(f, acc.Home) || contains(f, real)) {
				out = append(out, domain.OpenChat{ID: id, PID: p.PID, Cwd: p.Cwd})
			}
		}
	}
	return out, ctx.Err()
}

func contains(path, dir string) bool {
	return strings.Contains(path, filepath.Clean(dir)+string(filepath.Separator))
}
