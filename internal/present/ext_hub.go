package present

import (
	"fmt"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// extHubPreview dibuja las vistas previas de las extensiones: las de este
// equipo (papelera) y las del servidor.
func extHubPreview(p app.Preview, o PlanOptions) Lines {
	switch v := p.(type) {
	case *app.ExtRemovePreview:
		return extRemovePreview(v)
	case *app.ExtTrashPreview:
		return extTrashPreview(v)
	case *app.ExtPushPreview:
		return extPushPreview(v, o)
	case *app.ExtPullPreview:
		return extPullPreview(v, o)
	case *app.ExtRemoteRemovePreview:
		return extRemoteRemovePreview(v, o)
	}
	return nil
}

func extPushPreview(pv *app.ExtPushPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Subir a tu %s de %s, de %s (%s):", workspaceName(pv.Space, pv.Plain), san(pv.Server.Name), san(string(pv.Account.Tool)),
		san(pv.Account.Name)))
	for _, l := range pv.Items {
		out = out.add(KindInfo, fmt.Sprintf("  ↑ %s  %s, %s  %s", san(l.Key()), text.HumanSize(l.Bytes),
			text.Pluralf(l.Files, "%d archivo", "%d archivos"), pushVerb(l)))
		out = append(out, extDetails(l)...)
	}
	if len(pv.Items) == 0 {
		out = out.add(KindInfo, "  (nada que subir)")
	}
	return append(out, extRest(pv.Kept, pv.Skipped, pv.Unchanged, pv.Warnings, o)...)
}

// pushVerb dice qué pasa en el servidor con la que se sube.
func pushVerb(l app.HubExtLine) string {
	switch {
	case l.Rev == 0:
		return "(nueva)"
	case l.Status == app.SyncLocalNewer:
		return "(versión nueva)"
	}
	return "(encima de una distinta, que queda como versión anterior)"
}

// extDetails es lo que ejecuta y los posibles secretos, por tipo.
func extDetails(l app.HubExtLine) Lines {
	var out Lines
	for _, c := range l.Code {
		out = out.add(KindWarn, "      ejecuta: "+san(c))
	}
	if len(l.Secrets) > 0 {
		out = out.add(KindDanger, "      posibles secretos: "+extSecrets(l.Secrets))
	}
	return out
}

func extSecrets(cs []domain.SecretCount) string {
	parts := make([]string, 0, len(cs))
	for _, c := range cs {
		parts = append(parts, fmt.Sprintf("%s (%d)", san(c.Kind), c.Count))
	}
	return strings.Join(parts, ", ")
}

// extRest dice lo que no se toca, lo que se salta y lo que ya está igual.
func extRest(kept, skipped []app.HubExtLine, same int, ws []domain.Warning, o PlanOptions) Lines {
	var out Lines
	if same > 0 {
		out = out.add(KindInfo, "  = "+text.Pluralf(same, "%d ya está igual", "%d ya están iguales"))
	}
	out = append(out, ExtWarnings(ws)...)
	if len(kept) > 0 && !o.NoCLIHints {
		out = out.add(KindInfo, "Con --replace se reemplazan (lo de este equipo va al respaldo; lo del servidor queda como versión anterior).")
	}
	return append(out, extSkippedHints(skipped, o)...)
}

// extSkippedHints dice con qué opción irían las saltadas.
func extSkippedHints(skipped []app.HubExtLine, o PlanOptions) Lines {
	secrets, plugins := false, false
	for _, l := range skipped {
		secrets, plugins = secrets || len(l.Secrets) > 0, plugins || l.Plugin
	}
	var out Lines
	if secrets && !o.NoCLIHints {
		out = out.add(KindInfo, "Con --with-secrets también van las que llevan posibles secretos.")
	}
	if plugins && !o.NoCLIHints {
		out = out.add(KindInfo, allowPluginHint)
	}
	return out
}

// allowPluginHint es cómo instalar también las que son plugins.
const allowPluginHint = "Con --allow-plugin se instalan también las que son plugins (pide confirmarlo: --accept ext_plugin)."

func extPullPreview(pv *app.ExtPullPreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Instalar de tu %s de %s:", workspaceName(pv.Space, pv.Plain), san(pv.Server.Name)))
	for _, l := range pv.Items {
		kind, verb := KindInfo, "+"
		if l.Action == app.ExtReplace {
			kind, verb = KindWarn, "~"
		}
		line := fmt.Sprintf("  %s %s → %s  (%s, subida el %s por %s)", verb, san(l.Key()), Dash(l.Dest), text.HumanSize(l.Bytes),
			extDate(l.PushedAt), san(l.By.Label()))
		if l.Action == app.ExtReplace {
			line += " — se reemplaza; la actual va al respaldo"
		}
		out = out.add(kind, line)
		out = append(out, extDetails(l)...)
	}
	if len(pv.Items) == 0 {
		out = out.add(KindInfo, "  (nada que instalar)")
	}
	return append(out, extRest(pv.Kept, pv.Skipped, pv.UpToDate, pv.Warnings, o)...)
}

