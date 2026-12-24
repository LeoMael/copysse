package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"copysse/internal/domain"
)

// WorkspacePairRequest es `space pair`.
type WorkspacePairRequest struct{ Server, Name string }

// WorkspacePairResult es el código para otro equipo. Code es un secreto: quien
// lo tenga y pueda entrar en esa cuenta del servidor abre el workspace.
type WorkspacePairResult struct {
	Server, Name string
	Code         string
	ExpiresAt    time.Time // con el reloj del servidor
}

// Pair da un código para abrir en otro equipo un workspace que aquí ya está
// abierto, sin su frase. Vale una vez y domain.PairTTL. En el servidor queda la
// llave envuelta con él, igual que key.age con la frase; el código no sale de
// aquí.
func (w *Workspaces) Pair(ctx context.Context, req WorkspacePairRequest) (*WorkspacePairResult, error) {
	if err := domain.ValidWorkspaceName(req.Name); err != nil {
		return nil, usageError("%v", err)
	}
	h := w.d.Hub
	srv, err := resolveFor(ctx, h.d.Servers, req.Server, "")
	if err != nil {
		return nil, err
	}
	info, err := h.workspaceInfo(ctx, srv, req.Name)
	if err != nil {
		return nil, err
	}
	open, err := w.opens(ctx, srv, info)
	switch {
	case err != nil:
		return nil, err
	case !info.Encrypted:
		return nil, usageError("%s va sin cifrar: el otro equipo no necesita ningún código", info.Name)
	case !open:
		base := fmt.Sprintf("el workspace %s no está abierto en este equipo", info.Name)
		return nil, WithSteps(fmt.Errorf("%w: %s: ábrelo con «copysse space open %s»", ErrNotConnected, base, info.Name), base, StepServers)
	}
	id, err := h.d.Keys.LoadKey(ctx, srv.Name, info.Name)
	if err != nil {
		return nil, err
	}
	code, err := w.d.Codes.PairCode()
	if err != nil {
		return nil, fmt.Errorf("generar el código: %w", err)
	}
	wrapped, err := h.d.Pass.LockKey(id, code)
	if err != nil {
		return nil, err
	}
	until, err := w.d.Pairs.PutPair(ctx, srv, info.Name, wrapped, domain.PairTTL)
	if err != nil {
		return nil, fmt.Errorf("dejar la llave esperando en el servidor: %w", err)
	}
	return &WorkspacePairResult{Server: srv.Name, Name: info.Name, Code: code, ExpiresAt: until}, nil
}

// openPaired pide el código de otro equipo y abre con él la llave que espera en
// el servidor. Tomarla la gasta; si el código no era, se devuelve.
func (w *Workspaces) openPaired(ctx context.Context, srv domain.Server, space string) (string, error) {
	d := w.d.Hub.d
	typed, err := d.Phrases.Passphrase(ctx, PassPair, false)
	if err != nil {
		return "", err
	}
	code, ok := domain.ParsePairCode(typed)
	if !ok {
		return "", usageError("eso no es un código de emparejar: son 12 letras y números, como XXXX-XXXX-XXXX")
	}
	name, wrapped, err := w.d.Pairs.TakePair(ctx, srv, space)
	if errors.Is(err, ErrPairGone) {
		return "", fmt.Errorf("%w para %s: duran 10 minutos y valen una vez. Genera otro en el equipo que ya lo tiene abierto", ErrPairGone, space)
	}
	if err != nil {
		return "", err
	}
	id, err := d.Pass.UnlockKey(wrapped, code)
	if err == nil {
		return id, nil
	}
	back := w.d.Pairs.ReturnPair(context.WithoutCancel(ctx), srv, space, name)
	if errors.Is(err, ErrWrongPassphrase) {
		err = fmt.Errorf("%w: el código no es el último que se generó para %s", ErrWrongPassphrase, space)
	}
	if back != nil && !errors.Is(back, ErrPairGone) { // si caducó mientras tanto, da igual
		err = errors.Join(err, fmt.Errorf("y no se pudo devolver al servidor (genera otro código): %w", back))
	}
	return "", err
}

// recoveryCode genera el que hace de frase y lo entrega a save antes de usarlo.
func (w *Workspaces) recoveryCode(save func(string) error) (string, error) {
	code, err := w.d.Codes.RecoveryCode()
	if err != nil {
		return "", fmt.Errorf("generar el código de recuperación: %w", err)
	}
	if err := save(code); err != nil {
		return "", fmt.Errorf("guardar el código de recuperación (no se creó nada): %w", err)
	}
	return code, nil
}
