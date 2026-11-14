// Package ui es la interfaz de terminal de copysse (`copysse ui`), hecha con
// Bubble Tea. Solo llama a los casos de uso de internal/app y dibuja con
// internal/present: no tiene lógica de negocio, y todo lo que hace se puede
// hacer también con la CLI (cada pantalla muestra el comando equivalente).
//
// Reglas que se respetan aquí:
//   - la TUI es el app.Confirmer y el app.Reviewer de las operaciones que
//     lanza: el plan se muestra con present.Preview y cada confirmación se
//     acepta con la tecla "s", nunca con Enter;
//   - todo texto no confiable pasa por text.Sanitize;
//   - nunca se muestran secretos (de los tokens solo se dice si existen);
//   - las operaciones largas corren fuera del bucle de Bubble Tea; mientras
//     una escribe (instalar, crear el paquete) Ctrl-C no sale;
//   - al salir se cancela el contexto y se espera a las operaciones en curso,
//     que borran sus carpetas temporales (las gestiona app/infra).
package ui

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// MinWidth y MinHeight son el tamaño mínimo de terminal soportado.
const (
	MinWidth  = 80
	MinHeight = 24
)

// Deps son los casos de uso que usa la TUI (los construye cmd/copysse).
// Credentials, Auth y Doctor son opcionales: sin ellos no se gestionan las
// credenciales nativas ni se muestran el estado de autenticación y el
// diagnóstico. La TUI se pasa a sí misma como app.Confirmer en cada llamada.
type Deps struct {
	Sessions    *app.Sessions
	Accounts    app.AccountLookup // resolver y listar cuentas (app.AccountResolver)
	Credentials *app.Credentials
	Auth        *app.Auth
	Tools       app.ToolSource
	Doctor      func(ctx context.Context) present.Lines // líneas tipadas de `copysse doctor` (present.Check)
}

// Options configura la interfaz al abrirla.
type Options struct {
	Tool    domain.ToolID // "" = domain.DefaultTool
	Account string        // "" = la principal
	Project string        // carpeta del proyecto (ruta física)
	All     bool          // empezar mostrando todos los proyectos
}

func (d Deps) check() error {
	if d.Sessions == nil || d.Accounts == nil || d.Tools == nil {
		return fmt.Errorf("%w: la TUI necesita Sessions, Accounts y Tools", app.ErrMisconfig)
	}
	return nil
}

// Run abre la interfaz y no vuelve hasta que el usuario sale. Al salir (con
// q, Ctrl-C o una señal) cancela lo pendiente y espera a que termine.
func Run(ctx context.Context, d Deps, o Options) error {
	if err := d.check(); err != nil {
		return err
	}
	m, err := newModel(ctx, d, o)
	if err != nil {
		return err
	}
	// La pantalla alternativa la pide View; NO_COLOR lo respeta newModel.
	p := tea.NewProgram(m, tea.WithContext(ctx))
	_, err = p.Run()
	m.shutdown()
	if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, tea.ErrProgramKilled) {
		return errors.New("interrumpido (se borraron los archivos temporales)")
	}
	return err
}
