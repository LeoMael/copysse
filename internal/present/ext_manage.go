package present

import (
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtShow dibuja los datos, los archivos y el contenido de una extensión. El
// contenido no es confiable: va saneado, línea a línea.
func ExtShow(r *app.ExtDetail) Lines {
	x := r.Ext
	out := info(fmt.Sprintf("%s (%s)", san(x.Key), san(string(x.Tool))))
	if l := r.Remote; l != nil {
		out = append(out, extStoredLine(*l, "  En el servidor: "))
		out = out.add(KindInfo, fmt.Sprintf("  Versión n.º %d, %s", l.Rev, text.HumanSize(l.Bytes)))
	} else if r.InBundle {
		out = out.add(KindInfo, "  En el paquete: no está instalada")
	} else {
		out = out.add(KindInfo, "  Origen: "+ExtOriginLabel(x.Origin)+" · alcance: "+ExtScopeLabel(x)+" · "+ExtTransferLabel(x.Transfer))
	}
	if x.Account != "" {
		out = out.add(KindInfo, "  Cuenta: "+san(x.Account))
	}
	if x.Description != "" {
		out = out.add(KindInfo, "  "+text.Trunc(san(x.Description), 300))
	}
	if x.Path != "" {
		out = out.add(KindInfo, "  "+san(x.Path))
	}
	if r.Favorite {
		out = out.add(KindInfo, "  Favorita")
	}
	if x.Plugin {
		out = out.add(KindDanger, "  Es también un plugin o lleva uno dentro: puede ejecutar código al abrir una sesión, sin usarla")
	}
	for _, c := range r.Code {
		out = out.add(KindWarn, "  Ejecuta: "+san(c))
	}
	if x.HasSecrets {
		out = out.add(KindWarn, "  Puede llevar secretos")
	}
	out = append(out, extFiles(r.Files)...)
	out = append(out, extContent(r.Content)...)
	return append(out, ExtWarnings(r.Warnings)...)
}

func extFiles(fs []app.ExtFileInfo) Lines {
	if len(fs) == 0 {
		return nil
	}
	out := info("", fmt.Sprintf("Archivos (%d):", len(fs)))
	for _, f := range fs {
		line := fmt.Sprintf("  %10s  %s", text.HumanSize(f.Size), san(f.Path))
		if f.Executable {
			line += "  [ejecutable]"
		}
		if f.Binary {
			line += "  [binario]"
		}
		out = out.add(KindInfo, line)
	}
	return out
}

func extContent(c *app.ExtContent) Lines {
	if c == nil {
		return nil
	}
	if c.Binary {
		return info("", san(c.Path)+" es binario: no se enseña")
	}
	out := info("", "── "+san(c.Path)+" ──")
	for _, l := range strings.Split(strings.TrimRight(strings.ReplaceAll(c.Text, "\r\n", "\n"), "\n"), "\n") {
		out = out.add(KindInfo, san(strings.ReplaceAll(l, "\t", "    ")))
	}
	if c.Truncated {
		out = out.add(KindWarn, "(sigue: es demasiado largo para enseñarlo entero)")
	}
	if c.Redacted {
		out = out.add(KindWarn, "(se taparon posibles secretos)")
	}
	return out
}

// extRemovePreview dibuja lo que va a la papelera.
func extRemovePreview(pv *app.ExtRemovePreview) Lines {
	out := info(fmt.Sprintf("A la papelera, de %s (%s):", san(string(pv.Account.Tool)), san(pv.Account.Name)))
	for _, x := range pv.Items {
		out = out.add(KindInfo, fmt.Sprintf("  - %s  [%s]  %s  %s", san(x.Key), ExtScopeLabel(x), text.HumanSize(x.Size), san(x.Path)))
	}
	return append(out, ExtWarnings(pv.Warnings)...)
}

// ExtRemoveResult dibuja el resultado de `ext rm`.
func ExtRemoveResult(r *app.ExtRemoveResult) Lines {
	if r.DryRun {
		return info("(--dry-run: no se movió nada)")
	}
	var out Lines
	for _, t := range r.Removed {
		out = out.add(KindOK, fmt.Sprintf("✓ En la papelera: %s (%s)", san(t.Key()), t.ID))
	}
	return out.add(KindInfo, "Se guarda 30 días: copysse ext trash restore ID la devuelve a su sitio.")
}

// ExtTrashTable dibuja la papelera.
func ExtTrashTable(l *app.ExtTrashList) Lines {
	if len(l.Items) == 0 {
		return append(info("La papelera de extensiones está vacía."), Warnings(l.Warnings)...)
	}
	var out Lines
	for _, t := range l.Items {
		out = append(out, trashedLine(t))
	}
	return append(out, Warnings(l.Warnings)...)
}

func trashedLine(t domain.ExtTrashed) Line {
	place := string(t.Tool)
	if t.Account != "" {
		place += "/" + t.Account
	}
	line := fmt.Sprintf("%s  %s  %s  %s  hasta el %s", t.ID, san(t.Key()), san(place), text.HumanSize(t.Size), when(t.Expires()))
	if t.Damaged {
		line = fmt.Sprintf("%s  %s  %s  %s  %s", t.ID, san(t.Key()), san(place), text.HumanSize(t.Size), ExtTrashProblem(t))
	}
	return Line{KindInfo, line}
}

// ExtTrashProblem dice qué no cuadra en una extensión de la papelera ("" =
// nada).
func ExtTrashProblem(t domain.ExtTrashed) string {
	if !t.Damaged {
		return ""
	}
	return "no está como se guardó: se devuelve tal como esté"
}

// ExtRestoreResult dibuja lo restaurado.
func ExtRestoreResult(ts []domain.ExtTrashed) Lines {
	var out Lines
	for _, t := range ts {
		out = out.add(KindOK, fmt.Sprintf("✓ Restaurada: %s → %s", san(t.Key()), san(t.Path)))
	}
	return out
}

func extTrashPreview(pv *app.ExtTrashPreview) Lines {
	if len(pv.Items)+len(pv.Broken) == 0 {
		return info("No hay nada que borrar de la papelera.")
	}
	out := Lines(nil).add(KindDanger, "Se borrarán para siempre de la papelera:")
	for _, t := range pv.Items {
		out = append(out, trashedLine(t))
	}
	return append(out, brokenLines(pv.Broken)...).add(KindInfo, "En total, "+text.HumanSize(pv.Size)+".")
}

// ExtTrashEmptyResult dibuja el resultado de `ext trash empty`.
func ExtTrashEmptyResult(r *app.ExtTrashEmptyResult) Lines {
	switch {
	case r.DryRun:
		return info("(--dry-run: no se borró nada)")
	case len(r.Deleted) == 0:
		return brokenDeleted(r.Broken)
	}
	return append(Lines(nil).add(KindOK, "✓ "+text.Pluralf(len(r.Deleted), "%d extensión borrada", "%d extensiones borradas")+
		" para siempre ("+text.HumanSize(r.Size)+")"), brokenDeleted(r.Broken)...)
}

// ExtFavorites dibuja las favoritas.
func ExtFavorites(refs []domain.ExtRef) Lines {
	if len(refs) == 0 {
		return info("No hay extensiones favoritas.")
	}
	var out Lines
	for _, r := range refs {
		out = out.add(KindInfo, "★ "+san(r.Key()))
	}
	return out
}

// extDate es una fecha, o nada si no se sabe.
func extDate(t time.Time) string {
	if t.IsZero() {
		return "?"
	}
	return when(t)
}
