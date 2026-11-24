package agy

// app.ExtensionWriter de agy: traduce cada carga al formato de agy y
// devuelve un fsplan.Plan con el contenido en línea. No escribe nada.
//
// Mapeo (todo va a ~/.gemini/config, compartido por todas las cuentas):
//
//	skill   (Claude, Codex, agy)   → skills/<n>/ (name = carpeta, description obligatoria)
//	command (Claude, Codex)        → skills/<n>/SKILL.md (los argumentos se pierden)
//	rule    (instrucciones globales) → ~/.gemini/GEMINI.md, solo si no existe o con Replace
//	rule                           → rules/<n>.md (con trigger: always_on si falta)
//	agent   (de agy)               → agents/<n>.md; de otra herramienta: no se instala
//	mcp, plugin, hook…             → no se instala en esta fase

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

var _ app.ExtensionWriter = (*Tool)(nil)

// planBuilder acumula el plan de instalación.
type planBuilder struct {
	isolated bool
	r        extRoots
	req      app.ExtInstallRequest
	plan     *app.ExtInstallPlan
	claimed  map[string]bool // destinos ya usados por este plan (sin mayúsculas)
	runs     []string        // extensiones que ejecutan código
	replace  bool            // algo se reemplaza
}

// PlanExtensionInstall arma la instalación en ~/.gemini/config. Rechaza con
// un error los nombres y rutas que salgan de su carpeta. Lo que agy no admite
// (o descartaría) no es un error: sale en el resumen como ExtUnsupported con
// su motivo.
func (t *Tool) PlanExtensionInstall(ctx context.Context, acc domain.Account, ps []domain.ExtPayload, req app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	r, err := t.extRoots(acc)
	if err != nil {
		return nil, err
	}
	b := &planBuilder{r: r, req: req, plan: &app.ExtInstallPlan{}, claimed: map[string]bool{}, isolated: !acc.IsMain()}
	for _, p := range ps {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("planificar extensiones de agy: %w", err)
		}
		if err := b.add(p); err != nil {
			return nil, err
		}
	}
	b.finish()
	return b.plan, nil
}

// add valida el nombre y las rutas de p y lo planifica según su tipo.
func (b *planBuilder) add(p domain.ExtPayload) error {
	name := p.Ext.Name
	if err := extkit.ValidName(name); err != nil {
		return fmt.Errorf("instalar %q en agy: %w", name, err)
	}
	files, err := extkit.CleanTree(p.Files)
	if err != nil {
		return fmt.Errorf("instalar %q en agy: %w", name, err)
	}
	p.Files = files
	it := app.ExtInstallItem{Key: domain.ExtKey(p.Ext.Kind, name), Kind: p.Ext.Kind, Name: name, Scope: domain.ScopeMachine}
	if b.isolated {
		it.Scope = domain.ScopeAccount
	}
	if why := b.refusal(p); why != "" {
		b.unsupported(it, why)
		return nil
	}
	switch p.Ext.Kind {
	case domain.ExtSkill:
		return b.planSkill(p, it, translateSkill(p, name))
	case domain.ExtCommand:
		return b.planSkill(p, it, translateCommand(p, name))
	case domain.ExtRule:
		return b.planRule(p, it)
	}
	return b.planAgent(p, it)
}

// refusal devuelve por qué agy no admite la carga ("" si la admite).
func (b *planBuilder) refusal(p domain.ExtPayload) string {
	switch {
	case p.Ext.Origin != "" && p.Ext.Origin != domain.OriginUser && p.Ext.Origin != domain.OriginProject:
		return fmt.Sprintf("no es una extensión del usuario (origen %s)", p.Ext.Origin)
	case b.req.Scope == domain.ScopeProject:
		return "instalar en un proyecto todavía no está soportado para agy"
	case p.Ext.Kind == domain.ExtAgent && isForeign(p):
		return "agy no admite agentes de otras herramientas: su formato es distinto y no hay traducción verificada"
	}
	switch p.Ext.Kind {
	case domain.ExtSkill, domain.ExtCommand, domain.ExtRule, domain.ExtAgent:
		return ""
	}
	return fmt.Sprintf("agy todavía no admite instalar extensiones de tipo %s con copysse", p.Ext.Kind)
}

func (b *planBuilder) planSkill(p domain.ExtPayload, it app.ExtInstallItem, tr translation) error {
	if tr.why == "" {
		tr.why = skillNameProblem(it.Name)
	}
	if tr.why != "" {
		b.unsupported(it, tr.why)
		return nil
	}
	return b.installTree(p, it, filepath.Join(b.r.skillsDir(), it.Name), tr)
}

