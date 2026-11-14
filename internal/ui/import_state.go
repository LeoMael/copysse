package ui

import (
	"context"
	"errors"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"copysse/internal/app"
	"copysse/internal/present"
)

type impStep int

const (
	impPath     impStep = iota // pedir el archivo
	impPlanning                // ImportSessions extrayendo y planificando
	impReview                  // plan + opciones (Review pendiente)
	impEditDest                // cambiar la carpeta de destino
	impConfirm                 // pregunta de la app (Confirm pendiente)
	impApplying                // instalando
	impDone                    // resultado (bien o mal)
)

// importState es el asistente de Importar. La operación es
// app.Sessions.ImportSessions: extrae el paquete en un temporal (que borra
// al terminar), planifica, pide la revisión y cada confirmación, e instala.
// Cambiar una opción contesta "no" a la revisión y vuelve a empezar.
type importState struct {
	task
	step impStep
	path textinput.Model
	dest textinput.Model

	bundle       string // ruta absoluta del paquete
	destOverride string // --cwd ("" = la del paquete)
	withMem      bool
	withCk       bool
	noRewrite    bool
	force        bool

	preview  *app.ImportPreview
	err      error // error de abrir o planificar
	inputErr error

	result   *app.ImportResult
	applyErr error
	scroll   int
}

func (im *importState) working() bool {
	return im != nil && (im.step == impPlanning || im.step == impApplying)
}

func (m *Model) openImport() tea.Cmd {
	if !m.caps.Import {
		m.flash = san(string(m.tool)) + " no permite importar sesiones."
		return nil
	}
	im := &importState{path: newTextInput("Paquete: "), dest: newTextInput("Carpeta del proyecto: ")}
	im.path.Focus()
	m.imp = im
	m.screen = scrImport
	return nil
}

// closeImport cierra la pantalla; la operación pendiente termina (y borra su
// carpeta temporal) al recibir el "no".
func (m *Model) closeImport() tea.Cmd {
	var cmd tea.Cmd
	if m.imp != nil {
		cmd = m.imp.abandon()
	}
	m.imp = nil
	m.goMain()
	return cmd
}

// planImport lanza ImportSessions con las opciones actuales.
func (m *Model) planImport() tea.Cmd {
	im := m.imp
	im.step = impPlanning
	im.preview, im.err = nil, nil
	req := app.ImportRequest{
		DestCwd: im.destOverride, WithMemory: im.withMem, WithCheckpoints: im.withCk,
		Force: im.force, NoRewrite: im.noRewrite,
	}
	svc, tg, path := m.deps.Sessions, m.target(), im.bundle
	o, cmd := m.startOp(func(ctx context.Context, o *op) (any, error) {
		return svc.ImportSessions(ctx, path, tg, req, o)
	})
	im.start(o)
	return tea.Batch(cmd, m.startSpin())
}

// replanImport vuelve a planificar: si hay una revisión pendiente, primero la
// deja y espera a que la operación termine (borra su temporal).
func (m *Model) replanImport() tea.Cmd {
	if cmd := m.imp.restart(); cmd != nil {
		m.imp.step = impPlanning
		return cmd
	}
	if m.imp.op != nil {
		m.imp.replan = true // aún planificando: se repite al terminar
		return nil
	}
	return m.planImport()
}

// importPrompt recibe el plan (Review) o una pregunta (Confirm).
func (m *Model) importPrompt(msg promptMsg) tea.Cmd {
	im := m.imp
	if im.replan { // una opción cambió mientras se planificaba
		im.prompt = &msg
		return im.restart()
	}
	im.prompt = &msg
	if msg.confirm != nil {
		im.step = impConfirm
		return nil
	}
	im.preview, _ = msg.preview.(*app.ImportPreview)
	im.step = impReview
	return nil
}

// importDone recibe el resultado: el informe (también el de un fallo a
// mitad), o el error de planificar, que se muestra en el resumen.
func (m *Model) importDone(msg doneMsg) tea.Cmd {
	im := m.imp
	im.prompt = nil
	if im.replan {
		return m.planImport()
	}
	im.op = nil
	res, _ := msg.res.(*app.ImportResult)
	switch {
	case msg.err == nil || im.step == impApplying || (res != nil && res.Install != nil):
		im.result, im.applyErr = res, msg.err
		im.step, im.scroll = impDone, 0
		if msg.err == nil {
			return tea.Batch(m.reloadSessions(), m.startSpin())
		}
	default:
		im.err = msg.err
		im.step = impReview
	}
	return nil
}

func (m *Model) importCLI() string {
	im := m.imp
	return present.SessionImportCLI(im.bundle, m.target(), app.ImportRequest{DestCwd: im.destOverride,
		WithMemory: im.withMem, WithCheckpoints: im.withCk, NoRewrite: im.noRewrite, Force: im.force})
}

// bundlePath valida la ruta escrita del paquete (sin tocar el disco: lo
// comprueba la app al abrirlo).
func bundlePath(v string) (string, error) {
	p := absPath(v)
	if p == "" {
		return "", errors.New("indica la ruta de un archivo .copysse")
	}
	return p, nil
}
