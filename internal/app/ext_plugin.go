package app

import (
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// Una skill cuya carpeta es también un plugin (extkit.IsPlugin) puede ejecutar
// código al abrir una sesión, sin que nadie la use. No se instala en ninguna
// herramienta salvo que se pida (ExtInstallRequest.AllowPlugin), y entonces con
// su propia confirmación de peligro.

// ExtCausePlugin es el motivo de no instalar una que es también un plugin.
const ExtCausePlugin ExtKeepCause = "plugin"

// pluginWhen es cuándo se ejecuta lo de un plugin que Claude Code carga solo, y
// pluginIf, lo de uno que no (su manifiesto está más abajo o no está).
const (
	pluginWhen = "al abrir la siguiente sesión, sin usar la skill"
	pluginIf   = "si se carga como plugin, sin usar la skill (desde ahí, Claude Code no lo carga solo)"
)

func pluginMoment(loads bool) string {
	if loads {
		return pluginWhen
	}
	return pluginIf
}

// splitPlugins aparta las que son plugins (salvo con allow): las posiciones
// de ps que se instalan, y por cada apartada su fila del resumen.
func splitPlugins(ps []domain.ExtPayload, scope domain.ExtScope, allow bool) (keep []domain.ExtPayload, blocked map[int]ExtInstallItem) {
	blocked = map[int]ExtInstallItem{}
	for i, p := range ps {
		parts := extkit.PluginPaths(p.Files)
		if allow || len(parts) == 0 {
			keep = append(keep, p)
			continue
		}
		blocked[i] = ExtInstallItem{Key: domain.ExtKey(p.Ext.Kind, p.Ext.Name), Kind: p.Ext.Kind, Name: p.Ext.Name, Scope: scope,
			Action: ExtUnsupported, Cause: ExtCausePlugin, Reason: pluginReason(p.Files, parts)}
	}
	return keep, blocked
}

func pluginReason(files []domain.PayloadFile, parts []string) string {
	what, loads := "lleva dentro un plugin", extkit.LoadsAsPlugin(files)
	if loads {
		what = "es también un plugin"
	}
	return fmt.Sprintf("%s (%s): ejecutaría código %s", what, text.Trunc(text.Sanitize(strings.Join(parts, ", ")), 120), pluginMoment(loads))
}

// mergeBlocked pone en el resumen las apartadas, cada una en su sitio si el
// escritor dijo algo de cada una de las demás.
func mergeBlocked(items []ExtInstallItem, blocked map[int]ExtInstallItem, n int) []ExtInstallItem {
	if len(blocked) == 0 {
		return items
	}
	out := make([]ExtInstallItem, 0, n)
	next := 0
	for i := range n {
		if b, ok := blocked[i]; ok {
			out = append(out, b)
			continue
		}
		if next < len(items) {
			out, next = append(out, items[next]), next+1
		}
	}
	return append(out, items[next:]...)
}

// pluginLines es qué ejecutarían solas las que son plugins, una línea por cosa.
func (e *Extensions) pluginLines(ps []domain.ExtPayload) []ExtCodeLine {
	var out []ExtCodeLine
	for _, p := range ps {
		loads := extkit.LoadsAsPlugin(p.Files)
		for _, h := range extkit.PluginHints(p.Files, e.redactor(p.Secrets)) {
			out = append(out, ExtCodeLine{Key: p.Ext.Key, Detail: h, loads: loads})
		}
	}
	return out
}

// pluginAsk es la confirmación de peligro de instalar plugins: qué se ejecuta
// y cuándo.
func pluginAsk(lines []ExtCodeLine) domain.Confirmation {
	const most = 6
	var names, what []string
	loads, waits := false, false
	for _, l := range lines {
		loads, waits = loads || l.loads, waits || !l.loads
		if k := text.Sanitize(l.Key); len(names) == 0 || names[len(names)-1] != k {
			names = append(names, k)
		}
		if len(what) < most {
			what = append(what, text.Sanitize(strings.TrimPrefix(l.Detail, "plugin, ")))
		}
	}
	more := ""
	if n := len(lines) - len(what); n > 0 {
		more = fmt.Sprintf(" y %d más", n)
	}
	moment := pluginMoment(loads)
	if loads && waits {
		moment += " (las que no llevan su manifiesto en la raíz, solo si se cargan como plugin)"
	}
	return domain.Confirmation{ID: domain.ConfirmExtPlugin, Danger: true, Text: fmt.Sprintf(
		"%s %s también %s: se ejecutará %s: %s%s. ¿Instalar de todos modos?", strings.Join(names, ", "),
		text.Plural(len(names), "es", "son"), text.Plural(len(names), "un plugin", "plugins"), moment,
		strings.Join(what, "; "), more)}
}

// pluginWarnings avisa de las que son plugins en lo que se guarda o se sube:
// llevarlas no las ejecuta, instalarlas sí.
func pluginWarnings(items []domain.Extension) []domain.Warning {
	var names []string
	for _, x := range items {
		if x.Plugin {
			names = append(names, x.Key)
		}
	}
	return pluginWarning(names)
}

// linePluginWarnings es pluginWarnings de lo que va al servidor.
func linePluginWarnings(ls []HubExtLine) []domain.Warning {
	var names []string
	for _, l := range ls {
		if l.Plugin {
			names = append(names, l.Key())
		}
	}
	return pluginWarning(names)
}

func pluginWarning(names []string) []domain.Warning {
	if len(names) == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnExtPlugin, Text: fmt.Sprintf(
		"%s: no es solo una skill, es también un plugin (o lleva uno dentro) y donde se instale puede ejecutar código al abrir una sesión, sin usar la skill",
		strings.Join(names, ", "))}}
}
