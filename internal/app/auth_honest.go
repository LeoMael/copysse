package app

import (
	"context"
	"fmt"
	"runtime"

	"copysse/internal/domain"
)

// Avisos honestos al instalar un inicio de sesión (ARQUITECTURA.md §6.7):
// qué abrirá de verdad el comando del usuario después de instalar.

// goos es el sistema para el que se decide (AuthDeps.GOOS o el actual).
func (a *Auth) goos() string {
	if a.d.GOOS != "" {
		return a.d.GOOS
	}
	return runtime.GOOS
}

// mainTokenReach dice si el `<herramienta>` a secas recibe el token de la
// principal en las terminales del usuario: nunca en Windows (CMD, Git Bash y
// los IDE no ven las funciones de PowerShell) y, en el resto, solo si el
// archivo de arranque carga las funciones. known = false si no se sabe.
func (a *Auth) mainTokenReach(ctx context.Context) (reach, known bool) {
	if a.goos() == "windows" {
		return false, true
	}
	if a.d.Shell == nil {
		return false, false
	}
	ok, err := a.d.Shell.Installed(ctx)
	return ok, err == nil
}

// mainTokenWarning es el aviso de que el `claude` normal no usará la llave
// instalada en la principal.
func (a *Auth) mainTokenWarning(acc domain.Account) domain.Warning {
	cmd := acc.Launcher()
	if a.goos() == "windows" {
		return domain.Warning{Code: domain.WarnLaunchPath, Text: fmt.Sprintf("el `%s` normal no usará esta llave; usa `%s` "+
			"desde PowerShell con copysse activado, o importa en modo credenciales", cmd, cmd)}
	}
	return domain.Warning{Code: domain.WarnLaunchPath, Text: fmt.Sprintf("el `%s` normal no usará esta llave hasta que "+
		"actives copysse en tu shell (copysse shell-init --install); los IDE y otros programas que abren `%s` "+
		"directamente tampoco la usan: si los usas, importa en modo credenciales", cmd, cmd)}
}

// activeOther es la cuenta activa de la herramienta si no es la principal
// (la que abre el comando a secas); nil si no hay.
func (a *Auth) activeOther(ctx context.Context, tool domain.ToolID) *domain.Account {
	accs, err := a.d.Accounts.ListAccounts(ctx, tool)
	if err != nil {
		return nil
	}
	for _, x := range accs {
		if x.Active && !x.IsMain() {
			return &x
		}
	}
	return nil
}

// mainNotActiveWarning avisa de que el comando de la herramienta a secas
// abre otra cuenta, no la principal en la que se instala.
func mainNotActiveWarning(acc, active domain.Account) domain.Warning {
	return domain.Warning{Code: domain.WarnLaunchPath, Text: fmt.Sprintf("`%s` abre ahora la cuenta activa `%s`, no la "+
		"principal: lo que instales en la principal no se usará con `%s` hasta que ejecutes copysse account use default%s",
		acc.Tool, active.Launcher(), acc.Tool, toolArg(acc.Tool))}
}

