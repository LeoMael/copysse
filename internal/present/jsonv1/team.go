package jsonv1

import "copysse/internal/app"

// MemberJSON es un miembro declarado (no es una firma).
type MemberJSON struct {
	Name   string `json:"name"`
	Device string `json:"device"`
}

// TeamData es `team init` y `team join` (docs/SERVIDOR.md §7).
type TeamData struct {
	Team    string     `json:"team"`
	Server  string     `json:"server"`
	Member  MemberJSON `json:"member"`
	Created bool       `json:"created"`
	Members int        `json:"members"`
	Chats   int        `json:"chats"`
}

// Team traduce Team.Init y Team.Join.
func Team(r *app.TeamResult) TeamData {
	return TeamData{Team: r.Team, Server: r.Server.Name, Member: MemberJSON{Name: san(r.Member.Name), Device: san(r.Member.Device)},
		Created: r.Created, Members: r.Members, Chats: r.Chats}
}

// TeamEntry es una fila de `team ls`.
type TeamEntry struct {
	Team    string   `json:"team"`
	Server  string   `json:"server"`
	Joined  bool     `json:"joined"`
	Members []string `json:"members"`
	Chats   int      `json:"chats"`
	Consent bool     `json:"consent"`
}

// TeamListData es `team ls`.
type TeamListData struct {
	Teams []TeamEntry `json:"teams"`
}

// TeamList traduce Team.List.
func TeamList(list []app.TeamEntry) TeamListData {
	out := TeamListData{Teams: []TeamEntry{}}
	for _, e := range list {
		members := []string{}
		for _, m := range e.Members {
			members = append(members, san(m))
		}
		out.Teams = append(out.Teams, TeamEntry{Team: e.Team, Server: e.Server, Joined: e.Joined, Members: members,
			Chats: e.Chats, Consent: e.Consent})
	}
	return out
}
