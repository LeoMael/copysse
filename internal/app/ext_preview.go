package app

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// maxCodeScripts limita los scripts que se listan de una extensión.
const maxCodeScripts = 5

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

// codeLines dice qué ejecutan las extensiones con RunsCode, sin secretos.
func codeLines(ps []domain.ExtPayload) []ExtCodeLine {
	var out []ExtCodeLine
	for _, p := range ps {
		if !p.Ext.RunsCode {
			continue
		}
		out = append(out, ExtCodeLine{Key: p.Ext.Key, Detail: codeDetail(p)})
	}
	return out
}

func codeDetail(p domain.ExtPayload) string {
	switch {
	case p.MCP != nil && p.MCP.Transport == domain.MCPStdio:
		args := append([]string{p.MCP.Command}, p.MCP.Args...)
		return redactSecrets(strings.Join(args, " "), p.Secrets)
	case p.MCP != nil:
		return "se conecta a " + redactSecrets(hostOnly(p.MCP.URL), p.Secrets)
	}
	var scripts []string
	for _, f := range p.Files {
		if f.Executable() || strings.HasPrefix(f.Path, "scripts/") || strings.HasPrefix(f.Path, "hooks/") {
			scripts = append(scripts, path.Clean(f.Path))
		}
	}
	if len(scripts) == 0 {
		return "ejecuta código al usarse (revisa sus archivos)"
	}
	more := ""
	if len(scripts) > maxCodeScripts {
		more = fmt.Sprintf(" y %d más", len(scripts)-maxCodeScripts)
		scripts = scripts[:maxCodeScripts]
	}
	return "scripts: " + strings.Join(scripts, ", ") + more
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
// la confirmación (scripts, hooks, allowed-tools, órdenes en línea…): manda el
// contenido, no lo que diga quien las trae. Las filas items se ponen igual.
func markCode(ps []domain.ExtPayload, items []domain.Extension) {
	runs := map[string]bool{}
	for i := range ps {
		if len(extkit.CodeHints(ps[i].Files)) > 0 {
			ps[i].Ext.RunsCode, runs[ps[i].Ext.Key] = true, true
		}
	}
	for i := range items {
		items[i].RunsCode = items[i].RunsCode || runs[items[i].Key]
	}
}

// hintLines es qué ejecuta cada una, una línea por cosa; sin nada que se
// reconozca, lo de codeLines.
func (e *Extensions) hintLines(ps []domain.ExtPayload) []ExtCodeLine {
	var out []ExtCodeLine
	for _, p := range ps {
		hints := redactedHints(e.d.Secrets, p.Files)
		if len(hints) == 0 || p.MCP != nil {
			out = append(out, codeLines([]domain.ExtPayload{p})...)
			continue
		}
		for _, h := range hints {
			out = append(out, ExtCodeLine{Key: p.Ext.Key, Detail: redactSecrets(h, p.Secrets)})
		}
	}
	return out
}

// redactedHints es extkit.CodeHints sin posibles secretos (s nil = no tapa).
func redactedHints(s SecretScanner, files []domain.PayloadFile) []string {
	out := extkit.CodeHints(files)
	for i := range out {
		if s != nil {
			out[i] = s.Redact(out[i])
		}
	}
	return out
}

// installedCode es lo que ejecutarán las extensiones que el plan escribe:
// lo que se conserva, ya está igual o no se admite no se instala y no hace
// falta avisar de su código.
func (e *Extensions) installedCode(plan *ExtInstallPlan, ps []domain.ExtPayload) []ExtCodeLine {
	keys := installedKeys(plan, ps)
	var written []domain.ExtPayload
	for _, p := range ps {
		if keys[p.Ext.Key] {
			written = append(written, p)
		}
	}
	return e.hintLines(written)
}

// installs dice si la acción del plan escribe algo.
func (a ExtInstallAction) installs() bool { return a == ExtInstall || a == ExtReplace }

// installedKeys son las claves que el plan va a escribir. Una extensión
// que el plan no menciona se cuenta como instalada (lo prudente).
func installedKeys(plan *ExtInstallPlan, ps []domain.ExtPayload) map[string]bool {
	out := map[string]bool{}
	for _, p := range ps {
		out[p.Ext.Key] = true
	}
	for _, it := range plan.Summary.Items {
		if !it.Action.installs() {
			delete(out, it.Key)
		}
	}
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
		"se instalan en el equipo y no en una cuenta: las verán todas las cuentas de %s (%s)", tool, strings.Join(names, ", "))}}
}

// installAsks son las preguntas de una instalación, en orden: las del plan,
// las que app exige aunque el adaptador no las pida (ejecutar código,
// valores secretos) y la final.
func installAsks(pv *ExtPreview, ps []domain.ExtPayload, acc domain.Account) []domain.Confirmation {
	var asks []domain.Confirmation
	for _, q := range pv.Plan.Confirmations {
		if !hasAsk(asks, q.ID) {
			asks = append(asks, q)
		}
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
