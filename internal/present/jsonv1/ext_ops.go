package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// ExtInstallItem es lo que se hace con una extensión en el destino: install,
// replace, same, keep o unsupported.
type ExtInstallItem struct {
	Key    string `json:"key"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Action string `json:"action"`
	Scope  string `json:"scope,omitempty"`
	Dest   string `json:"dest,omitempty"`
	Cause  string `json:"cause,omitempty"` // de keep: differs, link, blocked o batch; de unsupported: plugin
	Reason string `json:"reason,omitempty"`
}

// ExtCode es lo que ejecuta una extensión (sin secretos).
type ExtCode struct {
	Key    string `json:"key"`
	Detail string `json:"detail"`
}

// ExtPreview es el detalle de la vista previa de una orden de ext: cada una
// rellena lo suyo.
type ExtPreview struct {
	From       *ExtEnd          `json:"from,omitempty"`
	To         *ExtEnd          `json:"to,omitempty"`
	Extensions []Extension      `json:"extensions,omitempty"` // copy, export, import y rm
	Install    []ExtInstallItem `json:"install,omitempty"`    // copy e import
	Code       []ExtCode        `json:"code,omitempty"`
	// Plugins es lo que las que son plugins ejecutarán solas al abrir una
	// sesión (ext_plugin).
	Plugins []ExtCode `json:"plugins,omitempty"`
	// SecretNames son solo nombres de variables.
	SecretNames []string `json:"secret_names,omitempty"`
	// PlainSecrets (export): posibles secretos en archivos, que van sin cifrar.
	PlainSecrets []string     `json:"plain_secrets,omitempty"`
	WithSecrets  bool         `json:"with_secrets,omitempty"`
	Encrypted    bool         `json:"encrypted,omitempty"`
	Output       string       `json:"output,omitempty"`
	Items        []ExtLine    `json:"items,omitempty"` // push, pull y remote rm
	Kept         []ExtLine    `json:"kept,omitempty"`
	Skipped      []ExtLine    `json:"skipped,omitempty"`
	Unchanged    int          `json:"unchanged,omitempty"`
	Replace      bool         `json:"replace,omitempty"`
	Trash        []ExtTrashed `json:"trash,omitempty"` // trash empty
}

// extPreviewOf traduce las vistas previas de ext (nil si no es una).
func extPreviewOf(p app.Preview) *Preview {
	switch v := p.(type) {
	case *app.ExtPreview:
		return extPlanPreview(v)
	case *app.ExtRemovePreview:
		return &Preview{Kind: "ext_rm", Account: v.Account.Name, Warnings: Warnings(v.Warnings),
			Ext: &ExtPreview{From: accEnd(v.Account), Extensions: extensions(v.Items, nil)}}
	case *app.ExtTrashPreview:
		return &Preview{Kind: "ext_trash_empty", Freed: v.Size, TrashBroken: brokenOf(v.Broken), Ext: &ExtPreview{Trash: trashed(v.Items)}}
	case *app.ExtPushPreview:
		return &Preview{Kind: "ext_push", Server: v.Server.Name, Space: domain.PersonalSpace, Warnings: Warnings(v.Warnings),
			Ext: &ExtPreview{From: accEnd(v.Account), Items: ExtLines(v.Items), Kept: ExtLines(v.Kept), Skipped: ExtLines(v.Skipped),
				Unchanged: v.Unchanged, Replace: v.Replace}}
	case *app.ExtPullPreview:
		return &Preview{Kind: "ext_pull", Server: v.Server.Name, Space: domain.PersonalSpace, Warnings: Warnings(v.Warnings),
			Ext: &ExtPreview{Items: ExtLines(v.Items), Kept: ExtLines(v.Kept), Skipped: ExtLines(v.Skipped), Unchanged: v.UpToDate,
				Replace: v.Replace, Plugins: extCodes(v.Plugins)}}
	case *app.ExtRemoteRemovePreview:
		return &Preview{Kind: "server_ext_rm", Server: v.Server.Name, Target: san(v.Server.Target), Space: domain.PersonalSpace,
			Freed: v.Freed, Warnings: Warnings(v.Warnings), Ext: &ExtPreview{Items: ExtLines(v.Items)}}
	}
	return nil
}

func extPlanPreview(v *app.ExtPreview) *Preview {
	ws := append([]domain.Warning(nil), v.Warnings...)
	d := &ExtPreview{From: extEnd(v.From), To: extEnd(v.To), Extensions: extensions(v.Items, nil), SecretNames: sanAll(v.SecretNames),
		WithSecrets: v.WithSecrets, Encrypted: v.Encrypted, Output: san(v.Output)}
	d.Code, d.Plugins, d.PlainSecrets = extCodes(v.Code), extCodes(v.Plugins), sanAll(v.PlainSecrets)
	if v.Plan != nil {
		ws = append(ws, v.Plan.Warnings...)
		d.Install = installItems(v.Plan)
	}
	return &Preview{Kind: "ext_" + extVerb(v.Action), Warnings: Warnings(ws), Ext: d}
}

func extCodes(cs []app.ExtCodeLine) []ExtCode {
	var out []ExtCode
	for _, c := range cs {
		out = append(out, ExtCode{Key: san(c.Key), Detail: san(c.Detail)})
	}
	return out
}

// extVerb es la orden de una operación: copy, export o import.
func extVerb(a app.ExtAction) string {
	if a == app.ExtActionTransfer {
		return "copy"
	}
	return string(a)
}

func installItems(p *app.ExtInstallPlan) []ExtInstallItem {
	out := []ExtInstallItem{}
	for _, it := range p.Summary.Items {
		out = append(out, ExtInstallItem{Key: san(it.Key), Kind: string(it.Kind), Name: san(it.Name), Action: string(it.Action),
			Scope: string(it.Scope), Dest: san(it.Dest), Cause: string(it.Cause), Reason: san(it.Reason)})
	}
	return out
}

func extEnd(e *app.ExtEnd) *ExtEnd {
	if e == nil {
		return nil
	}
	return &ExtEnd{Tool: string(e.Tool), Account: e.Account.Name}
}

func accEnd(a domain.Account) *ExtEnd { return &ExtEnd{Tool: string(a.Tool), Account: a.Name} }

// ExtInstallData es `ext copy` y `ext import`.
type ExtInstallData struct {
	From      *ExtEnd          `json:"from,omitempty"`
	To        *ExtEnd          `json:"to"`
	Items     []ExtInstallItem `json:"items"`
	Installed int              `json:"installed"` // instaladas o reemplazadas
	// SecretNames son las variables que hay que definir en el destino.
	SecretNames []string `json:"secret_names,omitempty"`
	BackupDir   string   `json:"backup_dir,omitempty"`
	DryRun      bool     `json:"dry_run,omitempty"`
	Preview     *Preview `json:"preview,omitempty"` // con --dry-run, la del código 3
}

// ExtInstall traduce Transfer e Import.
func ExtInstall(r *app.ExtTransferResult) (ExtInstallData, []Warning) {
	pv := PreviewOf(r.Preview)
	d := ExtInstallData{From: pv.Ext.From, To: pv.Ext.To, Items: []ExtInstallItem{}, SecretNames: pv.Ext.SecretNames, DryRun: r.DryRun}
	if pv.Ext.Install != nil {
		d.Items = pv.Ext.Install
	}
	if r.DryRun {
		d.Preview = pv
		return d, pv.Warnings
	}
	for _, it := range d.Items {
		if it.Action == string(app.ExtInstall) || it.Action == string(app.ExtReplace) {
			d.Installed++
		}
	}
	if r.Install != nil {
		d.BackupDir = san(r.Install.BackupDir)
	}
	return d, pv.Warnings
}

// ExtExportData es `ext export`.
type ExtExportData struct {
	Path        string      `json:"path"`
	Size        int64       `json:"size"`
	From        *ExtEnd     `json:"from"`
	Extensions  []Extension `json:"extensions"`
	SecretNames []string    `json:"secret_names,omitempty"`
	Encrypted   bool        `json:"encrypted"` // lleva los valores secretos, cifrados
	// Omitted: elegidas que no van por llevar posibles secretos en sus
	// archivos: el paquete no está completo.
	Omitted []string `json:"omitted,omitempty"`
}

// ExtExport traduce Export.
func ExtExport(r *app.ExtExportResult) (ExtExportData, []Warning) {
	pv := PreviewOf(r.Preview)
	ws := append(pv.Warnings, Warnings(r.Bundle.Warnings)...)
	return ExtExportData{Path: san(r.Bundle.Path), Size: r.Bundle.Size, From: pv.Ext.From, Extensions: pv.Ext.Extensions,
		SecretNames: pv.Ext.SecretNames, Encrypted: pv.Ext.Encrypted, Omitted: sanAll(r.Preview.Omitted)}, ws
}

// ExtTrashed es una extensión en la papelera.
type ExtTrashed struct {
	ID          string `json:"id"`
	Tool        string `json:"tool"`
	Account     string `json:"account,omitempty"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Key         string `json:"key"`
	Scope       string `json:"scope"`
	Description string `json:"description,omitempty"`
	Size        int64  `json:"size"`
	Path        string `json:"path"` // a dónde vuelve
	Link        bool   `json:"link,omitempty"`
	DeletedAt   string `json:"deleted_at"`
	ExpiresAt   string `json:"expires_at"`
	// Damaged: no está como se guardó; no caduca y solo vuelve con --damaged.
	Damaged bool `json:"damaged,omitempty"`
}

