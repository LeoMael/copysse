package desktop

import (
	"context"
	"errors"
	"io/fs"
	"strings"

	"copysse/internal/app"
	"copysse/internal/infra/secret"
	"copysse/internal/present"
)

// desktopOpts: los planes y resultados se dibujan sin las pistas de opciones
// de la CLI y con los siguientes pasos como acciones de la app
// (present.HintDesktop), nunca como comandos.
var desktopOpts = present.PlanOptions{NoCLIHints: true, Hints: present.HintDesktop}

// errNoProject es el error de Sessions sin carpeta ni "todas".
var errNoProject = errors.New("elige la carpeta del proyecto o marca «todas»")

// canceled dice si err es una cancelación (un "No", Cancel o el cierre de
// la ventana) y no un fallo. Cancelar un borrado a medias
// (app.ErrRemovalUnknown) sí lo es: no se sabe si se borró, y hay que decirlo.
func canceled(err error) bool {
	if errors.Is(err, app.ErrRemovalUnknown) {
		return false
	}
	return errors.Is(err, app.ErrCanceled) || errors.Is(err, context.Canceled) ||
		errors.Is(err, secret.ErrInterrupted)
}

// userMessage es el texto de err para el frontend: en español, con los
// siguientes pasos como acciones de la app (present.ErrorText) y saneado
// línea a línea. Las cancelaciones y los errores de E/S del sistema (que Go
// da en inglés) se traducen; el contexto en español que añade la app se
// conserva.
func userMessage(err error) string {
	switch {
	case err == nil:
		return ""
	case canceled(err):
		return "Cancelado."
	case errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, app.ErrRemovalUnknown):
		return "Se agotó el tiempo de espera."
	}
	msg := present.ErrorText(err, present.HintDesktop)
	var pe *fs.PathError
	if errors.As(err, &pe) {
		if es := pathErrorES(pe); es != "" {
			msg = strings.Replace(msg, pe.Error(), es, 1)
		}
	}
	ls := strings.Split(msg, "\n")
	for i, l := range ls {
		ls[i] = san(l)
	}
	return strings.Join(ls, "\n")
}

// pathErrorES traduce los errores de archivo más comunes ("" = no se sabe).
func pathErrorES(pe *fs.PathError) string {
	switch {
	case errors.Is(pe, fs.ErrNotExist):
		return "no existe " + pe.Path
	case errors.Is(pe, fs.ErrPermission):
		return "no tienes permiso sobre " + pe.Path
	case errors.Is(pe, fs.ErrExist):
		return "ya existe " + pe.Path
	}
	return ""
}

// userError es err listo para rechazar la promesa de Wails (que lo envía
// como string), o nil.
func userError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(userMessage(err))
}
