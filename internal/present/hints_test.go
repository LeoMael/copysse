package present

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

func TestDesktopSteps(t *testing.T) {
	tests := []struct {
		steps []app.NextStep
		want  string
	}{
		{[]app.NextStep{app.StepForgetBadToken, app.StepLogin, app.StepNewToken},
			"Ve a Este equipo → Olvidar llave no válida, y luego Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."},
		{[]app.NextStep{app.StepLogin, app.StepNewToken}, "Ve a Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."},
		{[]app.NextStep{app.StepNewToken}, "Ve a Llevar → Cuenta → Llave de acceso."},
		{[]app.NextStep{app.StepForgetBadToken}, "Ve a Este equipo → Olvidar llave no válida."},
		{[]app.NextStep{app.StepRecopyToken, app.StepAutoToken},
			"Vuelve a copiar solo la llave, entera, o ve a Llevar → Cuenta → Llave de acceso → Crear la llave automáticamente."},
		{[]app.NextStep{app.StepHandoffs}, "Ve a Servidor → Sesiones."},
		{[]app.NextStep{app.StepNewToken, app.StepHandoffLogin},
			"Ve a Llevar → Cuenta → Llave de acceso, o elige «Iniciaré sesión yo allí» en «Tu cuenta allí»."},
		{[]app.NextStep{"desconocido"}, ""},
		{nil, ""},
	}
	for _, tt := range tests {
		if got := DesktopSteps(tt.steps); got != tt.want {
			t.Errorf("DesktopSteps(%v) =\n %q\nquiero\n %q", tt.steps, got, tt.want)
		}
	}
}

// TestErrorTextStyles: la CLI dice el error tal cual (con sus comandos); el
// escritorio cambia solo la pista por las acciones de la app y conserva el
// contexto de fuera y errors.Is.
func TestErrorTextStyles(t *testing.T) {
	inner := app.WithSteps(fmt.Errorf("la llave guardada de la cuenta 2 no vale: no la exporto. Créala de nuevo con "+
		"copysse auth token setup --account 2 o inicia sesión con copysse account login 2: %w", app.ErrFallback),
		"la llave guardada de la cuenta 2 no vale: no la exporto",
		app.StepForgetBadToken, app.StepLogin, app.StepNewToken)
	err := fmt.Errorf("exportar la cuenta 2: %w", inner)
	cli := ErrorText(err, HintCLI)
	if cli != err.Error() || !strings.Contains(cli, "copysse auth token setup --account 2") {
		t.Errorf("CLI = %q", cli)
	}
	desk := ErrorText(err, HintDesktop)
	want := "exportar la cuenta 2: la llave guardada de la cuenta 2 no vale: no la exporto. Ve a Este equipo → " +
		"Olvidar llave no válida, y luego Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."
	if desk != want {
		t.Errorf("escritorio =\n %q\nquiero\n %q", desk, want)
	}
	if !errors.Is(err, app.ErrFallback) {
		t.Error("se perdió errors.Is")
	}
	bare := fmt.Errorf("pasar el trabajo: %w", app.WithSteps(errors.New("uso incorrecto: el proyecto no es un "+
		"repositorio git: usa --snapshot rsync"), "el proyecto no es un repositorio git"))
	if got := ErrorText(bare, HintDesktop); got != "pasar el trabajo: el proyecto no es un repositorio git" {
		t.Errorf("sin pasos, el escritorio solo dice lo que pasó: %q", got)
	}
	plain := errors.New("otra cosa: copysse doctor")
	if ErrorText(plain, HintDesktop) != plain.Error() || ErrorText(nil, HintDesktop) != "" {
		t.Error("un error sin pasos cambió")
	}
	if got := ErrorText(app.WithSteps(errors.New("x: copysse y"), "x", "desconocido"), HintDesktop); got != "x" {
		t.Errorf("sin pasos conocidos = %q", got)
	}
}

