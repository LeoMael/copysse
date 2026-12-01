package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"copysse/internal/domain"
)

// scratchAge es cuánto tiene que llevar sin cambios una carpeta temporal
// del almacén (de un accept o un pack que murió a medias) para barrerla.
const scratchAge = time.Hour

// sweep barre las carpetas temporales viejas al empezar cada orden del
// servidor (mejor esfuerzo: un fallo no para la orden).
func (s *HandoffServer) sweep(hubDir string) { _ = s.d.Space.Sweep(hubDir, scratchAge) }

// Clean deja el servidor sin el traspaso: la llave (lo primero), la sesión
// tmux, la carpeta de trabajo (con los --with-file), la conversación y, al
// final, el estado. Sigue aunque un paso falle: lo que falte lo hace una
// limpieza repetida. auth (--keep-auth) trae por stdin la llave, que se
// instala en la cuenta de aquí (como `auth token install`); nil = ninguna.
// Si el agente cambió algo desde la foto de vuelta, no borra nada (código 7).
func (s *HandoffServer) Clean(ctx context.Context, hubDir, id string, auth io.Reader) (*HandoffCleaned, error) {
	s.sweep(hubDir)
	tok, err := readAuth(auth)
	defer clear(tok)
	if err != nil {
		return nil, err
	}
	h, err := s.d.Space.Load(hubDir, id)
	if errors.Is(err, ErrHubMissing) {
		return &HandoffCleaned{}, s.d.Space.DropToken(hubDir, id)
	}
	if err != nil {
		return nil, errors.Join(err, s.d.Space.DropToken(hubDir, id))
	}
	dropped := s.d.Space.DropToken(hubDir, id)
	if err := s.stillPacked(ctx, hubDir, h); err != nil {
		return nil, errors.Join(dropped, err)
	}
	got, err := s.clean(ctx, hubDir, *h, tok)
	return &got, errors.Join(dropped, err)
}

// readAuth lee la llave de --keep-auth (con tope).
func readAuth(r io.Reader) ([]byte, error) {
	if r == nil {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(r, maxTokenPart+1))
	if err != nil {
		clear(data)
		return nil, err
	}
	if len(data) > maxTokenPart || len(bytes.TrimSpace(data)) == 0 {
		clear(data)
		return nil, WithSteps(usageError("con --keep-auth la llave llega por la entrada estándar, y no llegó bien"),
			"la llave de acceso no llegó bien al servidor")
	}
	return bytes.TrimSpace(data), nil
}

// stillPacked: desde la foto de vuelta (Pack) el agente no se ha vuelto a
// poner en marcha ni ha cambiado nada (la huella del contenido, no solo
// cuántos archivos); si no, o si no se puede saber, código 7 y no se borra
// nada, porque se perdería lo nuevo. Pasada la comprobación se olvida, así
// que una limpieza que se repite tras un fallo a medias (con la carpeta ya
// medio borrada) no la vuelve a hacer.
func (s *HandoffServer) stillPacked(ctx context.Context, hubDir string, h *domain.HandoffHere) error {
	p := h.Packed
	if p == nil {
		return nil
	}
	l, err := s.paneState(ctx, *h)
	if err != nil {
		return err
	}
	same, err := s.samePacked(ctx, *h, *p)
	if err != nil {
		return busyError("no se pudo comprobar si el agente cambió algo después de empaquetar la vuelta, así que no "+
			"se ha borrado nada: %v", err)
	}
	if l.State == domain.HandoffRunning || s.chatSize(ctx, *h) != p.ChatSize || !same {
		return busyError("el agente siguió trabajando aquí después de empaquetar la vuelta: no se ha borrado nada " +
			"(tráelo de vuelta otra vez)")
	}
	h.Packed = nil
	return s.d.Space.Save(hubDir, *h)
}

// samePacked dice si la carpeta de trabajo sigue como la vio Pack: la misma
// huella (o, en un estado de una versión anterior sin ella, el mismo número
// de cambios). Sin carpeta no hay nada que perder.
func (s *HandoffServer) samePacked(ctx context.Context, h domain.HandoffHere, p domain.HandoffPacked) (bool, error) {
	if !s.d.Space.WorkExists(h.Spec.Work) {
		return true, nil
	}
	work, err := s.d.Snapshots.Changes(ctx, h)
	if err != nil {
		return false, err
	}
	if p.Print == "" {
		return work.Count == p.Changes, nil
	}
	return work.Print == p.Print, nil
}

