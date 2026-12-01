package present

import (
	"fmt"
	"slices"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ExtPlan dibuja lo que se va a hacer con las extensiones (pasarlas,
// exportarlas o importarlas): de dónde a dónde, qué se instala, reemplaza,
// omite o no se admite y por qué, qué código ejecutarán (sin secretos),
// avisos y las preguntas que se harán. Solo muestra nombres de variables
// secretas, nunca sus valores.
func ExtPlan(pv *app.ExtPreview) Lines { return ExtPlanWith(pv, PlanOptions{}) }

// ExtPlanWith es ExtPlan con opciones: con AssumeYes (-y) no se anuncian
// preguntas que no se van a hacer.
func ExtPlanWith(pv *app.ExtPreview, o PlanOptions) Lines {
	if pv == nil {
		return nil
	}
	out := extHeader(pv)
	if pv.Plan != nil && len(pv.Plan.Summary.Items) > 0 {
		out = append(out, extSummary(pv.Plan.Summary)...)
	} else {
		for _, e := range pv.Items {
			out = out.add(KindInfo, extItemLine(e))
		}
	}
	out = append(out, extCode(pv.Code)...)
	out = append(out, ExtWarnings(extWarnings(pv))...)
	if len(pv.SecretNames) > 0 {
		out = out.add(KindInfo, "Variables con secreto (solo nombres): "+sanJoin(pv.SecretNames))
	}
	if extHasShared(pv) {
		out = out.add(KindInfo, ExtSharedNote)
	}
	return append(out, extTail(pv, o)...)
}

// extHeader dice la operación y sus extremos.
func extHeader(pv *app.ExtPreview) Lines {
	switch pv.Action {
	case app.ExtActionExport:
		out := info("Exportar extensiones de " + extEnd(pv.From))
		out = out.add(KindInfo, "Total: "+text.Pluralf(len(pv.Items), "%d extensión", "%d extensiones")+" → "+san(pv.Output))
		return out
	case app.ExtActionImport:
		return info(importLine(pv), "Destino: "+extEnd(pv.To))
	}
	return info("Pasar extensiones de "+extEnd(pv.From), "              a "+extEnd(pv.To))
}

func importLine(pv *app.ExtPreview) string {
	if m := pv.Manifest; m != nil {
		return fmt.Sprintf("Importar extensiones de %s (%s), %s, creado %s", san(m.Source.Hostname), san(m.Source.OS),
			san(string(m.Tool)), m.CreatedAt.Local().Format("2006-01-02 15:04"))
	}
	return "Importar extensiones de un paquete"
}

func extEnd(e *app.ExtEnd) string {
	if e == nil {
		return "?"
	}
	if e.Account.Name == "" {
		return san(string(e.Tool))
	}
	return san(string(e.Tool)) + " (" + san(e.Account.Name) + ")"
}

func extItemLine(e domain.Extension) string {
	return "  • " + san(e.Key) + "  [" + ExtOriginLabel(e.Origin) + ", " + ExtScopeLabel(e) + "]"
}

// extSummary dibuja qué hará el destino con cada extensión.
func extSummary(s app.ExtInstallSummary) Lines {
	if len(s.Items) == 0 {
		return nil
	}
	out := info("", "Qué pasará:")
	for _, it := range s.Items {
		out = append(out, extActionLine(it))
	}
	return out
}

func extActionLine(it app.ExtInstallItem) Line {
	key, why := san(it.Key), ""
	if it.Reason != "" {
		why = " — " + san(it.Reason)
	}
	switch it.Action {
	case app.ExtInstall:
		return Line{KindInfo, "  + " + key + " → " + Dash(it.Dest) + why}
	case app.ExtReplace:
		return Line{KindWarn, "  ~ " + key + " → " + Dash(it.Dest) + " (se reemplaza; la actual va al respaldo)" + why}
	case app.ExtSame:
		return Line{KindInfo, "  = " + key + ": ya está igual en el destino, se omite" + why}
	case app.ExtKeep:
		return Line{KindWarn, "  ! " + key + ": " + keepText(it)}
	case app.ExtUnsupported:
		if it.Cause == app.ExtCausePlugin {
			return Line{KindDanger, "  x " + key + ": no se instala" + why}
		}
		return Line{KindWarn, "  x " + key + ": el destino no la admite, no se instala" + why}
	}
	return Line{KindInfo, "  ? " + key + " (" + san(string(it.Action)) + ")" + why}
}

// keepText explica por qué se conserva el destino. Lo decide la causa
// estructurada, no el texto libre: «usa --replace» solo se dice cuando
// --replace sirve (la causa es que el destino es distinto). Reason añade
// detalle, salvo que repita lo que ya dice la frase.
func keepText(it app.ExtInstallItem) string {
	head := "ya existe y es distinta; se conserva la del destino (usa --replace para reemplazarla)"
	switch it.Cause {
	case app.ExtCauseLink:
		head = "el destino es un enlace simbólico; no se toca (--replace no lo cambia)"
	case app.ExtCauseBlocked:
		head = "no se puede leer o escribir en el destino; no se toca (revisa sus permisos)"
	case app.ExtCauseBatch:
		head = "otra extensión del mismo lote usa ese nombre; se conserva la primera"
	}
	if it.Reason == "" || (it.Cause == "" || it.Cause == app.ExtCauseDiffers) && restatesKeep(it.Reason) {
		return head
	}
	return head + " — " + san(it.Reason)
}

// restatesKeep dice si un motivo escrito por un adaptador solo repite que
// ya existe una distinta y se conserva.
func restatesKeep(reason string) bool {
	r := strings.ToLower(reason)
	return strings.Contains(r, "ya existe") && strings.Contains(r, "se conserva")
}

// extCode dibuja lo que ejecutarán las extensiones con RunsCode.
func extCode(cs []app.ExtCodeLine) Lines {
	if len(cs) == 0 {
		return nil
	}
	out := info("").add(KindDanger, "Estas extensiones ejecutan código en tu equipo:")
	for _, c := range cs {
		out = out.add(KindDanger, "  "+san(c.Key)+": "+text.Trunc(san(c.Detail), 200))
	}
	return out
}

// extWarnings junta los avisos de app y los del plan del destino. Si ya se
// lista lo que ejecutarán las extensiones (extCode), no se repite como aviso.
func extWarnings(pv *app.ExtPreview) []domain.Warning {
	all := append([]domain.Warning(nil), pv.Warnings...)
	if pv.Plan != nil {
		all = append(all, pv.Plan.Warnings...)
	}
	ws := all[:0]
	for _, w := range all {
		if w.Code != domain.WarnRunsCode || len(pv.Code) == 0 {
			ws = append(ws, w)
		}
	}
	return ws
}

// extHasShared dice si algo de lo que se hace es de alcance «equipo».
func extHasShared(pv *app.ExtPreview) bool {
	for _, e := range pv.Items {
		if e.Scope == domain.ScopeMachine {
			return true
		}
	}
	if pv.Plan != nil {
		for _, it := range pv.Plan.Summary.Items {
			if it.Scope == domain.ScopeMachine {
				return true
			}
		}
	}
	return false
}

// extTail son la frase de paso y lo que pasará al hacerlo de verdad. Las
// preguntas se hacen justo después del plan, así que no se repiten aquí;
// en --dry-run (que no pregunta nada) se avisa de que se harán, salvo con -y.
// El aviso de que no se escribe nada lo da el resultado, no el plan.
func extTail(pv *app.ExtPreview, o PlanOptions) Lines {
	out := extPassphraseNote(pv)
	if !o.NoCLIHints && extHasPlugin(pv) {
		out = out.add(KindInfo, allowPluginHint)
	}
	if pv.DryRun && !o.AssumeYes && len(pv.Confirmations) > 0 && extWrites(pv) {
		out = out.add(KindInfo, "Al hacerlo de verdad se te pedirá confirmar antes de escribir.")
	}
	return out
}

// extHasPlugin dice si algo no se instala por ser un plugin.
func extHasPlugin(pv *app.ExtPreview) bool {
	return pv.Plan != nil && slices.ContainsFunc(pv.Plan.Summary.Items, func(it app.ExtInstallItem) bool {
		return it.Cause == app.ExtCausePlugin
	})
}

// extWrites dice si el plan escribe algo; sin operaciones no se pregunta nada.
func extWrites(pv *app.ExtPreview) bool {
	return pv.Plan != nil && len(pv.Plan.Install.Ops) > 0
}

// extPassphraseNote avisa de la frase de paso, que se pide después de
// confirmar (y nunca en --dry-run).
func extPassphraseNote(pv *app.ExtPreview) Lines {
	if len(pv.PlainSecrets) > 0 {
		out := Lines(nil).add(KindDanger, "Llevan posibles secretos en sus archivos, que van SIN cifrar:")
		for _, s := range pv.PlainSecrets {
			out = out.add(KindDanger, "  "+san(s))
		}
		if !pv.Encrypted {
			return out
		}
		return append(out, extPassphrase(pv)...)
	}
	return extPassphrase(pv)
}

func extPassphrase(pv *app.ExtPreview) Lines {
	if !pv.Encrypted || !pv.WithSecrets {
		return nil
	}
	when := ""
	if !pv.DryRun {
		when = ": se te pedirá la frase de paso después de confirmar"
	}
	if pv.Action == app.ExtActionImport {
		return info("Los valores secretos del paquete están cifrados con una frase de paso" + when + ".")
	}
	return info("Los valores secretos irán cifrados con una frase de paso" + when + ".")
}
