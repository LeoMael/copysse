package jsonv1

import (
	"copysse/internal/app"
	"copysse/internal/domain"
)

// ExtLine es una extensión frente al servidor.
type ExtLine struct {
	Tool string `json:"tool"`
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Key es herramienta:tipo:nombre; Ref, además «@rev»: nombra la versión
	// que se ve, para ext remote rm y ext pull.
	Key         string `json:"key"`
	Ref         string `json:"ref"`
	Description string `json:"description,omitempty"`
	// Status es su estado respecto a este equipo (los de las conversaciones)
	// y Note, por qué no se pudo comparar o no se toca.
	Status  string `json:"status"`
	Note    string `json:"note,omitempty"`
	Account string `json:"account,omitempty"` // la de este equipo donde está
	Scope   string `json:"scope,omitempty"`
	Space   string `json:"space,omitempty"` // el workspace donde está guardada
	// Bytes y Files: lo que ocupa su contenido.
	Bytes       int64 `json:"bytes"`
	Files       int   `json:"files"`
	RunsCode    bool  `json:"runs_code"`
	Plugin      bool  `json:"plugin"` // ejecuta código al abrir una sesión, sin usarla
	WithSecrets bool  `json:"with_secrets"`
	// Del servidor (rev 0: no está): la última versión, cuántas se guardan y
	// lo que ocupan cifradas la última y todas.
	Rev        int    `json:"rev"`
	Versions   int    `json:"versions"`
	Size       int64  `json:"size"`
	StoredSize int64  `json:"stored_size"`
	Author     string `json:"author,omitempty"`
	By         string `json:"by,omitempty"`
	PushedAt   string `json:"pushed_at,omitempty"`
	// En una vista previa: qué ejecuta, los posibles secretos (tipo y
	// recuento) y, al bajar, qué se hará y dónde.
	Code    []string `json:"code,omitempty"`
	Secrets []Secret `json:"secrets,omitempty"`
	Action  string   `json:"action,omitempty"`
	Dest    string   `json:"dest,omitempty"`
}

// ExtLines traduce las extensiones frente al servidor.
func ExtLines(ls []app.HubExtLine) []ExtLine {
	out := []ExtLine{}
	for _, l := range ls {
		out = append(out, ExtLine{Tool: string(l.Tool), Kind: string(l.Kind), Name: san(l.Name), Key: san(l.Key()), Ref: san(l.Ref()),
			Description: san(l.Description), Status: string(l.Status), Note: sanLines(l.Note), Account: l.Account, Scope: string(l.Scope), Space: l.Space,
			Bytes: l.Bytes, Files: l.Files, RunsCode: l.RunsCode, Plugin: l.Plugin, WithSecrets: l.WithSecrets, Rev: l.Rev, Versions: l.Versions,
			Size: l.Size, StoredSize: l.StoredSize, Author: memberLabel(l.Author), By: memberLabel(l.By), PushedAt: stamp(l.PushedAt),
			Code: sanAll(l.Code), Secrets: secrets(l.Secrets), Action: string(l.Action), Dest: san(l.Dest)})
	}
	return out
}

func memberLabel(m domain.Member) string {
	if m.Name == "" && m.Device == "" {
		return ""
	}
	return san(m.Label())
}

// ExtPushData es `ext push`.
type ExtPushData struct {
	Server    string    `json:"server"`
	Space     string    `json:"space"`
	Rev       int       `json:"rev"`
	Pushed    []ExtLine `json:"pushed"`
	Kept      []ExtLine `json:"kept"`    // se separaron o allí son más nuevas: no se tocaron
	Skipped   []ExtLine `json:"skipped"` // no se pueden subir
	Unchanged int       `json:"unchanged"`
	DryRun    bool      `json:"dry_run,omitempty"`
	Preview   *Preview  `json:"preview,omitempty"`
}

// ExtPush traduce Skills.Push.
func ExtPush(r *app.ExtPushResult) (ExtPushData, []Warning) {
	pv := PreviewOf(r.Preview)
	d := ExtPushData{Server: r.Server, Space: r.Space, Rev: r.Rev, Pushed: ExtLines(r.Pushed), Kept: ExtLines(r.Kept),
		Skipped: ExtLines(r.Skipped), Unchanged: r.Unchanged, DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = pv
	}
	return d, pv.Warnings
}

// ExtPullData es `ext pull`.
type ExtPullData struct {
	Server    string    `json:"server"`
	Space     string    `json:"space"`
	Rev       int       `json:"rev"`
	Installed []ExtLine `json:"installed"`
	Kept      []ExtLine `json:"kept"` // aquí son distintas: no se tocaron
	Skipped   []ExtLine `json:"skipped"`
	UpToDate  int       `json:"up_to_date"`
	BackupDir string    `json:"backup_dir,omitempty"` // lo reemplazado
	DryRun    bool      `json:"dry_run,omitempty"`
	Preview   *Preview  `json:"preview,omitempty"`
}

// ExtPull traduce Skills.Pull.
func ExtPull(r *app.ExtPullResult) (ExtPullData, []Warning) {
	pv := PreviewOf(r.Preview)
	d := ExtPullData{Server: r.Server, Space: r.Space, Rev: r.Rev, Installed: ExtLines(r.Installed), Kept: ExtLines(r.Kept),
		Skipped: ExtLines(r.Skipped), UpToDate: r.UpToDate, DryRun: r.DryRun}
	if r.Install != nil {
		d.BackupDir = san(r.Install.BackupDir)
	}
	if r.DryRun {
		d.Preview = pv
	}
	return d, append(pv.Warnings, Warnings(r.Warnings)...)
}

// ExtRemoteData es `ext pull --list` y `ext remote ls`.
type ExtRemoteData struct {
	Server     string    `json:"server"`
	Space      string    `json:"space"`
	Rev        int       `json:"rev"`
	Size       int64     `json:"size"`
	Extensions []ExtLine `json:"extensions"`
}

// ExtRemote traduce Skills.RemoteList.
func ExtRemote(r *app.HubExtList) ExtRemoteData {
	return ExtRemoteData{Server: r.Server, Space: r.Space, Rev: r.Rev, Size: r.Size, Extensions: ExtLines(r.Exts)}
}

// ExtRemoteRemoveData es `ext remote rm`.
type ExtRemoteRemoveData struct {
	Server  string    `json:"server"`
	Space   string    `json:"space"`
	Rev     int       `json:"rev"`
	Removed []ExtLine `json:"removed"` // con su estado de ahora
	Freed   int64     `json:"freed"`
	DryRun  bool      `json:"dry_run,omitempty"`
	Preview *Preview  `json:"preview,omitempty"`
}

// ExtRemoteRemove traduce Skills.RemoteRemove.
func ExtRemoteRemove(r *app.ExtRemoteRemoveResult) (ExtRemoteRemoveData, []Warning) {
	d := ExtRemoteRemoveData{Server: r.Server, Space: r.Space, Rev: r.Rev, Removed: ExtLines(r.Removed), Freed: r.Freed,
		DryRun: r.DryRun}
	if r.DryRun {
		d.Preview = PreviewOf(r.Preview)
		return d, d.Preview.Warnings
	}
	return d, Warnings(r.Warnings)
}
