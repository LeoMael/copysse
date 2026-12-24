package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// ErrConflicts: la vuelta se hizo, pero hay archivos con conflictos que
// resolver a mano (código 4).
var ErrConflicts = errors.New("hay conflictos que resolver a mano")

// HandoffBackRequest es `copysse handoff back`.
type HandoffBackRequest struct {
	Server     string
	ID         string
	ProjectDir string
	Stop       bool // cerrar el agente si sigue en marcha (cuando lleve un rato sin actividad)
	KeepRemote bool // no limpiar el servidor (el traspaso queda guardado aquí como Kept)
	KeepAuth   bool // dejar la llave instalada en la cuenta del servidor (confirmación de peligro)
}

// HandoffBackPreview es lo que va a hacer Back.
type HandoffBackPreview struct {
	Record   domain.HandoffRecord
	Live     domain.HandoffLive
	Server   domain.Server
	Clean    bool
	KeepAuth bool
	// Stop: el agente sigue en marcha y, con --stop, se cerrará después de
	// confirmar (antes, nada cambia en el servidor).
	Stop bool
	// Memory, si no es nil, es lo nuevo que trae la memoria del proyecto
	// (se rellena tras bajar la vuelta, antes de escribir nada).
	Memory *HandoffMemory
}

// HandoffMemory es lo que la memoria que vuelve añadiría aquí.
type HandoffMemory struct {
	Dir   string   // carpeta de la memoria del proyecto aquí
	Lines int      // líneas nuevas en los archivos que se fusionan (MEMORY.md)
	Files []string // archivos nuevos (relativos a Dir)
}

func (*HandoffBackPreview) isPreview() {}

// HandoffBackResult es el resultado de Back.
type HandoffBackResult struct {
	Record  domain.HandoffRecord
	Merge   domain.MergeResult
	Chat    string // replaced | forked | installed | returned
	ForkID  string // con forked: lo que había aquí sigue entero con este id
	Cleaned bool
	// Kept: el servidor se quedó como estaba y el traspaso sigue guardado
	// aquí (otro Back trae lo nuevo y limpia).
	Kept bool
	// Memory es domain.MemoryUnchanged, MemoryInstalled o MemorySkipped
	// ("" si no trajo memoria o ya había vuelto).
	Memory   string
	Warnings []domain.Warning
	Preview  *HandoffBackPreview
	// Saved es la versión que se guardó en el workspace del que salió (nil si
	// no salió de ninguno o no se pudo: un aviso lo dice).
	Saved *domain.HandoffOrigin

	memorySHA string // la memoria que trajo (la base de la próxima vuelta)
}

// HandoffConflicts es el error de una vuelta con conflictos: lleva el
// resultado (código 4).
type HandoffConflicts struct{ Result *HandoffBackResult }

func (e *HandoffConflicts) Error() string {
	return fmt.Sprintf("%s: %s", ErrConflicts, text.Pluralf(len(e.Result.Merge.Conflicts), "%d archivo", "%d archivos"))
}

// Is hace que errors.Is(err, ErrConflicts) funcione.
func (e *HandoffConflicts) Is(target error) bool { return target == ErrConflicts }

// Back trae el trabajo de vuelta (§5.7): con el agente cerrado allí, el
// servidor hace la foto de vuelta y la manda con la conversación; aquí se
// combina con lo que cambiara entretanto sin perder nada (respaldo antes de
// volver y rama con la historia del servidor), la conversación vuelve (o,
// si también cambió aquí, lo de aquí queda como rama) y, salvo
// --keep-remote, el servidor queda sin carpeta, sin conversación y sin
// llave.
func (h *Handoff) Back(ctx context.Context, req HandoffBackRequest, c Confirmer) (*HandoffBackResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: falta Confirmer", ErrMisconfig)
	}
	if err := checkKeepAuth(req); err != nil {
		return nil, err
	}
	rec, srv, live, err := h.backTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	if req.KeepAuth, err = keepAuth(req, rec); err != nil {
		return nil, err
	}
	pv, err := h.backGate(ctx, req, rec, srv, live, c)
	if err != nil {
		return nil, err
	}
	if pv.Clean {
		rec.KeepAuth = pv.KeepAuth // por si la limpieza se queda a medias (cleanFailed)
	}
	res := &HandoffBackResult{Record: *rec, Chat: ChatReturned}
	if !rec.Returned {
		if res, err = h.bringBack(ctx, rec, srv, pv, c); err != nil {
			return nil, err
		}
		h.rebase(ctx, rec, res)
		h.saveOrigin(ctx, rec, res, c)
	}
	res.Preview = pv
	if err := h.finish(ctx, req, rec, srv, res); err != nil {
		return res, err
	}
	if len(res.Merge.Conflicts) > 0 {
		return res, &HandoffConflicts{Result: res}
	}
	return res, nil
}

