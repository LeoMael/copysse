package desktop

import (
	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/present"
)

// Conversión de las extensiones a los DTOs del puente.

// favorites son las claves de las favoritas (nil = ninguna).
type favorites map[string]bool

func extItemOf(x domain.Extension, fav favorites) ExtItem {
	out := ExtItem{ExtRef: ExtRef{Tool: string(x.Tool), Account: san(x.Account), Scope: string(x.Scope), Kind: string(x.Kind),
		Name: san(x.Name), Origin: string(x.Origin), Project: san(x.Project)}, Key: san(x.Key), Version: san(x.Version),
		Description: san(x.Description), Path: san(x.Path), Size: x.Size, Hash: x.Hash, RunsCode: x.RunsCode, Plugin: x.Plugin,
		HasSecrets: x.HasSecrets, Copyable: app.ExtCopyable(x), Removable: app.ExtRemovable(x), Favorite: fav[x.Key],
		Warnings: lines(present.ExtWarnings(x.Warnings))}
	if x.Scope == domain.ScopeMachine {
		out.Account = "" // la comparten todas
	}
	return out
}

func extMatrixOf(m *app.ExtMatrix, fav favorites) ExtMatrix {
	out := ExtMatrix{Columns: make([]ExtColumn, 0, len(m.Columns)), Rows: make([]ExtMatrixRow, 0, len(m.Rows)),
		Warnings: lines(present.ExtWarnings(m.Warnings))}
	for _, c := range m.Columns {
		out.Columns = append(out.Columns, ExtColumn{Tool: string(c.Tool), Account: san(c.Account), Scope: string(c.Scope)})
	}
	for _, r := range m.Rows {
		row := ExtMatrixRow{Key: san(r.Key), Kind: string(r.Kind), Name: san(r.Name), Origin: string(r.Origin), Scope: string(r.Scope),
			Project: san(r.Project), Cells: make([]ExtCell, 0, len(r.Cells))}
		for i, c := range r.Cells {
			row.Cells = append(row.Cells, extCellOf(c, m.Columns[i], fav))
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}

func extCellOf(c app.ExtCell, col app.ExtColumn, fav favorites) ExtCell {
	out := ExtCell{State: string(c.State)}
	if c.Ext != nil {
		it := extItemOf(*c.Ext, fav)
		if it.Account == "" {
			it.Account = san(col.Account)
		}
		out.Item = &it
	}
	return out
}

func extDetailOf(d *app.ExtDetail) ExtDetail {
	out := ExtDetail{Item: extItemOf(d.Ext, nil), Files: make([]ExtFile, 0, len(d.Files)), Code: sanList(d.Code),
		Warnings: lines(present.ExtWarnings(d.Warnings))}
	out.Item.Favorite = d.Favorite
	if out.Item.Account == "" && d.Ext.Scope == domain.ScopeAccount {
		out.Item.Account = san(d.Account.Name)
	}
	for _, f := range d.Files {
		out.Files = append(out.Files, ExtFile{Path: san(f.Path), Size: f.Size, Executable: f.Executable, Binary: f.Binary})
	}
	if c := d.Content; c != nil {
		out.Content = &ExtContent{Path: san(c.Path), Text: plain(c.Text), Binary: c.Binary, Truncated: c.Truncated, Redacted: c.Redacted}
	}
	if d.Remote != nil {
		r := remoteExtOf(*d.Remote, favorites{d.Ext.Key: d.Favorite})
		out.Remote = &r
	}
	if d.Remote != nil || d.InBundle {
		// No está en ninguna cuenta de aquí: ni se copia ni se borra.
		out.Item.Copyable, out.Item.Removable, out.Item.Scope = false, false, string(domain.ScopeAccount)
	}
	return out
}

func extBundleOf(b *app.ExtBundle) ExtBundle {
	out := ExtBundle{Path: san(b.Path), Tool: san(string(b.Manifest.Tool)), Host: san(b.Manifest.Source.Hostname),
		CreatedAt: rfc3339(b.Manifest.CreatedAt), Encrypted: b.Encrypted, Items: make([]ExtBundleItem, 0, len(b.Items)),
		Warnings: lines(present.ExtWarnings(b.Warnings))}
	for _, it := range b.Items {
		x := it.Ext
		out.Items = append(out.Items, ExtBundleItem{Index: it.Index, Kind: string(x.Kind), Name: san(x.Name), Key: san(x.Key),
			Description: san(x.Description), Size: x.Size, Files: it.Files, RunsCode: x.RunsCode, Plugin: x.Plugin,
			Code: sanList(it.Code), SecretNames: sanList(it.SecretNames)})
	}
	if b.Detail != nil {
		d := extDetailOf(b.Detail)
		out.Detail = &d
	}
	return out
}

func remoteExtOf(l app.HubExtLine, fav favorites) RemoteExt {
	out := RemoteExt{Space: san(l.Space), Tool: string(l.Tool), Kind: string(l.Kind), Name: san(l.Name), Key: san(l.Key()), Ref: san(l.Ref()),
		Description: san(l.Description), Status: string(l.Status), StatusLabel: present.ExtStatusLabel(l.Status), Account: san(l.Account),
		Scope: string(l.Scope), Bytes: l.Bytes, Files: l.Files, RunsCode: l.RunsCode, Plugin: l.Plugin, WithSecrets: l.WithSecrets, Rev: l.Rev,
		Versions: l.Versions, Size: l.Size, StoredSize: l.StoredSize, Author: san(l.Author.Label()), By: san(l.By.Label()),
		PushedAt: rfc3339(l.PushedAt), Favorite: fav[domain.ExtKey(l.Kind, l.Name)]}
	if l.Status != app.SyncUnknown { // la de una que no se pudo comparar es el error del motor
		out.Note = present.WithoutCLIFlags(san(l.Note))
	}
	return out
}

func remoteExtsOf(ls []app.HubExtLine, fav favorites) []RemoteExt {
	out := make([]RemoteExt, 0, len(ls))
	for _, l := range ls {
		out = append(out, remoteExtOf(l, fav))
	}
	return out
}

func extTrashOf(l *app.ExtTrashList) ExtTrash {
	out := ExtTrash{Entries: make([]TrashedExt, 0, len(l.Items)), Broken: len(l.Broken), Warnings: lines(present.Warnings(l.Warnings))}
	for _, t := range l.Items {
		out.Size += t.Size
		out.Entries = append(out.Entries, TrashedExt{ID: san(t.ID), Tool: string(t.Tool), Account: san(t.Account), Scope: string(t.Scope),
			Kind: string(t.Kind), Name: san(t.Name), Key: san(t.Key()), Description: san(t.Description), Size: t.Size, Path: san(t.Path),
			DeletedAt: rfc3339(t.DeletedAt), ExpiresAt: rfc3339(t.Expires()), Problem: present.ExtTrashProblem(t)})
	}
	return out
}

func favoritesOf(refs []domain.ExtRef) []ExtFavorite {
	out := make([]ExtFavorite, 0, len(refs))
	for _, r := range refs {
		out = append(out, ExtFavorite{Kind: string(r.Kind), Name: san(r.Name), Key: san(r.Key())})
	}
	return out
}
