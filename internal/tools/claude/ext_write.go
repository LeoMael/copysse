package claude

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extkit"
)

// PlanExtensionInstall traduce extensiones canónicas (de Claude, Codex o
// agy) a lo que Claude Code usa y devuelve el plan. No escribe nada: solo
// planifica carpetas de la cuenta (o del proyecto con req.Scope project).
//
//   - skill: <carpeta>/skills/<n>/ con todos sus archivos.
//   - command: <carpeta>/commands/<n>.md ("a/b" va en commands/a/b.md).
//   - agent: <carpeta>/agents/<n>.md, solo si viene de Claude.
//   - rule: <carpeta>/CLAUDE.md, solo si no existe o con req.Replace.
//
// Un destino con el mismo contenido (mismo hash) se omite; con otro, se
// conserva salvo req.Replace, que lo sustituye dejando un respaldo. Un
// nombre o una ruta que salga de su carpeta es un error.
func (t *Tool) PlanExtensionInstall(ctx context.Context, acc domain.Account, ps []domain.ExtPayload, req app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	base, err := installBase(acc, req)
	if err != nil {
		return nil, err
	}
	pl := &extPlanner{base: base, req: req, plan: &app.ExtInstallPlan{}, seen: map[string]bool{}}
	for _, p := range ps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := pl.add(p); err != nil {
			return nil, fmt.Errorf("instalar %s %q: %w", p.Ext.Kind, p.Ext.Name, err)
		}
	}
	pl.confirmRunsCode()
	return pl.plan, nil
}

// extPlanner acumula el plan de una instalación.
type extPlanner struct {
	base extBase
	req  app.ExtInstallRequest
	plan *app.ExtInstallPlan
	seen map[string]bool // destinos ya planificados (en minúsculas)
	runs []string        // lo que instala programas
}

// add planifica una extensión.
func (pl *extPlanner) add(p domain.ExtPayload) error {
	if !phaseOneKind(p.Ext.Kind) {
		pl.item(p, "", app.ExtUnsupported, fmt.Sprintf("Claude Code todavía no instala extensiones de tipo %q con copysse", p.Ext.Kind))
		return nil
	}
	tg, err := pl.prepare(p)
	if err != nil {
		return err
	}
	if tg.reason != "" {
		pl.item(p, tg.dest, app.ExtUnsupported, tg.reason)
		return nil
	}
	low := domain.NormalizeExtName(tg.dest)
	if pl.seen[low] {
		pl.item(p, tg.dest, app.ExtKeep, "otra extensión de esta instalación va al mismo destino: se conserva la primera")
		return nil
	}
	pl.seen[low] = true
	st := inspectDest(tg)
	act, reason := pl.decide(st, tg)
	pl.item(p, tg.dest, act, reason)
	if act == app.ExtInstall || act == app.ExtReplace {
		pl.install(p, tg, st, act)
	}
	return nil
}

// decide elige qué hacer con el destino según lo que ya hay.
func (pl *extPlanner) decide(st destState, tg extTarget) (app.ExtInstallAction, string) {
	switch {
	case st.err != nil:
		return app.ExtKeep, fmt.Sprintf("no pude leer lo que ya hay en el destino: %v", st.err)
	case st.link:
		return app.ExtKeep, "el destino es un enlace simbólico: no se escribe a través de él"
	case !st.exists:
		return app.ExtInstall, ""
	case st.hash == tg.hash():
		return app.ExtSame, "ya está instalada con el mismo contenido"
	case pl.req.Replace:
		return app.ExtReplace, "se reemplaza lo que había; el original queda en el respaldo"
	}
	return app.ExtKeep, "ya existe con otro contenido: se conserva (usa reemplazar para sustituirla)"
}

// install añade las operaciones, los avisos y la confirmación de una
// extensión que sí se instala.
func (pl *extPlanner) install(p domain.ExtPayload, tg extTarget, st destState, act app.ExtInstallAction) {
	pol := fsplan.KeepExisting
	if act == app.ExtReplace {
		pol = fsplan.Replace
	}
	pl.plan.Install.Ops = append(pl.plan.Install.Ops, tg.ops(pol, st.stale)...)
	pl.plan.Warnings = append(pl.plan.Warnings, lossyWarnings(p, tg.files)...)
	if p.Ext.HasSecrets {
		pl.warn(domain.WarnSecrets, fmt.Sprintf("%s %q puede llevar claves o credenciales: revisa su contenido antes de usarla", p.Ext.Kind, p.Ext.Name))
	}
	if p.Ext.RunsCode || (p.Ext.Kind == domain.ExtSkill && extkit.RunsCode(tg.files)) {
		pl.runs = append(pl.runs, p.Ext.Name)
		pl.warn(domain.WarnRunsCode, fmt.Sprintf("%s %q trae programas que se ejecutan al usarla", p.Ext.Kind, p.Ext.Name))
	}
}

func (pl *extPlanner) warn(code, text string) {
	pl.plan.Warnings = append(pl.plan.Warnings, domain.Warning{Code: code, Text: text})
}

func (pl *extPlanner) item(p domain.ExtPayload, dest string, act app.ExtInstallAction, reason string) {
	pl.plan.Summary.Items = append(pl.plan.Summary.Items, app.ExtInstallItem{
		Key: domain.ExtKey(p.Ext.Kind, p.Ext.Name), Kind: p.Ext.Kind, Name: p.Ext.Name, Dest: dest, Action: act, Reason: reason, Scope: pl.base.scope})
}

// confirmRunsCode pide una sola confirmación si algo de lo que se instala
// trae programas.
func (pl *extPlanner) confirmRunsCode() {
	if len(pl.runs) == 0 {
		return
	}
	pl.plan.Confirmations = append(pl.plan.Confirmations, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true,
		Text: "Esto instala programas que se ejecutan al usarlos (" + strings.Join(pl.runs, ", ") + "). ¿Los instalo?"})
}
