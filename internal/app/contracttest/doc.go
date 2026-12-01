// Package contracttest tiene las pruebas de contrato que todo adaptador de
// herramienta debe pasar (principio de sustitución de Liskov). Cada
// adaptador las llama desde sus propias pruebas:
//
//	func TestContract(t *testing.T) {
//		contracttest.TestAll(t, func(t testing.TB) (app.Tool, domain.Account, contracttest.Fixture) {
//			home := t.TempDir() // ... dejar sesiones de prueba en home
//			return claude.New(...), domain.Account{Tool: "claude", Name: domain.DefaultAccount, Home: home},
//				contracttest.Fixture{SessionIDs: ids, Cwd: cwd, NewTarget: newEmptyAccount,
//					Auth: &contracttest.AuthFixture{Secrets: tokens}}
//		})
//	}
//
// TestAll elige las pruebas por los puertos que implementa la herramienta.
// Cada prueba suelta (TestCatalog, TestAuth, TestImportDeclined…) recibe un
// testing.TB: con Record se ejecuta en el mismo proceso para comprobar que
// un adaptador defectuoso la hace fallar (pruebas de mutación).
//
// Las pruebas solo usan los puertos de app y, para instalar, el app.Installer
// real (infra/installer, que ejecuta con infra/fsx): así comprueban lo mismo
// que ejecutará la app. No usan internal/app/apptest,
// que es solo para archivos _test.go.
package contracttest

import (
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Fixture describe los datos que el adaptador dejó preparados en la cuenta.
type Fixture struct {
	// SessionIDs son sesiones que existen en la cuenta (mejor dos o más, con
	// fechas distintas). Todas cuelgan de Cwd.
	SessionIDs []string
	// Cwd es la carpeta del proyecto de esas sesiones.
	Cwd string
	// NewTarget crea otra cuenta vacía de la misma herramienta en la que
	// importar. nil = se omiten las pruebas de importación.
	NewTarget func(t testing.TB) domain.Account
	// DestCwd es la carpeta del proyecto en el destino ("" = Cwd).
	DestCwd string
	// Bundles es el BundleIO real (infra/bundle). nil = un paquete en
	// carpeta que instala las entradas con infra/installer (DirBundles).
	Bundles app.BundleIO
	// Watch son carpetas extra que no deben cambiar al planificar.
	Watch []string
	// Auth prepara TestAuth. nil = se omite.
	Auth *AuthFixture
}

func (f Fixture) destCwd() string {
	if f.DestCwd != "" {
		return f.DestCwd
	}
	return f.Cwd
}

// NewToolFunc prepara un adaptador, la cuenta con los datos de prueba y su Fixture.
type NewToolFunc func(t testing.TB) (app.Tool, domain.Account, Fixture)

// TestAll ejecuta las pruebas de contrato de los puertos que implementa la herramienta.
func TestAll(t *testing.T, newTool NewToolFunc) {
	t.Helper()
	tool, _, _ := newTool(t)
	caps := app.Capabilities(tool)
	t.Run("Tool", func(t *testing.T) { TestTool(t, newTool) })
	if caps.Sessions {
		t.Run("Catalog", func(t *testing.T) { TestCatalog(t, newTool) })
	}
	if caps.Export {
		t.Run("Exporter", func(t *testing.T) { TestExporter(t, newTool) })
	}
	if caps.Import && caps.Export {
		runImportTests(t, tool, caps, newTool)
	}
	if caps.Credentials {
		t.Run("Credentials", func(t *testing.T) { TestCredentials(t, newTool) })
	}
	if caps.Auth {
		t.Run("Auth", func(t *testing.T) { TestAuth(t, newTool) })
	}
	if _, ok := app.As[app.AccountProvisioner](tool); ok {
		t.Run("Provisioner", func(t *testing.T) { TestProvisioner(t, newTool) })
	}
	if caps.Hub {
		t.Run("Hub", func(t *testing.T) { TestHub(t, newTool) })
	}
	if _, ok := app.As[app.ChatCatalog](tool); ok {
		t.Run("Chats", func(t *testing.T) { TestChats(t, newTool) })
	}
	if _, ok := app.As[app.SessionForker](tool); ok {
		t.Run("Fork", func(t *testing.T) { TestFork(t, newTool) })
	}
}

// runImportTests ejecuta las pruebas de importación que corresponden a los
// puertos de la herramienta (que también exporta).
func runImportTests(t *testing.T, tool app.Tool, caps domain.Capabilities, newTool NewToolFunc) {
	t.Helper()
	if caps.NativeImport {
		t.Run("NativeImporter", func(t *testing.T) { TestNativeImporter(t, newTool) })
	} else {
		t.Run("Importer", func(t *testing.T) { TestImporter(t, newTool) })
	}
	t.Run("ImportDeclined", func(t *testing.T) { TestImportDeclined(t, newTool) })
	if _, project := app.As[app.ProjectImporter](tool); project {
		t.Run("ImportUnconfirmed", func(t *testing.T) { TestImportUnconfirmed(t, newTool) })
	}
	if !caps.NativeImport && caps.Sessions {
		t.Run("RoundTrip", func(t *testing.T) { TestRoundTrip(t, newTool) })
	}
}

// TestTool comprueba lo mínimo de app.Tool: ID válido y layout coherente.
func TestTool(t testing.TB, newTool NewToolFunc) {
	tool, acc, _ := newTool(t)
	if !tool.ID().Valid() {
		t.Fatalf("ID() = %q, no es una herramienta conocida", tool.ID())
	}
	if acc.Tool != "" && acc.Tool != tool.ID() {
		t.Errorf("la cuenta de prueba es de %q, la herramienta es %q", acc.Tool, tool.ID())
	}
	l := tool.Layout()
	if l != nil {
		home, err := l.Home(domain.DefaultAccount)
		if err != nil || home == "" {
			t.Errorf("Layout().Home(default) = %q, %v; se espera una carpeta", home, err)
		}
	}
	if r, ok := app.As[app.Resumer](tool); ok {
		checkResumer(t, r, acc)
	}
}

// checkResumer exige una orden no vacía cuyo primer elemento es el
// lanzador, y variables con forma KEY=VALUE.
func checkResumer(t testing.TB, r app.Resumer, acc domain.Account) {
	t.Helper()
	argv, env := r.ResumeArgs(acc, "abc")
	if len(argv) == 0 || argv[0] == "" {
		t.Errorf("ResumeArgs devolvió una orden vacía: %q", argv)
	}
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); !ok || k == "" {
			t.Errorf("ResumeArgs: variable sin forma KEY=VALUE: %q", kv)
		}
	}
}
