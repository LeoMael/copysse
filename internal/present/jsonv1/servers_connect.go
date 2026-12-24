package jsonv1

import (
	"errors"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// HostKeyData es data.host_key del error host_key_unknown.
type HostKeyData struct {
	Host        string `json:"host"`
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
}

type hostKeyError struct {
	HostKey HostKeyData `json:"host_key"`
}

// hostKeyOf son los datos de una huella sin aceptar (nil si err es otro).
func hostKeyOf(err error) any {
	var hk *app.HostKeyUnknown
	if !errors.As(err, &hk) {
		return nil
	}
	return hostKeyError{HostKeyData{Host: san(hk.Host), Type: san(hk.KeyType), Fingerprint: hk.Fingerprint}}
}

// LocalKey es una fila de `server keys`.
type LocalKey struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Fingerprint string `json:"fingerprint"`
	Dedicated   bool   `json:"dedicated"`
}

// ServerKeysData es `server keys`.
type ServerKeysData struct {
	Dir  string     `json:"dir"`
	Keys []LocalKey `json:"keys"`
}

// ServerKeys traduce Servers.LocalKeys.
func ServerKeys(r *app.LocalKeysResult) ServerKeysData {
	out := ServerKeysData{Dir: r.Dir, Keys: []LocalKey{}}
	for _, k := range r.Keys {
		out.Keys = append(out.Keys, LocalKey{Path: san(k.Path), Name: san(k.Name), Type: k.Type, Fingerprint: k.Fingerprint, Dedicated: k.Dedicated})
	}
	return out
}

// SSHHost es una fila de `server ssh-hosts`.
type SSHHost struct {
	Alias      string   `json:"alias"`
	User       string   `json:"user"`
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	Identity   []string `json:"identity"`
	ProxyJump  string   `json:"proxy_jump"`
	Resolved   bool     `json:"resolved"`
	Registered string   `json:"registered"` // el servidor de copysse que ya usa ese alias
}

// SSHHostsData es `server ssh-hosts`.
type SSHHostsData struct {
	Hosts []SSHHost `json:"hosts"`
}

// SSHHosts traduce Servers.SSHHosts.
func SSHHosts(list []app.SSHHostLine) SSHHostsData {
	out := SSHHostsData{Hosts: []SSHHost{}}
	for _, l := range list {
		h := SSHHost{Alias: san(l.Host.Alias), User: san(l.Host.User), Host: san(l.Host.HostName), Port: l.Host.Port,
			Identity: sanList(l.Host.Identity), ProxyJump: san(l.Host.ProxyJump), Resolved: l.Host.Resolved, Registered: l.Registered}
		if h.Identity == nil {
			h.Identity = []string{}
		}
		out.Hosts = append(out.Hosts, h)
	}
	return out
}

// ResolvedTarget es a dónde lleva un servidor según ssh.
type ResolvedTarget struct {
	User string `json:"user"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

func resolvedOf(h *domain.SSHHost) *ResolvedTarget {
	if h == nil {
		return nil
	}
	return &ResolvedTarget{User: san(h.User), Host: san(h.HostName), Port: h.Port}
}

// ServerUseData es `server use`.
type ServerUseData struct {
	Name       string `json:"name"`
	LastUsed   bool   `json:"last_used"`
	Default    bool   `json:"default"`
	Connection string `json:"connection"`
}

// ServerUse traduce Servers.Use.
func ServerUse(r *app.ServerUseResult) ServerUseData {
	return ServerUseData{Name: r.Server.Name, LastUsed: true, Default: r.Server.Default, Connection: string(r.Conn)}
}

// ServerDisconnectData es `server disconnect`.
type ServerDisconnectData struct {
	Name         string `json:"name"`
	WasConnected bool   `json:"was_connected"`
}

// ServerDisconnect traduce Servers.Disconnect.
func ServerDisconnect(r *app.ServerDisconnectResult) ServerDisconnectData {
	return ServerDisconnectData{Name: r.Name, WasConnected: r.WasConnected}
}

// ServerForgetData es `server forget`.
type ServerForgetData struct {
	Name         string `json:"name"`
	Disconnected bool   `json:"disconnected"`
	Keys         string `json:"keys"` // kept | removed
	LocalKeys    int    `json:"local_keys"`
}

// ServerForget traduce Servers.Forget.
func ServerForget(r *app.ServerForgetResult) ServerForgetData {
	keys := "kept"
	if r.Keys == app.ForgetKeysRemove {
		keys = "removed"
	}
	return ServerForgetData{Name: r.Name, Disconnected: r.Disconnected, Keys: keys, LocalKeys: r.LocalKeys}
}

// ServerInstallKeyData es `server install-key`.
type ServerInstallKeyData struct {
	Server     string `json:"server"`
	Key        string `json:"key"`
	KeyCreated bool   `json:"key_created"`
	KeyAdded   bool   `json:"key_added"`
	Restricted bool   `json:"restricted"`
	Verified   bool   `json:"verified"`
}

// ServerInstallKey traduce Servers.InstallKey.
func ServerInstallKey(r *app.ServerInstallKeyResult) ServerInstallKeyData {
	return ServerInstallKeyData{Server: r.Server.Name, Key: r.Key.Private, KeyCreated: r.KeyCreated, KeyAdded: r.KeyAdded,
		Restricted: r.Restricted, Verified: r.Verified}
}

// connectPreviewOf traduce las vistas previas de conectar (nil si no es una).
func connectPreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.HostKeyPreview:
		return &Preview{Kind: "host_key", Server: v.Server.Name, Target: v.Server.Target, Key: v.Key.Fingerprint}
	case *app.ServerInstallKeyPreview:
		out := &Preview{Kind: "install_key", Server: v.Server.Name, Target: v.Server.Target, NewKey: v.Key == nil}
		if v.Key != nil {
			out.Key = v.Key.Path
		}
		return out
	}
	return nil
}