func trashed(ts []domain.ExtTrashed) []ExtTrashed {
	out := []ExtTrashed{}
	for _, t := range ts {
		out = append(out, ExtTrashed{ID: t.ID, Tool: string(t.Tool), Account: t.Account, Kind: string(t.Kind), Name: san(t.Name),
			Key: san(t.Key()), Scope: string(t.Scope), Description: san(t.Description), Size: t.Size, Path: san(t.Path), Link: t.Link,
			DeletedAt: stamp(t.DeletedAt), ExpiresAt: stamp(t.Expires()), Damaged: t.Damaged})
	}
	return out
}

// ExtRemoveData es `ext rm`.
type ExtRemoveData struct {
	From    *ExtEnd      `json:"from"`
	Removed []ExtTrashed `json:"removed"`
	DryRun  bool         `json:"dry_run,omitempty"`
	Preview *Preview     `json:"preview,omitempty"`
}

// ExtRemove traduce Skills.Remove.
func ExtRemove(r *app.ExtRemoveResult) (ExtRemoveData, []Warning) {
	pv := PreviewOf(r.Preview)
	d := ExtRemoveData{From: accEnd(r.Account), Removed: trashed(r.Removed), DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = pv
	}
	return d, pv.Warnings
}

// ExtTrashItems es `ext trash list`.
type ExtTrashItems struct {
	Items []ExtTrashed `json:"items"`
	// Broken: no se pueden leer; ni se restauran ni caducan.
	Broken []TrashBroken `json:"broken,omitempty"`
}

