package codex

import (
	"os"
	"slices"
	"time"

	"copysse/internal/domain"
	"copysse/internal/infra/jsonlog"
	"copysse/internal/infra/owned"
)

// summary es lo que se sabe de un rollout para gestionarlo.
type summary struct {
	*rollout
	log      transcript
	first    time.Time
	lastUsed time.Time
	messages int
	models   []string
	branch   string
	approx   []string
}

// sample resume el rollout con una muestra de él.
func (s *summary) sample() error {
	f, err := os.Open(s.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	sm, err := jsonlog.Read(f, s.Size)
	if err != nil {
		return err
	}
	s.BadLines = 0
	for _, l := range sm.Lines() {
		s.line(l)
	}
	if !sm.Whole {
		s.messages = sm.Scale(s.messages)
		s.approx = append(s.approx, domain.ApproxMessages)
	}
	return nil
}

// line incorpora una línea.
func (s *summary) line(b []byte) {
	l, msgs, ok := s.log.parse(b)
	if !ok {
		s.BadLines++
		return
	}
	if t, err := time.Parse(time.RFC3339Nano, l.Timestamp); err == nil {
		if s.first.IsZero() {
			s.first = t
		}
		s.lastUsed = t
	}
	if m := l.Payload.Model; l.Type == "turn_context" && m != "" && !slices.Contains(s.models, m) {
		s.models = append(s.models, m)
	}
	if b := l.Payload.Git.Branch; l.Type == "session_meta" && b != "" {
		s.branch = b
	}
	for _, m := range msgs {
		if m.Kind == domain.MsgText {
			s.messages++
		}
	}
}

// chat convierte el resumen, con el tamaño de todo lo suyo.
func (s *summary) chat(home string, all []*rollout, sizes *owned.Lister) domain.Chat {
	c := domain.Chat{Session: toSession(s.rollout), Created: s.StartedAt, LastUsed: s.lastUsed, Messages: s.messages,
		Approx: s.approx, Models: s.models, Branch: s.branch, BadLines: s.BadLines, Log: s.Path, LogSize: s.rollout.Size}
	if c.Created.IsZero() {
		c.Created = s.first
	}
	if c.Created.IsZero() {
		c.Approx = append(c.Approx, domain.ApproxCreated)
	}
	if c.LastUsed.IsZero() {
		c.Approx = append(c.Approx, domain.ApproxLastUsed)
	}
	if files, err := sizes.Files(owns(home, s.rollout, all)); err == nil {
		c.Size = files.Size()
	} else {
		c.Approx = append(c.Approx, domain.ApproxSize)
	}
	return c
}
