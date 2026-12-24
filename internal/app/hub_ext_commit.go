package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// sealedExt es el paquete de una extensión, ya cifrado para el espacio.
type sealedExt struct {
	object string
	size   int64
	path   string
}

// pushExts cifra y confirma, y reintenta si otro equipo escribió a la vez,
// siempre que ninguna de las que se suben haya cambiado allí.
func (s *Skills) pushExts(ctx context.Context, v *extView, src *extSource, items []extPushItem, dir string, res *ExtPushResult) error {
	h := s.d.Hub
	version, _ := src.tool.Detect(ctx)
	for i := range items {
		var err error
		if items[i].sealed, err = s.sealExt(ctx, v, src, items[i].payload, dir); err != nil {
			return err
		}
	}
	for try := 1; ; try++ {
		if err := sameExts(v.view, items); err != nil {
			return err
		}
		next, objs, err := h.nextExts(v.view, items, version)
		if err != nil {
			return err
		}
		drop := unreferenced(v.index, next)
		rev, err := h.commit(ctx, v.view, next, HubCommit{Objects: objs, Drop: append(drop, h.orphans(ctx, v.view, next, drop)...)})
		if err != nil && !errors.Is(err, ErrHubStale) {
			rev, err = h.lostExts(ctx, v, items, err)
		}
		switch {
		case err == nil:
			res.Rev = rev
			return s.pushedExts(ctx, v, items, res)
		case !errors.Is(err, ErrHubStale):
			return err
		case try == maxCommitTries:
			return fmt.Errorf("%w: el servidor cambió %d veces mientras subías", ErrHubLocked, try)
		}
		if err := h.reloadExts(ctx, v); err != nil {
			return err
		}
	}
}

// sealExt empaqueta una extensión (el formato de export) y la cifra en dir.
// El paquete en claro vive en una carpeta temporal propia que se borra.
func (s *Skills) sealExt(ctx context.Context, v *extView, src *extSource, p domain.ExtPayload, dir string) (_ *sealedExt, err error) {
	h := s.d.Hub
	plainDir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	out, err := s.bundleExt(ctx, src, p, plainDir)
	if err != nil {
		return nil, err
	}
	sha, size, path, err := h.seal(v.view, out, dir)
	if err != nil {
		return nil, fmt.Errorf("preparar %s para subirla: %w", p.Ext.Key, err)
	}
	return &sealedExt{object: sha, size: size, path: path}, nil
}

// bundleExt escribe en dir el paquete de una extensión.
func (s *Skills) bundleExt(ctx context.Context, src *extSource, p domain.ExtPayload, dir string) (string, error) {
	p.Ext.Path, p.Ext.Account, p.Ext.Warnings, p.Secrets = "", "", nil, nil // de este equipo: no hacen falta allí
	out := filepath.Join(dir, "ext"+BundleExt)
	one := &extSource{tool: src.tool, acc: src.acc, payloads: []domain.ExtPayload{p}}
	_, err := s.d.Ext.writeExtBundle(ctx, &ExtPreview{Output: out}, one, nil)
	return out, err
}

// sameExts: en el servidor sigue lo que se vio de cada una.
func sameExts(v *view, items []extPushItem) error {
	for _, it := range items {
		now := ""
		if head := v.index.Exts[it.key].Head(); head != nil {
			now = head.Object
		}
		if now != it.seen {
			return fmt.Errorf("%w (%s): otro equipo la subió o la borró del servidor. No se subió nada; la de este equipo sigue igual",
				ErrExtChanged, it.key)
		}
	}
	return nil
}

// nextExts es el índice siguiente con una versión más de cada una (numeradas
// como las conversaciones: nextIndex).
func (h *Hub) nextExts(v *view, items []extPushItem, toolVersion string) (*domain.HubIndex, []HubUpload, error) {
	next, err := cloneIndex(v.index)
	if err != nil {
		return nil, nil, err
	}
	if next.Exts == nil {
		next.Exts = map[string]*domain.HubExt{}
	}
	me, now := h.member(v), h.now()
	if !h.hasMember(v, next) {
		m := me
		m.JoinedAt = now
		next.Members = append(next.Members, m)
	}
	var objs []HubUpload
	for _, it := range items {
		x := next.Exts[it.key]
		n := v.head.Rev + 1
		if x.Head() == nil {
			x = &domain.HubExt{Tool: it.line.Tool, Kind: it.line.Kind, Name: it.line.Name, Author: me, Born: n}
			next.Exts[it.key] = x
		} else {
			n = x.Head().N + 1
		}
		x.Description = text.Trunc(text.Sanitize(it.line.Description), 300)
		x.AddRev(domain.HubExtRev{N: n, Object: it.sealed.object, Size: it.sealed.size, Hash: extkit.HashTree(it.payload.Files),
			Bytes: it.line.Bytes, Files: it.line.Files, RunsCode: it.line.RunsCode, Plugin: it.line.Plugin, WithSecrets: it.line.WithSecrets, By: me,
			PushedAt: now, ToolVersion: toolVersion})
		objs = append(objs, HubUpload{Name: it.sealed.object + ".age", Path: it.sealed.path})
	}
	return next, objs, nil
}

// lostExts dice si se subió cuando se perdió la respuesta: relee el índice
// y, si ya están todas, es un éxito. Si no, err: al volver a subir, lo que
// esté ya no se repite.
func (h *Hub) lostExts(ctx context.Context, v *extView, items []extPushItem, err error) (int, error) {
	for _, e := range notCommitted {
		if errors.Is(err, e) {
			return 0, err
		}
	}
	if ctx.Err() != nil || h.reloadExts(ctx, v) != nil {
		return 0, err
	}
	for _, it := range items {
		if head := v.index.Exts[it.key].Head(); head == nil || head.Object != it.sealed.object {
			return 0, err
		}
	}
	return v.head.Rev, nil
}

// pushedExts anota lo subido: en el resultado y como base.
func (s *Skills) pushedExts(ctx context.Context, v *extView, items []extPushItem, res *ExtPushResult) error {
	for _, it := range items {
		x := v.index.Exts[it.key]
		head := x.Head()
		setExtBase(v.view, it.place, it.key, head, head.Hash)
		l := extLine(x)
		l.Account, l.Scope, l.Status, l.Code, l.Secrets = it.line.Account, it.line.Scope, SyncUpToDate, it.line.Code, it.line.Secrets
		res.Pushed = append(res.Pushed, l)
	}
	return s.d.Hub.saveState(ctx, v.view)
}
