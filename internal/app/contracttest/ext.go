package contracttest

import (
	"context"
	"fmt"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
)

// ExtFixture describe las extensiones que el adaptador dejó preparadas.
type ExtFixture struct {
	// Keys son claves (domain.ExtKey) de extensiones de usuario que existen
	// en la cuenta y que se pueden copiar (TransferFiles o TransferMerge).
	Keys []string
	// NewTarget crea otra cuenta vacía de la misma herramienta en la que
	// planificar la instalación. nil = se omite TestExtWriter.
	NewTarget func(t testing.TB) domain.Account
	// Roots son carpetas fuera de la cuenta donde el adaptador puede escribir
	// (p. ej. las de alcance machine, aisladas por la prueba). Se vigilan y se
	// admiten como destino.
	Roots []string
}

// NewExtToolFunc prepara un adaptador, la cuenta con las extensiones de
// prueba y su ExtFixture.
type NewExtToolFunc func(t testing.TB) (app.Tool, domain.Account, ExtFixture)

// TestExtensions ejecuta las pruebas de contrato de los puertos de
// extensiones que implementa la herramienta.
func TestExtensions(t *testing.T, newTool NewExtToolFunc) {
	t.Helper()
	tool, _, _ := newTool(t)
	if _, ok := app.As[app.ExtensionCatalog](tool); ok {
		t.Run("ExtCatalog", func(t *testing.T) { TestExtCatalog(t, newTool) })
	}
	if _, ok := app.As[app.ExtensionReader](tool); ok {
		t.Run("ExtReader", func(t *testing.T) { TestExtReader(t, newTool) })
	}
	if _, ok := app.As[app.ExtensionWriter](tool); ok {
		t.Run("ExtWriter", func(t *testing.T) { TestExtWriter(t, newTool) })
	}
}

// TestExtCatalog comprueba app.ExtensionCatalog: listar no escribe nada,
// cada fila es coherente (tipo, origen, alcance, clave), nada que no sea del
// usuario o del proyecto se ofrece como copiable y las extensiones del
// Fixture aparecen.
func TestExtCatalog(t testing.TB, newTool NewExtToolFunc) {
	tool, acc, fx := newTool(t)
	checkExtCatalog(t, tool, acc, fx)
}

func checkExtCatalog(t testing.TB, tool app.Tool, acc domain.Account, fx ExtFixture) {
	t.Helper()
	cat, ok := app.As[app.ExtensionCatalog](tool)
	if !ok {
		t.Skip("la herramienta no implementa ExtensionCatalog")
	}
	roots := append([]string{acc.Home}, fx.Roots...)
	before := snapshot(t, roots...)
	list, err := cat.ListExtensions(context.Background(), acc, app.ExtQuery{IncludeInfoOnly: true})
	if err != nil {
		t.Fatalf("ListExtensions(IncludeInfoOnly): %v", err)
	}
	seen := map[string]bool{}
	for _, e := range list.Items {
		checkExtRow(t, tool.ID(), acc, e)
		id := fmt.Sprintf("%s|%s|%s|%s", e.Key, e.Origin, e.Scope, e.Project)
		if seen[id] {
			t.Errorf("extensión repetida: %s", id)
		}
		seen[id] = true
	}
	for _, k := range fx.Keys {
		if !hasExtKey(list.Items, k) {
			t.Errorf("ListExtensions no devuelve la extensión %s", k)
		}
	}
	checkNoInfoByDefault(t, cat, acc)
	assertUnchanged(t, before, snapshot(t, roots...), "listar extensiones")
}

// checkNoInfoByDefault exige que, sin IncludeInfoOnly, no salgan filas
// informativas.
func checkNoInfoByDefault(t testing.TB, cat app.ExtensionCatalog, acc domain.Account) {
	t.Helper()
	list, err := cat.ListExtensions(context.Background(), acc, app.ExtQuery{})
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	for _, e := range list.Items {
		if e.Transfer == domain.TransferInfo {
			t.Errorf("%s es solo informativa y salió sin IncludeInfoOnly", e.Key)
		}
	}
}

// checkExtRow comprueba la coherencia de una fila del inventario.
func checkExtRow(t testing.TB, id domain.ToolID, acc domain.Account, e domain.Extension) {
	t.Helper()
	if e.Tool != id {
		t.Errorf("%s con Tool %q, se espera %q", e.Key, e.Tool, id)
	}
	if !e.Kind.Valid() || !e.Origin.Valid() || !e.Scope.Valid() || !e.Transfer.Valid() {
		t.Errorf("fila con valores desconocidos: kind=%q origin=%q scope=%q transfer=%q", e.Kind, e.Origin, e.Scope, e.Transfer)
	}
	if e.Name == "" || e.Key != domain.ExtKey(e.Kind, e.Name) {
		t.Errorf("Key %q no es ExtKey(%s, %q)", e.Key, e.Kind, e.Name)
	}
	checkExtScope(t, acc, e)
	switch e.Origin {
	case domain.OriginSynced, domain.OriginPlugin, domain.OriginBuiltin, domain.OriginManaged:
		if e.Transfer == domain.TransferFiles || e.Transfer == domain.TransferMerge {
			t.Errorf("%s (origen %s) no es del usuario y no puede ofrecerse como copiable (%s)", e.Key, e.Origin, e.Transfer)
		}
	}
}

func checkExtScope(t testing.TB, acc domain.Account, e domain.Extension) {
	t.Helper()
	switch e.Scope {
	case domain.ScopeAccount:
		if e.Account != acc.Name {
			t.Errorf("%s es de alcance account y tiene Account %q, se espera %q", e.Key, e.Account, acc.Name)
		}
	case domain.ScopeMachine, domain.ScopeProject:
		if e.Account != "" {
			t.Errorf("%s es de alcance %s y no debe llevar cuenta (%q)", e.Key, e.Scope, e.Account)
		}
	}
	if (e.Scope == domain.ScopeProject) != (e.Project != "") {
		t.Errorf("%s: Project %q no concuerda con el alcance %s", e.Key, e.Project, e.Scope)
	}
}

