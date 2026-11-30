package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// bringBack baja la vuelta, comprueba lo que trae la conversación (solo la
// del traspaso; la memoria nueva, con su propia confirmación) antes de
// escribir nada, la combina con el árbol de aquí y trae la conversación. Si
// algo falla, el servidor no se toca: no se pierde nada.
func (h *Handoff) bringBack(ctx context.Context, rec *domain.HandoffRecord, srv domain.Server, pv *HandoffBackPreview, c Confirmer) (_ *HandoffBackResult, err error) {
	dir, done, err := h.d.Hub.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	back, err := h.d.Link.Pack(ctx, srv, rec.Bin, rec.ID, dir)
	if err != nil {
		return nil, fmt.Errorf("traer el trabajo de %s: %w", srv.Name, err)
	}
	pkg := filepath.Join(dir, PartChat)
	mem, err := h.checkBackChat(ctx, rec, srv, pkg)
	if err != nil {
		return nil, err
	}
	memState, err := askMemory(ctx, c, pv, rec, mem)
	if err != nil {
		return nil, err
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
	res := &HandoffBackResult{Record: *rec, Merge: *m, Memory: memState, memorySHA: mem.sha}
	res.Chat, res.ForkID, err = h.returnChat(ctx, rec, pkg, memState != domain.MemorySkipped, c)
	return res, err
}

// checkBackChat: el paquete de vuelta trae exactamente la conversación del
// traspaso (un servidor comprometido, o el agente engañado, podría meter
// otra con el id de una de aquí y reemplazarla). Devuelve lo que trae la
// memoria.
func (h *Handoff) checkBackChat(ctx context.Context, rec *domain.HandoffRecord, srv domain.Server, pkg string) (memoryDiff, error) {
	got, err := h.peekChat(ctx, Target{Tool: rec.Tool, Account: rec.Account}, rec.Cwd, pkg)
	if err != nil {
		return memoryDiff{}, fmt.Errorf("revisar la conversación que vuelve: %w", err)
	}
	if len(got.sessions) != 1 || !strings.EqualFold(got.sessions[0], rec.Chat) {
		return memoryDiff{}, fmt.Errorf("%w: la vuelta de %s trae %d conversaciones en vez de solo la del traspaso: "+
			"no se trae nada", ErrIntegrity, srv.Name, len(got.sessions))
	}
	return got.memory, nil
}

// rebase: tras traer el trabajo, lo traído es la nueva base del proyecto,
// de la conversación y de la memoria. Si el traspaso sigue (Kept, por
// --keep-remote o porque el agente siguió trabajando: el camino Busy de
// cleanFailed), la próxima vuelta no confunde lo traído con un cambio de
// aquí: con git, la base de la fusión es B y no S; con rsync, el manifiesto
// de esta vuelta (auditoría N-4). La memoria no aceptada se queda como
// estaba, para volver a preguntar.
func (h *Handoff) rebase(ctx context.Context, rec *domain.HandoffRecord, res *HandoffBackResult) {
	if res.Merge.Next.Kind != "" {
		rec.Snapshot = res.Merge.Next
	}
	if lc, _ := h.localChat(ctx, rec); lc != nil {
		if st, err := h.d.Hub.stat(*lc); err == nil {
			rec.ChatSize, rec.ChatSHA = st.Size, st.SHA
		}
	}
	if res.memorySHA != "" && res.Memory != domain.MemorySkipped {
		rec.MemorySHA = res.memorySHA
	}
	rec.Kept = false
}

// finish limpia el servidor y olvida el traspaso aquí. Con --keep-remote el
// servidor se queda como está y el traspaso sigue guardado (Kept): status
// lo enseña y otro back trae lo nuevo y limpia.
func (h *Handoff) finish(ctx context.Context, req HandoffBackRequest, rec *domain.HandoffRecord, srv domain.Server, res *HandoffBackResult) error {
	if req.KeepRemote {
		rec.Kept, res.Kept = true, true
		return h.d.Records.Save(ctx, *rec)
	}
	got, err := h.cleanRemote(ctx, req, rec, srv)
	if err != nil {
		return h.cleanFailed(ctx, rec, srv, res, err)
	}
	res.Cleaned = true
	res.Warnings = append(res.Warnings, cleanWarnings(srv, got)...)
	if err := h.d.Snapshots.Drop(ctx, rec.Root, rec.ID); err != nil {
		return err
	}
	return h.d.Records.Remove(ctx, rec.ID)
}

// cleanRemote limpia el servidor; con --keep-auth, la llave guardada aquí
// viaja por stdin para quedarse instalada allí.
func (h *Handoff) cleanRemote(ctx context.Context, req HandoffBackRequest, rec *domain.HandoffRecord, srv domain.Server) (*HandoffCleaned, error) {
	var tok []byte
	if req.KeepAuth {
		_, pay, _, err := h.d.Hub.d.Auth.payload(ctx, Target{Tool: rec.Tool, Account: rec.Account}, domain.AuthToken)
		if err != nil {
			return nil, hintContext("la llave para --keep-auth", "la llave que se queda en el servidor", err)
		}
		tok = []byte(pay.Data)
	}
	return h.d.Link.Clean(ctx, srv, rec.Bin, rec.ID, tok)
}

// cleanFailed: el trabajo ya está aquí, pero el servidor no quedó limpio.
// Si el agente siguió trabajando allí después de empaquetar (código 7), no
// se borró nada: el traspaso queda Kept y otro back trae lo nuevo. Si no,
// queda Returned y otro back solo limpia (y, si esta llevaba --keep-auth,
// la vuelve a dejar: KeepAuth lo guardó Back). Con Busy la llave no llegó a
// instalarse allí, así que KeepAuth se olvida.
func (h *Handoff) cleanFailed(ctx context.Context, rec *domain.HandoffRecord, srv domain.Server, res *HandoffBackResult, err error) error {
	busy := errors.Is(err, ErrHubLocked)
	rec.Returned, rec.Kept, res.Kept = !busy, busy, busy
	rec.KeepAuth = rec.KeepAuth && !busy
	if serr := h.d.Records.Save(ctx, *rec); serr != nil {
		return errors.Join(err, serr)
	}
	return &HandoffNotCleaned{ID: rec.ID, Server: srv.Name, Busy: busy, Err: err}
}

// HandoffNotCleaned es el error de una vuelta que ya trajo el trabajo pero
// no dejó limpio el servidor. Busy: el agente siguió trabajando allí
// después de empaquetar y no se borró nada (el traspaso queda Kept); si
// no, la limpieza se quedó a medias (Returned). En los dos casos, otro
// Back lo termina. Envuelve el error de la limpieza (errors.Is sigue
// valiendo); el texto es el de la CLI.
type HandoffNotCleaned struct {
	ID, Server string
	Busy       bool
	Err        error
}

func (e *HandoffNotCleaned) Error() string {
	if e.Busy {
		return fmt.Sprintf("el trabajo ya está aquí, pero el agente siguió trabajando en %s después de empaquetarlo, así "+
			"que allí no se borró nada (trae lo nuevo con «copysse handoff back --id %s»): %v", e.Server, e.ID, e.Err)
	}
	return fmt.Sprintf("el trabajo ya está aquí, pero no se pudo limpiar %s (repite «copysse handoff back --id %s» "+
		"para limpiarlo): %v", e.Server, e.ID, e.Err)
}

func (e *HandoffNotCleaned) Unwrap() error { return e.Err }
