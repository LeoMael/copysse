package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// HandoffData es `handoff` (docs/SERVIDOR.md §7).
type HandoffData struct {
	ID       string `json:"id,omitempty"`
	Server   string `json:"server"`
	Tool     string `json:"tool"`
	Chat     string `json:"chat"`
	Snapshot string `json:"snapshot,omitempty"` // el commit S (git) o "rsync"
	// History: la foto git lleva la historia de la rama (--history).
	History bool     `json:"history,omitempty"`
	WorkDir string   `json:"workdir,omitempty"`
	Tmux    string   `json:"tmux"`
	Attach  []string `json:"attach,omitempty"`
	Auth    string   `json:"auth"`
	DryRun  bool     `json:"dry_run,omitempty"`
	// Preview: con --dry-run, la misma vista previa que trae el código 3.
	Preview *Preview `json:"preview,omitempty"`
}

// HandoffPlan es la parte de la vista previa propia de un traspaso.
type HandoffPlan struct {
	Project  string `json:"project"`
	Tool     string `json:"tool"`
	Chat     string `json:"chat"`
	Title    string `json:"title"`
	Snapshot string `json:"snapshot"`
	// History: la foto git lleva la historia de la rama (--history).
	History bool     `json:"history,omitempty"`
	Changes int      `json:"changes"`
	Files   []string `json:"files,omitempty"`
	// Ignored: lo que no viaja (ignorado o sin seguimiento y con nombre de
	// archivo con secretos, sin los --with-file); como files, solo si hay.
	Ignored []string `json:"ignored,omitempty"`
	// SharedUser: el usuario del servidor no es dedicado o no se sabe (aviso
	// y confirmación handoff_shared_user).
	SharedUser bool    `json:"shared_user,omitempty"`
	Auth       string  `json:"auth"`
	Account    string  `json:"remote_account"`
	WorkDir    string  `json:"workdir"`
	Tmux       string  `json:"tmux"`
	Checks     []Check `json:"checks"`
	// Space y Rev (server run): de qué workspace y versión sale la conversación.
	// NoProject: sin proyecto; lo que haga el agente vuelve a Root.
	Space     string `json:"space,omitempty"`
	Rev       int    `json:"rev,omitempty"`
	NoProject bool   `json:"no_project,omitempty"`
	Root      string `json:"root,omitempty"`
	// Back: lo que trae `handoff back` (cambios en el servidor y si limpia).
	ID      string `json:"id,omitempty"`
	State   string `json:"state,omitempty"`
	Cleanup *bool  `json:"cleanup,omitempty"`
	// KeepAuth: la llave se queda instalada allí (confirmación keep_auth).
	KeepAuth bool `json:"keep_auth,omitempty"`
	// Kept: ya se trajo antes y el servidor se quedó como estaba.
	Kept bool `json:"kept,omitempty"`
	// Stop: el agente sigue en marcha y se cerrará al confirmar (--stop).
	Stop bool `json:"stop,omitempty"`
	// Memory: lo nuevo que trae la memoria del proyecto (confirmación memory).
	Memory *HandoffMemory `json:"memory,omitempty"`
}

// HandoffMemory es lo nuevo que traería la memoria del proyecto.
type HandoffMemory struct {
	Dir   string   `json:"dir"`
	Lines int      `json:"lines"`
	Files []string `json:"files"`
}

// Handoff traduce Handoff.Start.
func Handoff(r *app.HandoffResult) (HandoffData, []Warning) {
	pv := r.Preview
	if r.DryRun {
		return HandoffData{Server: pv.Server.Name, Tool: string(pv.Tool), Chat: pv.Chat, Snapshot: pv.Snapshot,
			History: pv.History, Tmux: pv.Tmux, Auth: pv.Auth, DryRun: true, Preview: PreviewOf(pv)}, Warnings(pv.Warnings)
	}
	rec := r.Record
	snap := rec.Snapshot.Commit
	if snap == "" {
		snap = rec.Snapshot.Kind
	}
	return HandoffData{ID: rec.ID, Server: rec.Server, Tool: string(rec.Tool), Chat: rec.Chat, Snapshot: snap,
		History: rec.Snapshot.History, WorkDir: san(rec.WorkDir), Tmux: rec.Tmux, Attach: sanAll(r.Attach),
		Auth: rec.Auth}, Warnings(pv.Warnings)
}

