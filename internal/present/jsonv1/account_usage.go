package jsonv1

import (
	"math"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Estados de los límites de una cuenta (AccountUsage.State).
const (
	UsageOK          = "ok"          // hay dato
	UsageNoData      = "no_data"     // la cuenta aún no lo apuntó
	UsageUnsupported = "unsupported" // la herramienta no lo deja en disco
	UsageError       = "error"       // no se pudo leer
	UsageLive        = "live"        // no lo apunta: se pregunta en vivo (--live)
)

// UsageWindow es un límite de uso. Los porcentajes van de 0 a 100.
type UsageWindow struct {
	Kind        string  `json:"kind"`            // "5h", "week" u "other"
	Scope       string  `json:"scope,omitempty"` // modelos a los que se limita ("" = todos)
	Minutes     int     `json:"minutes,omitempty"`
	UsedPercent float64 `json:"used_percent"`
	LeftPercent float64 `json:"left_percent"`
	ResetsAt    string  `json:"resets_at,omitempty"` // RFC 3339; vacío si no se sabe
	// Renewed: la ventana se renovó después de apuntarse el dato; lo gastado ya no cuenta.
	Renewed bool `json:"renewed"`
}

// AccountUsage son los límites de una cuenta (`account usage`).
type AccountUsage struct {
	Tool    string `json:"tool"`
	Name    string `json:"name"`
	Number  int    `json:"number,omitempty"`
	Main    bool   `json:"main"`
	Command string `json:"command"`
	State   string `json:"state"`
	// Live: la herramienta no lo apunta y se le pregunta en vivo (--live).
	Live bool `json:"live"`
	// CanProbe: se le puede preguntar en vivo con --live aunque lo apunte en
	// disco (lo apuntado puede ir atrasado).
	CanProbe bool          `json:"can_probe"`
	ReadAt   string        `json:"read_at,omitempty"` // cuándo lo apuntó la herramienta (RFC 3339)
	Plan     string        `json:"plan,omitempty"`
	Windows  []UsageWindow `json:"windows"`
	Error    string        `json:"error,omitempty"`
}

// AccountUsageData es `account usage`.
type AccountUsageData struct {
	Accounts []AccountUsage `json:"accounts"`
}

// AccountUsageList traduce AccountOverview.Usage; now decide Renewed.
func AccountUsageList(rows []app.UsageRow, now time.Time) AccountUsageData {
	out := AccountUsageData{Accounts: []AccountUsage{}}
	for _, r := range rows {
		out.Accounts = append(out.Accounts, accountUsageOf(r, now))
	}
	return out
}

func accountUsageOf(r app.UsageRow, now time.Time) AccountUsage {
	a := r.Account
	out := AccountUsage{Tool: string(a.Tool), Name: san(a.Name), Number: accountNumber(a.Name), Main: a.IsMain(),
		Command: san(a.Launcher()), State: UsageNoData, Live: r.Live, CanProbe: r.Probe, Windows: []UsageWindow{}}
	switch {
	case !r.Supported && !r.Live:
		out.State = UsageUnsupported
	case r.Err != nil:
		out.State, out.Error = UsageError, san(r.Err.Error())
	case r.Usage != nil:
		out.State, out.ReadAt, out.Plan = UsageOK, stamp(r.Usage.ReadAt), san(r.Usage.Plan)
		for _, w := range r.Usage.Windows {
			out.Windows = append(out.Windows, usageWindowOf(w, now))
		}
	case r.Live:
		out.State = UsageLive
	}
	return out
}

func usageWindowOf(w domain.UsageWindow, now time.Time) UsageWindow {
	return UsageWindow{Kind: string(w.Kind), Scope: san(w.Scope), Minutes: w.Minutes, UsedPercent: round1(w.UsedPercent),
		LeftPercent: round1(w.LeftPercent()), ResetsAt: stamp(w.ResetsAt), Renewed: w.Renewed(now)}
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
