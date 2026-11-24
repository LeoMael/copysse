package codex

import (
	"context"
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// PlanExtensionInstall traduce el modelo canónico al formato de Codex
// (app.ExtensionWriter). No escribe nada: devuelve un fsplan con el contenido
// en línea.
//
//	skill    $CODEX_HOME/skills/<n>/ (por defecto), ~/.agents/skills/<n>/ con
//	         Options["codex-agents-dir"] o Scope machine, <proy>/.agents/skills/<n>/
//	         con Scope project
//	command  $CODEX_HOME/prompts/<n>.md (los de subcarpeta no tienen equivalente)
//	rule     $CODEX_HOME/AGENTS.md, solo si no existe o con Replace
//	agent    no existe en Codex
//
// Lo que ya existe se conserva (ExtKeep) salvo con Replace, que lo respalda.
// Con el mismo contenido no se hace nada (ExtSame). Los nombres y las rutas
// que salen de su carpeta son un error. Una skill con scripts pide
// domain.ConfirmRunsCode.
func (t *Tool) PlanExtensionInstall(ctx context.Context, acc domain.Account, ps []domain.ExtPayload, req app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	if err := checkAccountHome(acc); err != nil {
		return nil, err
	}
	pl := &extPlanner{t: t, acc: acc, req: req, plan: &app.ExtInstallPlan{}, claimed: map[string]bool{}}
	for _, p := range ps {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := pl.add(p); err != nil {
			return nil, err
		}
	}
	pl.finish()
	return pl.plan, nil
}

// extPlanner acumula el plan de instalación.
type extPlanner struct {
	t       *Tool
	acc     domain.Account
	req     app.ExtInstallRequest
	plan    *app.ExtInstallPlan
	claimed map[string]bool // destinos ya usados por el lote
	runs    []string        // nombres de lo que ejecuta código y se instala
	notes   map[string]bool // avisos generales ya dados
}

// add planifica una extensión según su tipo.
func (pl *extPlanner) add(p domain.ExtPayload) error {
	switch p.Ext.Kind {
	case domain.ExtSkill:
		return pl.planSkill(p)
	case domain.ExtCommand:
		return pl.planCommand(p)
	case domain.ExtRule:
		return pl.planRule(p)
	case domain.ExtAgent:
		pl.skip(p, "Codex no tiene agents")
	default:
		pl.skip(p, fmt.Sprintf("copysse todavía no instala extensiones de tipo %s en Codex", p.Ext.Kind))
	}
	return nil
}

// skip registra una extensión que Codex no admite.
func (pl *extPlanner) skip(p domain.ExtPayload, reason string) {
	pl.item(p, "", app.ExtUnsupported, reason)
}

// item añade una fila al resumen.
func (pl *extPlanner) item(p domain.ExtPayload, dest string, action app.ExtInstallAction, reason string) {
	pl.plan.Summary.Items = append(pl.plan.Summary.Items, app.ExtInstallItem{
		Key: domain.ExtKey(p.Ext.Kind, p.Ext.Name), Kind: p.Ext.Kind, Name: p.Ext.Name,
		Dest: dest, Action: action, Reason: reason, Scope: pl.scopeOf(p.Ext.Kind),
	})
}

// scopeOf es el alcance donde queda instalada una extensión de ese tipo:
// solo las skills pueden ir a ~/.agents/skills (machine) o al proyecto; lo
// demás (prompts, reglas) es siempre de la cuenta.
func (pl *extPlanner) scopeOf(kind domain.ExtKind) domain.ExtScope {
	switch {
	case kind != domain.ExtSkill:
		return domain.ScopeAccount
	case pl.req.Scope == domain.ScopeProject:
		return domain.ScopeProject
	case pl.req.Scope == domain.ScopeMachine || pl.req.Options[app.OptCodexAgentsDir]:
		return domain.ScopeMachine
	}
	return domain.ScopeAccount
}

// lastInstalls dice si la última extensión anotada en el plan se instala o
// se reemplaza. Los avisos de lo que se pierde al traducir y los del destino
// solo se dan entonces: lo que se conserva o ya está igual no se escribe.
func (pl *extPlanner) lastInstalls() bool {
	items := pl.plan.Summary.Items
	if len(items) == 0 {
		return false
	}
	a := items[len(items)-1].Action
	return a == app.ExtInstall || a == app.ExtReplace
}

// warn añade un aviso al plan.
func (pl *extPlanner) warn(code, format string, args ...any) {
	pl.plan.Warnings = append(pl.plan.Warnings, warning(code, format, args...))
}

// note añade un aviso general una sola vez por plan.
func (pl *extPlanner) note(id, format string, args ...any) {
	pl.noteAs(domain.WarnGeneric, id, format, args...)
}

// noteAs es note con un código de aviso concreto.
func (pl *extPlanner) noteAs(code, id, format string, args ...any) {
	if pl.notes == nil {
		pl.notes = map[string]bool{}
	}
	if pl.notes[id] {
		return
	}
	pl.notes[id] = true
	pl.warn(code, format, args...)
}

// claim reserva un destino para el lote; false si ya lo usa otra extensión.
func (pl *extPlanner) claim(id string) bool {
	id = domain.NormalizeExtName(id)
	if pl.claimed[id] {
		return false
	}
	pl.claimed[id] = true
	return true
}

// common avisa de lo que toda extensión instalada puede llevar.
func (pl *extPlanner) common(p domain.ExtPayload) {
	if p.Ext.HasSecrets {
		pl.warn(domain.WarnSecrets, "%s puede llevar secretos: revísalo antes de usarlo", p.Ext.Name)
	}
}

// finish añade la confirmación de código y los avisos del lote.
func (pl *extPlanner) finish() {
	if len(pl.runs) == 0 {
		return
	}
	pl.plan.Confirmations = append(pl.plan.Confirmations, domain.Confirmation{
		ID:     domain.ConfirmRunsCode,
		Text:   "Estas extensiones incluyen scripts que se ejecutarán al usarlas: " + strings.Join(pl.runs, ", ") + ". ¿Instalarlas?",
		Danger: true,
	})
}

// checkInstallName rechaza los nombres que no sirven como nombre de archivo
// o carpeta de Codex: los no válidos (extkit.ValidName) y los que empiezan
// por punto (.system y las carpetas ocultas).
func checkInstallName(name string) error {
	if err := extkit.ValidName(name); err != nil {
		return err
	}
	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("%w: %q empieza por punto", extkit.ErrInvalidName, name)
	}
	return nil
}