func hasExtKey(items []domain.Extension, key string) bool {
	for _, e := range items {
		if e.Key == key {
			return true
		}
	}
	return false
}

// TestExtReader comprueba app.ExtensionReader: leer no escribe nada, devuelve
// una carga por extensión pedida, con la forma que corresponde a su tipo,
// rutas relativas seguras y un hash igual al del catálogo; una extensión
// inexistente es un error.
func TestExtReader(t testing.TB, newTool NewExtToolFunc) {
	tool, acc, fx := newTool(t)
	checkExtReader(t, tool, acc, fx)
}

func checkExtReader(t testing.TB, tool app.Tool, acc domain.Account, fx ExtFixture) {
	t.Helper()
	rd, ok := app.As[app.ExtensionReader](tool)
	if !ok {
		t.Skip("la herramienta no implementa ExtensionReader")
	}
	refs, listed := fixtureRefs(t, tool, acc, fx)
	roots := append([]string{acc.Home}, fx.Roots...)
	before := snapshot(t, roots...)
	payloads, _, err := rd.ReadExtensions(context.Background(), acc, refs)
	if err != nil {
		t.Fatalf("ReadExtensions: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, roots...), "leer extensiones")
	if len(payloads) != len(refs) {
		t.Fatalf("ReadExtensions devuelve %d cargas para %d extensiones", len(payloads), len(refs))
	}
	for _, p := range payloads {
		checkPayload(t, p, listed[p.Ext.Key])
	}
	checkRefScopes(t, rd, acc, refs)
	missing := []domain.ExtRef{{Kind: domain.ExtSkill, Name: "no-existe-0000", Origin: domain.OriginUser}}
	if got, _, err := rd.ReadExtensions(context.Background(), acc, missing); err == nil && len(got) > 0 {
		t.Errorf("ReadExtensions(inexistente) devuelve %d cargas sin error", len(got))
	}
}

// checkRefScopes: una referencia con alcance nunca lee la de otro: o la de ese
// alcance, o un error.
func checkRefScopes(t testing.TB, rd app.ExtensionReader, acc domain.Account, refs []domain.ExtRef) {
	t.Helper()
	for _, r := range refs {
		for _, sc := range []domain.ExtScope{domain.ScopeAccount, domain.ScopeMachine} {
			r.Scope = sc
			got, _, err := rd.ReadExtensions(context.Background(), acc, []domain.ExtRef{r})
			if err == nil && (len(got) != 1 || got[0].Ext.Scope != sc) {
				t.Errorf("ReadExtensions(%s de alcance %s) devuelve otra: %+v", r.Key(), sc, got)
			}
		}
	}
}

// fixtureRefs convierte las claves del Fixture en referencias, usando el
// catálogo. También devuelve las filas por clave.
func fixtureRefs(t testing.TB, tool app.Tool, acc domain.Account, fx ExtFixture) ([]domain.ExtRef, map[string]domain.Extension) {
	t.Helper()
	cat, ok := app.As[app.ExtensionCatalog](tool)
	if !ok {
		t.Skip("la herramienta no implementa ExtensionCatalog")
	}
	if len(fx.Keys) == 0 {
		t.Skip("ExtFixture.Keys está vacío")
	}
	list, err := cat.ListExtensions(context.Background(), acc, app.ExtQuery{})
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	byKey := map[string]domain.Extension{}
	var refs []domain.ExtRef
	for _, e := range list.Items {
		byKey[e.Key] = e
	}
	for _, k := range fx.Keys {
		e, ok := byKey[k]
		if !ok {
			t.Fatalf("ListExtensions no devuelve la extensión %s del Fixture", k)
		}
		refs = append(refs, e.Ref())
	}
	return refs, byKey
}

// checkPayload comprueba que la carga tiene la forma de su tipo y concuerda
// con la fila del catálogo.
func checkPayload(t testing.TB, p domain.ExtPayload, row domain.Extension) {
	t.Helper()
	key := p.Ext.Key
	if key != domain.ExtKey(p.Ext.Kind, p.Ext.Name) || key != row.Key {
		t.Errorf("carga con clave %q que no concuerda con %q", key, row.Key)
	}
	switch p.Ext.Kind {
	case domain.ExtMCP:
		if p.MCP == nil || !p.MCP.Transport.Valid() || len(p.Files) > 0 || p.Plugin != nil {
			t.Errorf("%s: un MCP lleva solo MCPServer con transporte stdio o http", key)
		}
	case domain.ExtPlugin:
		if p.Plugin == nil || len(p.Files) > 0 || p.MCP != nil {
			t.Errorf("%s: un plugin viaja por referencia, sin archivos", key)
		}
	default:
		checkPayloadFiles(t, p, row)
	}
}

func checkPayloadFiles(t testing.TB, p domain.ExtPayload, row domain.Extension) {
	t.Helper()
	key := p.Ext.Key
	if len(p.Files) == 0 {
		t.Errorf("%s: la carga no trae archivos", key)
	}
	for _, f := range p.Files {
		if err := extkit.ValidRelPath(f.Path); err != nil {
			t.Errorf("%s: %v", key, err)
		}
		if extkit.IsEphemeral(f.Path) {
			t.Errorf("%s: el archivo efímero %s no debe viajar", key, f.Path)
		}
	}
	if row.Hash != "" && extkit.HashTree(p.Files) != row.Hash {
		t.Errorf("%s: el hash del catálogo no es el de los archivos leídos", key)
	}
}