func handoffPreview(v *app.HandoffPreview) *Preview {
	checks := ServerCheck(&app.ServerCheckResult{Checks: v.Checks}).Checks
	out := &Preview{Kind: "handoff", Server: v.Server.Name, Target: v.Server.Target, Warnings: Warnings(v.Warnings),
		Handoff: &HandoffPlan{Project: san(v.Project), Tool: string(v.Tool), Chat: v.Chat, Title: san(v.Title),
			Snapshot: v.Snapshot, History: v.History, Changes: v.Changes, Files: sanAll(v.Files),
			Ignored: sanAll(v.Ignored), SharedUser: v.SharedUser, Auth: v.Auth,
			Account: v.Account, WorkDir: "~/" + domain.WorkDir(v.Work), Tmux: v.Tmux, Checks: checks}}
	if v.Run {
		out.Kind, out.Handoff.NoProject, out.Handoff.Root = "server_run", v.NoProject, san(v.Root)
	}
	if o := v.Origin; o != nil {
		out.Space, out.Handoff.Space, out.Handoff.Rev = o.Space, o.Space, o.Rev
	}
	return out
}

func handoffBackPreview(v *app.HandoffBackPreview) *Preview {
	r := v.Record
	clean := v.Clean
	return &Preview{Kind: "handoff_back", Server: v.Server.Name, Target: v.Server.Target,
		Handoff: &HandoffPlan{ID: r.ID, Project: san(r.Project), Tool: string(r.Tool), Chat: r.Chat, Title: san(r.Title),
			Snapshot: r.Snapshot.Kind, History: r.Snapshot.History, Changes: v.Live.Changes, Auth: r.Auth,
			Account: r.RemoteAccount, WorkDir: san(r.WorkDir), Tmux: r.Tmux, State: v.Live.State, Cleanup: &clean,
			Checks: []Check{}, KeepAuth: v.KeepAuth, Kept: r.Kept, Stop: v.Stop, Memory: handoffMemory(v.Memory)}}
}

func handoffMemory(m *app.HandoffMemory) *HandoffMemory {
	if m == nil {
		return nil
	}
	return &HandoffMemory{Dir: san(m.Dir), Lines: m.Lines, Files: append([]string{}, sanAll(m.Files)...)}
}

// HandoffLine es un traspaso de `handoff status`.
type HandoffLine struct {
	ID           string   `json:"id"`
	Server       string   `json:"server"`
	Project      string   `json:"project"`
	Tool         string   `json:"tool"`
	Chat         string   `json:"chat"`
	State        string   `json:"state"`
	ExitCode     *int     `json:"exit_code,omitempty"`
	StartedAt    string   `json:"started_at"`
	LastActivity string   `json:"last_activity,omitempty"`
	Changes      int      `json:"changes"`
	ChatSize     int64    `json:"chat_size"`
	Attach       []string `json:"attach,omitempty"`
	Error        string   `json:"error,omitempty"`
	// Kept: ya se trajo, pero el servidor se quedó como estaba (--keep-remote).
	Kept bool `json:"kept,omitempty"`
	// Tmux es su sesión en el socket copysse; Space, el workspace del que salió
	// (server run).
	Tmux  string `json:"tmux,omitempty"`
	Space string `json:"space,omitempty"`
}

// HandoffStatusData es `handoff status`.
type HandoffStatusData struct {
	Handoffs []HandoffLine `json:"handoffs"`
}

// HandoffStatus traduce Handoff.Status.
func HandoffStatus(ls []app.HandoffLine) HandoffStatusData {
	out := HandoffStatusData{Handoffs: []HandoffLine{}}
	for _, l := range ls {
		r := l.Record
		space := ""
		if r.Origin != nil {
			space = r.Origin.Space
		}
		out.Handoffs = append(out.Handoffs, HandoffLine{Tmux: r.Tmux, Space: space,
			ID: r.ID, Server: r.Server, Project: san(r.Project), Tool: string(r.Tool),
			Chat: r.Chat, State: l.Live.State, ExitCode: l.Live.ExitCode, StartedAt: stamp(r.StartedAt),
			LastActivity: stamp(l.Live.LastActivity), Changes: l.Live.Changes, ChatSize: l.Live.ChatSize,
			Attach: sanAll(l.Attach), Error: san(l.Err), Kept: r.Kept})
	}
	return out
}

