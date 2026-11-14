package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/fsx"
)

// ErrNoTokenPather indica que la Integration se construyó sin TokenPather.
var ErrNoTokenPather = errors.New("integración de shell sin ruta de tokens (falta TokenPather)")

// Integration implementa app.ShellIntegration. Se construye con
// NewIntegration: Tokens es obligatorio (no hay valor por defecto). Lo
// propio de cada herramienta sale de sus puertos: la variable de la carpeta
// (Layout().EnvVar) y la del token (app.TokenEnvVarer).
type Integration struct {
	Tools  app.ToolSource  // herramientas registradas (binario, EnvVar y TokenEnvVar)
	Tokens app.TokenPather // obligatorio: ruta del archivo de token de cada cuenta
	RC     string          // archivo de arranque; "" = DefaultRC()
	// OwnLauncher, opcional, dice si un ejecutable es un lanzador de copysse
	// (no cuenta como programa tapado por una función).
	OwnLauncher func(path string) bool
	// Policy, opcional (Windows), es la directiva de ejecución de PowerShell:
	// si impide el perfil, Installed es false aunque esté la línea.
	Policy app.ExecPolicy

	goos     string                       // "" = runtime.GOOS (pruebas)
	lookPath func(string) (string, error) // nil = exec.LookPath (pruebas)
}

var (
	_ app.ShellIntegration = (*Integration)(nil)
	_ app.ShellStatus      = (*Integration)(nil)
)

// NewIntegration construye la integración con sus dos dependencias.
func NewIntegration(tools app.ToolSource, tokens app.TokenPather) *Integration {
	return &Integration{Tools: tools, Tokens: tokens}
}

// Render devuelve el contenido del archivo de funciones de un shell ("zsh",
// "bash" o "pwsh"), sin la BOM de shell.ps1.
func (i *Integration) Render(accs []domain.Account, sh string) (string, error) {
	fns, err := i.Functions(accs)
	if err != nil {
		return "", err
	}
	if sh == PowerShell {
		return renderPS(fns), nil
	}
	return renderSh(fns, sh), nil
}

// fileContent es lo que se escribe: Render más, en shell.ps1, la BOM.
func (i *Integration) fileContent(accs []domain.Account, sh string) (string, error) {
	s, err := i.Render(accs, sh)
	if err != nil {
		return "", err
	}
	if sh == PowerShell {
		s = utf8BOM + s
	}
	return s, nil
}

// Regenerate escribe shell.zsh, shell.bash y shell.ps1 (0644, de forma
// atómica; la carpeta queda 0700) y devuelve sus rutas. Si alguna cuenta no
// es válida no escribe nada.
func (i *Integration) Regenerate(ctx context.Context, accs []domain.Account) ([]string, error) {
	contents := make([]string, len(Shells))
	for n, sh := range Shells {
		c, err := i.fileContent(accs, sh)
		if err != nil {
			return nil, fmt.Errorf("generar las funciones de %s: %w", sh, err)
		}
		contents[n] = c
	}
	var paths []string
	for n, sh := range Shells {
		if err := ctx.Err(); err != nil {
			return paths, err
		}
		p, err := ShellFile(sh)
		if err != nil {
			return paths, err
		}
		if err := writeShellFile(p, contents[n]); err != nil {
			return paths, err
		}
		paths = append(paths, p)
	}
	return paths, nil
}

func writeShellFile(p, content string) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("crear %s: %w", dir, err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("permisos de %s: %w", dir, err)
	}
	return fsx.WriteAtomic(p, []byte(content), 0o644)
}

// UpToDate indica si los archivos generados existen y coinciden con accs.
func (i *Integration) UpToDate(_ context.Context, accs []domain.Account) (bool, error) {
	for _, sh := range Shells {
		want, err := i.fileContent(accs, sh)
		if err != nil {
			return false, err
		}
		p, err := ShellFile(sh)
		if err != nil {
			return false, err
		}
		got, err := os.ReadFile(p)
		if err != nil || string(got) != want {
			return false, nil
		}
	}
	return true, nil
}

// Installed indica si el archivo de arranque (i.RC o DefaultRC) ya carga las
// funciones con la línea actual. En Windows, sin i.RC, tienen que cargarlas
// todas las ediciones de PowerShell presentes y la directiva de ejecución
// (Policy) permitir el perfil. Si no se sabe qué shell usa el usuario
// ($SHELL vacío o no soportado) responde false sin error.
func (i *Integration) Installed(ctx context.Context) (bool, error) {
	rc := i.RC
	if rc == "" {
		var err error
		if rc, err = defaultRC(i.os(), i.look()); err != nil {
			return false, nil
		}
		if eds := i.psProfiles(rc); eds != nil {
			return i.installedEditions(ctx, eds)
		}
	}
	_, current, err := RCStatus(rc)
	return current, err
}
