package desktop

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

func localKeysOf(ks []domain.LocalKey) []LocalKey {
	out := make([]LocalKey, 0, len(ks))
	for _, k := range ks {
		out = append(out, LocalKey{Path: k.Path, Name: san(k.Name), Type: san(k.Type), Fingerprint: san(k.Fingerprint), Dedicated: k.Dedicated})
	}
	return out
}

func sshHostsOf(ls []app.SSHHostLine) []SSHHost {
	out := make([]SSHHost, 0, len(ls))
	for _, l := range ls {
		h := l.Host
		out = append(out, SSHHost{Alias: san(h.Alias), User: san(h.User), Host: san(h.HostName), Port: h.Port,
			Identity: orEmpty(sanList(h.Identity)), ProxyJump: san(h.ProxyJump), Resolved: h.Resolved, Registered: san(l.Registered)})
	}
	return out
}

func sshDestOf(h *domain.SSHHost) *SSHDest {
	if h == nil {
		return nil
	}
	return &SSHDest{User: san(h.User), Host: san(h.HostName), Port: h.Port}
}
