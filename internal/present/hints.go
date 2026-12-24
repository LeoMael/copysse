package present

import (
	"errors"
	"slices"
	"strings"

	"copysse/internal/app"
)

// HintStyle es dónde se muestran los siguientes pasos: en la terminal
// (comandos de copysse) o en la app de escritorio (acciones de la ventana).
// Lo elige quien muestra el texto (PlanOptions.Hints): la CLI y la TUI dejan
// el valor por defecto y el puente de escritorio pasa HintDesktop.
type HintStyle int

const (
	// HintCLI: comandos para la terminal (por defecto).
	HintCLI HintStyle = iota
	// HintDesktop: acciones de la app de escritorio ("Gestión → Cuentas → Iniciar sesión").
	HintDesktop
)

// Acciones de la app de escritorio (los nombres de pantallas y botones de
// desktop/frontend).
const (
	uiForgetToken = "Este equipo → Olvidar llave no válida"
	uiLogin       = "Gestión → Cuentas → Iniciar sesión"
	uiNewToken    = "Llevar → Cuenta → Llave de acceso"
	uiAutoToken   = "Llevar → Cuenta → Llave de acceso → Crear la llave automáticamente"
	uiLiveCheck   = "Gestión → Cuentas → Comprobar con el servicio"
	uiReceive     = "Traer → De un archivo"
	uiHandoffs    = "Servidor → Sesiones"
	uiServers     = "Servidor"
	uiTeams       = "Servidor → Grupos"
	uiLoginThere  = "elige «Iniciaré sesión yo allí» en «Tu cuenta allí»"
)

// ErrorText es el texto de err para mostrarlo con el estilo s. Con
// HintDesktop, la pista para la terminal de un app.HintError se cambia por
// las acciones de la app (sin pasos, solo queda Base); el resto del texto
// (el contexto que añadieron las capas de fuera) se conserva. Sin sanear:
// lo hace quien lo muestra.
func ErrorText(err error, s HintStyle) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	var he *app.HintError
	if s != HintDesktop || !errors.As(err, &he) {
		return msg
	}
	desk := he.Base
	if hint := DesktopSteps(he.Steps); hint != "" {
		desk += ". " + hint
	}
	return strings.Replace(msg, he.Error(), desk, 1)
}

// DesktopSteps escribe los siguientes pasos como acciones de la app de
// escritorio, en una frase: "Ve a Este equipo → Olvidar llave no válida, y
// luego Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."
func DesktopSteps(steps []app.NextStep) string {
	lead := ""
	if slices.Contains(steps, app.StepForgetBadToken) {
		lead = "ve a " + uiForgetToken
	}
	alts := desktopAlternatives(steps, lead != "")
	out := lead
	switch {
	case lead != "" && alts != "":
		out = lead + ", y luego " + alts
	case lead == "":
		out = alts
	}
	if out == "" {
		return ""
	}
	return strings.ToUpper(out[:1]) + out[1:] + "."
}

// desktopAlternatives son los pasos (salvo olvidar la llave) unidos con
// "o". Un destino que abre la frase, o que sigue a una acción, lleva "ve a"
// (salvo justo tras afterLead: "…, y luego Gestión → Cuentas → …").
func desktopAlternatives(steps []app.NextStep, afterLead bool) string {
	alts := ""
	navRun := false // la alternativa anterior era un destino
	for _, st := range steps {
		phrase, nav := stepPhrase(st)
		if phrase == "" {
			continue
		}
		if nav && !navRun && (alts != "" || !afterLead) {
			phrase = "ve a " + phrase
		}
		switch {
		case alts == "":
			alts = phrase
		case nav && navRun:
			alts += " o " + phrase
		default:
			alts += ", o " + phrase
		}
		navRun = nav
	}
	return alts
}

// stepPhrase es el paso st en la app y si es un destino (pantalla → botón).
func stepPhrase(st app.NextStep) (string, bool) {
	switch st {
	case app.StepLogin:
		return uiLogin, true
	case app.StepNewToken:
		return uiNewToken, true
	case app.StepAutoToken:
		return uiAutoToken, true
	case app.StepRecopyToken:
		return "vuelve a copiar solo la llave, entera", false
	case app.StepHandoffs:
		return uiHandoffs, true
	case app.StepHandoffLogin:
		return uiLoginThere, false
	case app.StepServers:
		return uiServers, true
	case app.StepTeams:
		return uiTeams, true
	case app.StepPickChat:
		return "elige otra conversación", false
	case app.StepPickProject:
		return "elige la carpeta de ese proyecto o úsala sin proyecto", false
	}
	return "", false
}
