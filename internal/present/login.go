package present

import (
	"fmt"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// LiveQuotaNote avisa de que la comprobación real gasta cuota.
const LiveQuotaNote = "La comprobación real envía un mensaje corto y gasta un poco de tu cuota."

// LiveCheckIntro se muestra antes de la comprobación real.
func LiveCheckIntro(acc domain.Account) Lines {
	return info(fmt.Sprintf("Comprobando contra el servidor la sesión de `%s`… (%s)", san(acc.Launcher()),
		LiveQuotaNote))
}

// LiveCheck dibuja el resultado de la comprobación real.
func LiveCheck(r *app.LiveCheck) Lines { return LiveCheckWith(r, PlanOptions{}) }

// LiveCheckWith es LiveCheck con opciones (estilo de las pistas).
func LiveCheckWith(r *app.LiveCheck, o PlanOptions) Lines {
	if r == nil {
		return nil
	}
	cmd := san(r.Account.Launcher())
	switch r.Probe.Outcome {
	case app.LiveOK:
		return Lines{{KindOK, fmt.Sprintf("Comprobado contra el servidor: la sesión de `%s` funciona.", cmd)},
			{KindInfo, LiveQuotaNote}}
	case app.LiveRejected:
		return Lines{{KindError, fmt.Sprintf("El servidor rechazó la sesión de `%s`: la llave o las credenciales "+
			"no valen (caducaron, se revocaron o no son de verdad).", cmd)},
			reloginLine(r.Account, o.Hints)}
	}
	return Lines{{KindWarn, fmt.Sprintf("No se pudo confirmar la sesión de `%s`: %s respondió con un error "+
		"(código %d) que no parece de inicio de sesión. Vuelve a probar más tarde.", cmd, nameOr(r.ToolName), r.Probe.ExitCode)}}
}

// reloginLine dice cómo iniciar sesión de nuevo o crear otra llave.
func reloginLine(acc domain.Account, s HintStyle) Line {
	if s == HintDesktop {
		return Line{KindInfo, "Inicia sesión de nuevo o crea otra llave. " +
			DesktopSteps([]app.NextStep{app.StepLogin, app.StepNewToken})}
	}
	return Line{KindInfo, "Inicia sesión de nuevo: copysse account login" + loginArgs(acc) +
		", o crea otra llave: copysse auth token setup" + accountCLIFlags(acc)}
}

func nameOr(name string) string {
	if name == "" {
		return "la herramienta"
	}
	return san(name)
}

// loginArgs son el nombre y -t de `copysse account login` para acc.
func loginArgs(acc domain.Account) string {
	out := ""
	if !acc.IsMain() {
		out = " " + san(acc.Name)
	}
	return out + toolFlag(acc.Tool)
}

// AccountLoginIntro se muestra antes de iniciar sesión en una cuenta.
func AccountLoginIntro(acc domain.Account) Lines {
	return info(fmt.Sprintf("Iniciar sesión en la cuenta %s (`%s`), carpeta %s.", san(acc.Name), san(acc.Launcher()),
		san(acc.Home)),
		"copysse ejecuta el inicio de sesión de la herramienta; se abrirá el navegador para aprobarlo.",
		"")
}

// AccountLoginResult dibuja la sesión iniciada.
func AccountLoginResult(r *app.LoginResult) Lines {
	if r == nil {
		return nil
	}
	who := ""
	if r.Email != "" {
		who = " (" + san(r.Email) + ")"
	}
	out := Lines{{KindOK, fmt.Sprintf("Sesión iniciada en la cuenta %s%s: se abre con `%s`.", san(r.Account.Name), who,
		san(r.Account.Launcher()))}}
	if len(r.ShellFiles) > 0 {
		out = out.add(KindInfo, "Funciones de shell actualizadas: "+sanJoin(r.ShellFiles))
	}
	out = append(out, Warnings(r.Warnings)...)
	if r.Access != nil {
		out = append(out, accessLine(r.Access, ""))
	}
	return out
}

// LoginFallback explica cómo iniciar sesión a mano si el inicio automático
// no funcionó.
func LoginFallback(acc domain.Account) Lines {
	return info("Para iniciar sesión a mano: ejecuta `" + san(acc.Launcher()) + "` en una terminal y escribe /login.")
}
