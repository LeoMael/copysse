package jsonv1

import "copysse/internal/app"

// CopysseInfo es el copysse del servidor respecto al de aquí.
type CopysseInfo struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version"` // "" = no está o no lo dice
	Here      string `json:"here"`
	// Outdated es null si no se puede saber; State lo dice entero: missing,
	// current, newer, outdated o unknown.
	Outdated *bool  `json:"outdated"`
	State    string `json:"state"`
}

// ServerUser es el usuario con el que entra copysse.
type ServerUser struct {
	Name      string `json:"name"`
	Dedicated bool   `json:"dedicated"`
	CanRoot   bool   `json:"can_root"`
}

func copysseInfo(c app.CopysseThere) CopysseInfo {
	out := CopysseInfo{Installed: c.State != app.CopysseMissing, Path: san(c.Path), Version: san(c.Version), Here: san(c.Here),
		State: string(c.State)}
	if c.State != app.CopysseUnknown {
		old := c.State == app.CopysseOutdated
		out.Outdated = &old
	}
	return out
}

// fill añade los datos de s (nil = ninguno).
func (d *ServerCheckData) fill(s *app.ServerStatus) {
	if s == nil {
		return
	}
	c, tmux, git := copysseInfo(s.Copysse), san(s.Tmux), san(s.Git)
	d.Copysse, d.Tmux, d.Git = &c, &tmux, &git
	d.User = &ServerUser{Name: san(s.User), Dedicated: s.Dedicated, CanRoot: s.CanRoot}
	d.Agents = map[string]string{}
	for k, v := range s.Agents {
		d.Agents[k] = san(v)
	}
	if s.FreeKB >= 0 {
		n := s.FreeKB << 10
		d.Free = &n
	}
}
