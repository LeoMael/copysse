package desktop

import (
	"math"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// UsageWindow es un límite de uso de una cuenta. Los porcentajes van de 0 a
// 100; resetsAt va en RFC 3339 ("" = no se sabe). Mismo nombre en TS.
type UsageWindow struct {
	Kind        string  `json:"kind"`  // "5h", "week" u "other"
	Scope       string  `json:"scope"` // modelos a los que se limita ("" = todos)
	Minutes     int     `json:"minutes"`
	UsedPercent float64 `json:"usedPercent"`
	LeftPercent float64 `json:"leftPercent"`
	ResetsAt    string  `json:"resetsAt"`
	// Renewed: se renovó después de apuntarse el dato; lo gastado ya no cuenta.
	Renewed bool `json:"renewed"`
}

// AccountUsage son los límites de una cuenta, tal como los dejó la
// herramienta en disco (app.UsageRow). state: "ok", "no_data",
// "unsupported" o "error" (el texto, en error).
type AccountUsage struct {
	Tool    string        `json:"tool"`
	Name    string        `json:"name"`
	State   string        `json:"state"`
	ReadAt  string        `json:"readAt"` // cuándo lo apuntó la herramienta (RFC 3339; "" = no se sabe)
	Plan    string        `json:"plan"`
	Windows []UsageWindow `json:"windows"`
	Error   string        `json:"error"`
}

// AccountsUsage son los límites de uso de las cuentas de tool ("" = de
// todas). Solo lee lo que cada herramienta dejó en disco.
func (a *API) AccountsUsage(tool string) ([]AccountUsage, error) {
	rows, err := a.d.Overview.Usage(a.base, domain.ToolID(tool))
	if err != nil {
		return nil, userError(err)
	}
	now := a.d.Clock()
	out := make([]AccountUsage, 0, len(rows))
	for _, r := range rows {
		out = append(out, accountUsageOf(r, now.Unix()))
	}
	return out, nil
}

func accountUsageOf(r app.UsageRow, now int64) AccountUsage {
	out := AccountUsage{Tool: string(r.Account.Tool), Name: san(r.Account.Name), State: "no_data", Windows: []UsageWindow{}}
	switch {
	case !r.Supported:
		out.State = "unsupported"
	case r.Err != nil:
		out.State, out.Error = "error", userMessage(r.Err)
	case r.Usage != nil:
		out.State, out.ReadAt, out.Plan = "ok", rfc3339(r.Usage.ReadAt), san(r.Usage.Plan)
		for _, w := range r.Usage.Windows {
			out.Windows = append(out.Windows, UsageWindow{Kind: string(w.Kind), Scope: san(w.Scope), Minutes: w.Minutes,
				UsedPercent: round1(w.UsedPercent), LeftPercent: round1(w.LeftPercent()), ResetsAt: rfc3339(w.ResetsAt),
				Renewed: !w.ResetsAt.IsZero() && w.ResetsAt.Unix() <= now})
		}
	}
	return out
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
