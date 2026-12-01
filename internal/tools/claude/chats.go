package claude

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
	"copysse/internal/infra/owned"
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

// ListChats (app.ChatCatalog) lista como ListSessions, pero de los registros
// grandes solo lee el principio y el final (jsonlog.Read).
func (t *Tool) ListChats(ctx context.Context, acc domain.Account, q app.SessionQuery) ([]domain.Chat, []domain.Warning, error) {
	dir := ""
	if !q.All {
		var err error
		if dir, err = cwdProjectDir(acc.Home, q.Cwd); errors.Is(err, errNoProjectDir) {
			return nil, nil, nil
		} else if err != nil {
			return nil, nil, err
		}
	}
	dirs, err := projectDirs(acc.Home, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("leer las conversaciones de %s: %w", acc.Home, err)
	}
	var paths []string
	var warns []domain.Warning
	for _, d := range dirs {
		ps, err := sessionFiles(d)
		if err != nil {
			warns = append(warns, skipWarning(d, err))
			continue
		}
		paths = append(paths, ps...)
	}
	chats, skipped, err := summarizeAll(ctx, acc.Home, paths)
	return chats, append(warns, skipped...), err
}

// FindChats (app.ChatCatalog).
func (t *Tool) FindChats(ctx context.Context, acc domain.Account, ref string) ([]domain.Chat, error) {
	dirs, err := projectDirs(acc.Home, "")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, d := range dirs {
		ps, err := sessionFiles(d)
		if err != nil {
			return nil, err
		}
		for _, p := range ps {
			id := strings.TrimSuffix(filepath.Base(p), ".jsonl")
			if id == ref || len(ref) >= minIDPrefix && strings.HasPrefix(id, ref) {
				paths = append(paths, p)
			}
		}
	}
	chats, warns, err := summarizeAll(ctx, acc.Home, paths)
	if err == nil && len(warns) > 0 {
		err = errors.New(warns[0].Text)
	}
	return chats, err
}

// summarizeAll resume los registros en paralelo, sin ordenar. Lo que
// desaparece mientras tanto se omite y lo ilegible, con un aviso.
func summarizeAll(ctx context.Context, home string, paths []string) ([]domain.Chat, []domain.Warning, error) {
	sums := make([]*summary, len(paths))
	errs := make([]error, len(paths))
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.NumCPU())
	for i := range paths {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			if errs[i] = ctx.Err(); errs[i] == nil {
				sums[i], errs[i] = summarize(paths[i])
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	var out []domain.Chat
	var warns []domain.Warning
	sizes, copies := owned.New(home), idCopies(home)
	for i, s := range sums {
		switch {
		case errors.Is(errs[i], fs.ErrNotExist):
		case errs[i] != nil:
			warns = append(warns, skipWarning(paths[i], errs[i]))
		default:
			out = append(out, s.chat(home, sizes, copies[filepath.Base(paths[i])] > 1))
		}
	}
	return out, warns, nil
}

// InspectChat (app.ChatInspector) lee el registro entero.
func (t *Tool) InspectChat(ctx context.Context, acc domain.Account, c domain.Chat) (domain.Chat, error) {
	s, f, err := openSummary(c.Log)
	if err != nil {
		return c, err
	}
	defer f.Close()
	bad, err := jsonlog.Each(ctx, f, jsonlog.MaxLine, func(line []byte) error { s.line(line); return nil })
	if err != nil {
		return c, fmt.Errorf("leer la conversación %s: %w", short(c.ID), err)
	}
	s.BadLines += bad
	s.finish()
	out := s.chat(acc.Home, owned.New(acc.Home), inOtherProject(acc.Home, s.ProjectDir, s.ID))
	out.Running = c.Running
	return out, nil
}

// summary es lo que se sabe de una conversación para gestionarla.
type summary struct {
	*session
	log      transcript
	created  time.Time
	lastUsed time.Time
	messages int
	models   []string
	branch   string
	approx   []string
	logSize  int64
}

// openSummary abre el registro path (un archivo normal) para resumirlo.
func openSummary(path string) (*summary, *os.File, error) {
	if fi, err := os.Lstat(path); err != nil {
		return nil, nil, err
	} else if !fi.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s no es un archivo normal", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	s := &session{ID: strings.TrimSuffix(filepath.Base(path), ".jsonl"), ProjectDir: filepath.Base(filepath.Dir(path)),
		Path: path, Size: fi.Size(), ModTime: fi.ModTime(),
		seenCwd: map[string]bool{}, seenVer: map[string]bool{}, seenSlug: map[string]bool{}}
	return &summary{session: s, logSize: fi.Size()}, f, nil
}

// summarize resume un registro con una muestra de él.
func summarize(path string) (*summary, error) {
	s, f, err := openSummary(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sample, err := jsonlog.Read(f, s.logSize)
	if err != nil {
		return nil, err
	}
	for _, l := range sample.Lines() {
		s.line(l)
	}
	if !sample.Whole {
		s.messages = sample.Scale(s.messages)
		s.approx = append(s.approx, domain.ApproxMessages)
	}
	s.finish()
	return s, nil
}

// line incorpora una línea.
func (s *summary) line(b []byte) {
	s.scanLine(b)
	l, msgs, ok := s.log.parse(b)
	if !ok {
		return // scanLine ya la contó
	}
	if t, err := time.Parse(time.RFC3339Nano, l.Timestamp); err == nil {
		if s.created.IsZero() {
			s.created = t
		}
		s.lastUsed = t
	}
	if l.GitBranch != "" {
		s.branch = l.GitBranch
	}
	if m := l.Message.Model; m != "" && m != "<synthetic>" && !slices.Contains(s.models, m) {
		s.models = append(s.models, m)
	}
	for _, m := range msgs {
		if m.Kind == domain.MsgText && !m.Sidechain {
			s.messages++
		}
	}
}

// finish completa lo que no dijo ninguna línea.
func (s *summary) finish() {
	s.LaunchCwd = launchCwd(s.Cwds, s.ProjectDir)
	if s.created.IsZero() {
		s.approx = append(s.approx, domain.ApproxCreated)
	}
	if s.lastUsed.IsZero() {
		s.approx = append(s.approx, domain.ApproxLastUsed)
	}
}

// chat convierte el resumen, con el tamaño de todo lo suyo (shared: su id
// está también en otro proyecto).
func (s *summary) chat(home string, sizes *owned.Lister, shared bool) domain.Chat {
	c := domain.Chat{Session: toDomain(s.session), Created: s.created, LastUsed: s.lastUsed, Messages: s.messages,
		Approx: s.approx, Models: s.models, Branch: s.branch, BadLines: s.BadLines, Log: s.Path, LogSize: s.logSize}
	if files, err := sizes.Files(s.owns(home, shared)); err == nil {
		c.Size = files.Size()
	} else {
		c.Approx = append(c.Approx, domain.ApproxSize)
	}
	return c
}
