package jsonv1

import (
	"copysse/internal/app"
)

// ServerAddData es `server add`.
type ServerAddData struct {
	Name    string `json:"name"`
	Target  string `json:"target"`
	Default bool   `json:"default"`
	Space   string `json:"space"`
	Created bool   `json:"created"`
}

// ServerAdd traduce el resultado de Servers.Add.
func ServerAdd(r *app.ServerAddResult) ServerAddData {
	return ServerAddData{Name: r.Server.Name, Target: r.Server.Target, Default: r.Server.Default, Space: r.Space, Created: r.Created}
}

// ServerEntry es una fila de `server ls`.
type ServerEntry struct {
	Name     string   `json:"name"`
	Target   string   `json:"target"`
	Default  bool     `json:"default"`
	HubDir   string   `json:"hub_dir"`
	Identity string   `json:"identity,omitempty"`
	Spaces   []string `json:"spaces"`
	Team     string   `json:"team,omitempty"` // el servidor es el usuario de ese grupo
}

// ServerListData es `server ls`.
type ServerListData struct {
	Servers []ServerEntry `json:"servers"`
}

// ServerList traduce Servers.List.
func ServerList(list []app.ServerEntry) ServerListData {
	out := ServerListData{Servers: []ServerEntry{}}
	for _, e := range list {
		spaces := e.Spaces
		if spaces == nil {
			spaces = []string{}
		}
		out.Servers = append(out.Servers, ServerEntry{Name: e.Server.Name, Target: e.Server.Target, Default: e.Server.Default,
			HubDir: e.Server.Hub(), Identity: e.Server.Identity, Spaces: spaces, Team: e.Server.Team})
	}
	return out
}

// ServerRemoveData es `server rm`.
type ServerRemoveData struct {
	Name             string `json:"name"`
	Purged           bool   `json:"purged"`
	LocalKeysRemoved int    `json:"local_keys_removed"`
}

// ServerRemove traduce Servers.Remove.
func ServerRemove(r *app.ServerRemoveResult) ServerRemoveData {
	return ServerRemoveData{Name: r.Name, Purged: r.Purged, LocalKeysRemoved: r.KeysFound}
}

// Check es una comprobación del servidor.
type Check struct {
	ID     string `json:"id"`
	Level  string `json:"level"`
	Text   string `json:"text"`
	Fix    string `json:"fix,omitempty"`
	Danger bool   `json:"danger,omitempty"`
}

// ServerCheckData es `server check`.
type ServerCheckData struct {
	Checks []Check `json:"checks"`
	Fixed  bool    `json:"fixed"`
}

var levelNames = map[app.CheckLevel]string{app.CheckOK: "ok", app.CheckWarn: "warn", app.CheckFail: "fail", app.CheckInfo: "info"}

// ServerCheck traduce Servers.Check.
func ServerCheck(r *app.ServerCheckResult) ServerCheckData {
	out := ServerCheckData{Checks: []Check{}, Fixed: r.Fixed}
	for _, c := range r.Checks {
		out.Checks = append(out.Checks, Check{ID: c.Kind, Level: levelNames[c.Level], Text: san(c.Msg), Fix: san(c.Detail), Danger: c.Danger})
	}
	return out
}

// ServerSetupData es `server setup`.
type ServerSetupData struct {
	Server         string `json:"server"`
	Admin          string `json:"admin"`
	Target         string `json:"target"`
	User           string `json:"user"`
	UserCreated    bool   `json:"user_created"`
	UserAdopted    bool   `json:"user_adopted"`
	KeyAdded       bool   `json:"key_added"`
	KeyCreated     bool   `json:"key_created"`
	Key            string `json:"key"`
	PasswordLocked bool   `json:"password_locked"`
	Sudo           bool   `json:"sudo"`
	Linger         string `json:"linger"`
	Home           string `json:"home"`
	Registered     bool   `json:"registered"`
	AlreadyKnown   bool   `json:"already_registered"`
	SpaceCreated   bool   `json:"space_created"`
	// Solo con --team: el grupo, el miembro cuya llave se añadió o se
	// quitó, cuántas llaves quedan y cuántas líneas ajenas a la puerta se
	// quitaron de authorized_keys.
	Team          string `json:"team,omitempty"`
	Member        string `json:"member,omitempty"`
	MemberRemoved bool   `json:"member_removed,omitempty"`
	Members       int    `json:"members,omitempty"`
	DroppedKeys   int    `json:"dropped_keys,omitempty"`
}

// ServerSetup traduce Servers.Setup.
func ServerSetup(r *app.ServerSetupResult) ServerSetupData {
	d := ServerSetupData{Server: r.Server.Name, Admin: r.Preview.Admin, Target: r.Preview.Target, User: r.Preview.User, KeyCreated: r.KeyCreated,
		Key: r.Key.Path, AlreadyKnown: r.Existing}
	if f := r.Facts; f != nil {
		d.UserCreated, d.KeyAdded, d.PasswordLocked, d.Sudo, d.Linger, d.Home = f.Created, f.KeyAdded, f.PasswordLocked,
			f.HasSudo, san(f.Linger), san(f.Home)
		d.UserAdopted = f.Adopted
	}
	if reg := r.Registered; reg != nil {
		d.Registered, d.SpaceCreated = true, reg.Created
	}
	if r.Preview.Team != "" {
		d.Team, d.Member = r.Preview.Team, r.Preview.Member
		if f := r.Facts; f != nil {
			d.MemberRemoved, d.Members, d.DroppedKeys = f.Removed, f.Members, f.Dropped
		}
	}
	return d
}
