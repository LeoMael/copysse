package app

import (
	"context"
	"errors"
	"fmt"

	"copysse/internal/domain"
	"copysse/internal/infra/extkit"
	"copysse/internal/infra/text"
)

// RemoteShow enseña una extensión del servidor como Show: ref vale como en
// Pull, y con «@N» elige cualquiera de las versiones guardadas. file "" es el
// archivo principal. No instala ni anota nada: lo bajado y lo descifrado
// pasan por carpetas temporales 0700 de este equipo (el lector de paquetes
// necesita archivos) que se borran antes de volver, también si se cancela.
func (s *Skills) RemoteShow(ctx context.Context, tg HubTarget, ref, file string) (_ *ExtDetail, err error) {
	h := s.d.Hub
	v, err := h.openExts(ctx, tg)
	if err != nil {
		return nil, err
	}
	x, n, err := pickExt(v.view, ref)
	if err != nil {
		return nil, err
	}
	rev := x.Head()
	if n != 0 {
		rev = x.Rev(n)
	}
	if rev == nil {
		return nil, fmt.Errorf("%w (%s): esa versión ya no se guarda", ErrExtChanged, text.Sanitize(ref))
	}
	dir, done, err := h.scratch()
	if err != nil {
		return nil, err
	}
	defer done(&err)
	err = h.d.Reader.FetchObjects(ctx, v.srv, v.space, []HubObject{{Name: rev.Object, Size: rev.Size}}, dir)
	if errors.Is(err, ErrObjectGone) {
		err = s.goneExts(ctx, v, []extPullItem{{x: x}}, err)
	}
	if err != nil {
		return nil, err
	}
	p, err := s.openExt(ctx, v.view, x, rev, dir)
	if err != nil {
		return nil, err
	}
	return s.remoteDetail(ctx, v.view, x, rev, p, file)
}

// remoteDetail arma el detalle: los datos salen del paquete ya comprobado.
func (s *Skills) remoteDetail(ctx context.Context, v *view, x *domain.HubExt, rev *domain.HubExtRev, p domain.ExtPayload,
	file string) (*ExtDetail, error) {
	line := s.locals().line(ctx, v, x)
	line.Rev, line.Size, line.Bytes, line.Files, line.By, line.PushedAt = rev.N, rev.Size, rev.Bytes, rev.Files, rev.By, rev.PushedAt
	out := &ExtDetail{Ext: p.Ext, Files: fileInfos(p.Files), Code: s.allHints(p.Files), Remote: &line}
	out.Ext.RunsCode, out.Ext.Plugin = out.Ext.RunsCode || len(out.Code) > 0, extkit.IsPlugin(p.Files)
	line.Plugin = out.Ext.Plugin
	out.Ext.HasSecrets = out.Ext.HasSecrets || rev.WithSecrets
	out.Ext.Scope, out.Ext.Account = "", "" // no está en ninguna cuenta: lo dice Remote
	line.RunsCode, line.WithSecrets = out.Ext.RunsCode, rev.WithSecrets
	var err error
	if out.Favorite, err = s.isFavorite(ctx, out.Ext.Key); err != nil {
		return nil, err
	}
	out.Content, err = s.content(p, file)
	return out, err
}
