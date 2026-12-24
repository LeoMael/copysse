package jsonv1

import (
	"copysse/internal/app"
)

// ServerAddData es `server add`.
type ServerAddData struct {
	Name       string `json:"name"`
	Target     string `json:"target"`
	Port       int    `json:"port"` // 0 = el de ssh
	Identity   string `json:"identity"`
	Default    bool   `json:"default"`
	LastUsed   bool   `json:"last_used"`
	Auth       string `json:"auth"` // key | password | ssh
	Connection string `json:"connection"`
	// Space y Created solo con --passphrase-stdin (o el grupo, con --team).
	Space   string `json:"space"`
	Created bool   `json:"created"`
	Team    string `json:"team,omitempty"` // el servidor es el usuario de ese grupo
}

// ServerAdd traduce el resultado de Servers.Add.
func ServerAdd(r *app.ServerAddResult) ServerAddData {
	return ServerAddData{Name: r.Server.Name, Target: r.Server.Target, Default: r.Server.Default, Space: r.Space, Created: r.Created,
		Team: r.Server.Team, Port: r.Server.Port, Identity: r.Server.Identity, LastUsed: r.LastUsed, Auth: r.Auth, Connection: string(r.Conn)}
}

// ServerEntry es una fila de `server ls`.
type ServerEntry struct {
	Name     string `json:"name"`
	Target   string `json:"target"`
	Default  bool   `json:"default"`
	HubDir   string `json:"hub_dir"`
	Port     int    `json:"port"` // 0 = el de ssh
	LastUsed bool   `json:"last_used"`
	// Connection: connected, closed o unknown (se mira sin red).
	Connection string `json:"connection"`
	// Resolved: a dónde lleva según ssh -G (no va si no se sabe).
	Resolved *ResolvedTarget `json:"resolved,omitempty"`
	Identity string          `json:"identity,omitempty"`
	Spaces   []string        `json:"spaces"`
	Team     string          `json:"team,omitempty"` // el servidor es el usuario de ese grupo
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
			HubDir: e.Server.Hub(), Identity: e.Server.Identity, Spaces: spaces, Team: e.Server.Team,
			Port: e.Server.Port, LastUsed: e.LastUsed, Connection: string(e.Conn), Resolved: resolvedOf(e.Resolved)})
	}
	return out
}

// ServerRemoveData es `server rm`.
type ServerRemoveData struct {
	Name             string `json:"name"`
	Purged           bool   `json:"purged"`
	LocalKeysRemoved int    `json:"local_keys_removed"`
	Team             string `json:"team,omitempty"` // era el servidor de ese grupo: este equipo salió de él
}

// ServerRemove traduce Servers.Remove.
func ServerRemove(r *app.ServerRemoveResult) ServerRemoveData {
	return ServerRemoveData{Name: r.Name, Purged: r.Purged, LocalKeysRemoved: r.KeysFound, Team: r.Team}
}

// ServerKeyData es `server key`: la llave pública con el comentario
// "copysse", como viaja en server setup.
type ServerKeyData struct {
	Path    string `json:"path"`              // el archivo .pub
	Private string `json:"private,omitempty"` // la privada ("" si solo está la pública)
	Public  string `json:"public"`
	Type    string `json:"type"`
	Created bool   `json:"created"`
}

// ServerKey traduce Servers.Key.
func ServerKey(r *app.ServerKeyResult) ServerKeyData {
	return ServerKeyData{Path: r.Key.Path, Private: r.Key.Private, Public: r.Key.Public, Type: r.Type, Created: r.Created}
}

// Check es una comprobación del servidor.
type Check struct {
	ID     string `json:"id"`
	Level  string `json:"level"`
	Text   string `json:"text"`
	Fix    string `json:"fix,omitempty"`
	Danger bool   `json:"danger,omitempty"`
}