func extRemoteRemovePreview(pv *app.ExtRemoteRemovePreview, o PlanOptions) Lines {
	out := info(fmt.Sprintf("Servidor %s (%s), tu %s", san(pv.Server.Name), san(pv.Server.Target), workspaceName(pv.Space, false)))
	out = out.add(KindDanger, "Se borrarán del servidor, con todas sus versiones:")
	for _, l := range pv.Items {
		out = append(out, extStoredLine(l, "  "))
		if !o.NoCLIHints {
			out = out.add(KindInfo, "      referencia: "+san(l.Ref()))
		}
	}
	out = out.add(KindInfo, "Se liberan "+text.HumanSize(pv.Freed)+". Lo de este equipo, y lo de los otros que ya las bajaron, no se toca.")
	return append(out, ExtWarnings(pv.Warnings)...)
}

func extStoredLine(l app.HubExtLine, pad string) Line {
	s := fmt.Sprintf("%s%s  %s  %s · %s · subida el %s por %s", pad, san(l.Key()), ExtStatusLabel(l.Status),
		text.Pluralf(l.Versions, "%d versión", "%d versiones"), text.HumanSize(l.StoredSize), extDate(l.PushedAt), san(l.By.Label()))
	switch {
	case l.Plugin:
		s += " · es también un plugin: ejecuta código al abrir una sesión"
	case l.RunsCode:
		s += " · ejecuta código"
	}
	if l.Note != "" {
		s += " (" + san(l.Note) + ")"
	}
	return Line{KindInfo, s}
}

// ExtRemoteTable dibuja lo que hay en el servidor.
func ExtRemoteTable(r *app.HubExtList) Lines {
	if len(r.Exts) == 0 {
		return info("No hay extensiones en tu " + workspaceName(r.Space, r.Plain) + " de " + san(r.Server) + ".")
	}
	out := info(fmt.Sprintf("En tu %s de %s: %s, %s", workspaceName(r.Space, r.Plain), san(r.Server), text.Pluralf(len(r.Exts), "%d extensión", "%d extensiones"),
		text.HumanSize(r.Size)))
	for _, l := range r.Exts {
		out = append(out, extStoredLine(l, "  "))
	}
	return out
}

// ExtPushResult dibuja el resultado de `ext push`.
func ExtPushResult(r *app.ExtPushResult) Lines {
	if r.DryRun {
		return info("(--dry-run: no se subió nada)")
	}
	var out Lines
	for _, l := range r.Pushed {
		out = out.add(KindOK, fmt.Sprintf("✓ Subida %s (n.º %d)", san(l.Key()), l.Rev))
	}
	return out.add(KindInfo, extTotals("subidas", len(r.Pushed), r.Unchanged, r.Kept, r.Skipped))
}

func extTotals(verb string, done, same int, kept, skipped []app.HubExtLine) string {
	return fmt.Sprintf("%d %s, %d ya iguales, %d sin tocar, %d saltadas.", done, verb, same, len(kept), len(skipped))
}

// ExtPullResult dibuja el resultado de `ext pull`; con err, lo que quedó.
func ExtPullResult(r *app.ExtPullResult) Lines {
	if r.DryRun {
		return info("(--dry-run: no se instaló nada)")
	}
	var out Lines
	for _, l := range r.Installed {
		out = out.add(KindOK, fmt.Sprintf("✓ Instalada %s → %s", san(l.Key()), Dash(l.Dest)))
	}
	out = append(out, installLines(r.Install)...)
	out = out.add(KindInfo, extTotals("instaladas", len(r.Installed), r.UpToDate, r.Kept, r.Skipped))
	if len(r.Installed) > 0 {
		out = out.add(KindInfo, "Abre una sesión nueva de la herramienta para que cargue lo instalado.")
	}
	return append(out, ExtWarnings(r.Warnings)...)
}

// ExtRemoteRemoveResult dibuja el resultado de `ext remote rm`.
func ExtRemoteRemoveResult(r *app.ExtRemoteRemoveResult) Lines {
	if r.DryRun {
		return info("(simulación: no se borró nada)")
	}
	var out Lines
	for _, l := range r.Removed {
		out = out.add(KindOK, fmt.Sprintf("✓ Borrada del servidor %s · %s", san(l.Key()), ExtStatusLabel(l.Status)))
	}
	out = out.add(KindInfo, "Se liberaron "+text.HumanSize(r.Freed)+" en "+san(r.Server)+".")
	return append(out, ExtWarnings(r.Warnings)...)
}
