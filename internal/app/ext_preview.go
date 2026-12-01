package app

import (
	"fmt"
	"maps"
	"net/url"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// secretWarning avisa de las variables con secreto de las extensiones. Sin
// valores (with = false) dice cuáles hay que definir en el destino; con
// ellos, qué viaja (cifrado en un paquete, en claro en otra cuenta).
func secretWarning(names []string, with, bundle bool) []domain.Warning {
	if len(names) == 0 {
		return nil
	}
	list := strings.Join(names, ", ")
	n := text.Pluralf(len(names), "%d variable", "%d variables")
	var msg string
	switch {
	case !with:
		msg = fmt.Sprintf("%s con secreto (%s): sus valores NO se copian y quedan como ${NOMBRE}; define esas variables donde las uses", n, list)
	case bundle:
		msg = fmt.Sprintf("%s con secreto (%s): los valores viajan cifrados en el paquete", n, list)
	default:
		msg = fmt.Sprintf("%s con secreto (%s): los valores se escribirán en la configuración del destino, sin cifrar", n, list)
	}
	return []domain.Warning{{Code: domain.WarnSecrets, Text: msg}}
}

// codeLine dice qué ejecuta una extensión sin pistas en sus archivos (un MCP, o
// una que se declara así), sin secretos.
func codeLine(p domain.ExtPayload) ExtCodeLine {
	out := ExtCodeLine{Key: p.Ext.Key, Detail: "ejecuta código al usarse (revisa sus archivos)"}
	switch {
	case p.MCP != nil && p.MCP.Transport == domain.MCPStdio:
		args := append([]string{p.MCP.Command}, p.MCP.Args...)
		out.Detail = redactSecrets(strings.Join(args, " "), p.Secrets)
	case p.MCP != nil:
		out.Detail = "se conecta a " + redactSecrets(hostOnly(p.MCP.URL), p.Secrets)
	}
	return out
}

// hostOnly deja solo el esquema, el servidor y la ruta de una URL (sin
// usuario, consulta ni fragmento, donde suelen ir las claves).
func hostOnly(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "un servidor remoto"
	}
	return u.Scheme + "://" + u.Host + u.Path
}

// redactSecrets sustituye por ${NOMBRE} los valores secretos que hubiera en s.
func redactSecrets(s string, secrets []domain.SecretRef) string {
	for _, sec := range secrets {
		if len(sec.Value) >= 4 {
			s = strings.ReplaceAll(s, sec.Value, "${"+sec.Name+"}")
		}
	}
	return s
}

// markCode marca las cargas que ejecutan código según la misma lista que enseña
// la confirmación (extkit): manda el contenido, no lo que diga quien las trae.
// Las filas items se ponen igual.
func markCode(ps []domain.ExtPayload, items []domain.Extension) {
	marked := map[domain.ExtRef]domain.Extension{}
	for i := range ps {
		x := &ps[i].Ext
		x.RunsCode = x.RunsCode || extkit.RunsCode(ps[i].Files)
		x.Plugin = extkit.IsPlugin(ps[i].Files)
		marked[x.Place()] = *x
	}
	for i := range items {
		if x, ok := marked[items[i].Place()]; ok {
			items[i].RunsCode, items[i].Plugin = items[i].RunsCode || x.RunsCode, x.Plugin
		}
	}
}

// hintLines es qué ejecuta cada una, una línea por cosa.
func (e *Extensions) hintLines(ps []domain.ExtPayload) []ExtCodeLine {
	var out []ExtCodeLine
	for _, p := range ps {
		hints := extkit.CodeHints(p.Files, e.redactor(p.Secrets))
		for _, h := range hints {
			out = append(out, ExtCodeLine{Key: p.Ext.Key, Detail: h})
		}
		if len(hints) == 0 && p.Ext.RunsCode {
			out = append(out, codeLine(p))
		}
	}
	return out
}

// redactor tapa los valores de secrets y los posibles secretos.
func (e *Extensions) redactor(secrets []domain.SecretRef) extkit.Redactor {
	return func(s string) string { return e.redact(redactSecrets(s, secrets)) }
}

