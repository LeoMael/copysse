package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// Workspace es un workspace del servidor visto desde este equipo.
type Workspace struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"` // personal o workspace
	Encrypted bool   `json:"encrypted"`
	// Open: se puede leer aquí sin pedir nada. Downgraded: este equipo lo vio
	// con frase y ahora sale sin cifrar; no se usa.
	Open       bool   `json:"open"`
	PlainOK    bool   `json:"plain_ok"` // aquí ya se aceptó subir a él sin cifrar
	Downgraded bool   `json:"downgraded,omitempty"`
	CreatedAt  string `json:"created_at"`
	Rev        int    `json:"rev"`
	Objects    int    `json:"objects"`
	Size       int64  `json:"size"`
	Accounts   int    `json:"accounts"` // entregas sin caducar
	// Solo con --items y si se pudo leer (error dice por qué no).
	Chats  *int   `json:"chats,omitempty"`
	Skills *int   `json:"skills,omitempty"`
	Error  *Error `json:"error,omitempty"`
}

// LooseTotals es lo suelto, en números. Items son los archivos que hay.
type LooseTotals struct {
	Rev      int   `json:"rev"`
	Items    int   `json:"items"`
	Size     int64 `json:"size"`
	Accounts int   `json:"accounts"`
}

// WorkspaceListData es `space ls`.
type WorkspaceListData struct {
	Server     string      `json:"server"`
	Last       string      `json:"last"` // el último usado aquí
	Workspaces []Workspace `json:"workspaces"`
	Loose      LooseTotals `json:"loose"`
}

// WorkspaceList traduce Workspaces.List.
func WorkspaceList(r *app.WorkspaceListResult) WorkspaceListData {
	return WorkspaceListData{Server: r.Server.Name, Last: r.Last, Workspaces: workspaces(r.Workspaces), Loose: looseTotals(r.Loose)}
}

func workspaces(ls []app.WorkspaceLine) []Workspace {
	out := []Workspace{}
	for _, l := range ls {
		out = append(out, workspace(l))
	}
	return out
}

func workspace(l app.WorkspaceLine) Workspace {
	return Workspace{Name: l.Name, Kind: l.Kind, Encrypted: l.Encrypted, Open: l.Open, PlainOK: l.PlainOK, Downgraded: l.Downgraded,
		CreatedAt: stamp(l.CreatedAt), Rev: l.Rev, Objects: l.Objects, Size: l.Size, Accounts: l.Creds, Chats: l.Chats, Skills: l.Skills,
		Error: blockError(l.Err)}
}

func looseTotals(l domain.LooseInfo) LooseTotals {
	return LooseTotals{Rev: l.Rev, Items: l.Objects, Size: l.Size, Accounts: l.Creds}
}

// WorkspaceNewData es `space new`.
type WorkspaceNewData struct {
	Server    string `json:"server"`
	Name      string `json:"name"`
	Encrypted bool   `json:"encrypted"`
	Created   bool   `json:"created"`
}

// WorkspaceNew traduce Workspaces.New.
func WorkspaceNew(r *app.WorkspaceResult) WorkspaceNewData {
	return WorkspaceNewData{Server: r.Server, Name: r.Name, Encrypted: r.Encrypted, Created: r.Created}
}

// WorkspaceOpenData es `space open`.
type WorkspaceOpenData struct {
	Server    string `json:"server"`
	Name      string `json:"name"`
	Encrypted bool   `json:"encrypted"`
	Opened    bool   `json:"opened"`  // se abrió ahora, con su frase
	Already   bool   `json:"already"` // ya estaba abierto aquí
}

// WorkspaceOpen traduce Workspaces.Open.
func WorkspaceOpen(r *app.WorkspaceResult) WorkspaceOpenData {
	return WorkspaceOpenData{Server: r.Server, Name: r.Name, Encrypted: r.Encrypted, Opened: r.Opened, Already: r.Already}
}

// WorkspacePairData es `space pair`. El código no va aquí: es un secreto.
type WorkspacePairData struct {
	Server    string `json:"server"`
	Name      string `json:"name"`
	ExpiresAt string `json:"expires_at"`
}

// WorkspacePair traduce Workspaces.Pair.
func WorkspacePair(r *app.WorkspacePairResult) WorkspacePairData {
	return WorkspacePairData{Server: r.Server, Name: r.Name, ExpiresAt: stamp(r.ExpiresAt)}
}

// WorkspaceRemoveData es `space rm`. Also son los espacios que se borran con él
// (con personal, el de sus skills).
type WorkspaceRemoveData struct {
	Server          string   `json:"server"`
	Name            string   `json:"name"`
	Removed         bool     `json:"removed"`
	Freed           int64    `json:"freed"`
	Also            []string `json:"also"`
	LocalKeyRemoved bool     `json:"local_key_removed"`
	DryRun          bool     `json:"dry_run,omitempty"`
	Preview         *Preview `json:"preview,omitempty"`
}

