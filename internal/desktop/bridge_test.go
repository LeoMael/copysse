package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// holds dice si v (recorriendo punteros, structs, mapas, slices e
// interfaces, también campos no exportados) contiene una cadena con secret.
// No entra en los context.Context: su estado interno lo protege su propio
// mutex (la goroutine de la operación lo cambia al esperar o cancelar) y el
// puente solo deriva contextos de cancelación, sin valores.
func holds(v reflect.Value, secret string, seen map[uintptr]bool) bool {
	if v.Kind() == reflect.Interface && v.Type() == reflect.TypeFor[context.Context]() {
		return false
	}
	switch v.Kind() {
	case reflect.String:
		return strings.Contains(v.String(), secret)
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return false
		}
		if v.Kind() == reflect.Pointer {
			if seen[v.Pointer()] {
				return false
			}
			seen[v.Pointer()] = true
		}
		return holds(v.Elem(), secret, seen)
	case reflect.Struct:
		for i := range v.NumField() {
			if holds(v.Field(i), secret, seen) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if holds(v.Index(i), secret, seen) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			if holds(k, secret, seen) || holds(v.MapIndex(k), secret, seen) {
				return true
			}
		}
	}
	return false
}

// TestSecretsNotRetained: el token y la frase de paso llegan al caso de uso
// y no quedan en el puente ni salen en ningún evento.
func TestSecretsNotRetained(t *testing.T) {
	const token, pass = "sk-ant-oat01-SECRETO-token", "frase de paso SECRETA"
	h := newHarness(t)
	h.auth.export = func(ctx context.Context, c app.Confirmer) (*app.AuthExportResult, error) {
		_ = c.(app.Reviewer).Review(ctx, &app.AuthPreview{Action: app.AuthExportFile, Dest: "/home/u/x.copysse-auth"})
		if ok, err := c.Confirm(ctx, domain.Confirmation{ID: domain.ConfirmCreate, Text: "¿Continuar?"}); err != nil || !ok {
			return nil, app.ErrCanceled
		}
		return &app.AuthExportResult{Path: "/home/u/x.copysse-auth"}, nil
	}
	var seen []event
	if _, err := h.api.StartTokenInstall("claude", "", token); err != nil {
		t.Fatal(err)
	}
	seen = append(seen, h.ev.next(t, EventDone))
	id, err := h.api.StartAuthExport("claude", "", "token", "", pass)
	if err != nil {
		t.Fatal(err)
	}
	seen = append(seen, h.ev.next(t, EventReview))
	q := h.ev.next(t, EventConfirm)
	seen = append(seen, q)
	// Con la operación en curso (esperando Answer): su estado, leído con los
	// mismos cerrojos que usa el puente (a.mu para el registro, o.mu para las
	// preguntas pendientes), no guarda ningún secreto.
	h.assertNoSecrets(t, token, pass)
	_ = h.api.Answer(id, q.payload.(ConfirmEvent).ConfirmID, true)
	seen = append(seen, h.ev.next(t, EventDone))
	if h.auth.gotToken != token || h.auth.gotPass != pass {
		t.Fatalf("el caso de uso no recibió el secreto: %q %q", h.auth.gotToken, h.auth.gotPass)
	}
	// Tras el evento final la operación ya salió del registro.
	if _, ok := h.api.lookup(id); ok {
		t.Errorf("la operación %s sigue registrada tras op:done", id)
	}
	h.assertNoSecrets(t, token, pass)
	for _, e := range seen {
		if js := jsonOf(t, e.payload); strings.Contains(js, token) || strings.Contains(js, pass) {
			t.Errorf("el secreto sale en %s: %s", e.name, js)
		}
	}
}

