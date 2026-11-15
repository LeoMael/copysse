package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Métodos de la ampliación para el rediseño de UX (DESKTOP_BRIDGE.md).

// desktopDoctor es la revisión que pide la app de escritorio: copysse
// fuera del PATH es solo información.
var desktopDoctor = app.DoctorRequest{Desktop: true}

// checkLevels traduce los niveles de app.Doctor al contrato.
var checkLevels = map[app.CheckLevel]string{app.CheckOK: "ok", app.CheckInfo: "info", app.CheckWarn: "warn",
	app.CheckFail: "error"}

// DoctorChecks es el diagnóstico estructurado.
func (a *API) DoctorChecks() ([]Check, error) {
	rep, err := a.d.Doctor.RunFor(a.base, desktopDoctor)
	if err != nil {
		return nil, userError(err)
	}
	out := make([]Check, 0, len(rep.Checks))
	for i, c := range rep.Checks {
		ch := Check{ID: fmt.Sprintf("%s-%d", c.Kind, i), Tool: string(c.Tool), Account: san(c.Account),
			Level: checkLevels[c.Level], Title: san(c.Msg), Detail: san(c.Detail)}
		if ch.Level == "" {
			ch.Level = "info"
		}
		if c.Fix != nil {
			ch.FixID, ch.FixLabel = c.Fix.ID, fixLabelOf(*c.Fix)
		}
		out = append(out, ch)
	}
	return out, nil
}

// fixLabels es el texto del botón de cada clase de arreglo.
var fixLabels = map[app.FixKind]string{app.FixChmod: "Corregir permisos", app.FixInstallCLI: "Instalar comando de terminal",
	app.FixInstallLaunchers: app.LaunchersFixLabel(nil), app.FixUserPath: app.UserPathFixLabel,
	app.FixExecPolicy: "Permitir scripts de PowerShell", app.FixInstallRC: "Activar en la terminal",
	app.FixForgetToken: app.ForgetTokenFixLabel, app.FixTokenUserEnv: app.UserEnvFixLabel,
	app.FixTokenUserEnvUnset: "Quitar la variable"}

// fixLabelOf es el texto del botón de un arreglo: el suyo (p. ej. "Activar
// comandos claude2") o el de su clase.
func fixLabelOf(f app.DoctorFix) string {
	if f.Label != "" {
		return f.Label
	}
	return fixLabel(f.Kind)
}

func fixLabel(k app.FixKind) string {
	if l, ok := fixLabels[k]; ok {
		return l
	}
	return "Arreglar"
}

// StartFix aplica un arreglo de DoctorChecks. La app vuelve a revisar y
// solo acepta un fixId que esa revisión ofrezca; pregunta con op:confirm.
func (a *API) StartFix(fixID string) (string, error) {
	if fixID == "" {
		return "", errors.New("esta comprobación no tiene arreglo automático")
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Doctor.Fix(ctx, desktopDoctor, fixID, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.FixResultWith(res, desktopOpts)}, nil
	}), nil
}

// TokenSetupInfo es lo que hace falta para crear la llave de acceso de la
// cuenta: la orden para una terminal, la explicación del adaptador y si ya
// hay una guardada.
func (a *API) TokenSetupInfo(tool, account string) (TokenSetup, error) {
	ts, err := a.d.Auth.TokenTarget(a.base, target(tool, account))
	if err != nil {
		return TokenSetup{}, userError(err)
	}
	return TokenSetup{Command: present.ResumeLine("", ts.Command, nil, a.d.Shell),
		Intro: lines(present.TokenSetupIntro(ts)), HasToken: ts.HasToken}, nil
}

// StartAuthSend envía el inicio de sesión por ssh a la cuenta remoteAccount
// ("" = la misma) de host. El equipo lo valida la app; el secreto viaja por
// la entrada estándar de ssh, nunca en argv.
func (a *API) StartAuthSend(tool, account, host, remoteAccount, mode string) (string, error) {
	m := domain.AuthMode(mode)
	if m != domain.AuthToken && m != domain.AuthCreds {
		return "", errors.New("elige el modo: token o creds")
	}
	if strings.TrimSpace(host) == "" {
		return "", errors.New("escribe el equipo de destino (usuario@equipo)")
	}
	tg := target(tool, account)
	r := app.Remote{Host: host, Account: remoteAccount, Bin: "copysse"}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Auth.Send(ctx, tg, m, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.AuthExportResultWith(res, desktopOpts)}, nil
	}), nil
}

// DetectFile dice qué contiene el archivo por su contenido, no por su
// extensión: "conversations" (abre Traer conversaciones), "account" (abre
// Traer mi cuenta) o "unknown", con la explicación. No extrae ni descifra.
func (a *API) DetectFile(path string) (FileKind, error) {
	if path == "" {
		return FileKind{}, errors.New("elige un archivo")
	}
	d, err := a.d.Files.DetectFile(a.base, path)
	if err != nil {
		return FileKind{}, userError(err)
	}
	return FileKind{Kind: string(d.Kind), Detail: lines(present.FileDetection(d))}, nil
}