// WorkspaceRemove traduce Workspaces.Remove.
func WorkspaceRemove(r *app.WorkspaceRemoveResult) WorkspaceRemoveData {
	d := WorkspaceRemoveData{Server: r.Server, Name: r.Name, Removed: !r.DryRun, Freed: r.Freed, Also: append([]string{}, r.Also...),
		LocalKeyRemoved: r.LocalKeyRemoved, DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = PreviewOf(r.Preview)
	}
	return d
}

// workspacePreviewOf traduce las de workspaces y lo suelto (nil si no es una).
func workspacePreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.WorkspacePreview:
		w := workspace(v.Line)
		out := &Preview{Kind: "space_new", Server: v.Server.Name, Target: san(v.Server.Target), Space: v.Line.Name, Workspace: &w}
		if v.Remove {
			out.Kind, out.Freed, out.Also = "space_rm", v.Line.Size, v.Also
		}
		return out
	case *app.LoosePushPreview:
		return &Preview{Kind: "loose_push", Server: v.Server.Name, Space: domain.LooseSpace, Loose: looseItems(v.Items),
			Warnings: Warnings(v.Warnings)}
	case *app.LoosePullPreview:
		return &Preview{Kind: "loose_pull", Server: v.Server.Name, Space: domain.LooseSpace, Loose: looseItems([]domain.LooseItem{v.Item}),
			Warnings: Warnings(v.Warnings)}
	case *app.LooseRemovePreview:
		return &Preview{Kind: "loose_rm", Server: v.Server.Name, Space: domain.LooseSpace, Loose: looseItems(v.Items), Freed: v.Freed}
	}
	return nil
}

// ServerSummaryData es `server summary`. Lo que no se pudo mirar va a null (o
// vacío) y su motivo, en errors.
type ServerSummaryData struct {
	Server     string           `json:"server"`
	Target     string           `json:"target"`
	Connection string           `json:"connection"`
	Last       string           `json:"last"` // el último workspace usado aquí
	Workspaces []Workspace      `json:"workspaces"`
	Loose      LooseTotals      `json:"loose"`
	Teams      []SummaryTeam    `json:"teams"`
	Sessions   *SummarySessions `json:"sessions"`
	Status     *SummaryStatus   `json:"status"`
	Accounts   SummaryAccounts  `json:"accounts"`
	Errors     map[string]Error `json:"errors"`
}

// SummaryTeam es un grupo de este equipo y su servidor.
type SummaryTeam struct {
	Team   string `json:"team"`
	Server string `json:"server"`
}

// SummarySessions son los contadores de `server sessions`.
type SummarySessions struct {
	Handoffs  int    `json:"handoffs"`
	Open      int    `json:"open"`
	Processes int    `json:"processes"`
	Missing   string `json:"missing"`
}

// SummaryStatus es lo de `server check` que cabe en un resumen.
type SummaryStatus struct {
	Copysse *CopysseInfo `json:"copysse"`
	User    *ServerUser  `json:"user"`
	Free    *int64       `json:"free,omitempty"`
}

// SummaryAccounts son las cuentas subidas. Expired es null si algún workspace
// no se pudo leer.
type SummaryAccounts struct {
	Pending int  `json:"pending"`
	Expired *int `json:"expired"`
}

// ServerSummary traduce ServerOverview.Summary.
func ServerSummary(r *app.ServerSummary) ServerSummaryData {
	d := ServerSummaryData{Server: r.Server.Name, Target: san(r.Server.Target), Connection: string(r.Conn), Workspaces: []Workspace{},
		Teams: []SummaryTeam{}, Accounts: SummaryAccounts{Pending: r.Accounts.Pending, Expired: r.Accounts.Expired}, Errors: map[string]Error{}}
	if w := r.Workspaces; w != nil {
		d.Last, d.Workspaces, d.Loose = w.Last, workspaces(w.Workspaces), looseTotals(w.Loose)
	}
	for _, t := range r.Teams {
		d.Teams = append(d.Teams, SummaryTeam{Team: t.Team, Server: t.Name})
	}
	if s := r.Sessions; s != nil {
		d.Sessions = &SummarySessions{Handoffs: s.Handoffs, Open: s.Open, Processes: s.Processes, Missing: s.Missing}
	}
	if r.Status != nil {
		var c ServerCheckData
		c.fill(r.Status)
		d.Status = &SummaryStatus{Copysse: c.Copysse, User: c.User, Free: c.Free}
	}
	for part, err := range r.Errors {
		d.Errors[part] = *blockError(err)
	}
	return d
}
