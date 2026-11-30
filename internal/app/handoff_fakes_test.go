package app_test

import (
	"context"
	"errors"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func errorsAs(err error, target any) bool { return errors.As(err, target) }
func errorsIs(err, target error) bool     { return errors.Is(err, target) }

// fakeFacts es la sonda de un servidor con todo lo que pide un traspaso.
type fakeFacts struct{}

func (fakeFacts) Probe(context.Context, domain.Server) (*app.ServerFacts, error) {
	return &app.ServerFacts{OS: "Linux", Arch: "x86_64", FreeKB: 50 << 20, User: "copysse", UID: "1001", Dedicated: true,
		CopyssePath: "/home/copysse/.local/bin/copysse", HubExists: true, HubMode: "drwx------",
		Versions: map[string]string{"tmux": "tmux 3.4", "git": "git version 2.45.0", "claude": "2.1.332 (Claude Code)",
			"copysse": "copysse test"}, Tools: map[string]bool{}}, nil
}

type fakeRuntimes struct{}

func (fakeRuntimes) Versions(_ context.Context, names []string) map[string]string {
	out := map[string]string{}
	for _, n := range names {
		out[n] = "v1.0.0"
	}
	return out
}

// fakeTmux recuerda las sesiones: Start crea un panel vivo.
type fakeTmux struct {
	panes   map[string]*app.TmuxPane
	started []tmuxStart
	keys    []string
	killErr error // Kill falla con esto (y no cierra nada)
}

type tmuxStart struct {
	name, dir string
	argv      []string
}

func (f *fakeTmux) Start(_ context.Context, name, dir string, argv []string) error {
	f.started = append(f.started, tmuxStart{name: name, dir: dir, argv: argv})
	f.panes[name] = &app.TmuxPane{Exists: true, LastActivity: time.Now().Add(-time.Minute)}
	return nil
}

func (f *fakeTmux) Pane(_ context.Context, name string) (app.TmuxPane, error) {
	if p := f.panes[name]; p != nil {
		return *p, nil
	}
	return app.TmuxPane{}, nil
}

func (f *fakeTmux) SendKeys(_ context.Context, name string, keys []string) error {
	f.keys = append(f.keys, keys...)
	if p := f.panes[name]; p != nil {
		p.Dead = true
	}
	return nil
}

func (f *fakeTmux) Kill(_ context.Context, name string) error {
	if f.killErr != nil {
		return f.killErr
	}
	delete(f.panes, name)
	return nil
}

type fakeExec struct {
	dir       string
	argv, env []string
}

func (f *fakeExec) Exec(dir string, argv, env []string) error {
	f.dir, f.argv, f.env = dir, argv, env
	return nil
}
