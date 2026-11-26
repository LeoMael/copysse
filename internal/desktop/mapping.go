package desktop

import (
	"slices"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
	"copysse/internal/present"
)

// kindNames traduce present.Kind al LineKind del contrato.
var kindNames = map[present.Kind]string{
	present.KindInfo:   "info",
	present.KindOK:     "ok",
	present.KindWarn:   "warn",
	present.KindDanger: "danger",
	present.KindError:  "error",
}

func kindName(k present.Kind) string {
	if n, ok := kindNames[k]; ok {
		return n
	}
	return "info"
}

// lines convierte líneas de present (ya saneadas). Nunca devuelve nil: el
// frontend espera un array.
func lines(ls present.Lines) []Line {
	out := make([]Line, 0, len(ls))
	for _, l := range ls {
		out = append(out, Line{Kind: kindName(l.Kind), Text: l.Text})
	}
	return out
}

// titleWidth es el largo máximo (en caracteres) del título de una sesión.
const titleWidth = 200

// san sanea un dato que no pasó por present (títulos, rutas, equipos).
func san(s string) string { return text.Sanitize(s) }

// orEmpty garantiza un array JSON (no null).
func orEmpty(ss []string) []string {
	if ss == nil {
		return []string{}
	}
	return ss
}

// capsOf son las capacidades de t para la UI: las de app.Capabilities más
// si sabe iniciar sesión sola (app.AccountLoginer), comprobarla de verdad
// (app.LiveProber) y si se puede pasar su trabajo al servidor (como
// app.Handoff: la del servidor, no experimental y con app.Resumer).
func capsOf(t app.Tool) Caps {
	c := app.Capabilities(t)
	_, login := app.As[app.AccountLoginer](t)
	_, live := app.As[app.LiveProber](t)
	_, resumer := app.As[app.Resumer](t)
	_, exp := app.Describe(t)
	return Caps{Sessions: c.Sessions, Export: c.Export, Import: c.Import, Auth: c.Auth,
		Accounts: c.Accounts, Credentials: c.Credentials, Login: login, LiveCheck: live, Hub: c.Hub,
		Handoff: c.Hub && !exp && resumer}
}

// authModesOf son los modos que admite el adaptador: "token" si sabe
// generar un token (app.TokenGenerator) y "creds" si gestiona el inicio de
// sesión (app.AuthProvider). El primero es el recomendado: el que diga el
// adaptador para la cuenta principal (app.AuthModesOrderer; p. ej. creds en
// Windows) o, si no dice nada, token.
func authModesOf(t app.Tool) []string {
	modes := []string{}
	if _, ok := app.As[app.AuthProvider](t); !ok {
		return modes
	}
	if _, ok := app.As[app.TokenGenerator](t); ok {
		modes = append(modes, string(domain.AuthToken))
	}
	modes = append(modes, string(domain.AuthCreds))
	o, ok := app.As[app.AuthModesOrderer](t)
	if !ok {
		return modes
	}
	main := domain.Account{Tool: t.ID(), Name: domain.DefaultAccount, IsDefault: true}
	ordered := []string{}
	for _, m := range o.PreferredAuthModes(main) {
		if slices.Contains(modes, string(m)) && !slices.Contains(ordered, string(m)) {
			ordered = append(ordered, string(m))
		}
	}
	for _, m := range modes {
		if !slices.Contains(ordered, m) {
			ordered = append(ordered, m)
		}
	}
	return ordered
}

// accountOf es una fila de AccountOverview; la etiqueta del inicio de
// sesión la escribe present.OverviewAuth, como en la tabla de la CLI, y
// LoggedIn sale de domain.AuthStatus (solo si la herramienta lo verificó).
// SessionClosed es app.OverviewRow.SessionClosed (creds y sin sesión).
func accountOf(r app.OverviewRow) Account {
	a := r.Account
	acc := Account{Tool: string(a.Tool), Name: san(a.Name), Command: san(a.Launcher()), Home: san(a.Home),
		Auth: present.OverviewAuth(r), Sessions: r.Sessions, Main: a.IsMain(), Active: a.Active}
	if r.Status != nil && r.StatusErr == nil {
		acc.Email = san(r.Status.Email)
		if acc.Email != "" {
			acc.EmailSource = string(r.Status.EmailSource)
		}
		acc.LoggedIn = r.Status.Verified && r.Status.LoggedIn && (r.HomeExists || a.IsMain())
		acc.FormatOnly = acc.LoggedIn && r.Status.FormatOnly
	}
	acc.SessionClosed = r.SessionClosed()
	return acc
}

func sessionOf(s domain.Session) Session {
	return Session{ID: san(s.ID), Title: present.SessionLabel(s, titleWidth), Cwd: san(s.Cwd), Size: s.Size,
		ModTime: rfc3339(s.ModTime), Running: s.Running}
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// summaryOf es lo que muestra la pantalla de importar antes de empezar. Los
// avisos (versión distinta o herramienta ausente, otro sistema) los
// escribe present.
func summaryOf(in *app.BundleInspection) BundleSummary {
	m := in.Manifest
	out := BundleSummary{Tool: san(string(m.Tool)), SourceHost: san(m.Source.Hostname), SourceOS: san(m.Source.OS),
		CreatedAt: rfc3339(m.CreatedAt), Sessions: make([]BundleSession, 0, len(m.Sessions)),
		HasMemory: m.WithMemory, HasCheckpoints: m.WithCheckpoints}
	for _, s := range m.Sessions {
		out.Sessions = append(out.Sessions, BundleSession{ID: san(s.ID), Title: present.SessionLabel(s, titleWidth), Size: s.Size})
	}
	ws := append([]domain.Warning(nil), in.Warnings...)
	if w, ok := present.VersionWarning(m.Tool, m.ToolVersion, in.LocalVersion, in.LocalFound); ok && in.Known {
		ws = append(ws, w)
	}
	out.Lines = lines(present.Warnings(ws))
	return out
}
