package present

import (
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func syncedRow(name string) domain.Extension {
	return extRow(domain.ExtSkill, name, func(e *domain.Extension) {
		e.Origin, e.Transfer = domain.OriginSynced, domain.TransferInfo
		e.Warnings = []domain.Warning{{Code: domain.WarnInfoOnly,
			Text: fmt.Sprintf("la skill %q viene de claude.ai: aparece sola y no se copia", name)}}
	})
}

// Los avisos que dicen lo mismo de varias extensiones salen una sola vez,
// con su número, y la tabla queda corta.
func TestExtTableGroupsIdenticalWarnings(t *testing.T) {
	var items []domain.Extension
	for _, n := range []string{"pdf", "docx", "xlsx", "pptx", "docs"} {
		items = append(items, syncedRow(n))
	}
	items = append(items, extRow(domain.ExtSkill, "propia", func(e *domain.Extension) {
		e.Warnings = []domain.Warning{{Code: domain.WarnLossy, Text: "la skill propia pierde allowed-tools"}}
	}))
	out := ExtTable(app.ExtList{Tool: domain.ToolClaude, Account: "default", Items: items})
	txt := strings.Join(out.Strings(), "\n")
	if n := strings.Count(txt, "viene de claude.ai"); n != 1 {
		t.Errorf("el aviso repetido sale %d veces:\n%s", n, txt)
	}
	for _, want := range []string{"Extensiones de claude, cuenta default (alcance: por cuenta)", "Skills (6)", "Avisos",
		"¹ Solo se muestra: la skill «nombre» viene de claude.ai", "(5 extensiones)", "² Se pierde al traducir: la skill propia pierde allowed-tools"} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "ALCANCE") {
		t.Errorf("sin alcances mezclados no hace falta la columna ALCANCE:\n%s", txt)
	}
	if len(out) > 20 {
		t.Errorf("la tabla debía ser corta, tiene %d líneas:\n%s", len(out), txt)
	}
	// Cada fila lleva el número de su aviso.
	if c := strings.Count(txt, " ¹"); c != 6 { // 5 filas + la nota
		t.Errorf("marcas ¹ = %d:\n%s", c, txt)
	}
}

// Un aviso sin comparsa conserva su texto con el nombre; los de WarnShared no
// se repiten (la cabecera y el alcance ya lo dicen); la cabecera dice el
// alcance compartido y lo saneado se mantiene.
func TestExtTableSharedHeaderAndSanitizing(t *testing.T) {
	shared := func(name string) domain.Extension {
		return extRow(domain.ExtSkill, name, func(e *domain.Extension) {
			e.Tool, e.Account, e.Scope = domain.ToolCodex, "", domain.ScopeMachine
			e.Warnings = []domain.Warning{{Code: domain.WarnShared, Text: "compartida por " + name + evil}}
		})
	}
	txt := strings.Join(ExtTable(app.ExtList{Tool: domain.ToolCodex, Account: "default",
		Items: []domain.Extension{shared("a"), shared("b" + evil)}}).Strings(), "\n")
	for _, want := range []string{"Extensiones de codex (alcance: compartido por todas las cuentas)", "ALCANCE", "equipo", ExtSharedNote} {
		if !strings.Contains(txt, want) {
			t.Errorf("falta %q en:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "cuenta default") || strings.Contains(txt, "Avisos") || strings.Contains(txt, "compartida por") {
		t.Errorf("el aviso de compartido no debía repetirse ni la cuenta mostrarse:\n%s", txt)
	}
	if strings.Contains(txt, "\x1b") || strings.Contains(txt, "‮") {
		t.Errorf("caracteres de control: %q", txt)
	}
	empty := ExtTable(app.ExtList{Tool: domain.ToolClaude, Account: "work"}).Strings()
	if len(empty) != 2 || empty[0] != "Extensiones de claude, cuenta work" || empty[1] != NoExtensions {
		t.Errorf("vacía = %q", empty)
	}
}

func TestSuperscriptAndWarnShape(t *testing.T) {
	if superscript(1) != "¹" || superscript(12) != "¹²" || superscript(10) != "¹⁰" {
		t.Errorf("superíndices: %s %s %s", superscript(1), superscript(12), superscript(10))
	}
	if got := warnShape(`la skill "a.b" y a.b: ok`, "a.b"); got != "la skill «nombre» y «nombre»: ok" {
		t.Errorf("warnShape = %q", got)
	}
	if got := warnShape("el cuadro de la caja", "a"); got != "el cuadro de la caja" {
		t.Errorf("no debe tocar palabras que contienen el nombre: %q", got)
	}
}

// Con -y no se anuncian preguntas (no se van a hacer) y fuera de --dry-run
// tampoco: la pregunta sale una sola vez, cuando se hace.
func TestExtPlanQuestionsOnlyAnnouncedInDryRun(t *testing.T) {
	pv := extPreview()
	for _, c := range []struct {
		dry, yes, want bool
	}{{false, false, false}, {false, true, false}, {true, true, false}, {true, false, true}} {
		pv.DryRun = c.dry
		txt := strings.Join(PreviewWith(pv, PlanOptions{AssumeYes: c.yes}).Strings(), "\n")
		if got := strings.Contains(txt, "se te pedirá confirmar"); got != c.want {
			t.Errorf("dry=%v yes=%v: anuncia preguntas = %v\n%s", c.dry, c.yes, got, txt)
		}
		if strings.Contains(txt, "Estas extensiones ejecutan código en tu equipo") == false {
			t.Error("el código que se ejecuta debe verse siempre")
		}
	}
}

// El plan de una exportación que ya existe no dice nada de ello: lo dice el
// error, una sola vez.
func TestExtPlanNeverRepeatsOutputExists(t *testing.T) {
	exp := &app.ExtPreview{Action: app.ExtActionExport, From: &app.ExtEnd{Tool: domain.ToolClaude}, Output: "/tmp/e.copysse"}
	if txt := strings.Join(ExtPlan(exp).Strings(), "\n"); strings.Contains(txt, "ya existe") {
		t.Errorf("el plan repite el error:\n%s", txt)
	}
}
