package main

import (
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// cliExtKinds son los tipos de extensión que la CLI lleva de una cuenta a
// otra, en el orden de la ayuda (los demás, como MCP o plugins, no los
// lista todavía ningún adaptador).
var cliExtKinds = []domain.ExtKind{domain.ExtSkill, domain.ExtCommand, domain.ExtAgent, domain.ExtRule}

const (
	kindFlagHelp = "tipos de extensión, separados por comas: skill, command, agent o rule"
	nameFlagHelp = "extensiones por nombre, separadas por comas: TIPO:NOMBRE (skill:mi-skill) o NOMBRE con un solo --kind"
)

// extKindList es "skill, command, agent o rule".
func extKindList() string {
	names := make([]string, len(cliExtKinds))
	for i, k := range cliExtKinds {
		names[i] = string(k)
	}
	return joinOr(names)
}

// splitList parte una lista separada por comas: sin espacios, sin vacíos y
// sin repetidos, en el orden dado.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// parseKind valida un tipo de extensión.
func parseKind(s string) (domain.ExtKind, error) {
	k := domain.ExtKind(strings.ToLower(strings.TrimSpace(s)))
	if slices.Contains(cliExtKinds, k) {
		return k, nil
	}
	if k.Valid() {
		return "", fmt.Errorf("el tipo %q todavía no se puede llevar con copysse (se espera %s)", s, extKindList())
	}
	return "", fmt.Errorf("tipo de extensión desconocido %q (se espera %s)", s, extKindList())
}

// parseKinds valida una lista de tipos (--kind).
func parseKinds(s string) ([]domain.ExtKind, error) {
	var out []domain.ExtKind
	for _, p := range splitList(s) {
		k, err := parseKind(p)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out, nil
}

// parseEnd interpreta HERRAMIENTA[:CUENTA] de --from o --to. El nombre de la
// cuenta lo valida el caso de uso al resolverla.
func parseEnd(flagName, s string) (app.Target, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return app.Target{}, fmt.Errorf("falta %s HERRAMIENTA[:CUENTA] (por ejemplo %s claude:trabajo)", flagName, flagName)
	}
	tool, account, hasAccount := strings.Cut(s, ":")
	if hasAccount && account == "" {
		return app.Target{}, fmt.Errorf("%s %q: falta el nombre de la cuenta después de «:» (o quita los dos puntos para la principal)", flagName, s)
	}
	id, err := parseTool(tool)
	if err != nil {
		return app.Target{}, fmt.Errorf("%s: %w", flagName, err)
	}
	return app.Target{Tool: id, Account: account}, nil
}

// parseImportEnd interpreta el --to de ext import: HERRAMIENTA[:CUENTA], o
// :CUENTA para la herramienta del paquete.
func parseImportEnd(s string) (app.Target, error) {
	s = strings.TrimSpace(s)
	account, only := strings.CutPrefix(s, ":")
	if !only {
		return parseEnd("--to", s)
	}
	if account == "" {
		return app.Target{}, fmt.Errorf("--to %q: falta el nombre de la cuenta después de «:»", s)
	}
	return app.Target{Account: account}, nil
}

// selFlags son --kind, --name y --all: qué extensiones tocar.
type selFlags struct {
	kinds string
	names string
	all   bool
	scope string
}

// addSelection declara --kind y --name (y --all si withAll).
func addSelection(fs *flag.FlagSet, withAll bool) *selFlags {
	s := &selFlags{}
	fs.StringVar(&s.kinds, "kind", "", kindFlagHelp)
	fs.StringVar(&s.names, "name", "", nameFlagHelp)
	if withAll {
		fs.BoolVar(&s.all, "all", false, "todas las extensiones de "+extKindList())
		fs.StringVar(&s.scope, "scope", "", scopeFlagHelp)
	}
	return s
}

// selection arma la selección de la app. Sin ninguna opción devuelve
// errNeedSelection si required y la selección vacía si no.
func (s *selFlags) selection(required bool) (app.ExtSelection, error) {
	out, err := s.pick(required)
	if err == nil {
		out.Scope, err = parseScope(s.scope)
	}
	return out, err
}

// scopeFlagHelp es --scope; parseScope lo valida.
const scopeFlagHelp = "account (de la cuenta) o machine (del equipo): la misma puede estar en las dos"

func parseScope(s string) (domain.ExtScope, error) {
	sc := domain.ExtScope(s)
	if sc != "" && sc != domain.ScopeAccount && sc != domain.ScopeMachine {
		return "", fmt.Errorf("--scope %q: se espera account o machine", s)
	}
	return sc, nil
}

func (s *selFlags) pick(required bool) (app.ExtSelection, error) {
	kinds, err := parseKinds(s.kinds)
	if err != nil {
		return app.ExtSelection{}, err
	}
	names := splitList(s.names)
	switch {
	case s.all && (len(kinds) > 0 || len(names) > 0):
		return app.ExtSelection{}, errors.New("--all no se combina con --kind ni --name")
	case s.all:
		return app.ExtSelection{Kinds: slices.Clone(cliExtKinds)}, nil
	case len(names) > 0:
		refs, err := parseRefs(names, kinds)
		return app.ExtSelection{Refs: refs}, err
	case len(kinds) > 0:
		return app.ExtSelection{Kinds: kinds}, nil
	case required:
		return app.ExtSelection{}, errNeedSelection
	}
	return app.ExtSelection{}, nil
}

// parseRefs convierte los --name en referencias. kinds son los --kind dados.
func parseRefs(names []string, kinds []domain.ExtKind) ([]domain.ExtRef, error) {
	refs := make([]domain.ExtRef, 0, len(names))
	for _, n := range names {
		k, name, err := refKind(n, kinds)
		if err != nil {
			return nil, err
		}
		refs = append(refs, domain.ExtRef{Kind: k, Name: name})
	}
	return refs, nil
}

// refKind separa el tipo y el nombre de un --name: TIPO:NOMBRE, o NOMBRE si
// hay un único --kind.
func refKind(n string, kinds []domain.ExtKind) (domain.ExtKind, string, error) {
	if prefix, rest, ok := strings.Cut(n, ":"); ok {
		k, err := parseKind(prefix)
		switch {
		case err == nil && rest == "":
			return "", "", fmt.Errorf("--name %q: falta el nombre después de «:»", n)
		case err == nil && len(kinds) > 0 && !slices.Contains(kinds, k):
			return "", "", fmt.Errorf("--name %q no coincide con --kind", n)
		case err == nil:
			return k, rest, nil
		case domain.ExtKind(strings.ToLower(prefix)).Valid():
			return "", "", err
		}
	}
	switch len(kinds) {
	case 1:
		return kinds[0], n, nil
	case 0:
		return "", "", fmt.Errorf("--name %q: indica el tipo (--name skill:%s, o --kind skill)", n, n)
	}
	return "", "", fmt.Errorf("--name %q: con varios --kind escribe TIPO:NOMBRE (por ejemplo skill:%s)", n, n)
}

// installFlags son las opciones comunes de lo que instala: copy e import.
type installFlags struct {
	replace        bool
	withSecrets    bool
	dryRun         bool
	codexAgentsDir bool
	allowPlugin    bool
}

// allowPluginHelp es --allow-plugin.
const allowPluginHelp = "instalar también las skills que son plugins: pueden ejecutar código al abrir una sesión (peligro: --accept ext_plugin)"

// addInstall declara --replace, --with-secrets, --allow-plugin, --dry-run y
// --codex-agents-dir.
func addInstall(fs *flag.FlagSet) *installFlags {
	f := &installFlags{}
	fs.BoolVar(&f.replace, "replace", false, "reemplazar lo que ya existe con distinto contenido (con respaldo); por defecto se conserva")
	fs.BoolVar(&f.withSecrets, "with-secrets", false, "llevar también los valores secretos (en un paquete van cifrados con una frase de paso)")
	fs.BoolVar(&f.allowPlugin, "allow-plugin", false, allowPluginHelp)
	fs.BoolVar(&f.dryRun, "dry-run", false, "mostrar lo que se haría sin escribir nada")
	fs.BoolVar(&f.codexAgentsDir, "codex-agents-dir", false, "las skills de Codex van a ~/.agents/skills, compartido por todas sus cuentas")
	return f
}

// request es la petición de instalación de la app.
func (f *installFlags) request() app.ExtInstallRequest {
	req := app.ExtInstallRequest{Replace: f.replace, WithSecrets: f.withSecrets, AllowPlugin: f.allowPlugin}
	if f.codexAgentsDir {
		req.Options = map[string]bool{app.OptCodexAgentsDir: true}
	}
	return req
}
