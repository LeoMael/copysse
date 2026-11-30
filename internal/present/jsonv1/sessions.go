package jsonv1

import "copysse/internal/app"

// ExportChat es una conversación del archivo.
type ExportChat struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Size  int64  `json:"size"`
}

// Hidden es lo que se tapa en un archivo para otra persona: cuántos registros
// con instrucciones o memoria, cuántos datos de la cuenta, cuántos registros
// de contexto por tipo y cuántas líneas ilegibles se quitan.
type Hidden struct {
	Memory   int            `json:"memory"`
	Identity int            `json:"identity"`
	Other    map[string]int `json:"other"`
	Invalid  int            `json:"invalid"`
}

// Export es `session export`: el archivo (Size, solo ya creado) y lo que
// lleva. Con share, además lo que se tapa, los posibles secretos (nunca el
// valor) y unchecked si la herramienta no sabe taparlo.
type Export struct {
	Path            string       `json:"path"`
	Size            int64        `json:"size,omitempty"`
	Tool            string       `json:"tool"`
	Account         string       `json:"account"`
	Chats           []ExportChat `json:"chats"`
	WithMemory      bool         `json:"with_memory"`
	WithCheckpoints bool         `json:"with_checkpoints"`
	Share           bool         `json:"share"`
	Hidden          *Hidden      `json:"hidden,omitempty"`
	Unchecked       bool         `json:"unchecked,omitempty"`
	Secrets         []Secret     `json:"secrets,omitempty"`
}

// SessionExport traduce Sessions.ExportSessions; los avisos son los del plan
// y los del archivo ya escrito.
func SessionExport(r *app.ExportResult) (Export, []Warning) {
	d := exportOf(r.Preview)
	d.Path, d.Size = san(r.Bundle.Path), r.Bundle.Size
	return d, append(Warnings(r.Preview.Plan.Warnings), Warnings(r.Bundle.Warnings)...)
}

// exportPreview es la vista previa de session export (nil sin plan).
func exportPreview(pv *app.ExportPreview) *Preview {
	if pv.Plan == nil {
		return nil
	}
	e := exportOf(pv)
	return &Preview{Kind: "export", Export: &e, Warnings: Warnings(pv.Plan.Warnings)}
}

func exportOf(pv *app.ExportPreview) Export {
	out := Export{Path: san(pv.Output), Tool: string(pv.Tool), Account: san(pv.Account.Name), Chats: []ExportChat{},
		WithMemory: pv.Plan.WithMemory, WithCheckpoints: pv.Plan.WithCheckpoints, Share: pv.ForOther, Secrets: secrets(pv.Secrets)}
	for _, s := range pv.Plan.Sessions {
		out.Chats = append(out.Chats, ExportChat{ID: san(s.ID), Title: san(s.Label()), Size: s.Size})
	}
	if pv.ForOther && pv.Share != nil {
		out.Unchecked = pv.Share.Unchecked
		out.Hidden = hidden(pv.Share)
	}
	return out
}

// hidden es lo tapado (nil si la herramienta no sabe taparlo).
func hidden(st *app.ShareStats) *Hidden {
	if st.Unchecked {
		return nil
	}
	h := &Hidden{Memory: st.Memory, Identity: st.Identity, Invalid: st.Invalid, Other: map[string]int{}}
	for k, n := range st.Other {
		h.Other[san(k)] += n
	}
	return h
}
