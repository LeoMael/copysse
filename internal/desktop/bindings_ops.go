package desktop

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
)

// Arranque de las operaciones largas. Cada Start* valida lo que puede
// fallar sin preguntar nada (y entonces rechaza la promesa), lanza la
// operación y devuelve su opId; el resto llega por eventos.

// StartExport exporta las sesiones req.IDs a un paquete.
func (a *API) StartExport(req ExportReq) (string, error) {
	if len(req.IDs) == 0 {
		return "", errors.New("elige al menos una sesión")
	}
	r := app.ExportRequest{IDs: req.IDs, WithMemory: req.WithMemory, WithCheckpoints: req.WithCheckpoints, Output: req.Out,
		Share: req.Share}
	if req.Project != "" {
		real, err := a.d.RealPath(req.Project)
		if err != nil {
			return "", userError(err)
		}
		r.ProjectCwd = real
	}
	if r.Output == "" {
		out, err := a.DefaultExportPath(req.Tool, req.Account, r.ProjectCwd)
		if err != nil {
			return "", err
		}
		r.Output = out
	}
	tg := target(req.Tool, req.Account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Sessions.ExportSessions(ctx, tg, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ExportResult(res)}, nil
	}), nil
}

// StartImport importa el paquete req.Path (req.Tool "" = la del paquete).
func (a *API) StartImport(req ImportReq) (string, error) {
	if req.Path == "" {
		return "", errors.New("elige un paquete .copysse")
	}
	r := app.ImportRequest{DestCwd: req.DestCwd, WithMemory: req.WithMemory, WithCheckpoints: req.WithCheckpoints,
		Force: req.Force, NoRewrite: req.NoRewrite, DryRun: req.DryRun}
	tg := target(req.Tool, req.Account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Sessions.ImportSessions(ctx, req.Path, tg, r, c)
		if err != nil {
			return outcome{lines: present.ImportFailure(res)}, err
		}
		return a.importOutcome(res), nil
	}), nil
}

// importOutcome separa las líneas para reanudar (resume, para copiarlas)
// del resto del resultado.
func (a *API) importOutcome(res *app.ImportResult) outcome {
	shown := *res
	shown.Resume = nil
	out := outcome{lines: present.ImportResult(&shown, a.d.Shell, nil), resume: []string{}}
	for _, h := range res.Resume {
		if l := present.ResumeLine(h.Cwd, h.Argv, h.Env, a.d.Shell); l != "" {
			out.resume = append(out.resume, l)
		}
	}
	return out
}

// StartAddAccount crea una cuenta; req.Copy es lo que se copia de la
// principal (vacío = nada).
func (a *API) StartAddAccount(req AddAccountReq) (string, error) {
	r := app.AddAccountRequest{Tool: domain.ToolID(req.Tool), Name: req.Name, Command: req.Command,
		From: domain.DefaultAccount, Copy: req.Copy}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Accounts.Add(ctx, r, c)
		if err != nil {
			return outcome{lines: present.AddAccountFailure(res)}, err
		}
		return outcome{lines: present.AddAccountResult(res)}, nil
	}), nil
}

// StartRemoveAccount quita una cuenta (con logout, cierra antes su sesión).
func (a *API) StartRemoveAccount(tool, name string, logout bool) (string, error) {
	r := app.RemoveAccountRequest{Tool: domain.ToolID(tool), Name: name, Logout: logout}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Accounts.Remove(ctx, r, c)
		return outcome{lines: present.RemoveAccountResult(res)}, err
	}), nil
}

// StartUseAccount hace de name la cuenta activa de la herramienta.
func (a *API) StartUseAccount(tool, name string) (string, error) {
	tg := target(tool, name)
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		res, err := a.d.Accounts.Use(ctx, tg, a.d.Shell, true)
		return outcome{lines: present.UseHint(res)}, err
	}), nil
}

// StartTokenInstall guarda un token ya generado. El token va directo al caso
// de uso y no queda en el puente.
func (a *API) StartTokenInstall(tool, account, token string) (string, error) {
	if strings.TrimSpace(token) == "" {
		return "", errors.New("pega el token")
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Auth.InstallToken(ctx, tg, token)
		ls := present.AuthInstallResultWith(res, desktopOpts)
		if err == nil {
			ls = append(ls, a.offerUserEnv(ctx, tg, res, c)...)
		}
		return outcome{lines: ls}, err
	}), nil
}

// StartAuthExport guarda el inicio de sesión cifrado con la frase de paso
// (out "" = DefaultAuthExportPath).
func (a *API) StartAuthExport(tool, account, mode, out, passphrase string) (string, error) {
	m := domain.AuthMode(mode)
	if m != domain.AuthToken && m != domain.AuthCreds {
		return "", errors.New("elige el modo: token o creds")
	}
	if err := checkNewPassphrase(passphrase); err != nil {
		return "", err
	}
	if out == "" {
		def, err := a.DefaultAuthExportPath(tool, account, mode)
		if err != nil {
			return "", err
		}
		out = def
	}
	auth, err := a.d.AuthWith(passphrase)
	if err != nil {
		return "", userError(err)
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := auth.Export(ctx, tg, m, out, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.AuthExportResultWith(res, desktopOpts)}, nil
	}), nil
}

// StartAuthImport instala el inicio de sesión de un archivo .copysse-auth
// (tool "" = la del archivo; account "" = la del archivo si está registrada
// aquí y, si no, la principal: app.Auth.ImportOrMain).
func (a *API) StartAuthImport(path, tool, account, passphrase string) (string, error) {
	if path == "" {
		return "", errors.New("elige un archivo .copysse-auth")
	}
	if passphrase == "" {
		return "", errors.New("escribe la frase de paso")
	}
	auth, err := a.d.AuthWith(passphrase)
	if err != nil {
		return "", userError(err)
	}
	tg := target(tool, account)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := auth.ImportOrMain(ctx, path, tg, c)
		ls := present.AuthInstallResultWith(res, desktopOpts)
		if err == nil {
			ls = append(ls, offerDelete(ctx, auth, path, c)...)
		}
		return outcome{lines: ls}, err
	}), nil
}

// offerDelete ofrece borrar el archivo importado, como la CLI: una pregunta
// normal (no de peligro) que empieza en "No". Si no se borra, recuerda
// hacerlo; un fallo al borrar no deshace la importación.
func offerDelete(ctx context.Context, auth AuthService, path string, c app.Confirmer) present.Lines {
	deleted, err := auth.RemoveFile(ctx, path, c)
	var ls present.Lines
	if err != nil && !canceled(err) {
		ls = present.Lines{present.ErrorLine(userError(err))}
	}
	return append(ls, present.RemindDelete(path, deleted)...)
}

// checkNewPassphrase adelanta la regla de secret.Vault (que la vuelve a
// comprobar al cifrar) para rechazarla antes de preguntar nada.
func checkNewPassphrase(p string) error {
	if utf8.RuneCountInString(strings.TrimSpace(p)) < secret.MinPassphrase {
		return fmt.Errorf("la frase de paso debe tener al menos %d caracteres", secret.MinPassphrase)
	}
	return nil
}