// assertNoSecrets falla si el registro de operaciones o d.Shell guardan
// alguno de los secretos. Recorre cada operación con su o.mu tomado (y el
// registro con a.mu), así que no compite con la goroutine de la operación:
// lo demás de op (id, events, ctx, cancel) no cambia tras start.
func (h *harness) assertNoSecrets(t *testing.T, secrets ...string) {
	t.Helper()
	h.api.mu.Lock()
	defer h.api.mu.Unlock()
	for _, s := range secrets {
		for id, o := range h.api.ops {
			o.mu.Lock()
			found := holds(reflect.ValueOf(o).Elem(), s, map[uintptr]bool{})
			o.mu.Unlock()
			if found {
				t.Errorf("la operación %s guarda el secreto %q", id, s)
			}
		}
		if holds(reflect.ValueOf(h.api).Elem().FieldByName("d").FieldByName("Shell"), s, map[uintptr]bool{}) {
			t.Errorf("el puente guarda el secreto %q", s)
		}
	}
}

// TestErrorMapping: los errores de los métodos síncronos llegan en español
// y saneados, con el contexto que añade la app.
func TestErrorMapping(t *testing.T) {
	h := newHarness(t)
	pe := &fs.PathError{Op: "open", Path: "/x/\x1b[31mrojo.copysse", Err: fs.ErrNotExist}
	h.sess.inspect = func(string) (*app.BundleInspection, error) {
		return nil, fmt.Errorf("abrir el paquete: %w", pe)
	}
	_, err := h.api.InspectBundle("/x")
	if err == nil || strings.Contains(err.Error(), "\x1b") || !strings.HasPrefix(err.Error(), "abrir el paquete: no existe /x/") ||
		strings.Contains(err.Error(), "no such file") {
		t.Fatalf("error %q", err)
	}
	cases := map[error]string{
		context.Canceled:                                             "Cancelado.",
		fmt.Errorf("x: %w", app.ErrCanceled):                         "Cancelado.",
		&fs.PathError{Op: "open", Path: "/p", Err: fs.ErrPermission}: "no tienes permiso sobre /p",
		errors.New("línea 1\nlínea\x07 2"):                           "línea 1\nlínea? 2",
	}
	for in, want := range cases {
		if got := userMessage(in); got != want {
			t.Errorf("userMessage(%v) = %q, se esperaba %q", in, got, want)
		}
	}
	if _, err := h.api.Sessions("claude", "", "", false); err == nil || err.Error() != errNoProject.Error() {
		t.Errorf("sin proyecto: %v", err)
	}
}

func TestToolsAndArrays(t *testing.T) {
	h := newHarness(t)
	ts, err := h.api.Tools()
	if err != nil || len(ts) != 2 {
		t.Fatalf("%v %+v", err, ts)
	}
	if ts[0].Name != "Fake claude" || !ts[0].Detected || ts[0].Version != "1.2.3" || !ts[0].Caps.Sessions || ts[0].Caps.Export {
		t.Errorf("tool: %+v", ts[0])
	}
	if !ts[1].Experimental {
		t.Errorf("agy debería ser experimental: %+v", ts[1])
	}
	if js := jsonOf(t, ts[0].AuthModes); js != "[]" {
		t.Errorf("authModes sin AuthProvider = %s", js)
	}
	h.sess.list = func(app.SessionQuery) (*app.SessionList, error) { return &app.SessionList{}, nil }
	l, err := h.api.Sessions("claude", "", "", true)
	if err != nil || jsonOf(t, l) != `{"items":[],"warnings":[]}` {
		t.Errorf("lista vacía: %v %s", err, jsonOf(t, l))
	}
	pi, err := h.api.ProvisionItems("claude")
	if err != nil || jsonOf(t, pi) != `{"all":[],"defaults":[]}` {
		t.Errorf("provision: %v %s", err, jsonOf(t, pi))
	}
	if p, _ := h.api.PickFile("t", "*.copysse"); p != "/elegido" {
		t.Errorf("PickFile = %q", p)
	}
}

