package desktop

import (
	"errors"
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
	Tool  string `json:"tool"`
	Name  string `json:"name"`
	State string `json:"state"`
	// Live: no lo apunta en disco y se pregunta en vivo (AccountUsageProbe); state "live" hasta preguntar.
	Live bool `json:"live"`
	// CanProbe: se le puede preguntar en vivo (AccountUsageProbe) aunque lo
	// apunte en disco (Claude, Codex): lo apuntado puede ir atrasado.
	CanProbe bool          `json:"canProbe"`
	ReadAt   string        `json:"readAt"` // cuándo lo apuntó la herramienta (RFC 3339; "" = no se sabe)
	Plan     string        `json:"plan"`
	Windows  []UsageWindow `json:"windows"`
	Error    string        `json:"error"`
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

// AccountUsageProbe pregunta en vivo lo que le queda a la cuenta name de
// tool (Antigravity, Claude, Codex): usa su sesión, sin gastar turnos ni dejar nada en su
// carpeta. Solo cuando el usuario lo pide o lo eligió en Ajustes.
func (a *API) AccountUsageProbe(tool, name string) (AccountUsage, error) {
	row, err := a.d.Overview.ProbeUsage(a.base, domain.ToolID(tool), name)
	if err != nil {
		return AccountUsage{}, userError(err)
	}
	if row.Err != nil {
		inner := errors.Unwrap(row.Err)
		if inner == nil {
			inner = row.Err
		}
		return AccountUsage{}, userError(inner)
	}
	return accountUsageOf(row, a.d.Clock().Unix()), nil
}

func accountUsageOf(r app.UsageRow, now int64) AccountUsage {
	out := AccountUsage{Tool: string(r.Account.Tool), Name: san(r.Account.Name), State: "no_data", Live: r.Live, CanProbe: r.Probe,
		Windows: []UsageWindow{}}
	switch {
	case !r.Supported && !r.Live:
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
	case r.Live:
		out.State = "live"
	}
	return out
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