// skillNameProblem devuelve por qué agy no leería una skill con ese nombre.
func skillNameProblem(name string) string {
	switch {
	case strings.HasPrefix(name, "."):
		return "agy no lee las carpetas que empiezan por punto"
	case builtinSkillDirs[domain.NormalizeExtName(name)]:
		return fmt.Sprintf("%q es un nombre reservado de agy (carpeta propia del producto)", name)
	}
	return ""
}

func (b *planBuilder) planRule(p domain.ExtPayload, it app.ExtInstallItem) error {
	dest, stem, main := b.r.ruleDest(p)
	if err := extkit.ValidName(stem); err != nil {
		return fmt.Errorf("instalar %q en agy: %w", it.Name, err)
	}
	tr := translateRule(p, stem, main)
	if tr.why != "" {
		b.unsupported(it, tr.why)
		return nil
	}
	return b.installFile(p, it, dest, tr)
}

// planAgent instala un agente de agy tal cual (misma herramienta: sin
// traducir).
func (b *planBuilder) planAgent(p domain.ExtPayload, it app.ExtInstallItem) error {
	f, why := singleFile(p.Files)
	if why != "" {
		b.unsupported(it, why)
		return nil
	}
	stem := it.Name
	if s, ok := markdownStem(stem); ok {
		stem = s
	}
	if err := extkit.ValidName(stem); err != nil {
		return fmt.Errorf("instalar %q en agy: %w", it.Name, err)
	}
	tr := translation{files: []domain.PayloadFile{{Path: f.Path, Mode: 0o644, Data: append([]byte{}, f.Data...)}}}
	return b.installFile(p, it, filepath.Join(b.r.agentsDir(), stem+".md"), tr)
}

// unsupported anota una extensión que no se instala.
func (b *planBuilder) unsupported(it app.ExtInstallItem, why string) {
	it.Action = app.ExtUnsupported
	it.Reason = why
	b.plan.Summary.Items = append(b.plan.Summary.Items, it)
}

// claim reserva un destino; false si otra extensión del lote ya lo usa.
func (b *planBuilder) claim(dest string) bool {
	k := domain.NormalizeExtName(filepath.Clean(dest))
	if b.claimed[k] {
		return false
	}
	b.claimed[k] = true
	return true
}

// record anota el resultado de una extensión y, si se escribirá algo, sus
// avisos y si ejecuta código.
func (b *planBuilder) record(p domain.ExtPayload, it app.ExtInstallItem, tr translation, act app.ExtInstallAction, reason string) {
	it.Action, it.Reason = act, reason
	b.plan.Summary.Items = append(b.plan.Summary.Items, it)
	if act != app.ExtInstall && act != app.ExtReplace {
		return
	}
	if act == app.ExtReplace {
		b.replace = true
	}
	b.plan.Warnings = append(b.plan.Warnings, tr.warns...)
	label := fmt.Sprintf("%s %q", kindLabel(it.Kind), it.Name)
	if p.Ext.RunsCode || (p.Ext.Kind == domain.ExtSkill && extkit.RunsCode(p.Files)) {
		b.runs = append(b.runs, label)
		b.plan.Warnings = append(b.plan.Warnings, domain.Warning{Code: domain.WarnRunsCode,
			Text: label + " trae scripts que se ejecutarán cuando la uses"})
	}
	if p.Ext.HasSecrets {
		b.plan.Warnings = append(b.plan.Warnings, domain.Warning{Code: domain.WarnSecrets,
			Text: label + " puede llevar secretos: revísala antes de compartirla"})
	}
}

// installsAny indica si el plan escribe alguna extensión (no cuentan las
// que se omiten, se conservan o no se admiten).
func (b *planBuilder) installsAny() bool {
	for _, it := range b.plan.Summary.Items {
		if it.Action == app.ExtInstall || it.Action == app.ExtReplace {
			return true
		}
	}
	return false
}

// finish añade el aviso de "compartido" (solo si algo se escribe: lo que no
// se instala no toca el equipo) y las confirmaciones.
func (b *planBuilder) finish() {
	if b.installsAny() && !b.isolated {
		b.plan.Warnings = append([]domain.Warning{sharedWarning()}, b.plan.Warnings...)
	}
	if len(b.runs) > 0 {
		b.plan.Confirmations = append(b.plan.Confirmations, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true,
			Text: fmt.Sprintf("Se instalará código que se ejecuta al usarlo (%s)%s. ¿Continuar?",
				strings.Join(b.runs, ", "), b.scopeSuffix())})
	}
	if b.replace {
		b.plan.Confirmations = append(b.plan.Confirmations, domain.Confirmation{ID: domain.ConfirmReplace,
			Text: "Se reemplazarán extensiones de agy que ya existen (lo anterior se guarda en el respaldo). ¿Continuar?"})
	}
}