func TestInspectAndDefaults(t *testing.T) {
	h := newHarness(t)
	h.sess.inspect = func(string) (*app.BundleInspection, error) {
		return &app.BundleInspection{Known: true, LocalVersion: "2.0", LocalFound: true,
			Manifest: app.Manifest{Tool: "claude", ToolVersion: "1.0", CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
				Source:   app.SourceHost{OS: "darwin", Hostname: "mac\x1b[2J"},
				Sessions: []domain.Session{{ID: "s1", Title: "hola", Size: 5}}, WithMemory: true}}, nil
	}
	s, err := h.api.InspectBundle("/p.copysse")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.SourceHost, "\x1b") || s.CreatedAt != "2026-01-02T03:04:05Z" ||
		len(s.Sessions) != 1 || s.Sessions[0].Title != "hola" || !s.HasMemory || !strings.Contains(jsonOf(t, s.Lines), "versión") {
		t.Errorf("resumen: %+v", s)
	}
	p, err := h.api.DefaultAuthExportPath("claude", "", "token")
	if err != nil || p != "/home/u/cuenta-claude-default-20261114-1030.copysse-auth" {
		t.Errorf("ruta de credenciales %q %v", p, err)
	}
}

// TestAuthImportOffersDelete: tras importar, como la CLI, se ofrece borrar
// el archivo con una pregunta normal (no de peligro). "No" lo conserva y
// recuerda borrarlo; "sí" lo borra con Auth.RemoveFile; si falla el borrado,
// la importación sigue hecha y se avisa.
func TestAuthImportOffersDelete(t *testing.T) {
	const file = "/media/usb/x.copysse-auth"
	cases := []struct {
		name      string
		yes       bool
		removeErr error
		want      []string
		removed   int
	}{
		{"no", false, nil, []string{"Recuerda borrar " + file}, 0},
		{"sí", true, nil, []string{"Borrado " + file}, 1},
		{"falla", true, fs.ErrPermission, []string{"no se pudo", "Recuerda borrar " + file}, 0},
	}
	for _, c := range cases {
		h := newHarness(t)
		h.auth.removeErr = c.removeErr
		h.auth.imp = func(context.Context, app.Confirmer) (*app.AuthInstallResult, error) {
			return &app.AuthInstallResult{Preview: &app.AuthPreview{Account: domain.Account{Name: "default"}},
				Result: &app.AuthImportResult{Mode: domain.AuthCreds}}, nil
		}
		id, err := h.api.StartAuthImport(file, "claude", "", "frase de paso")
		if err != nil {
			t.Fatal(err)
		}
		q := h.ev.next(t, EventConfirm).payload.(ConfirmEvent)
		if q.Danger || !strings.Contains(q.Question.Text, file) {
			t.Errorf("%s: pregunta = %+v", c.name, q)
		}
		_ = h.api.Answer(id, q.ConfirmID, c.yes)
		js := jsonOf(t, h.ev.next(t, EventDone).payload)
		for _, w := range c.want {
			if !strings.Contains(js, w) {
				t.Errorf("%s: falta %q en %s", c.name, w, js)
			}
		}
		if len(h.auth.removed) != c.removed {
			t.Errorf("%s: borrados = %v", c.name, h.auth.removed)
		}
	}
	// Si la importación falla, no se pregunta nada.
	h := newHarness(t)
	if _, err := h.api.StartAuthImport(file, "claude", "", "frase de paso"); err != nil {
		t.Fatal(err)
	}
	h.ev.next(t, EventError)
}

// La cuenta sin carpeta se etiqueta con present, como en la CLI.
func TestAccountWithoutHome(t *testing.T) {
	r := app.OverviewRow{Account: domain.Account{Tool: "claude", Name: "zeta", Home: "/home/u/.z"}}
	if got := accountOf(r).Auth; got != "sin carpeta" {
		t.Errorf("Auth = %q", got)
	}
}

