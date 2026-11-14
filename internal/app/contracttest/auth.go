package contracttest

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// AuthFixture prepara las pruebas de app.AuthProvider. La cuenta de origen
// debe tener una sesión iniciada (credenciales en disco o en la CLI falsa) y
// Status no puede depender de la red ni de la CLI real: el Fixture pone
// delante una falsa.
type AuthFixture struct {
	// Secrets son secretos que hay en la cuenta de origen (tokens, claves).
	// Nunca pueden salir en el estado, en los avisos ni en los errores.
	Secrets []string
}

// contractSecret es el secreto que TestAuth mete en una carga no válida.
const contractSecret = "sk-CONTRATO-SECRETO"

// TestAuth comprueba app.AuthProvider:
//   - Status responde sin red (los proxies apuntan a un puerto cerrado), sin
//     error y sin escribir nada;
//   - Export no escribe nada, arma la carga de la herramienta en algún modo
//     y nunca muestra un secreto en sus avisos ni en sus errores;
//   - Import rechaza toda carga que no pasa SecretPayload.Validate sin
//     escribir nada ni ejecutar programas, con errores saneados (sin
//     caracteres de control ni el contenido de la carga).
func TestAuth(t testing.TB, newTool NewToolFunc) {
	tool, acc, fx := newTool(t)
	checkAuth(t, tool, acc, fx)
}

func checkAuth(t testing.TB, tool app.Tool, acc domain.Account, fx Fixture) {
	t.Helper()
	ap, ok := app.As[app.AuthProvider](tool)
	if !ok || fx.Auth == nil {
		t.Skip("hace falta AuthProvider y Fixture.Auth")
	}
	offline(t)
	secrets := append([]string{contractSecret}, fx.Auth.Secrets...)
	checkStatus(t, ap, acc, fx, secrets)
	p := checkAuthExport(t, ap, tool.ID(), acc, fx, secrets)
	target := acc
	if fx.NewTarget != nil {
		target = fx.NewTarget(t)
	}
	checkImportRejects(t, ap, tool.ID(), target, fx, p, secrets)
}

// offline apunta los proxies a un puerto cerrado: un cliente HTTP que los
// respete falla al instante en vez de salir a la red.
func offline(t testing.TB) {
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		t.Setenv(k, "http://127.0.0.1:9")
	}
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
}

func checkStatus(t testing.TB, ap app.AuthProvider, acc domain.Account, fx Fixture, secrets []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	before := snapshot(t, watched(acc, fx)...)
	st, err := ap.Status(ctx, acc)
	if err != nil {
		t.Errorf("Status sin red: %v", err)
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "Status")
	noSecrets(t, "Status", fmt.Sprintf("%+v", st), secrets)
}

// checkAuthExport prueba Export en los dos modos y devuelve la primera
// carga armada (con Format puesto, como hace app).
func checkAuthExport(t testing.TB, ap app.AuthProvider, id domain.ToolID, acc domain.Account, fx Fixture, secrets []string) domain.SecretPayload {
	t.Helper()
	var first *domain.SecretPayload
	before := snapshot(t, watched(acc, fx)...)
	for _, mode := range []domain.AuthMode{domain.AuthToken, domain.AuthCreds} {
		p, ws, err := ap.Export(context.Background(), acc, mode)
		for _, w := range ws {
			noSecrets(t, "un aviso de Export("+string(mode)+")", w.Text, secrets)
		}
		if err != nil {
			noSecrets(t, "el error de Export("+string(mode)+")", err.Error(), secrets)
			continue
		}
		if first == nil {
			first = &p
		}
		if p.Tool != id || p.Mode != mode || p.Data == "" {
			t.Errorf("Export(%s) armó una carga de %q en modo %q (datos: %d bytes)", mode, p.Tool, p.Mode, len(p.Data))
		}
	}
	assertUnchanged(t, before, snapshot(t, watched(acc, fx)...), "Export")
	if first == nil {
		t.Fatal("Export no armó la carga en ningún modo (token ni creds)")
	}
	if first.Format == 0 {
		first.Format = domain.SecretFormat
	}
	return *first
}

// checkImportRejects importa variantes no válidas de la carga exportada ok:
// solo Validate puede ser el motivo del rechazo.
func checkImportRejects(t testing.TB, ap app.AuthProvider, id domain.ToolID, target domain.Account, fx Fixture,
	ok domain.SecretPayload, secrets []string) {
	t.Helper()
	var log string
	if runtime.GOOS != "windows" {
		log = logCommands(t, string(id))
	}
	before := snapshot(t, watched(target, fx)...)
	for name, p := range invalidPayloads(ok) {
		if p.Validate() == nil {
			t.Fatalf("la carga %q debería fallar Validate", name)
		}
		_, err := ap.Import(context.Background(), target, p)
		if err == nil {
			t.Errorf("Import aceptó una carga que no pasa Validate (%s)", name)
			continue
		}
		noSecrets(t, "el error de Import ("+name+")", err.Error(), secrets)
	}
	assertUnchanged(t, before, snapshot(t, watched(target, fx)...), "Import de cargas no válidas")
	if calls := loggedCalls(t, log); len(calls) > 0 {
		t.Errorf("Import de cargas no válidas ejecutó:\n%s", strings.Join(calls, "\n"))
	}
}

// invalidPayloads son variantes de la carga válida ok que no pasan Validate.
func invalidPayloads(ok domain.SecretPayload) map[string]domain.SecretPayload {
	with := func(f func(*domain.SecretPayload)) domain.SecretPayload {
		p := ok
		f(&p)
		return p
	}
	return map[string]domain.SecretPayload{
		"formato futuro":           with(func(p *domain.SecretPayload) { p.Format = domain.SecretFormat + 98 }),
		"herramienta mal formada":  with(func(p *domain.SecretPayload) { p.Tool = "Mal\x1b[31m" }),
		"modo desconocido":         with(func(p *domain.SecretPayload) { p.Mode = "raro\x1b[2J" }),
		"sin datos":                with(func(p *domain.SecretPayload) { p.Data = "" }),
		"token con salto de línea": with(func(p *domain.SecretPayload) { p.Mode, p.Data = domain.AuthToken, contractSecret+"\n\x1b[2J" }),
	}
}

// noSecrets falla si s contiene algún secreto o un carácter de control
// (salvo salto de línea y tabulador).
func noSecrets(t testing.TB, what, s string, secrets []string) {
	t.Helper()
	noSecretIn(t, what, s, secrets)
	if i := strings.IndexFunc(s, isControl); i >= 0 {
		t.Errorf("%s no está saneado (carácter de control %q): %q", what, s[i], s)
	}
}

// noSecretIn falla si s contiene algún secreto (sin mostrarlo).
func noSecretIn(t testing.TB, what, s string, secrets []string) {
	t.Helper()
	for _, sec := range secrets {
		if sec != "" && strings.Contains(s, sec) {
			t.Errorf("%s muestra un secreto", what)
		}
	}
}

func isControl(r rune) bool {
	return (r < 0x20 && r != '\n' && r != '\t') || (r >= 0x7f && r < 0xa0)
}