// HandoffBackData es `handoff back` (también en el fallo con conflictos).
type HandoffBackData struct {
	ID        string   `json:"id"`
	Applied   int      `json:"applied"`
	Conflicts []string `json:"conflicts"`
	Branch    string   `json:"branch,omitempty"`
	BackupRef string   `json:"backup_ref,omitempty"`
	Chat      string   `json:"chat"`
	ForkID    string   `json:"fork_id,omitempty"`
	Cleaned   bool     `json:"cleaned"`
	// Kept: el servidor se quedó como estaba y el traspaso sigue guardado.
	Kept bool `json:"kept,omitempty"`
	// KeepAuth: la llave quedó instalada en la cuenta del servidor.
	KeepAuth bool `json:"keep_auth,omitempty"`
	// Memory: unchanged | installed | skipped ("" si no trajo memoria).
	Memory string `json:"memory,omitempty"`
	// WrittenRef (git): W, lo que escribió esta vuelta
	// (refs/copysse/escrito/ID/N); se revisa con `git diff --stat
	// backup_ref written_ref`.
	WrittenRef string `json:"written_ref,omitempty"`
	// Held: lo que trajo el servidor y no se escribió aquí (ignorado aquí,
	// .gitignore, con secretos, enlaces, submódulos…); con git está en
	// Branch, salvo lo sensible que el servidor dejó sin commit, que solo
	// está en SensitiveRef; con rsync, en HeldDir.
	Held    []string `json:"held"`
	HeldDir string   `json:"held_dir,omitempty"`
	// SensitiveRef (git): refs/copysse/sensibles/ID, la foto de vuelta con
	// lo sensible que la rama no lleva.
	SensitiveRef string `json:"sensitive_ref,omitempty"`
	// Saved: la versión que se guardó en el workspace del que salió (server run).
	Saved *HandoffSaved `json:"saved,omitempty"`
}

// HandoffSaved es dónde quedó guardada la conversación que volvió.
type HandoffSaved struct {
	Server string `json:"server"`
	Space  string `json:"space"`
	Rev    int    `json:"rev"`
}

// HandoffBack traduce Handoff.Back.
func HandoffBack(r *app.HandoffBackResult) HandoffBackData {
	m := r.Merge
	var saved *HandoffSaved
	if o := r.Saved; o != nil {
		saved = &HandoffSaved{Server: o.Server, Space: o.Space, Rev: o.Rev}
	}
	return HandoffBackData{Saved: saved, ID: r.Record.ID, Applied: m.Applied, Conflicts: append([]string{}, sanAll(m.Conflicts)...),
		Branch: san(m.Branch), BackupRef: san(m.Backup), Chat: r.Chat, ForkID: r.ForkID, Cleaned: r.Cleaned, Kept: r.Kept,
		KeepAuth: r.Cleaned && r.Preview != nil && r.Preview.KeepAuth, Memory: r.Memory,
		WrittenRef: san(m.Written), Held: append([]string{}, sanAll(m.Held)...), HeldDir: san(m.HeldDir),
		SensitiveRef: san(m.SensitiveRef)}
}

// ServerRunData es `server run`. Con dry_run, solo lo que se haría (preview).
type ServerRunData struct {
	ID      string   `json:"id,omitempty"`
	Server  string   `json:"server"`
	Space   string   `json:"space"` // "" = algo suelto
	Chat    string   `json:"chat"`  // herramienta:id
	Rev     int      `json:"rev"`
	Tmux    string   `json:"tmux"`
	WorkDir string   `json:"workdir,omitempty"`
	Auth    string   `json:"auth"`
	Attach  []string `json:"attach,omitempty"`
	DryRun  bool     `json:"dry_run,omitempty"`
	Preview *Preview `json:"preview,omitempty"`
}

// ServerRun traduce ServerRuns.Run.
func ServerRun(r *app.HandoffResult) (ServerRunData, []Warning) {
	pv := r.Preview
	out := ServerRunData{Server: pv.Server.Name, Chat: domain.ChatKey(pv.Tool, pv.Chat), Tmux: pv.Tmux, Auth: pv.Auth}
	if o := pv.Origin; o != nil {
		out.Space, out.Rev = o.Space, o.Rev
	}
	if r.DryRun {
		out.DryRun, out.Preview = true, PreviewOf(pv)
		return out, Warnings(pv.Warnings)
	}
	out.ID, out.WorkDir, out.Attach = r.Record.ID, san(r.Record.WorkDir), sanAll(r.Attach)
	return out, Warnings(pv.Warnings)
}

// VersionData es `version`: la versión y lo que sabe hacer este copysse, para
// quien lo llama desde otro programa (docs/SERVIDOR.md §9).
type VersionData struct {
	Version  string   `json:"version"`
	Features []string `json:"features"`
}

// VersionOf es `version --json`.
func VersionOf(v string) VersionData {
	return VersionData{Version: v, Features: domain.Features()}
}
