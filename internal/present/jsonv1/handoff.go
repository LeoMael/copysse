package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// HandoffData es `handoff` (docs/SERVIDOR.md §7).
type HandoffData struct {
	ID       string   `json:"id,omitempty"`
	Server   string   `json:"server"`
	Tool     string   `json:"tool"`
	Chat     string   `json:"chat"`
	Snapshot string   `json:"snapshot,omitempty"` // el commit S (git) o "rsync"
	WorkDir  string   `json:"workdir,omitempty"`
	Tmux     string   `json:"tmux"`
	Attach   []string `json:"attach,omitempty"`
	Auth     string   `json:"auth"`
	DryRun   bool     `json:"dry_run,omitempty"`
	// Preview: con --dry-run, la misma vista previa que trae el código 3.
	Preview *Preview `json:"preview,omitempty"`
}

// HandoffPlan es la parte de la vista previa propia de un traspaso.
type HandoffPlan struct {
	Project  string   `json:"project"`
	Tool     string   `json:"tool"`
	Chat     string   `json:"chat"`
	Title    string   `json:"title"`
	Snapshot string   `json:"snapshot"`
	Changes  int      `json:"changes"`
	Files    []string `json:"files,omitempty"`
	Auth     string   `json:"auth"`
	Account  string   `json:"remote_account"`
	WorkDir  string   `json:"workdir"`
	Tmux     string   `json:"tmux"`
	Checks   []Check  `json:"checks"`
	// Back: lo que trae `handoff back` (cambios en el servidor y si limpia).
	ID      string `json:"id,omitempty"`
	State   string `json:"state,omitempty"`
	Cleanup *bool  `json:"cleanup,omitempty"`
}

// Handoff traduce Handoff.Start.
func Handoff(r *app.HandoffResult) (HandoffData, []Warning) {
	pv := r.Preview
	if r.DryRun {
		return HandoffData{Server: pv.Server.Name, Tool: string(pv.Tool), Chat: pv.Chat, Snapshot: pv.Snapshot, Tmux: pv.Tmux,
			Auth: pv.Auth, DryRun: true, Preview: PreviewOf(pv)}, Warnings(pv.Warnings)
	}
	rec := r.Record
	snap := rec.Snapshot.Commit
	if snap == "" {
		snap = rec.Snapshot.Kind
	}
	return HandoffData{ID: rec.ID, Server: rec.Server, Tool: string(rec.Tool), Chat: rec.Chat, Snapshot: snap,
		WorkDir: san(rec.WorkDir), Tmux: rec.Tmux, Attach: sanAll(r.Attach), Auth: rec.Auth}, Warnings(pv.Warnings)
}

func handoffPreview(v *app.HandoffPreview) *Preview {
	checks := ServerCheck(&app.ServerCheckResult{Checks: v.Checks}).Checks
	return &Preview{Kind: "handoff", Server: v.Server.Name, Target: v.Server.Target, Warnings: Warnings(v.Warnings),
		Handoff: &HandoffPlan{Project: san(v.Project), Tool: string(v.Tool), Chat: v.Chat, Title: san(v.Title),
			Snapshot: v.Snapshot, Changes: v.Changes, Files: sanAll(v.Files), Auth: v.Auth, Account: v.Account,
			WorkDir: "~/" + domain.WorkDir(v.Work), Tmux: v.Tmux, Checks: checks}}
}

func handoffBackPreview(v *app.HandoffBackPreview) *Preview {
	r := v.Record
	clean := v.Clean
	return &Preview{Kind: "handoff_back", Server: v.Server.Name, Target: v.Server.Target,
		Handoff: &HandoffPlan{ID: r.ID, Project: san(r.Project), Tool: string(r.Tool), Chat: r.Chat, Title: san(r.Title),
			Snapshot: r.Snapshot.Kind, Changes: v.Live.Changes, Auth: r.Auth, Account: r.RemoteAccount, WorkDir: san(r.WorkDir),
			Tmux: r.Tmux, State: v.Live.State, Cleanup: &clean, Checks: []Check{}}}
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
		out.Handoffs = append(out.Handoffs, HandoffLine{ID: r.ID, Server: r.Server, Project: san(r.Project), Tool: string(r.Tool),
			Chat: r.Chat, State: l.Live.State, ExitCode: l.Live.ExitCode, StartedAt: stamp(r.StartedAt),
			LastActivity: stamp(l.Live.LastActivity), Changes: l.Live.Changes, ChatSize: l.Live.ChatSize,
			Attach: sanAll(l.Attach), Error: san(l.Err)})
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
}

// HandoffBack traduce Handoff.Back.
func HandoffBack(r *app.HandoffBackResult) HandoffBackData {
	m := r.Merge
	return HandoffBackData{ID: r.Record.ID, Applied: m.Applied, Conflicts: append([]string{}, sanAll(m.Conflicts)...),
		Branch: san(m.Branch), BackupRef: san(m.Backup), Chat: r.Chat, ForkID: r.ForkID, Cleaned: r.Cleaned}
}