// redact tapa los posibles secretos de un texto (sin Secrets, no tapa).
func (e *Extensions) redact(s string) string {
	if e.d.Secrets == nil {
		return s
	}
	return e.d.Secrets.Redact(s)
}

// installedPayloads son las que el plan escribe: lo que se conserva, ya está
// igual o no se admite no se instala y no hace falta avisar de su código.
func installedPayloads(plan *ExtInstallPlan, ps []domain.ExtPayload) []domain.ExtPayload {
	keys := installedKeys(plan, ps)
	var out []domain.ExtPayload
	for _, p := range ps {
		if keys[p.Ext.Key] {
			out = append(out, p)
		}
	}
	return out
}

// installs dice si la acción del plan escribe algo.
func (a ExtInstallAction) installs() bool { return a == ExtInstall || a == ExtReplace }

// installedKeys son las claves que el plan va a escribir. Una extensión que el
// plan no menciona se cuenta como instalada (lo prudente), y una clave que sale
// varias veces (la de la cuenta y la del equipo), si se instala alguna.
func installedKeys(plan *ExtInstallPlan, ps []domain.ExtPayload) map[string]bool {
	out, said := map[string]bool{}, map[string]bool{}
	for _, it := range plan.Summary.Items {
		said[it.Key] = true
		out[it.Key] = out[it.Key] || it.Action.installs()
	}
	for _, p := range ps {
		if !said[p.Ext.Key] {
			out[p.Ext.Key] = true
		}
	}
	maps.DeleteFunc(out, func(_ string, on bool) bool { return !on })
	return out
}

// machineWarning avisa si el plan instala algo en el equipo (alcance
// machine), que ven todas las cuentas de la herramienta.
func machineWarning(plan *ExtInstallPlan, tool domain.ToolID) []domain.Warning {
	var names []string
	for _, it := range plan.Summary.Items {
		if it.Scope == domain.ScopeMachine && it.Action.installs() {
			names = append(names, it.Key)
		}
	}
	if len(names) == 0 {
		return nil
	}
	return []domain.Warning{{Code: domain.WarnMachineScope, Text: fmt.Sprintf(
		"se instalan en el equipo y no en una cuenta: las verán todas las cuentas de %s que comparten lo del equipo (%s)", tool, strings.Join(names, ", "))}}
}

// installAsks son las preguntas de una instalación, en orden: las del plan,
// las que app exige aunque el adaptador no las pida (plugins, ejecutar código,
// valores secretos) y la final.
func installAsks(pv *ExtPreview, ps []domain.ExtPayload, acc domain.Account) []domain.Confirmation {
	var asks []domain.Confirmation
	for _, q := range pv.Plan.Confirmations {
		if !hasAsk(asks, q.ID) {
			asks = append(asks, q)
		}
	}
	if len(pv.Plugins) > 0 {
		asks = append(asks, pluginAsk(pv.Plugins))
	}
	keys := installedKeys(pv.Plan, ps)
	if runsCode(ps, keys) && !hasAsk(asks, domain.ConfirmRunsCode) {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true,
			Text: "Estas extensiones ejecutan código cuando se usan (arriba se ve qué). ¿Instalarlas?"})
	}
	if pv.WithSecrets {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmWithSecrets, Danger: true,
			Text: "Se escribirán valores secretos en la configuración de " + accLabel(acc) + ". ¿Continuar?"})
	}
	n := len(keys)
	return append(asks, domain.Confirmation{ID: domain.ConfirmApply, Text: fmt.Sprintf("¿Instalar %s en %s?",
		text.Pluralf(n, "%d extensión", "%d extensiones"), accLabel(acc))})
}

func runsCode(ps []domain.ExtPayload, keys map[string]bool) bool {
	for _, p := range ps {
		if p.Ext.RunsCode && keys[p.Ext.Key] {
			return true
		}
	}
	return false
}

func hasAsk(cs []domain.Confirmation, id string) bool {
	for _, c := range cs {
		if c.ID == id {
			return true
		}
	}
	return false
}

// accLabel nombra la cuenta de destino en las preguntas.
func accLabel(acc domain.Account) string {
	return string(acc.Tool) + " (" + acc.Name + ")"
}