// clean hace la limpieza con lo mejor posible: la llave lo primero; cada
// paso aunque falle el anterior; el estado solo al final y si todo fue bien
// (lo necesita una limpieza repetida). Devuelve cuántas conversaciones más
// había en la carpeta de trabajo y lo que no se tocó por ser un enlace.
func (s *HandoffServer) clean(ctx context.Context, hubDir string, h domain.HandoffHere, tok []byte) (HandoffCleaned, error) {
	errs := []error{s.d.Space.DropToken(hubDir, h.Spec.ID)}
	errs = append(errs, s.d.Tmux.Kill(ctx, h.Spec.Tmux))
	errs = append(errs, s.d.Space.RemoveWork(h.Spec.Work))
	got, err := s.purgeChat(ctx, h)
	errs = append(errs, err)
	if len(tok) > 0 && h.Token {
		errs = append(errs, s.keepToken(ctx, h, tok))
	}
	if err := errors.Join(errs...); err != nil {
		return got, err
	}
	return got, s.d.Space.Remove(hubDir, h.Spec.ID)
}

// purgeChat borra de la cuenta de aquí lo que el traspaso dejó en claro, y
// solo lo de su carpeta de trabajo (SessionPurger): nunca una copia de la
// conversación en otro proyecto. Que ya no esté no es un error; lo que no
// se toca por estar tras un enlace (Skipped) es un aviso.
func (s *HandoffServer) purgeChat(ctx context.Context, h domain.HandoffHere) (HandoffCleaned, error) {
	if h.Cwd == "" {
		return HandoffCleaned{}, nil
	}
	t, acc, err := s.toolAccount(ctx, h.Spec.Tool, h.Spec.Account)
	if err != nil {
		return HandoffCleaned{}, err
	}
	p, ok := As[SessionPurger](t)
	if !ok {
		return HandoffCleaned{}, nil
	}
	what, err := p.SessionPurge(ctx, acc, h.Cwd, h.Spec.Chat)
	if err != nil || what == nil {
		return HandoffCleaned{}, err
	}
	skipped, err := s.d.Space.Purge(acc.Home, *what)
	return HandoffCleaned{Others: len(what.Others), Skipped: skipped}, err
}

func (s *HandoffServer) keepToken(ctx context.Context, h domain.HandoffHere, tok []byte) error {
	_, err := s.d.Auth.InstallToken(ctx, Target{Tool: h.Spec.Tool, Account: h.Spec.Account}, string(tok))
	return err
}

// undo deshace un Accept a medias: la llave y el estado se borran siempre;
// la carpeta y la sesión tmux, si son de este traspaso; la conversación,
// solo si llegó a instalarse (si no, la que haya con ese id es de otro).
func (s *HandoffServer) undo(ctx context.Context, hubDir string, h domain.HandoffHere, installed bool) {
	_ = s.d.Space.DropToken(hubDir, h.Spec.ID)
	if h.WorkDir != "" {
		_ = s.d.Tmux.Kill(ctx, h.Spec.Tmux)
		_ = s.d.Space.RemoveWork(h.Spec.Work)
		if installed {
			_, _ = s.purgeChat(ctx, h)
		}
	}
	_ = s.d.Space.Remove(hubDir, h.Spec.ID)
}

// makeRoom: si ya hay un traspaso de ese proyecto (sesión tmux o carpeta),
// sin Replace es el código 7; con Replace se cierra y se borra entero. El
// estado y la llave que dejara un accept deshecho (sin sesión ni carpeta)
// se borran siempre: no queda nada que perder.
func (s *HandoffServer) makeRoom(ctx context.Context, hubDir string, spec domain.HandoffSpec) error {
	pane, err := s.d.Tmux.Pane(ctx, spec.Tmux)
	if err != nil {
		return err
	}
	busy := pane.Exists || s.d.Space.WorkExists(spec.Work)
	if busy && !spec.Replace {
		return busyError("ya hay un traspaso de este proyecto aquí (tráelo de vuelta o usa --replace)")
	}
	list, err := s.handoffs(hubDir)
	if err != nil {
		return err
	}
	var errs []error
	for _, old := range list {
		if old.Spec.Work != spec.Work {
			continue
		}
		if old.Unreadable != "" {
			return fmt.Errorf("%w y es de este mismo proyecto: %s; %s", ErrHandoffUnreadable, old.Unreadable, UnreadableFix)
		}
		_, err := s.clean(ctx, hubDir, old, nil)
		errs = append(errs, err)
	}
	if busy {
		errs = append(errs, s.d.Tmux.Kill(ctx, spec.Tmux), s.d.Space.RemoveWork(spec.Work))
	}
	return errors.Join(errs...)
}