// TestResultHintStyles: los resultados que muestra la app de escritorio
// dicen acciones de la ventana con HintDesktop y comandos por defecto.
func TestResultHintStyles(t *testing.T) {
	acc := domain.Account{Tool: domain.ToolClaude, Name: "2", Command: "claude2"}
	desk := PlanOptions{Hints: HintDesktop}
	install := &app.AuthInstallResult{Preview: &app.AuthPreview{Account: acc},
		Result: &app.AuthImportResult{Mode: domain.AuthToken}, ToolName: "Claude Code",
		Status: &domain.AuthStatus{Verified: true, LoggedIn: true, FormatOnly: true, Method: "oauth_token"}}
	rows := []app.AccountAuth{{Account: acc, Status: domain.AuthStatus{FormatOnly: true, LoggedIn: true}}}
	cases := []struct {
		name      string
		cli, desk Lines
		cliWant   string
		deskWant  string
	}{
		{"instalar llave", AuthInstallResult(install), AuthInstallResultWith(install, desk),
			"copysse auth status --live --account 2", "Gestión → Cuentas → Comprobar con el servicio"},
		{"comprobación rechazada", LiveCheck(&app.LiveCheck{Account: acc, Probe: app.LiveProbe{Outcome: app.LiveRejected}}),
			LiveCheckWith(&app.LiveCheck{Account: acc, Probe: app.LiveProbe{Outcome: app.LiveRejected}}, desk),
			"copysse account login 2", "Ve a Gestión → Cuentas → Iniciar sesión o Llevar → Cuenta → Llave de acceso."},
		{"llave olvidada", FixResult(&app.FixResult{Fix: app.DoctorFix{Kind: app.FixForgetToken, Tool: domain.ToolClaude, Account: "2"}}),
			FixResultWith(&app.FixResult{Fix: app.DoctorFix{Kind: app.FixForgetToken, Tool: domain.ToolClaude, Account: "2"}}, desk),
			"copysse account login 2", "Gestión → Cuentas → Iniciar sesión"},
		{"varias cuentas", AddManyResult(manyResult(acc)), AddManyResultWith(manyResult(acc), desk),
			"copysse account login NOMBRE", "ve a Gestión → Cuentas → Iniciar sesión, o importa su archivo de cuenta en Traer → De un archivo."},
		{"archivo de cuenta", AuthExportResult(&app.AuthExportResult{Path: "/u/x.copysse-auth", Preview: &app.AuthPreview{Account: acc}}),
			AuthExportResultWith(&app.AuthExportResult{Path: "/u/x.copysse-auth", Preview: &app.AuthPreview{Account: acc}}, desk),
			"copysse auth import /u/x.copysse-auth --account 2", "ve a Traer → De un archivo"},
		{"estado", AuthStatusTable(rows), AuthStatusTableWith(rows, desk), "añade --live", "Gestión → Cuentas → Comprobar con el servicio"},
	}
	for _, c := range cases {
		cli, d := joined(c.cli), joined(c.desk)
		if !strings.Contains(cli, c.cliWant) {
			t.Errorf("%s (CLI) sin %q:\n%s", c.name, c.cliWant, cli)
		}
		if !strings.Contains(d, c.deskWant) || strings.Contains(d, "copysse auth") || strings.Contains(d, "copysse account") ||
			strings.Contains(d, "--live") {
			t.Errorf("%s (escritorio) sin %q o con comandos:\n%s", c.name, c.deskWant, d)
		}
	}
}

func manyResult(acc domain.Account) *app.AddManyResult {
	return &app.AddManyResult{Items: []app.AddManyItem{{Result: &app.AddAccountResult{Preview: &app.AccountPreview{Account: acc}}}}}
}

// Los pasos de los errores de servidores y de elegir conversación.
func TestDesktopServerSteps(t *testing.T) {
	for st, want := range map[app.NextStep]string{app.StepServers: "Ve a Servidor.", app.StepTeams: "Ve a Servidor → Grupos.",
		app.StepPickChat:    "Elige otra conversación.",
		app.StepPickProject: "Elige la carpeta de ese proyecto o úsala sin proyecto."} {
		if got := DesktopSteps([]app.NextStep{st}); got != want {
			t.Errorf("%s: %q, se esperaba %q", st, got, want)
		}
	}
}
