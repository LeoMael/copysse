package present

import (
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// Cada estado del comando de una cuenta remite al arreglo de Diagnóstico
// con su mismo texto de botón.
func TestCommandAccess(t *testing.T) {
	if CommandAccess(nil) != nil {
		t.Error("nil")
	}
	cases := []struct {
		ca   app.CommandAccess
		kind Kind
		sub  string
	}{
		{app.CommandAccess{Command: "claude2"}, KindWarn, "«Activar comandos claude2»"},
		{app.CommandAccess{Command: "claude2", Launcher: true, PathKnown: true, CanAddPath: true, BinDir: `C:\u\.local\bin`},
			KindWarn, "«Añadir al PATH»"},
		{app.CommandAccess{Command: "claude2", Launcher: true, PathKnown: true, PathHint: "export PATH=x"}, KindWarn, "export PATH=x"},
		{app.CommandAccess{Command: "claude2", Launcher: true, PathKnown: true, OnPath: true}, KindOK, "funciona en cualquier terminal"},
	}
	for _, c := range cases {
		ls := CommandAccess(&c.ca)
		if len(ls) != 1 || ls[0].Kind != c.kind || !hasLine(ls, c.sub) {
			t.Errorf("%+v: %+v", c.ca, ls)
		}
	}
}

// La llave en la principal sin funciones de shell: el resultado no dice
// solo "Verificado", dice qué usa el `claude` normal.
func TestAuthInstallResultBareAndForgotten(t *testing.T) {
	main := domain.Account{Tool: domain.ToolClaude, Name: domain.DefaultAccount, IsDefault: true}
	r := &app.AuthInstallResult{Preview: &app.AuthPreview{Account: main},
		Result: &app.AuthImportResult{Mode: domain.AuthToken, Warnings: []domain.Warning{{Code: domain.WarnLaunchPath, Text: "el `claude` normal no usará esta llave"}}},
		Status: &domain.AuthStatus{Verified: true, LoggedIn: true, Method: "oauth_token"},
		Bare:   &domain.AuthStatus{Verified: true, LoggedIn: true, Method: "claude.ai", Email: "viejo@x"}}
	ls := AuthInstallResult(r)
	if !hasLine(ls, "Verificado con la llave (solo desde una terminal con copysse activado)") ||
		!hasLine(ls, "Sin la llave, el `claude` normal (CMD, Git Bash, los IDE) usa: claude.ai (viejo@x).") ||
		!hasLine(ls, "no usará esta llave") {
		t.Errorf("líneas: %+v", ls)
	}
	r = &app.AuthInstallResult{Preview: &app.AuthPreview{Account: domain.Account{Tool: domain.ToolClaude, Name: "w", Command: "claude-w"}},
		Result: &app.AuthImportResult{Mode: domain.AuthCreds}, TokenBackup: "/bk/claude-w.token",
		Access: &app.CommandAccess{Command: "claude-w", Launcher: true, PathKnown: true, OnPath: true}}
	ls = AuthInstallResult(r)
	if !hasLine(ls, "Llave guardada olvidada (copia en /bk/claude-w.token)") || !hasLine(ls, "`claude-w` funciona en cualquier terminal") {
		t.Errorf("líneas: %+v", ls)
	}
}

func TestShellInitLaunchersAndPath(t *testing.T) {
	r := &app.ShellInitResult{Files: []string{"/s.sh"},
		Launchers: &app.LauncherReport{BinDir: "/h/.local/bin", Commands: []string{"claude2", "claude3"}, Missing: []string{"claude3"},
			Removed: []string{"/h/.local/bin/claude4"}},
		PathPlan: &app.PathPlan{Dir: "/h/.local/bin", Changed: true}}
	ls := ShellInit(r)
	if !hasLine(ls, "Comandos de las cuentas en /h/.local/bin: claude2") || !hasLine(ls, "Sin comando de terminal todavía: claude3") ||
		!hasLine(ls, "Comandos quitados: /h/.local/bin/claude4") || !hasLine(ls, "copysse shell-init --install") {
		t.Errorf("líneas: %+v", ls)
	}
	if PathInstalled(r.PathPlan, &app.PathResult{Changed: true, Backup: "/bk/p"}) == nil || PathInstalled(nil, nil) != nil {
		t.Error("PathInstalled")
	}
	for _, k := range []app.FixKind{app.FixInstallLaunchers, app.FixUserPath, app.FixExecPolicy, app.FixInstallRC} {
		if len(FixResult(&app.FixResult{Fix: app.DoctorFix{Kind: k, Path: "/x"}, Written: []string{"/p"}})) == 0 {
			t.Errorf("FixResult %d sin líneas", k)
		}
	}
}
