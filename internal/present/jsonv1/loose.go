package jsonv1

import (
	"time"

	"copysse/internal/app"
	"copysse/internal/domain"
)

// LooseItem es algo suelto. Con mode passphrase solo se sabe lo que se ve sin
// la frase: su tipo, su nombre, su fecha y su tamaño.
type LooseItem struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // chat, skill o account
	Mode      string `json:"mode"` // passphrase o plain
	Label     string `json:"label"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at,omitempty"` // cuentas
	Keep      bool   `json:"keep,omitempty"`       // cuentas: vale para varios equipos
	// Solo con mode plain (y en la vista previa de lo que se sube).
	Tool    string   `json:"tool,omitempty"`
	Title   string   `json:"title,omitempty"`
	Project *Project `json:"project,omitempty"`
	By      string   `json:"by,omitempty"`
	ChatID  string   `json:"chat_id,omitempty"`
	Ext     string   `json:"ext,omitempty"` // TIPO:NOMBRE
}

func looseItems(xs []domain.LooseItem) []LooseItem {
	out := []LooseItem{}
	for _, x := range xs {
		it := LooseItem{ID: x.ID, Kind: x.Kind, Mode: x.Mode, Label: san(x.Label), Size: x.Size, CreatedAt: stamp(x.CreatedAt),
			ExpiresAt: stampOf(x.ExpiresAt), Keep: x.Keep, Tool: string(x.Tool), Title: san(x.Title), By: san(x.By), ChatID: san(x.ChatID),
			Ext: san(x.ExtKey)}
		if x.Project != nil {
			p := project(*x.Project)
			it.Project = &p
		}
		out = append(out, it)
	}
	return out
}

func stampOf(t *time.Time) string {
	if t == nil {
		return ""
	}
	return stamp(*t)
}

// LooseListData es `loose ls`.
type LooseListData struct {
	Server string      `json:"server"`
	Rev    int         `json:"rev"`
	Items  []LooseItem `json:"items"`
}

// LooseList traduce Loose.List.
func LooseList(r *app.LooseListResult) LooseListData {
	return LooseListData{Server: r.Server, Rev: r.Rev, Items: looseItems(r.Items)}
}

// LoosePushData es `push --loose` y `ext push --loose`.
type LoosePushData struct {
	Server  string      `json:"server"`
	Loose   []LooseItem `json:"loose"`
	Skipped []ExtLine   `json:"skipped,omitempty"` // extensiones que no se pueden subir
	DryRun  bool        `json:"dry_run,omitempty"`
	Preview *Preview    `json:"preview,omitempty"`
}

// LoosePush traduce Loose.Push, PushExts y PushAccount.
func LoosePush(r *app.LoosePushResult) (LoosePushData, []Warning) {
	d := LoosePushData{Server: r.Server, Loose: looseItems(r.Items), DryRun: r.DryRun}
	switch {
	case r.Preview != nil:
		if len(r.Preview.Skipped) > 0 {
			d.Skipped = ExtLines(r.Preview.Skipped)
		}
		if r.DryRun {
			d.Preview = PreviewOf(r.Preview)
		}
		return d, Warnings(r.Preview.Warnings)
	case r.Account != nil:
		return d, Warnings(r.Account.Warnings)
	}
	return d, nil
}

// LooseInstalled es algo suelto ya instalado.
type LooseInstalled struct {
	Tool    string   `json:"tool"`
	ID      string   `json:"id,omitempty"` // la conversación
	Account string   `json:"account,omitempty"`
	Resume  []string `json:"resume,omitempty"`
	Cwd     string   `json:"cwd,omitempty"`
}

// LoosePullData es `pull l-ID`.
type LoosePullData struct {
	Server  string `json:"server"`
	LooseID string `json:"loose_id"`
	Kind    string `json:"kind"`
	// Installed es la conversación o la cuenta; Extension, lo que se hizo con la
	// extensión.
	Installed []LooseInstalled `json:"installed"`
	Extension *ExtInstallData  `json:"extension,omitempty"`
	DryRun    bool             `json:"dry_run,omitempty"`
}

// LoosePull traduce Loose.Pull.
func LoosePull(r *app.LoosePullResult) (LoosePullData, []Warning) {
	d := LoosePullData{Server: r.Server, LooseID: r.Item.ID, Kind: r.Item.Kind, Installed: []LooseInstalled{}, DryRun: r.DryRun}
	ws := Warnings(r.Warnings)
	switch {
	case r.Chat != nil && r.Chat.Preview != nil:
		pv := r.Chat.Preview
		if pv.Plan != nil {
			ws = append(ws, Warnings(pv.Plan.Warnings)...)
		}
		if r.DryRun {
			break
		}
		for _, h := range r.Chat.Resume {
			d.Installed = append(d.Installed, LooseInstalled{Tool: string(pv.Account.Tool), ID: san(h.SessionID), Account: pv.Account.Name,
				Resume: sanAll(h.Argv), Cwd: san(h.Cwd)})
		}
	case r.Ext != nil:
		ext, ews := ExtInstall(r.Ext)
		d.Extension = &ext
		ws = append(ws, ews...)
	case r.Auth != nil && r.Auth.Preview != nil:
		acc := r.Auth.Preview.Account
		d.Installed = append(d.Installed, LooseInstalled{Tool: string(acc.Tool), Account: acc.Name})
	}
	return d, ws
}

// LooseRemoveData es `loose rm`.
type LooseRemoveData struct {
	Server  string   `json:"server"`
	Removed []string `json:"removed"`
	Freed   int64    `json:"freed"`
	DryRun  bool     `json:"dry_run,omitempty"`
	Preview *Preview `json:"preview,omitempty"`
}

// LooseRemove traduce Loose.Remove.
func LooseRemove(r *app.LooseRemoveResult) LooseRemoveData {
	d := LooseRemoveData{Server: r.Server, Removed: r.Removed, Freed: r.Freed, DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = PreviewOf(r.Preview)
	}
	return d
}
