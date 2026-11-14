package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
)

// authDestLines es la cuenta de destino de una instalación: la que ya
// existe (avisando si ya tiene sesión) o la nueva que se va a crear.
func authDestLines(pv *app.AuthPreview) Lines {
	if n := pv.NewAccount; n != nil {
		return info(fmt.Sprintf("Destino: cuenta nueva %s (`%s`, carpeta %s)", san(n.Account.Name),
			san(n.Account.Launcher()), san(n.Account.Home)))
	}
	out := info(fmt.Sprintf("Destino: cuenta %s (%s)", san(pv.Account.Name), san(pv.Account.Home)))
	if ex := pv.Existing; ex != nil {
		who := ""
		if ex.Email != "" {
			who = " (" + san(ex.Email) + ")"
		}
		out = out.add(KindWarn, fmt.Sprintf("Esa cuenta ya tiene un inicio de sesión%s.", who))
	}
	return out
}

// newAccountLines dice qué cuenta se creó para instalar el inicio de sesión.
func newAccountLines(r *app.AddAccountResult) Lines {
	if r == nil || r.Preview == nil {
		return nil
	}
	a := r.Preview.Account
	out := Lines{{KindOK, fmt.Sprintf("Cuenta nueva creada: %s (`%s`, carpeta %s).", san(a.Name), san(a.Launcher()), san(a.Home))}}
	if p := r.Preview.Provision; p != nil && r.Install != nil && len(p.Items) > 0 {
		out = out.add(KindInfo, "  copiado de la principal: "+san(strings.Join(p.Items, ", ")))
	}
	return append(out, provisionStats(r)...)
}

// useNewAccount dice con qué comando se abre la cuenta nueva.
func useNewAccount(r *app.AuthInstallResult) Lines {
	if r.NewAccount == nil || r.NewAccount.Preview == nil {
		return nil
	}
	cmd := san(r.NewAccount.Preview.Account.Launcher())
	out := Lines{{KindOK, fmt.Sprintf("Usa `%s` para abrir esta cuenta.", cmd)}}
	if r.Access != nil {
		return append(out, accessLine(r.Access, ""))
	}
	return out.add(KindInfo, fmt.Sprintf("Si tu terminal aún no conoce `%s`: copysse shell-init --install y abre una terminal nueva.", cmd))
}

// accessLines dice, tras instalar en una cuenta extra que ya existía, si su
// comando funciona desde cualquier terminal (la cuenta nueva lo dice en
// useNewAccount).
func accessLines(r *app.AuthInstallResult) Lines {
	if r.Access == nil || r.NewAccount != nil {
		return nil
	}
	return Lines{accessLine(r.Access, "")}
}
