package desktop

import (
	"context"
	"errors"
	"slices"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Gestión → Skills: copiar, guardar y traer de un archivo, papelera y
// servidor. Los planes y las preguntas llegan por eventos.

var errNoExt = errors.New("elige al menos una extensión")

// StartExtCopy copia extensiones de una cuenta a otra (de la misma
// herramienta o de otra). Lo que ejecuta código, los valores secretos y, si se
// piden, los plugins son confirmaciones de peligro (runs_code, with_secrets y
// ext_plugin).
func (a *API) StartExtCopy(req ExtCopyReq) (string, error) {
	from, sel, err := extSource(req.Refs)
	if err != nil {
		return "", err
	}
	to := target(req.ToTool, req.ToAccount)
	if to.Tool == "" {
		to.Tool = from.Tool
	}
	if err := a.otherAccount(from, to); err != nil {
		return "", err
	}
	r := app.ExtTransferRequest{From: from, To: to, Select: sel, Install: app.ExtInstallRequest{Replace: req.Replace, WithSecrets: req.WithSecrets, AllowPlugin: req.AllowPlugin}}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		return extInstalled(a.d.Manage.Extensions.Transfer(ctx, r, c))
	}), nil
}

// otherAccount rechaza copiar a la misma cuenta (el motor lo diría con las
// opciones de la terminal).
func (a *API) otherAccount(from, to app.Target) error {
	if from.Tool != to.Tool {
		return nil
	}
	src, err := a.d.Resolver.Resolve(a.base, from.Tool, from.Account)
	if err != nil {
		return userError(err)
	}
	dst, err := a.d.Resolver.Resolve(a.base, to.Tool, to.Account)
	if err != nil {
		return userError(err)
	}
	if src.Name == dst.Name {
		return errors.New("el origen y el destino son la misma cuenta: elige otra")
	}
	return nil
}

// extInstalled es el resultado de copiar o traer extensiones; con error, lo
// que llegó a hacerse (finish añade el error).
func extInstalled(res *app.ExtTransferResult, err error) (outcome, error) {
	if err != nil {
		var out outcome
		if res != nil {
			ls := present.ExtInstallResult(res, err)
			out.lines = deskLines(ls[:len(ls)-1])
		}
		return out, err
	}
	return outcome{lines: deskLines(present.ExtInstallResult(res, nil))}, nil
}

// StartExtExport guarda extensiones en un archivo .copysse. Con
// req.WithSecrets lleva también los valores secretos (peligro), cifrados con
// la frase, que no se guarda.
func (a *API) StartExtExport(req ExtExportReq, passphrase string) (string, error) {
	from, sel, err := extSource(req.Refs)
	if err != nil {
		return "", err
	}
	out := req.Out
	if out == "" {
		if out, err = a.DefaultExtExportPath(string(from.Tool)); err != nil {
			return "", err
		}
	}
	if req.WithSecrets {
		if err := checkNewPassphrase(passphrase); err != nil {
			return "", err
		}
	}
	ext, err := a.extWith(req.WithSecrets, passphrase)
	if err != nil {
		return "", err
	}
	r := app.ExtExportRequest{From: from, Select: sel, WithSecrets: req.WithSecrets, Output: out}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := ext.Export(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.ExtExportResult(res))}, nil
	}), nil
}

// StartExtImport instala las extensiones de un archivo .copysse. Con
// req.WithSecrets, también los valores secretos que traiga, con su frase.
func (a *API) StartExtImport(req ExtImportReq, passphrase string) (string, error) {
	if req.Path == "" {
		return "", errors.New("elige un archivo .copysse de extensiones")
	}
	if req.WithSecrets && passphrase == "" {
		return "", errors.New("escribe la frase de paso del archivo")
	}
	ext, err := a.extWith(req.WithSecrets, passphrase)
	if err != nil {
		return "", err
	}
	r := app.ExtImportRequest{Path: req.Path, To: target(req.ToTool, req.ToAccount),
		Install: app.ExtInstallRequest{Replace: req.Replace, WithSecrets: req.WithSecrets, AllowPlugin: req.AllowPlugin}}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		return extInstalled(ext.Import(ctx, r, c))
	}), nil
}

// extWith es Extensions, con la frase de esta operación si hace falta.
func (a *API) extWith(secrets bool, passphrase string) (ExtensionsService, error) {
	if !secrets {
		return a.d.Manage.Extensions, nil
	}
	e, err := a.d.Manage.ExtensionsWith(passphrase)
	return e, userError(err)
}

// StartExtRemove mueve extensiones a la papelera, con la confirmación normal
// ext_rm. Las de varias cuentas van por cuenta, cada una con su plan y su
// pregunta; si una falla o se dice que no, las anteriores ya están hechas.
func (a *API) StartExtRemove(refs []ExtRef) (string, error) {
	if len(refs) == 0 {
		return "", errNoExt
	}
	picks := picksOf(refs)
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		var out outcome
		for _, p := range picks {
			res, err := a.d.Manage.Skills.Remove(ctx, app.ExtRemoveRequest{Pick: p}, c)
			if err != nil {
				return out, err
			}
			out.lines = append(out.lines, deskLines(present.ExtRemoveResult(res))...)
		}
		return out, nil
	}), nil
}

