package desktop

import (
	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

func workspacesOf(r *app.WorkspaceListResult) []Workspace {
	out := make([]Workspace, 0, len(r.Workspaces))
	for _, w := range r.Workspaces {
		out = append(out, Workspace{Name: san(w.Name), Kind: san(w.Kind), Encrypted: w.Encrypted, Open: w.Open, Downgraded: w.Downgraded,
			PlainOK: w.PlainOK, LastUsed: w.Name == r.Last, CreatedAt: rfc3339(w.CreatedAt), Objects: w.Objects, Size: w.Size,
			Accounts: w.Creds, Chats: w.Chats, Skills: w.Skills, Error: userMessage(w.Err)})
	}
	return out
}

func looseTotalOf(l domain.LooseInfo) *LooseTotal {
	return &LooseTotal{Items: l.Objects + l.Creds, Size: l.Size}
}

func workspaceListOf(r *app.WorkspaceListResult) WorkspaceList {
	return WorkspaceList{Server: san(r.Server.Name), Last: san(r.Last), Workspaces: workspacesOf(r), Loose: looseTotalOf(r.Loose)}
}

func looseItemsOf(items []domain.LooseItem) []LooseItem {
	out := make([]LooseItem, 0, len(items))
	for _, x := range items {
		it := LooseItem{ID: san(x.ID), Kind: x.Kind, Mode: x.Mode, Label: san(x.Label), Size: x.Size, CreatedAt: rfc3339(x.CreatedAt),
			Tool: san(string(x.Tool)), Title: san(x.Title), By: san(x.By)}
		if x.ExpiresAt != nil {
			it.ExpiresAt = rfc3339(*x.ExpiresAt)
		}
		if x.Project != nil {
			it.Project = san(x.Project.Name)
		}
		out = append(out, it)
	}
	return out
}

func serverSummaryOf(r *app.ServerSummary) ServerSummary {
	out := ServerSummary{Server: san(r.Server.Name), Connection: string(r.Conn), Workspaces: []Workspace{}, Teams: []SummaryTeam{},
		Accounts: SummaryAccounts{Pending: r.Accounts.Pending, Expired: r.Accounts.Expired}, Errors: map[string]string{}}
	if r.Workspaces != nil {
		out.Workspaces, out.Loose = workspacesOf(r.Workspaces), looseTotalOf(r.Workspaces.Loose)
	}
	for _, t := range r.Teams {
		out.Teams = append(out.Teams, SummaryTeam{Team: san(t.Team), Server: san(t.Name)})
	}
	if s := r.Sessions; s != nil {
		out.Sessions = &SummarySessions{Handoffs: s.Handoffs, Open: s.Open, Processes: s.Processes, Missing: san(s.Missing)}
	}
	if s := r.Status; s != nil {
		out.Status = &SummaryStatus{CopysseState: string(s.Copysse.State), User: san(s.User), Dedicated: s.Dedicated, CanRoot: s.CanRoot}
	}
	for part, err := range r.Errors {
		out.Errors[part] = userMessage(err)
	}
	return out
}

// loosePullOutcome es lo instalado; de una conversación, con la orden para
// continuarla aparte (como al traer un archivo).
func (a *API) loosePullOutcome(res *app.LoosePullResult) outcome {
	var out outcome
	if res.Chat != nil {
		out = a.importOutcome(res.Chat)
		shown := *res
		shown.Chat = nil
		res = &shown
	}
	out.lines = append(out.lines, deskLines(present.LoosePull(res, a.d.Shell))...)
	return out
}
