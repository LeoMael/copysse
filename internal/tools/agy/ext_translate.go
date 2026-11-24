package agy

// Traducir una carga canónica al formato de agy (solo en memoria): skills,
// commands (que pasan a ser skills) y reglas. Nunca inventa contenido: si
// falta algo que agy exige (la description), la extensión no se instala.

import (
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// translation es el resultado de traducir una extensión.
type translation struct {
	files []domain.PayloadFile // lo que se instala (rutas relativas al destino)
	warns []domain.Warning     // avisos de pérdida (WarnLossy)
	note  string               // qué se cambió, para el resumen
	why   string               // si no es "", no se puede instalar y es el motivo
}

func refuse(format string, args ...any) translation {
	return translation{why: fmt.Sprintf(format, args...)}
}

// isForeign indica si la carga viene de otra herramienta.
func isForeign(p domain.ExtPayload) bool { return p.Ext.Tool != domain.ToolAgy }

// needDescription exige una description no vacía (agy descarta sin ella).
func needDescription(fm *extkit.Frontmatter, what string) string {
	if d, _ := fm.Get("description"); strings.TrimSpace(d) != "" {
		return ""
	}
	return what + " no tiene description en su frontmatter: agy descarta las skills sin ella y copysse no inventa una"
}

// translateSkill valida y deja SKILL.md con name = carpeta. El resto del
// árbol se copia tal cual.
func translateSkill(p domain.ExtPayload, name string) translation {
	idx := extkit.FileIndex(p.Files, skillFile)
	if idx < 0 {
		return refuse("la skill no tiene %s", skillFile)
	}
	fm, body, err := extkit.Parse(p.Files[idx].Data)
	if err != nil {
		return refuse("el frontmatter de %s no es válido: %v", skillFile, err)
	}
	if why := needDescription(fm, "la skill"); why != "" {
		return refuse("%s", why)
	}
	label := fmt.Sprintf("la skill %q", name)
	tr := translation{files: cloneFiles(p.Files)}
	if got, has := fm.Get("name"); !has || got != name {
		if has {
			tr.warns = append(tr.warns, lossy("%s: su name %q pasa a %q porque agy exige que coincida con la carpeta", label, got, name))
		}
		fm.Set("name", name)
		if tr.files[idx].Data, err = extkit.Render(fm, body); err != nil {
			return refuse("no se pudo escribir el frontmatter de %s: %v", skillFile, err)
		}
	}
	if isForeign(p) {
		tr.warns = append(tr.warns, foreignKeyWarnings(label, fm, foreignSkillKeys)...)
		tr.warns = append(tr.warns, sourcePathWarnings(label, tr.files)...)
		tr.warns = append(tr.warns, openAIWarnings(label, tr.files)...)
	}
	return tr
}

// translateCommand convierte un command (Claude/Codex) en la skill name.
// agy no tiene commands: las skills son los /nombre.
func translateCommand(p domain.ExtPayload, name string) translation {
	f, why := singleFile(p.Files)
	if why != "" {
		return refuse("%s", why)
	}
	fm, body, err := extkit.Parse(f.Data)
	if err != nil {
		return refuse("el frontmatter del command no es válido: %v", err)
	}
	if why := needDescription(fm, "el command"); why != "" {
		return refuse("%s", why)
	}
	label := fmt.Sprintf("el command %q", name)
	fm.Set("name", name)
	data, err := extkit.Render(fm, body)
	if err != nil {
		return refuse("no se pudo escribir el frontmatter del command: %v", err)
	}
	skill := domain.PayloadFile{Path: skillFile, Mode: 0o644, Data: data}
	tr := translation{files: []domain.PayloadFile{skill}, note: "agy no tiene commands: se instala como la skill /" + name}
	tr.warns = append(tr.warns, commandWarnings(label, body)...)
	tr.warns = append(tr.warns, foreignKeyWarnings(label, fm, foreignSkillKeys)...)
	tr.warns = append(tr.warns, sourcePathWarnings(label, tr.files)...)
	return tr
}

// translateRule prepara una regla. En config/rules agy la descarta sin un
// `trigger` conocido: si falta se añade `trigger: always_on`; uno desconocido
// no se toca y la regla no se instala. Una regla de instrucciones (main) va
// tal cual: GEMINI.md no lleva frontmatter. Nunca se recorta: si pasa de
// 24 KB solo se avisa.
func translateRule(p domain.ExtPayload, stem string, main bool) translation {
	f, why := singleFile(p.Files)
	if why != "" {
		return refuse("%s", why)
	}
	label := fmt.Sprintf("la regla %q", stem)
	tr := translation{files: []domain.PayloadFile{{Path: f.Path, Mode: 0o644, Data: f.Data}}}
	if !main {
		if tr = ensureTrigger(tr, label, isForeign(p)); tr.why != "" {
			return tr
		}
	}
	tr.warns = append(tr.warns, sizeWarning(label, len(tr.files[0].Data))...)
	if isForeign(p) && extkit.IsOverrideRule(p) {
		tr.warns = append(tr.warns, overrideWarning(label))
	}
	if isForeign(p) {
		tr.warns = append(tr.warns, sourcePathWarnings(label, tr.files)...)
	}
	return tr
}

// ensureTrigger deja la regla con un trigger válido.
func ensureTrigger(tr translation, label string, foreign bool) translation {
	fm, body, err := extkit.Parse(tr.files[0].Data)
	if err != nil {
		return refuse("el frontmatter de la regla no es válido: %v", err)
	}
	trigger, has := fm.Get("trigger")
	if has && !validTriggers[trigger] {
		return refuse("la regla tiene trigger %q y agy solo conoce always_on, glob, model_decision y manual: la descartaría", trigger)
	}
	if has {
		return tr
	}
	if foreign {
		tr.warns = append(tr.warns, foreignKeyWarnings(label, fm, foreignRuleKeys)...)
	}
	fm.Set("trigger", "always_on")
	if tr.files[0].Data, err = extkit.Render(fm, body); err != nil {
		return refuse("no se pudo escribir el frontmatter de la regla: %v", err)
	}
	tr.note = "se añadió trigger: always_on (agy descarta las reglas sin trigger)"
	return tr
}

// singleFile devuelve el único archivo de una regla, command o agente.
func singleFile(files []domain.PayloadFile) (domain.PayloadFile, string) {
	switch len(files) {
	case 1:
		return files[0], ""
	case 0:
		return domain.PayloadFile{}, "la carga no trae archivos"
	}
	return domain.PayloadFile{}, fmt.Sprintf("la carga trae %d archivos y se esperaba uno", len(files))
}

func cloneFiles(files []domain.PayloadFile) []domain.PayloadFile {
	out := make([]domain.PayloadFile, len(files))
	for i, f := range files {
		f.Data = append([]byte{}, f.Data...)
		out[i] = f
	}
	return out
}

// ruleDest decide dónde va una regla: las instrucciones globales (de otra
// herramienta) en GEMINI.md; las sueltas de agy donde estaban; el resto en
// config/rules/<nombre>.md. main indica un archivo sin frontmatter.
func (r extRoots) ruleDest(p domain.ExtPayload) (dest, stem string, main bool) {
	name := p.Ext.Name
	if !isForeign(p) {
		if path, ok := r.loosePathFor(name); ok {
			return path, name, true
		}
	} else if domain.IsInstructionsName(name) {
		return filepath.Join(r.gemini, "GEMINI.md"), "GEMINI.md", true
	}
	stem = name
	if s, ok := markdownStem(name); ok {
		stem = s
	}
	return filepath.Join(r.rulesDir(), stem+".md"), stem, false
}