// picksOf agrupa refs por cuenta y alcance, en su orden.
func picksOf(refs []ExtRef) []app.ExtPick {
	var out []app.ExtPick
	for _, r := range refs {
		p := extPick(r)
		i := slices.IndexFunc(out, func(o app.ExtPick) bool {
			return o.Target == p.Target && o.Scope == p.Scope && o.Project == p.Project
		})
		if i < 0 {
			out = append(out, p)
		} else {
			out[i].Refs = append(out[i].Refs, p.Refs...)
		}
	}
	return out
}

// StartExtTrashRestore devuelve extensiones a su sitio. No pregunta: nunca
// pisa nada.
func (a *API) StartExtTrashRestore(ids []string) (string, error) {
	return a.startExtRestore(ids, false)
}

// StartExtTrashRecover es StartExtTrashRestore para las que no están como se
// guardaron (problem): vuelven tal como estén.
func (a *API) StartExtTrashRecover(ids []string) (string, error) { return a.startExtRestore(ids, true) }

func (a *API) startExtRestore(ids []string, damaged bool) (string, error) {
	if len(ids) == 0 {
		return "", errors.New("elige al menos una extensión de la papelera")
	}
	ids = append([]string(nil), ids...)
	return a.start(func(ctx context.Context, _ app.Confirmer) (outcome, error) {
		ts, err := a.d.Manage.Skills.TrashRestore(ctx, ids, damaged)
		return outcome{lines: present.ExtRestoreResult(ts)}, err
	}), nil
}

// StartExtTrashEmpty borra para siempre lo de la papelera que lleva en ella
// al menos olderThanDays (0 = todo): confirmación de peligro trash_empty.
func (a *API) StartExtTrashEmpty(olderThanDays int) (string, error) {
	older, err := days(olderThanDays)
	if err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Skills.TrashEmpty(ctx, app.ExtTrashEmptyRequest{OlderThan: older}, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: orNothing(present.ExtTrashEmptyResult(res))}, nil
	}), nil
}

// StartExtPush sube extensiones, a un workspace: ext_push
// y, si llevan posibles secretos y se pidió, with_secrets (peligro).
func (a *API) StartExtPush(req ExtPushReq) (string, error) {
	r := app.ExtPushRequest{Hub: extHub(req.Server, req.Space), Fav: req.Fav, Replace: req.Replace, WithSecrets: req.WithSecrets}
	var err error
	if req.Fav {
		if req.FromTool == "" {
			return "", errors.New("elige de qué cuenta se suben las favoritas")
		}
		r.From = target(req.FromTool, req.FromAccount)
	} else if r.From, r.Select, err = extSource(req.Refs); err != nil {
		return "", err
	}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Skills.Push(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.ExtPushResult(res))}, nil
	}), nil
}

// StartExtPull instala extensiones de un workspace: runs_code (peligro)
// si alguna ejecuta código, ext_plugin (peligro) si se piden plugins y ext_pull.
func (a *API) StartExtPull(req ExtPullReq) (string, error) {
	if len(req.Refs) == 0 && !req.Fav && !req.All {
		return "", errNoExt
	}
	r := app.ExtPullRequest{Hub: extHub(req.Server, req.Space), To: target(req.ToTool, req.ToAccount), Refs: append([]string(nil), req.Refs...),
		Fav: req.Fav, All: req.All, Replace: req.Replace, AllowPlugin: req.AllowPlugin}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Skills.Pull(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: deskLines(present.ExtPullResult(res))}, nil
	}), nil
}

// StartExtRemoteRemove borra extensiones del servidor, con todas sus
// versiones: confirmación de peligro server_ext_rm con ConfirmEvent.Remove.
// Las de este equipo no se tocan.
func (a *API) StartExtRemoteRemove(req ExtRemoteRemoveReq) (string, error) {
	if len(req.Refs) == 0 {
		return "", errNoExt
	}
	r := app.ExtRemoteRemoveRequest{Hub: extHub(req.Server, req.Space), Refs: append([]string(nil), req.Refs...)}
	return a.start(func(ctx context.Context, c app.Confirmer) (outcome, error) {
		res, err := a.d.Manage.Skills.RemoteRemove(ctx, r, c)
		if err != nil {
			return outcome{}, err
		}
		return outcome{lines: present.ExtRemoteRemoveResult(res)}, nil
	}), nil
}

// extSource es de qué cuenta se leen refs y cuáles son. Todas de una cuenta:
// las del equipo valen con cualquiera de su herramienta. Cada una lleva su
// alcance: la misma puede estar en la cuenta y en el equipo.
func extSource(refs []ExtRef) (app.Target, app.ExtSelection, error) {
	if len(refs) == 0 {
		return app.Target{}, app.ExtSelection{}, errNoExt
	}
	from, sel := target(refs[0].Tool, ""), app.ExtSelection{}
	for _, r := range refs {
		other := r.Account != "" && from.Account != "" && r.Account != from.Account
		if domain.ToolID(r.Tool) != from.Tool || other {
			return from, sel, errors.New("elige extensiones de una sola cuenta")
		}
		if r.Account != "" {
			from.Account = r.Account
		}
		if r.Project != "" {
			sel.Project = r.Project
		}
		sel.Refs = append(sel.Refs, extRef(r))
	}
	return from, sel, nil
}