// runningWarning avisa de las sesiones abiertas en la carpeta de la cuenta.
func runningWarning(acc domain.Account, n int) domain.Warning {
	return domain.Warning{Code: domain.WarnSessionRunning, Text: fmt.Sprintf("hay %d %s de %s en la cuenta `%s`: "+
		"siguen con el inicio de sesión anterior; ciérralas y vuelve a abrirlas", n,
		plural(n, "sesión abierta", "sesiones abiertas"), acc.Tool, acc.Launcher())}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// runningIn es el número de sesiones abiertas en la cuenta (0 si la
// herramienta no lo sabe).
func (a *Auth) runningIn(acc domain.Account) int {
	t, ok := a.d.Tools.Get(acc.Tool)
	if !ok || t == nil {
		return 0
	}
	if sr, ok := As[SessionsRunning](t); ok {
		return sr.RunningSessions(acc)
	}
	return 0
}

// targetNotes son los avisos sobre la cuenta de destino que se muestran
// antes de confirmar y se repiten en el resultado.
func (a *Auth) targetNotes(ctx context.Context, acc domain.Account, mode domain.AuthMode) []domain.Warning {
	var ws []domain.Warning
	if n := a.runningIn(acc); n > 0 {
		ws = append(ws, runningWarning(acc, n))
	}
	if !acc.IsMain() {
		return ws
	}
	if act := a.activeOther(ctx, acc.Tool); act != nil {
		ws = append(ws, mainNotActiveWarning(acc, *act))
	}
	if mode == domain.AuthToken {
		if reach, known := a.mainTokenReach(ctx); known && !reach {
			ws = append(ws, a.mainTokenWarning(acc))
		}
	}
	return ws
}

// effective comprueba, tras instalar, lo que de verdad usará el comando del
// usuario: con la llave en la principal sin funciones de shell, el estado
// sin la llave (Bare); en una cuenta extra, si su lanzador funciona desde
// cualquier terminal (Access). Los avisos van al resultado.
func (a *Auth) effective(ctx context.Context, out *AuthInstallResult, acc domain.Account, mode domain.AuthMode) {
	notes := a.targetNotes(ctx, acc, mode)
	out.Result.Warnings = append(out.Result.Warnings, notes...)
	if acc.IsMain() {
		if mode == domain.AuthToken && hasWarnCode(notes, domain.WarnLaunchPath) {
			out.Bare = a.bareStatus(ctx, acc)
		}
		return
	}
	act := activation{launchers: a.d.Launchers, path: a.d.Path}
	accs, err := a.d.Accounts.ListAccounts(ctx, acc.Tool)
	if err != nil {
		return
	}
	out.Access = act.access(act.status(ctx, accs), acc.Launcher())
}

// bareStatus es el estado de la cuenta sin el token de copysse (nil si la
// herramienta no lo sabe dar).
func (a *Auth) bareStatus(ctx context.Context, acc domain.Account) *domain.AuthStatus {
	t, ok := a.d.Tools.Get(acc.Tool)
	if !ok || t == nil {
		return nil
	}
	bs, ok := As[BareStatuser](t)
	if !ok {
		return nil
	}
	st, err := bs.BareStatus(ctx, acc)
	if err != nil {
		return &domain.AuthStatus{Detail: err.Error()}
	}
	return &st
}

func hasWarnCode(ws []domain.Warning, code string) bool {
	for _, w := range ws {
		if w.Code == code {
			return true
		}
	}
	return false
}

// storedTokenChoice es la pregunta cuando se importan credenciales en una
// cuenta que además tiene una llave guardada (que tendría prioridad sobre
// ellas). nil si no hace falta preguntar.
func (a *Auth) storedTokenChoice(ctx context.Context, acc domain.Account, mode domain.AuthMode) *domain.Choice {
	if mode != domain.AuthCreds {
		return nil
	}
	if _, ok := a.d.Tokens.(TokenForgetter); !ok {
		return nil
	}
	if has, err := a.d.Tokens.HasToken(ctx, acc.Tool, acc.Name); err != nil || !has {
		return nil
	}
	cmd := acc.Launcher()
	return &domain.Choice{ID: domain.ChoiceStoredToken,
		Text: fmt.Sprintf("La cuenta `%s` tiene además una llave de acceso guardada, que tiene prioridad sobre las "+
			"credenciales que traes. ¿Qué hago con ella?", cmd),
		Options: []domain.ChoiceOption{
			{ID: domain.OptionForget, Recommended: true, Label: "Olvidar la llave",
				Detail: fmt.Sprintf("Queda una copia de respaldo; `%s` usará las credenciales que traes.", cmd)},
			{ID: domain.OptionKeep, Label: "Mantener la llave",
				Detail: fmt.Sprintf("`%s` seguirá usando la llave; las credenciales quedan instaladas pero sin usar.", cmd)},
		}}
}

// forgetStoredToken borra (con respaldo) la llave de acc tras instalar las
// credenciales y guarda dónde quedó la copia.
func (a *Auth) forgetStoredToken(ctx context.Context, out *AuthInstallResult, acc domain.Account) error {
	tf, ok := a.d.Tokens.(TokenForgetter)
	if !ok {
		return nil
	}
	bk, err := tf.ForgetToken(ctx, acc.Tool, acc.Name)
	if err != nil {
		return fmt.Errorf("olvidar la llave guardada de %s: %w", acc.Name, err)
	}
	out.TokenBackup = bk
	if t, err := lookupTool(a.d.Tools, acc.Tool); err == nil {
		if _, err := a.forgetUserEnv(t, acc); err != nil {
			return fmt.Errorf("quitar la llave del entorno del usuario: %w", err)
		}
	}
	return nil
}