// backGate enseña la vista previa y pregunta; solo con todo confirmado, si
// el agente sigue en marcha (--stop), lo cierra: una vista previa (código 3)
// no cambia nada en el servidor.
func (h *Handoff) backGate(ctx context.Context, req HandoffBackRequest, rec *domain.HandoffRecord, srv domain.Server, live *domain.HandoffLive, c Confirmer) (*HandoffBackPreview, error) {
	pv := &HandoffBackPreview{Record: *rec, Live: *live, Server: srv, Clean: !req.KeepRemote, KeepAuth: req.KeepAuth,
		Stop: live.State == domain.HandoffRunning}
	if err := gateAsk(ctx, c, pv, backAsks(pv)...); err != nil {
		return nil, err
	}
	if pv.Stop {
		got, err := h.stop(ctx, srv, rec)
		if err != nil {
			return nil, err
		}
		pv.Live = *got
	}
	return pv, nil
}

func checkKeepAuth(req HandoffBackRequest) error {
	if req.KeepAuth && req.KeepRemote {
		return WithSteps(usageError("--keep-auth no vale con --keep-remote: con --keep-remote el servidor se queda como está"),
			"la llave no se puede dejar allí si el servidor se queda como está")
	}
	return nil
}

// keepAuth es si la llave se queda allí: con --keep-auth (que exige que
// viajara una) o porque una vuelta con --keep-auth se quedó a medias y la
// llave pudo quedar ya instalada: la repetición la deja también, y lo
// dice, aunque no lleve --keep-auth.
func keepAuth(req HandoffBackRequest, rec *domain.HandoffRecord) (bool, error) {
	if req.KeepAuth && rec.Auth != domain.HandoffAuthToken {
		return false, WithSteps(usageError("--keep-auth: a este traspaso no viajó ninguna llave de acceso"),
			"a este traspaso no viajó ninguna llave de acceso")
	}
	return req.KeepAuth || rec.KeepAuth && !req.KeepRemote, nil
}

// backAsks: traer de vuelta (normal) y, con --keep-auth, dejar la llave
// allí (de peligro: dura un año y la puede usar quien entre en esa cuenta).
// Si ya se aceptó en la vuelta que se quedó a medias, no se pregunta otra
// vez: la llave pudo quedar ya instalada.
func backAsks(pv *HandoffBackPreview) []domain.Confirmation {
	stop := ""
	if pv.Stop {
		stop = " El agente sigue trabajando allí: se cerrará cuando termine su respuesta."
	}
	asks := []domain.Confirmation{{ID: domain.ConfirmHandoffBack, Text: fmt.Sprintf("¿Traer de vuelta el trabajo de %s "+
		"(%s y la conversación)? Lo que cambiaste aquí se conserva.%s%s", pv.Server.Name,
		text.Pluralf(pv.Live.Changes, "%d cambio", "%d cambios"), savedText(pv.Record.Origin), stop)}}
	if pv.KeepAuth && pv.Clean && !pv.Record.KeepAuth {
		asks = append(asks, domain.Confirmation{ID: domain.ConfirmKeepAuth, Danger: true, Text: fmt.Sprintf("Tu llave de "+
			"acceso, que dura un año, se quedará instalada en la cuenta %s de %s: quien entre en esa cuenta podrá usarla "+
			"hasta que la quites de esa cuenta en el servidor (copysse auth forget, allí). ¿Dejarla?", pv.Record.RemoteAccount,
			pv.Server.Name)})
	}
	return asks
}