// ServerCheckData es `server check` (y los datos del fallo de una
// comprobación, códigos 6 y 7).
type ServerCheckData struct {
	Checks    []Check `json:"checks"`
	Fixed     bool    `json:"fixed"`
	Installed string  `json:"installed,omitempty"` // dónde quedó copysse con --install-copysse
	// Ignored: en el fallo de `handoff`, lo que no viajaría (como en
	// preview.handoff.ignored).
	Ignored []string `json:"ignored,omitempty"`
	// Lo mismo que checks, como datos (ServerStatus); no van en el fallo de
	// otra orden que no lo miró todo.
	Copysse *CopysseInfo      `json:"copysse,omitempty"`
	User    *ServerUser       `json:"user,omitempty"`
	Agents  map[string]string `json:"agents,omitempty"` // claude y codex: su versión ("" = no está)
	Tmux    *string           `json:"tmux,omitempty"`   // su versión ("" = no está)
	Git     *string           `json:"git,omitempty"`
	Free    *int64            `json:"free,omitempty"` // bytes libres (no va si no se sabe)
}

var levelNames = map[app.CheckLevel]string{app.CheckOK: "ok", app.CheckWarn: "warn", app.CheckFail: "fail", app.CheckInfo: "info"}

// ServerCheck traduce Servers.Check.
func ServerCheck(r *app.ServerCheckResult) ServerCheckData {
	out := ServerCheckData{Checks: []Check{}, Fixed: r.Fixed, Installed: san(r.Installed)}
	out.fill(r.Status)
	for _, c := range r.Checks {
		out.Checks = append(out.Checks, Check{ID: c.Kind, Level: levelNames[c.Level], Text: san(c.Msg), Fix: san(c.TerminalDetail()),
			Danger: c.Danger})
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
	// Con --team, además: si al miembro se le cambió la llave (la vieja ya
	// no entra), el tope del almacén que quedó (bytes; 0 = sin tope; no va
	// si no se sabe), los nombres que --remove-member quitó de la lista de
	// miembros del índice, si se apartó authorized_keys2, si no se pudieron
	// cortar las sesiones abiertas y lo que dijo sshd -T ("ok", "na" o lo
	// que rodearía la puerta: keysfile, keyscommand, ca, userenv).
	MemberReplaced   bool     `json:"member_replaced,omitempty"`
	MaxStore         *int64   `json:"max_store,omitempty"`
	ForgottenMembers []string `json:"forgotten_members,omitempty"`
	Keys2Moved       bool     `json:"keys2_moved,omitempty"`
	SessionsUncut    bool     `json:"sessions_uncut,omitempty"`
	SSHD             string   `json:"sshd,omitempty"`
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
			teamSetupFacts(&d, f)
		}
		d.ForgottenMembers = sanList(r.Forgotten)
	}
	return d
}

func teamSetupFacts(d *ServerSetupData, f *app.ProvisionFacts) {
	d.MemberRemoved, d.Members, d.DroppedKeys = f.Removed, f.Members, f.Dropped
	d.MemberReplaced, d.Keys2Moved, d.SessionsUncut, d.SSHD = f.Replaced, f.Keys2Moved, f.Uncut, san(f.SSHD)
	if f.MaxStore >= 0 {
		n := f.MaxStore
		d.MaxStore = &n
	}
}

// ServerMembersData es `server setup --team G --list-members`: las
// etiquetas de las llaves de la puerta (las de --remove-member), cuántas
// líneas no pasan por ella, si hay authorized_keys2 y el tope del almacén
// (bytes; 0 = sin tope; no va si no hay ninguno puesto).
type ServerMembersData struct {
	Team     string   `json:"team"`
	Admin    string   `json:"admin"`
	Target   string   `json:"target"`
	User     string   `json:"user"`
	Members  []string `json:"members"`
	Others   int      `json:"other_keys"`
	Keys2    bool     `json:"authorized_keys2"`
	MaxStore *int64   `json:"max_store,omitempty"`
}

// ServerMembers traduce Servers.ListTeamMembers.
func ServerMembers(r *app.TeamMembersResult) ServerMembersData {
	d := ServerMembersData{Team: r.Team, Admin: san(r.Admin), Target: san(r.Target), User: r.User,
		Members: sanList(r.Keys.Members), Others: r.Keys.Others, Keys2: r.Keys.Keys2}
	if d.Members == nil {
		d.Members = []string{}
	}
	if r.Keys.MaxStore >= 0 {
		n := r.Keys.MaxStore
		d.MaxStore = &n
	}
	return d
}

// sanList sanea cada texto (nil si no hay ninguno).
func sanList(in []string) []string {
	var out []string
	for _, s := range in {
		out = append(out, san(s))
	}
	return out
}
