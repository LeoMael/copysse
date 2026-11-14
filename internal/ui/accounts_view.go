package ui

import (
	"fmt"

	"copysse/internal/present"
)

func (m *Model) accountsHelp() string {
	h := "↑↓ mover · enter usar en Sesiones · "
	if m.caps.Credentials {
		h += "c credenciales · "
	}
	return h + "r recargar · T herramienta · tab · q salir"
}

func (m *Model) accountsView() ([]string, string) {
	s := &m.accs
	help := m.accountsHelp()
	out := []string{stBold.Render("Cuentas de " + san(string(m.tool)))}
	switch {
	case s.loading && len(s.rows) == 0:
		return append(out, "", m.waiting("Leyendo el registro de cuentas…")), help
	case s.err != nil:
		return append(append(out, ""), errLines("✗ ", s.err, m.w)...), help
	}
	out = append(out, stDim.Render(fmt.Sprintf("    %-14s %-18s %-14s %8s", "NOMBRE", "COMANDO", "AUTH", "SESIONES")))
	for i, r := range s.rows {
		out = append(out, m.accountRow(r, i == s.cursor))
	}
	out = append(out, stDim.Render("  ● = cuenta usada en Sesiones e Importar"))
	if s.cursor < len(s.rows) {
		out = append(out, m.accountDetail(s.rows[s.cursor])...)
	}
	return append(out, m.accountsCLI()...), help
}

func (m *Model) accountRow(r accRow, cur bool) string {
	prefix, used := "  ", " "
	if cur {
		prefix = "> "
	}
	if r.a.Name == m.accountName() {
		used = "●"
	}
	authTxt := r.authText(m)
	if !r.authDone && !m.noAnim {
		authTxt = m.spin.View()
	}
	line := pad(fmt.Sprintf("%s%s %-14s %-18s %-14s %8s", prefix, used, san(r.a.Name), san(r.a.Launcher()),
		san(authTxt), r.countText(m)), m.w)
	if cur {
		return stSel.Render(line)
	}
	return line
}

// accountDetail: carpeta, modo y estado. Del token solo se dice si existe.
func (m *Model) accountDetail(r accRow) []string {
	tok := "no"
	if r.auth.Status.HasToken {
		tok = "sí (no se muestra)"
	}
	out := []string{"", stBold.Render("Cuenta " + san(r.a.Name)),
		"  carpeta: " + present.Dash(r.a.Home),
		"  modo registrado: " + present.Dash(string(r.a.AuthMode))}
	if m.authOK() {
		out[len(out)-1] += "   token de copysse: " + tok
		out = append(out, r.stateLine())
	}
	return out
}

func (r accRow) stateLine() string {
	st := r.auth.Status
	switch {
	case !r.authDone:
		return "  estado: comprobando…"
	case r.auth.Err != nil:
		return stWarn.Render("  no se pudo verificar: " + sanErr(r.auth.Err))
	case !st.Verified:
		return stWarn.Render("  estado: no se pudo comprobar " + san(st.Detail))
	case st.LoggedIn:
		return stOK.Render("  estado: con sesión — " + present.Dash(st.Method))
	}
	return stWarn.Render("  estado: sin sesión " + san(st.Detail))
}

// accountsCLI: crear, quitar o iniciar sesión se hace con la CLI.
func (m *Model) accountsCLI() []string {
	s := &m.accs
	name := "NOMBRE"
	if s.cursor < len(s.rows) && !s.rows[s.cursor].a.IsDefault {
		name = shellArg(s.rows[s.cursor].a.Name)
	}
	tf := m.toolFlag()
	out := []string{"", stDim.Render("Crear, quitar o iniciar sesión se hace por ahora desde la CLI:")}
	if m.caps.Accounts {
		out = append(out, stDim.Render("  copysse account add NOMBRE"+tf+"   copysse account remove "+name+tf))
	}
	if m.authOK() {
		out = append(out, stDim.Render("  copysse auth status --all"+tf))
	}
	return out
}
