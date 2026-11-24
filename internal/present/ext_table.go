package present

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// NoExtensions es la línea cuando no hay extensiones que listar.
const NoExtensions = "No hay extensiones."

// ExtTable dibuja el inventario de extensiones de una cuenta: una cabecera
// con la herramienta, la cuenta y el alcance, y una tabla por tipo con
// nombre, origen, estado (si se puede copiar) y marcas. Los avisos no se
// repiten en cada fila: cada aviso sale una sola vez en la lista «Avisos»
// del final y las filas llevan su número (¹, ²…). Con alcance «equipo»
// añade la nota fija ExtSharedNote. Nunca muestra contenido ni secretos.
func ExtTable(l app.ExtList) Lines {
	out := extListHeader(l)
	if len(l.Items) == 0 {
		out = out.add(KindInfo, NoExtensions)
		return append(out, Warnings(l.Warnings)...)
	}
	groups := extGroups(l.Items)
	notes := newExtNotes(groups)
	withScope := extMixedScopes(l.Items)
	for _, g := range groups {
		out = out.add(KindInfo, "", fmt.Sprintf("%s (%d)", ExtKindLabel(g.kind), len(g.items)))
		out = append(out, extGroupTable(g.items, notes, withScope)...)
	}
	out = append(out, notes.lines()...)
	if extAnyShared(l.Items) {
		out = out.add(KindInfo, "", ExtSharedNote)
	}
	return append(out, ExtWarnings(l.Warnings)...)
}

// extListHeader dice de qué herramienta y cuenta es el inventario y qué
// alcance tiene lo que se lista.
func extListHeader(l app.ExtList) Lines {
	tool, acc := l.Tool, l.Account
	if tool == "" && len(l.Items) > 0 {
		tool, acc = l.Items[0].Tool, l.Items[0].Account
	}
	if tool == "" {
		return nil
	}
	head := "Extensiones de " + san(string(tool))
	scopes := extScopePhrase(l.Items)
	if acc != "" && (scopes == "" || strings.Contains(scopes, "por cuenta")) {
		head += ", cuenta " + san(acc)
	}
	if scopes != "" {
		head += " (alcance: " + scopes + ")"
	}
	return info(head)
}

// extScopePhrase resume los alcances de items: «por cuenta», «compartido
// por todas las cuentas», «de proyecto» (unidos con «y»).
func extScopePhrase(items []domain.Extension) string {
	var has [3]bool
	for _, e := range items {
		switch e.Scope {
		case domain.ScopeMachine:
			has[1] = true
		case domain.ScopeProject:
			has[2] = true
		default:
			has[0] = true
		}
	}
	var parts []string
	for i, label := range []string{"por cuenta", ExtSharedLabel, "de proyecto"} {
		if has[i] {
			parts = append(parts, label)
		}
	}
	return strings.Join(parts, " y ")
}

// extMixedScopes dice si hay que mostrar la columna ALCANCE: solo cuando lo
// listado no es todo de la cuenta (la cabecera ya lo dice entonces).
func extMixedScopes(items []domain.Extension) bool {
	for _, e := range items {
		if e.Scope != domain.ScopeAccount {
			return true
		}
	}
	return false
}

func extAnyShared(items []domain.Extension) bool {
	for _, e := range items {
		if e.Scope == domain.ScopeMachine {
			return true
		}
	}
	return false
}

// extGroup son las extensiones de un tipo.
type extGroup struct {
	kind  domain.ExtKind
	items []domain.Extension
}

// extGroups reparte items por tipo, en el orden de los grupos (los tipos
// desconocidos, al final).
func extGroups(items []domain.Extension) []extGroup {
	var out []extGroup
	for _, k := range extKinds(items) {
		out = append(out, extGroup{kind: k, items: itemsOfKind(items, k)})
	}
	return out
}

// extKinds son los tipos presentes, en el orden de los grupos; los tipos
// desconocidos van al final.
func extKinds(items []domain.Extension) []domain.ExtKind {
	present := map[domain.ExtKind]bool{}
	for _, e := range items {
		present[e.Kind] = true
	}
	var out []domain.ExtKind
	for _, k := range extKindOrder {
		if present[k] {
			out = append(out, k)
			delete(present, k)
		}
	}
	for _, e := range items {
		if present[e.Kind] {
			out = append(out, e.Kind)
			delete(present, e.Kind)
		}
	}
	return out
}

func itemsOfKind(items []domain.Extension, k domain.ExtKind) []domain.Extension {
	var out []domain.Extension
	for _, e := range items {
		if e.Kind == k {
			out = append(out, e)
		}
	}
	return out
}

// extGroupTable es la tabla de un tipo. La columna ALCANCE solo sale con
// withScope.
func extGroupTable(items []domain.Extension, notes *extNotes, withScope bool) Lines {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  "+strings.Join(extColumns(withScope, "NOMBRE", "ORIGEN", "ALCANCE", "ESTADO", "AVISOS"), "\t"))
	for _, e := range items {
		cells := extColumns(withScope, text.Trunc(san(e.Name), LabelWidth), ExtOriginLabel(e.Origin), ExtScopeLabel(e),
			ExtTransferLabel(e.Transfer), Dash(extMarks(e, notes)))
		fmt.Fprintln(tw, "  "+strings.Join(cells, "\t"))
	}
	_ = tw.Flush()
	return infoLines(splitLines(b.String()))
}

// extColumns quita la tercera columna (ALCANCE) si no se muestra.
func extColumns(withScope bool, name, origin, scope, state, flags string) []string {
	if withScope {
		return []string{name, origin, scope, state, flags}
	}
	return []string{name, origin, state, flags}
}

// extMarks son las marcas de una extensión (ejecuta código, secretos) y los
// números de sus avisos.
func extMarks(e domain.Extension, notes *extNotes) string {
	marks := notes.marks(e)
	flags := extFlags(e)
	switch {
	case flags == "":
		return marks
	case marks == "":
		return flags
	}
	return flags + " " + marks
}