// ExtTrashList traduce Skills.TrashList.
func ExtTrashList(l *app.ExtTrashList) ExtTrashItems {
	return ExtTrashItems{Items: trashed(l.Items), Broken: brokenOf(l.Broken)}
}

// ExtRestoredData es `ext trash restore`.
type ExtRestoredData struct {
	Restored []ExtTrashed `json:"restored"`
}

// ExtRestored traduce Skills.TrashRestore.
func ExtRestored(ts []domain.ExtTrashed) ExtRestoredData {
	return ExtRestoredData{Restored: trashed(ts)}
}

// ExtTrashEmptyData es `ext trash empty`.
type ExtTrashEmptyData struct {
	Deleted []ExtTrashed `json:"deleted"`
	// Broken: las que no se podían leer, también borradas.
	Broken  []TrashBroken `json:"broken,omitempty"`
	Freed   int64         `json:"freed"`
	DryRun  bool          `json:"dry_run,omitempty"`
	Preview *Preview      `json:"preview,omitempty"`
}

// ExtTrashEmpty traduce Skills.TrashEmpty.
func ExtTrashEmpty(r *app.ExtTrashEmptyResult) ExtTrashEmptyData {
	d := ExtTrashEmptyData{Deleted: trashed(r.Deleted), Broken: brokenOf(r.Broken), Freed: r.Size, DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = PreviewOf(r.Preview)
	}
	return d
}
