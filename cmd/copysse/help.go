package main

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"copysse/internal/app"
	"copysse/internal/compose"
	"copysse/internal/domain"
	"copysse/internal/tools"
)

// helpRegistry es el registro de herramientas para textos de ayuda y para
// validar -t/--tool antes de construir el grafo (los adaptadores se crean
// sin E/S). El registro es la única fuente de las herramientas conocidas.
var helpRegistry = sync.OnceValue(func() *tools.Registry {
	r, err := compose.Registry()
	if err != nil {
		panic(fmt.Sprintf("registro de herramientas: %v", err))
	}
	return r
})

// toolList es "claude (por defecto), codex, opencode o agy".
func toolList(ids []domain.ToolID) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		n := string(id)
		if id == domain.DefaultTool {
			n += " (por defecto)"
		}
		names = append(names, n)
	}
	return joinOr(names)
}

// joinOr une con comas y "o" antes del último.
func joinOr(ss []string) string { return joinWith(ss, " o ") }

// joinWith une con comas y conj antes del último.
func joinWith(ss []string, conj string) string {
	if len(ss) <= 1 {
		return strings.Join(ss, "")
	}
	return strings.Join(ss[:len(ss)-1], ", ") + conj + ss[len(ss)-1]
}

// parseTool valida -t/--tool contra el registro.
func parseTool(s string) (domain.ToolID, error) {
	id := domain.ToolID(s)
	if _, ok := helpRegistry().Get(id); ok && id.Valid() {
		return id, nil
	}
	return "", fmt.Errorf("herramienta desconocida %q (se espera %s)", s, joinOr(toolStrings(helpRegistry().IDs())))
}

func toolStrings(ids []domain.ToolID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, string(id))
	}
	return out
}

// accountsHelp explica dónde vive cada cuenta extra de las herramientas con
// cuentas (de su Layout).
func accountsHelp() string {
	var parts []string
	for _, t := range helpRegistry().WithAccounts() {
		home, err := t.Layout().Home("nombre")
		if err != nil {
			continue
		}
		if user, err := os.UserHomeDir(); err == nil && strings.HasPrefix(home, user) {
			home = "~" + strings.TrimPrefix(home, user)
		}
		home = strings.TrimSuffix(home, "nombre") + "NOMBRE"
		parts = append(parts, fmt.Sprintf("  %s: %s, función %s-NOMBRE (fija %s)", t.ID(), home, t.ID(), t.Layout().EnvVar()))
	}
	return strings.Join(parts, "\n")
}

// copyHelp es la ayuda de --copy: qué sabe copiar cada herramienta.
func copyHelp() string {
	var all, defs []string
	for _, t := range helpRegistry().All() {
		p, ok := app.As[app.AccountProvisioner](t)
		if !ok {
			continue
		}
		a, d := p.ProvisionItems()
		all = append(all, fmt.Sprintf("%s: %s", t.ID(), strings.Join(a, ",")))
		defs = append(defs, fmt.Sprintf("%s: %s", t.ID(), strings.Join(d, ",")))
	}
	return "qué copiar de la cuenta de origen (" + strings.Join(all, "; ") + "; o none). Por defecto " +
		strings.Join(defs, "; ")
}

// authUsageText es la ayuda de `copysse auth`, con las herramientas del
// registro que gestionan el inicio de sesión (y cuáles solo con creds: las
// que no reciben un token de copysse).
func authUsageText() string {
	var all, credsOnly []string
	for _, t := range helpRegistry().WithAuth() {
		all = append(all, string(t.ID()))
		if _, ok := app.As[app.TokenEnvVarer](t); !ok {
			credsOnly = append(credsOnly, string(t.ID()))
		}
	}
	note := ""
	if len(credsOnly) > 0 {
		note = joinWith(credsOnly, " y ") + " solo admiten --mode creds."
	}
	r := strings.NewReplacer("{{AUTHTOOLS}}", toolList(idsOf(all)), "{{CREDSONLY}}", note, "{{MODES}}", authModes())
	return r.Replace(authUsage)
}

// authModes son los modos de inicio de sesión que explica cada herramienta
// (app.AuthModesDescriber); cmd no sabe nada de ninguna en concreto.
func authModes() string {
	var b strings.Builder
	for _, t := range helpRegistry().WithAuth() {
		d, ok := app.As[app.AuthModesDescriber](t)
		if !ok || strings.TrimSpace(d.AuthModes()) == "" {
			continue
		}
		fmt.Fprintf(&b, "\nModos (%s):\n%s", t.ID(), strings.TrimRight(d.AuthModes(), "\n")+"\n")
	}
	return b.String()
}

func idsOf(ss []string) []domain.ToolID {
	out := make([]domain.ToolID, 0, len(ss))
	for _, s := range ss {
		out = append(out, domain.ToolID(s))
	}
	return out
}

// usageText es la ayuda general, con las herramientas del registro.
func usageText() string {
	r := strings.NewReplacer("{{TOOLS}}", toolList(helpRegistry().IDs()), "{{ACCOUNTS}}", accountsHelp(), "{{EXTSYNOPSIS}}", extSynopsis)
	return r.Replace(usage)
}

// extUsageText es la ayuda de `copysse ext`, con las herramientas del
// registro que listan o reciben extensiones.
func extUsageText() string {
	r := strings.NewReplacer("{{EXTTOOLS}}", toolIDs(helpRegistry().WithExtensions()),
		"{{EXTINSTALL}}", toolIDs(helpRegistry().WithExtInstall()), "{{EXTKINDS}}", extKindList())
	return r.Replace(extUsage)
}
