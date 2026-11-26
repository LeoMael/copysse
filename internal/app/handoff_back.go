package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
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
	KeepRemote bool // no limpiar el servidor
	KeepAuth   bool // dejar la llave instalada en la cuenta del servidor
}

// HandoffBackPreview es lo que va a hacer Back.
type HandoffBackPreview struct {
	Record   domain.HandoffRecord
	Live     domain.HandoffLive
	Server   domain.Server
	Clean    bool
	KeepAuth bool
}

func (*HandoffBackPreview) isPreview() {}

// HandoffBackResult es el resultado de Back.
type HandoffBackResult struct {
	Record  domain.HandoffRecord
	Merge   domain.MergeResult
	Chat    string // replaced | forked | installed | returned
	ForkID  string // con forked: lo que había aquí sigue entero con este id
	Cleaned bool
	Preview *HandoffBackPreview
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
	rec, srv, live, err := h.backTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	pv := &HandoffBackPreview{Record: *rec, Live: *live, Server: srv, Clean: !req.KeepRemote, KeepAuth: req.KeepAuth}
	ask := domain.Confirmation{ID: domain.ConfirmHandoffBack, Text: fmt.Sprintf("¿Traer de vuelta el trabajo de %s "+
		"(%s y la conversación)? Lo que cambiaste aquí se conserva.", srv.Name,
		text.Pluralf(live.Changes, "%d cambio", "%d cambios"))}
	if err := gateAsk(ctx, c, pv, ask); err != nil {
		return nil, err
	}
	res := &HandoffBackResult{Record: *rec, Chat: ChatReturned}
	if !rec.Returned {
		if res, err = h.bringBack(ctx, rec, srv, c); err != nil {
			return nil, err
		}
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

// backTarget elige el traspaso y comprueba que el agente ya no trabaja
// (con --stop, lo cierra).
func (h *Handoff) backTarget(ctx context.Context, req HandoffBackRequest) (*domain.HandoffRecord, domain.Server, *domain.HandoffLive, error) {
	rec, err := h.backRecord(ctx, req)
	if err != nil {
		return nil, domain.Server{}, nil, err
	}
	srv, err := h.server(ctx, rec.Server)
	if err != nil {
		return nil, domain.Server{}, nil, err
	}
	live, err := h.live(ctx, srv, rec)
	if err == nil && live.State == domain.HandoffRunning && !rec.Returned {
		live, err = h.stop(ctx, srv, rec, req.Stop)
	}
	if err == nil && !rec.Returned {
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

// stop: sin --stop, un agente en marcha se rechaza (código 7); con --stop,
// el servidor lo cierra cuando lleva un rato sin actividad.
func (h *Handoff) stop(ctx context.Context, srv domain.Server, rec *domain.HandoffRecord, stop bool) (*domain.HandoffLive, error) {
	if !stop {
		return nil, fmt.Errorf("%w: el agente sigue trabajando en %s: espera a que termine su respuesta y ciérralo "+
			"(engánchate con la orden de «copysse handoff status») o usa --stop", ErrHubLocked, srv.Name)
	}
	if err := h.d.Link.Quit(ctx, srv, rec.Bin, rec.ID); err != nil {
		return nil, err
	}
	live, err := h.live(ctx, srv, rec)
	if err == nil && live.State == domain.HandoffRunning {
		err = fmt.Errorf("%w: el agente no se cerró en %s", ErrHubLocked, srv.Name)
	}
	return live, err
}

// bringBack baja la vuelta, la combina con el árbol de aquí y trae la
// conversación. Si algo falla, el servidor no se toca: no se pierde nada.
func (h *Handoff) bringBack(ctx context.Context, rec *domain.HandoffRecord, srv domain.Server, c Confirmer) (_ *HandoffBackResult, err error) {
	dir, done, err := h.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	back, err := h.d.Link.Pack(ctx, srv, rec.Bin, rec.ID, dir)
	if err != nil {
		return nil, fmt.Errorf("traer el trabajo de %s: %w", srv.Name, err)
	}
	m, plan, err := h.d.Snapshots.Merge(ctx, rec.Root, rec.ID, rec.Snapshot, *back, filepath.Join(dir, PartBack))
	if err != nil {
		return nil, err
	}
	if plan != nil && len(plan.Ops) > 0 {
		r, err := h.d.Hub.d.FS.Apply(context.WithoutCancel(ctx), *plan, fsplan.ApplyOptions{Now: h.now()})
		if err != nil {
			return nil, fmt.Errorf("escribir los cambios del servidor: %w", err)
		}
		m.Backup = r.BackupDir
	}
	res := &HandoffBackResult{Record: *rec, Merge: *m}
	res.Chat, res.ForkID, err = h.returnChat(ctx, rec, filepath.Join(dir, PartChat), c)
	return res, err
}

// finish limpia el servidor (salvo --keep-remote) y olvida el traspaso aquí.
func (h *Handoff) finish(ctx context.Context, req HandoffBackRequest, rec *domain.HandoffRecord, srv domain.Server, res *HandoffBackResult) error {
	if !req.KeepRemote {
		if err := h.d.Link.Clean(ctx, srv, rec.Bin, rec.ID, req.KeepAuth); err != nil {
			// Lo de aquí ya está: la próxima vez solo se limpia el servidor.
			rec.Returned = true
			if serr := h.d.Records.Save(ctx, *rec); serr != nil {
				return errors.Join(err, serr)
			}
			return fmt.Errorf("el trabajo ya está aquí, pero no se pudo limpiar %s (repite «copysse handoff back --id %s» "+
				"para limpiarlo): %w", srv.Name, rec.ID, err)
		}
		res.Cleaned = true
	}
	if err := h.d.Snapshots.Drop(ctx, rec.Root, rec.ID); err != nil {
		return err
	}
	return h.d.Records.Remove(ctx, rec.ID)
}