// LoggedIn sale de domain.AuthStatus, no de la etiqueta: solo cuenta lo
// verificado por la herramienta.
func TestAccountLoggedIn(t *testing.T) {
	main := domain.Account{Tool: "claude", Name: domain.DefaultAccount, IsDefault: true}
	cases := []struct {
		name string
		row  app.OverviewRow
		want bool
	}{
		{"iniciada", app.OverviewRow{Account: main, HomeExists: true, Status: &domain.AuthStatus{Verified: true, LoggedIn: true, Method: "x"}}, true},
		{"sin verificar", app.OverviewRow{Account: main, HomeExists: true, Status: &domain.AuthStatus{LoggedIn: true}}, false},
		{"sin sesión", app.OverviewRow{Account: main, HomeExists: true, Status: &domain.AuthStatus{Verified: true}}, false},
		{"error", app.OverviewRow{Account: main, Status: &domain.AuthStatus{Verified: true, LoggedIn: true}, StatusErr: fs.ErrNotExist}, false},
		{"sin estado", app.OverviewRow{Account: main}, false},
	}
	for _, c := range cases {
		if got := accountOf(c.row).LoggedIn; got != c.want {
			t.Errorf("%s: LoggedIn = %v", c.name, got)
		}
	}
}

// SessionClosed: la cuenta usa una sesión copiada (creds) y la herramienta
// confirma que ya no hay sesión; la etiqueta es la de la CLI.
func TestAccountSessionClosed(t *testing.T) {
	creds := domain.Account{Tool: "codex", Name: "w", Home: "/w", AuthMode: domain.AuthCreds}
	closed := &domain.AuthStatus{Verified: true}
	cases := []struct {
		name string
		row  app.OverviewRow
		want bool
	}{
		{"creds sin sesión", app.OverviewRow{Account: creds, HomeExists: true, Status: closed}, true},
		{"creds con sesión", app.OverviewRow{Account: creds, HomeExists: true, Status: &domain.AuthStatus{Verified: true, LoggedIn: true}}, false},
		{"creds sin verificar", app.OverviewRow{Account: creds, HomeExists: true, Status: &domain.AuthStatus{}}, false},
		{"creds con error", app.OverviewRow{Account: creds, HomeExists: true, Status: closed, StatusErr: fs.ErrNotExist}, false},
		{"creds sin carpeta", app.OverviewRow{Account: creds, Status: closed}, false},
		{"llave sin sesión", app.OverviewRow{Account: domain.Account{Tool: "claude", Name: "w", AuthMode: domain.AuthToken}, HomeExists: true, Status: closed}, false},
		{"sin modo", app.OverviewRow{Account: domain.Account{Tool: "claude", Name: "w"}, HomeExists: true, Status: closed}, false},
	}
	for _, c := range cases {
		got := accountOf(c.row)
		if got.SessionClosed != c.want || (c.want && (got.Auth != "sesión cerrada" || got.LoggedIn)) {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
	b, err := json.Marshal(accountOf(cases[0].row))
	if err != nil || !strings.Contains(string(b), `"sessionClosed":true`) {
		t.Errorf("JSON: %s %v", b, err)
	}
}

// authTool gestiona el inicio de sesión (app.AuthProvider); tokenTool además
// genera tokens (app.TokenGenerator).
type authTool struct{ fakeTool }

func (authTool) Status(context.Context, domain.Account) (domain.AuthStatus, error) {
	return domain.AuthStatus{}, nil
}
func (authTool) Export(context.Context, domain.Account, domain.AuthMode) (domain.SecretPayload, []domain.Warning, error) {
	return domain.SecretPayload{}, nil, nil
}
func (authTool) Import(context.Context, domain.Account, domain.SecretPayload) (*app.AuthImportResult, error) {
	return nil, nil
}

type tokenTool struct{ authTool }

func (tokenTool) GenerateToken(context.Context, domain.Account) error { return nil }
func (tokenTool) TokenSetupIntro(domain.Account) string               { return "" }

// orderedTool recomienda creds para la principal (Claude en Windows).
type orderedTool struct{ tokenTool }

func (orderedTool) PreferredAuthModes(domain.Account) []domain.AuthMode {
	return []domain.AuthMode{domain.AuthCreds, domain.AuthToken}
}

func TestAuthModesOf(t *testing.T) {
	cases := map[string]struct {
		tool app.Tool
		want string
	}{
		"ninguno":     {fakeTool{id: "agy"}, "[]"},
		"creds":       {authTool{fakeTool{id: "codex"}}, `["creds"]`},
		"token+creds": {tokenTool{authTool{fakeTool{id: "claude"}}}, `["token","creds"]`},
		"ordenados":   {orderedTool{tokenTool{authTool{fakeTool{id: "claude"}}}}, `["creds","token"]`},
	}
	for name, c := range cases {
		if got := jsonOf(t, authModesOf(c.tool)); got != c.want {
			t.Errorf("%s: %s, se esperaba %s", name, got, c.want)
		}
	}
}

// El email y su origen pasan al DTO; sin email no hay origen.
func TestAccountEmailSource(t *testing.T) {
	main := domain.Account{Tool: "claude", Name: domain.DefaultAccount, IsDefault: true}
	st := func(email string, src domain.EmailSource) *domain.AuthStatus {
		return &domain.AuthStatus{Verified: true, LoggedIn: true, ViaToken: true, Email: email, EmailSource: src}
	}
	cases := []struct {
		name        string
		row         app.OverviewRow
		email, from string
	}{
		{"estado", app.OverviewRow{Account: main, HomeExists: true, Status: st("a@b.c", domain.EmailFromStatus)}, "a@b.c", "status"},
		{"guardada", app.OverviewRow{Account: main, HomeExists: true, Status: st("a@b.c", domain.EmailFromStored)}, "a@b.c", "stored"},
		{"recordado", app.OverviewRow{Account: main, HomeExists: true, Status: st("a@b.c", domain.EmailFromRemembered)}, "a@b.c", "remembered"},
		{"sin email", app.OverviewRow{Account: main, HomeExists: true, Status: st("", domain.EmailFromStored)}, "", ""},
		{"error", app.OverviewRow{Account: main, Status: st("a@b.c", domain.EmailFromStatus), StatusErr: fs.ErrNotExist}, "", ""},
	}
	for _, c := range cases {
		if got := accountOf(c.row); got.Email != c.email || got.EmailSource != c.from {
			t.Errorf("%s: email=%q emailSource=%q", c.name, got.Email, got.EmailSource)
		}
	}
	b, err := json.Marshal(accountOf(cases[1].row))
	if err != nil || !strings.Contains(string(b), `"emailSource":"stored"`) {
		t.Errorf("JSON = %s %v", b, err)
	}
}

// TestDesktopHints: los errores y resultados de la app dicen acciones de la
// ventana, no comandos de copysse (present.HintDesktop); la CLI no cambia.
func TestDesktopHints(t *testing.T) {
	h := newHarness(t)
	bad := app.WithSteps(errors.New("la llave guardada de la cuenta 2 no vale: no la exporto. Créala de nuevo con "+
		"copysse auth token setup --account 2 o inicia sesión con copysse account login 2"),
		"la llave guardada de la cuenta 2 no vale: no la exporto", app.StepForgetBadToken, app.StepLogin, app.StepNewToken)
	h.auth.export = func(context.Context, app.Confirmer) (*app.AuthExportResult, error) {
		return nil, fmt.Errorf("exportar: %w", bad)
	}
	if _, err := h.api.StartAuthExport("claude", "2", "token", "", "frase de paso larga"); err != nil {
		t.Fatal(err)
	}
	js := jsonOf(t, h.ev.next(t, EventError).payload)
	want := "Ve a Este equipo → Olvidar llave no válida, y luego Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."
	if !strings.Contains(js, want) || strings.Contains(js, "copysse auth") || strings.Contains(js, "copysse account") {
		t.Errorf("op:error = %s", js)
	}
	login := app.WithSteps(fmt.Errorf("`claude auth login` no terminó bien; inicia sesión a mano: ejecuta `claude2` y "+
		"escribe /login: %w", app.ErrFallback), "`claude auth login` no terminó bien", app.StepLogin, app.StepNewToken)
	if got := userMessage(fmt.Errorf("iniciar sesión en la cuenta 2: %w", login)); got != "iniciar sesión en la cuenta 2: "+
		"`claude auth login` no terminó bien. Ve a Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso." {
		t.Errorf("inicio de sesión a mano = %q", got)
	}
	if !strings.Contains(login.Error(), "/login") {
		t.Error("la CLI perdió su pista")
	}
}
