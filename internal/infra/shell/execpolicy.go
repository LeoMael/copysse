package shell

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"copysse/internal/app"
	"copysse/internal/infra/sys"
	"copysse/internal/infra/text"
)

// policyTimeout limita cada consulta a powershell.exe (arranca en ~1 s;
// con antivirus, bastante más).
const policyTimeout = 20 * time.Second

// ExecPolicy consulta y cambia la directiva de ejecución de Windows
// PowerShell 5.1 (powershell.exe), la que decide si carga profile.ps1
// (app.ExecPolicy). Siempre -NoProfile: nunca se ejecuta el perfil del
// usuario para preguntar por él.
type ExecPolicy struct {
	Runner sys.Runner
	Bin    string // "" = powershell.exe
}

var _ app.ExecPolicy = ExecPolicy{}

func (e ExecPolicy) bin() string {
	if e.Bin != "" {
		return e.Bin
	}
	return "powershell.exe"
}

func (e ExecPolicy) run(ctx context.Context, script string) (string, error) {
	out, err := e.Runner.Run(ctx, sys.Cmd{Bin: e.bin(), Timeout: policyTimeout,
		Args: []string{"-NoProfile", "-NonInteractive", "-Command", script}})
	if err != nil {
		return "", err
	}
	if out.ExitCode != 0 {
		return "", fmt.Errorf("powershell terminó con código %d: %s", out.ExitCode, cut(string(out.Stderr)))
	}
	return strings.TrimSpace(string(out.Stdout)), nil
}

// ExecutionPolicy es la directiva efectiva (Get-ExecutionPolicy).
func (e ExecPolicy) ExecutionPolicy(ctx context.Context) (string, error) {
	s, err := e.run(ctx, "Get-ExecutionPolicy")
	if err != nil {
		return "", err
	}
	if s == "" {
		return "", errors.New("Get-ExecutionPolicy no respondió nada")
	}
	return text.Sanitize(s), nil
}

// AllowLocalScripts fija RemoteSigned para el usuario y comprueba que la
// directiva efectiva lo permita (una directiva de grupo puede impedirlo).
func (e ExecPolicy) AllowLocalScripts(ctx context.Context) error {
	if _, err := e.run(ctx, "Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned -Force"); err != nil {
		return fmt.Errorf("cambiar la directiva de ejecución: %w", err)
	}
	p, err := e.ExecutionPolicy(ctx)
	if err != nil {
		return err
	}
	if app.PolicyBlocksProfile(p) {
		return fmt.Errorf("la directiva sigue siendo %s: probablemente la fija una directiva de grupo del equipo", p)
	}
	return nil
}

// cut deja la primera línea y como mucho 200 caracteres.
func cut(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return text.Sanitize(s)
}

var _ app.PolicyLocker = ExecPolicy{}

// policyScopes son los ámbitos de directiva de grupo, por prioridad.
var policyScopes = []string{"MachinePolicy", "UserPolicy"}

// PolicyLock dice si una directiva de grupo fija una directiva que impide
// cargar el perfil (app.PolicyLocker): esas no se pueden cambiar con
// -Scope CurrentUser.
func (e ExecPolicy) PolicyLock(ctx context.Context) (scope, value string, err error) {
	s, err := e.run(ctx, `"{0} {1}" -f (Get-ExecutionPolicy -Scope MachinePolicy), (Get-ExecutionPolicy -Scope UserPolicy)`)
	if err != nil {
		return "", "", err
	}
	f := strings.Fields(s)
	for i, sc := range policyScopes {
		if i < len(f) && f[i] != "Undefined" && app.PolicyBlocksProfile(f[i]) {
			return sc, text.Sanitize(f[i]), nil
		}
	}
	return "", "", nil
}