// backTarget elige el traspaso y comprueba que el agente ya no trabaja: sin
// --stop, uno en marcha es el código 7; con --stop se cierra, pero solo
// después de confirmar (Back): aquí no se cambia nada en el servidor. Si el
// trabajo ya había vuelto (Returned), solo falta limpiar: no se pregunta
// nada al servidor, porque una limpieza a medias pudo dejar la carpeta de
// trabajo rota.
func (h *Handoff) backTarget(ctx context.Context, req HandoffBackRequest) (*domain.HandoffRecord, domain.Server, *domain.HandoffLive, error) {
	rec, err := h.backRecord(ctx, req)
	if err != nil {
		return nil, domain.Server{}, nil, err
	}
	srv, err := h.server(ctx, rec.Server)
	if err != nil {
		return nil, domain.Server{}, nil, err
	}
	if rec.Returned {
		return rec, srv, &domain.HandoffLive{ID: rec.ID, State: domain.HandoffMissing}, nil
	}
	live, err := h.live(ctx, srv, rec)
	if err == nil && live.State == domain.HandoffRunning && !req.Stop {
		err = busyError("el agente sigue trabajando en %s: espera a que termine su respuesta y ciérralo (engánchate "+
			"con la orden de «copysse handoff status») o usa --stop", srv.Name)
	}
	if err == nil {
		err = h.chatClosed(ctx, rec)
	}
	if err != nil {
		return nil, domain.Server{}, nil, err
	}
	return rec, srv, live, nil
}

// backRecord es el traspaso por id o el único del proyecto.
func (h *Handoff) backRecord(ctx context.Context, req HandoffBackRequest) (*domain.HandoffRecord, error) {
	root := ""
	if req.ID == "" && req.ProjectDir != "" {
		var err error
		if _, root, err = h.projectRoot(ctx, req.ProjectDir); err != nil {
			return nil, err
		}
	}
	return h.findRecord(ctx, req.Server, req.ID, root)
}

// chatClosed: la conversación no puede estar abierta aquí al volver.
func (h *Handoff) chatClosed(ctx context.Context, rec *domain.HandoffRecord) error {
	if lc, _ := h.localChat(ctx, rec); lc != nil && lc.session.Running {
		return fmt.Errorf("%w: cierra la conversación en este equipo antes de traerla de vuelta", ErrChatOpen)
	}
	return nil
}

func (h *Handoff) live(ctx context.Context, srv domain.Server, rec *domain.HandoffRecord) (*domain.HandoffLive, error) {
	list, err := h.d.Link.States(ctx, srv, rec.Bin, []string{rec.ID})
	if err != nil {
		return nil, err
	}
	for _, l := range list {
		if l.ID == rec.ID {
			return &l, nil
		}
	}
	return &domain.HandoffLive{ID: rec.ID, State: domain.HandoffMissing}, nil
}

// stop (--stop, ya confirmado): el servidor cierra el agente cuando lleva
// un rato sin actividad.
func (h *Handoff) stop(ctx context.Context, srv domain.Server, rec *domain.HandoffRecord) (*domain.HandoffLive, error) {
	if err := h.d.Link.Quit(ctx, srv, rec.Bin, rec.ID); err != nil {
		return nil, err
	}
	live, err := h.live(ctx, srv, rec)
	if err == nil && live.State == domain.HandoffRunning {
		err = busyError("el agente no se cerró en %s", srv.Name)
	}
	return live, err
}

// cleanWarnings son los avisos de la limpieza del servidor: las otras
// conversaciones de la carpeta de trabajo, que se borraron con ella, y lo
// que no se tocó por ser un enlace (rutas del servidor: se sanean).
func cleanWarnings(srv domain.Server, got *HandoffCleaned) []domain.Warning {
	var out []domain.Warning
	if got.Others > 0 {
		out = append(out, domain.Warning{Code: domain.WarnHandoffOthers, Text: fmt.Sprintf("en la carpeta de trabajo de "+
			"%s había %s (empezadas allí, p. ej. tras /clear): se borraron con ella y no vuelven", srv.Name,
			text.Pluralf(got.Others, "%d conversación más", "%d conversaciones más"))})
	}
	if len(got.Skipped) > 0 {
		out = append(out, domain.Warning{Code: domain.WarnHandoffSkipped, Text: fmt.Sprintf("en %s no se tocó %s: no "+
			"es un archivo normal o está tras un enlace, y puede guardar restos del traspaso en claro (quítalos allí a mano)",
			srv.Name, text.Trunc(text.Sanitize(strings.Join(got.Skipped, ", ")), 400))})
	}
	return out
}
