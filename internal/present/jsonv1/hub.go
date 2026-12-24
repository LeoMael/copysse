package jsonv1

import (
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Project es el proyecto de un chat (sin rutas absolutas).
type Project struct {
	Name   string `json:"name"`
	Remote string `json:"remote,omitempty"`
	Subdir string `json:"subdir,omitempty"`
}

// ChatLine es un chat con su estado frente al servidor.
type ChatLine struct {
	Tool    string  `json:"tool"`
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Project Project `json:"project"`
	Status  string  `json:"status"`
	Size    int64   `json:"size"`
	By      string  `json:"by,omitempty"`
	Rev     int     `json:"rev"`
	// De lo que está en el servidor: quién la creó, cuándo se subió la última
	// versión, cuántas se guardan y lo que ocupan todas, cifradas (size es
	// la última).
	Author     string `json:"author,omitempty"`
	PushedAt   string `json:"pushed_at,omitempty"`
	Versions   int    `json:"versions,omitempty"`
	StoredSize int64  `json:"stored_size,omitempty"`
	// Solo en la vista previa de una subida a un grupo (§4.3).
	Modified     string   `json:"modified,omitempty"`
	FirstMessage string   `json:"first_message,omitempty"`
	Secrets      []Secret `json:"secrets,omitempty"`
}

// Secret es un tipo de posible secreto con cuántas líneas lo traen. Nunca
// lleva el valor.
type Secret struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

// Pushed es una versión subida.
type Pushed struct {
	Tool  string `json:"tool"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Rev   int    `json:"rev"`
	Size  int64  `json:"size"`
}

// Forked es una rama creada.
type Forked struct {
	Tool   string `json:"tool"`
	ID     string `json:"id"`
	NewID  string `json:"new_id"`
	Reason string `json:"reason"`
}

// PushData es `push`.
type PushData struct {
	Server    string     `json:"server"`
	Space     string     `json:"space"`
	Encrypted bool       `json:"encrypted"`
	Rev       int        `json:"rev"`
	Pushed    []Pushed   `json:"pushed"`
	Forked    []Forked   `json:"forked"`
	Behind    []ChatLine `json:"behind"`
	Unchanged int        `json:"unchanged"`
	DryRun    bool       `json:"dry_run,omitempty"`
	Plan      []ChatLine `json:"plan,omitempty"`
	// Preview: con --dry-run, la misma vista previa que trae el código 3.
	Preview *Preview `json:"preview,omitempty"`
}

// Push traduce Hub.Push. Las ramas automáticas son también avisos "forked".
// Con --dry-run van además los avisos de la vista previa (team_share,
// team_scrub, secrets…), los mismos que enseña la vista previa sin -y.
func Push(r *app.PushResult) (PushData, []Warning) {
	d := PushData{Server: r.Server, Space: r.Space, Encrypted: !r.Plain, Rev: r.Rev, Pushed: []Pushed{}, Forked: forked(r.Forked),
		Behind: lines(r.Behind), Unchanged: r.Unchanged, DryRun: r.DryRun}
	for _, p := range r.Pushed {
		d.Pushed = append(d.Pushed, Pushed{Tool: string(p.Tool), ID: p.ID, Title: san(p.Title), Rev: p.Rev, Size: p.Size})
	}
	ws := forkWarnings(r.Forked)
	if r.DryRun && r.Preview != nil {
		d.Plan, d.Preview = lines(r.Preview.Chats), PreviewOf(r.Preview)
		ws = append(ws, Warnings(r.Preview.Warnings)...)
	}
	return d, ws
}

// Installed es un chat instalado.
type Installed struct {
	Tool    string   `json:"tool"`
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Account string   `json:"account"`
	By      string   `json:"by"`
	Rev     int      `json:"rev"`
	Resume  []string `json:"resume,omitempty"`
	Cwd     string   `json:"cwd,omitempty"`
	// Fork: resume es la orden de rama nativa (la última versión es de otra
	// persona u otro equipo del grupo, §4.2).
	Fork bool `json:"fork,omitempty"`
}

// Skipped es un chat que pull se salta (sigue con los demás).
type Skipped struct {
	ChatLine
	Reason string `json:"reason"`
}

// PullData es `pull`.
type PullData struct {
	Server     string      `json:"server"`
	Space      string      `json:"space"`
	Encrypted  bool        `json:"encrypted"`
	Rev        int         `json:"rev"`
	Installed  []Installed `json:"installed"`
	Forked     []Forked    `json:"forked"`
	LocalNewer []ChatLine  `json:"local_newer"`
	Skipped    []Skipped   `json:"skipped"`
	UpToDate   int         `json:"up_to_date"`
	DryRun     bool        `json:"dry_run,omitempty"`
	Plan       []ChatLine  `json:"plan,omitempty"`
	Preview    *Preview    `json:"preview,omitempty"` // con --dry-run, como en el código 3
}

// Pull traduce Hub.Pull. Las ramas y los chats que se saltan son también
// avisos ("forked" y "chat_skipped"); con --dry-run, también los de la
// vista previa.
func Pull(r *app.PullResult) (PullData, []Warning) {
	d := PullData{Server: r.Server, Space: r.Space, Encrypted: !r.Plain, Rev: r.Rev, Installed: []Installed{}, Forked: forked(r.Forked),
		LocalNewer: lines(r.LocalNewer), Skipped: skipped(r.Skipped), UpToDate: r.UpToDate, DryRun: r.DryRun}
	for _, p := range r.Installed {
		in := Installed{Tool: string(p.Tool), ID: p.ID, Title: san(p.Title), Account: p.Account, By: san(p.By.Label()), Rev: p.Rev,
			Fork: p.Fork}
		if len(p.Resume) > 0 {
			in.Resume, in.Cwd = sanAll(p.Resume[0].Argv), san(p.Resume[0].Cwd)
		}
		d.Installed = append(d.Installed, in)
	}
	ws := append(forkWarnings(r.Forked), skipWarnings(r.Skipped)...)
	if r.Preview != nil && (r.DryRun || r.Plain) { // de un sitio sin cifrar, siempre
		ws = append(ws, Warnings(r.Preview.Warnings)...)
	}
	if r.DryRun && r.Preview != nil {
		d.Plan, d.Preview = lines(r.Preview.Chats), PreviewOf(r.Preview)
	}
	return d, ws
}

func skipped(ss []app.HubSkippedChat) []Skipped {
	out := []Skipped{}
	for _, s := range ss {
		out = append(out, Skipped{ChatLine: lines([]app.HubChatLine{s.Chat})[0], Reason: san(s.Reason)})
	}
	return out
}

func skipWarnings(ss []app.HubSkippedChat) []Warning {
	var out []Warning
	for _, s := range ss {
		out = append(out, Warning{Code: domain.WarnChatSkipped, Text: "la conversación " + s.Chat.ID + " se salta: " + san(s.Reason)})
	}
	return out
}

// ListData es `pull --list`.
type ListData struct {
	Server    string `json:"server"`
	Space     string `json:"space"`
	Encrypted bool   `json:"encrypted"`
	Rev       int    `json:"rev"`
	// Only es el filtro: "remote" (--remote) o "local" (--local).
	Only  string     `json:"only,omitempty"`
	Chats []ChatLine `json:"chats"`
}

// List traduce Hub.List.
func List(r *app.HubListResult) ListData {
	return ListData{Server: r.Server, Space: r.Space, Encrypted: !r.Plain, Rev: r.Rev, Only: string(r.Only), Chats: lines(r.Chats)}
}

func lines(ls []app.HubChatLine) []ChatLine {
	out := []ChatLine{}
	for _, l := range ls {
		out = append(out, ChatLine{Tool: string(l.Tool), ID: l.ID, Title: san(l.Title), Project: project(l.Project),
			Status: string(l.Status), Size: l.Size, By: san(l.By), Rev: l.Rev, Modified: stamp(l.Modified),
			FirstMessage: san(l.FirstPrompt), Secrets: secrets(l.Secrets), Author: san(l.Author), PushedAt: stamp(l.PushedAt),
			Versions: l.Versions, StoredSize: l.StoredSize})
	}
	return out
}

func secrets(cs []domain.SecretCount) []Secret {
	var out []Secret
	for _, c := range cs {
		out = append(out, Secret{Kind: c.Kind, Count: c.Count})
	}
	return out
}

func project(p domain.HubProject) Project {
	return Project{Name: san(p.Name), Remote: san(p.Remote), Subdir: san(p.Subdir)}
}

func forked(fs []app.ForkedChat) []Forked {
	out := []Forked{}
	for _, f := range fs {
		out = append(out, Forked{Tool: string(f.Tool), ID: f.ID, NewID: f.NewID, Reason: f.Reason})
	}
	return out
}

func forkWarnings(fs []app.ForkedChat) []Warning {
	var out []Warning
	for _, f := range fs {
		out = append(out, Warning{Code: domain.WarnForked, Text: "la conversación " + f.ID +
			" cambió aquí y en el servidor: lo de este equipo sigue entero como " + f.NewID})
	}
	return out
}

func sanAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = san(s)
	}
	return out
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
