package jsonv1

import (
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/infra/text"
)

// Extension es una fila del inventario (nunca lleva contenido ni secretos).
type Extension struct {
	Tool    string `json:"tool"`
	Account string `json:"account,omitempty"` // vacío si es del equipo o de un proyecto
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	// Key es tipo:nombre, normalizado: la referencia de las demás órdenes.
	Key         string `json:"key"`
	Origin      string `json:"origin"`
	Scope       string `json:"scope"`
	Project     string `json:"project,omitempty"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
	Path        string `json:"path,omitempty"`
	Hash        string `json:"hash,omitempty"`
	Size        int64  `json:"size"`
	// Copyable: se puede copiar y subir. Removable: ext rm la acepta.
	Copyable   bool      `json:"copyable"`
	Removable  bool      `json:"removable"`
	RunsCode   bool      `json:"runs_code"`
	Plugin     bool      `json:"plugin"` // ejecuta código al abrir una sesión, sin usarla
	HasSecrets bool      `json:"has_secrets"`
	Favorite   bool      `json:"favorite"`
	Warnings   []Warning `json:"warnings,omitempty"`
}

// ExtEnd es un extremo de una operación.
type ExtEnd struct {
	Tool    string `json:"tool"`
	Account string `json:"account,omitempty"`
}

// ExtListData es `ext list`.
type ExtListData struct {
	Tool    string      `json:"tool"`
	Account string      `json:"account"`
	Items   []Extension `json:"items"`
}

// ExtList traduce Extensions.List; favs son las favoritas.
func ExtList(l app.ExtList, favs []domain.ExtRef) (ExtListData, []Warning) {
	d := ExtListData{Tool: string(l.Tool), Account: l.Account, Items: extensions(l.Items, favKeys(favs))}
	return d, Warnings(l.Warnings)
}

func favKeys(favs []domain.ExtRef) map[string]bool {
	out := map[string]bool{}
	for _, f := range favs {
		out[f.Key()] = true
	}
	return out
}

func extensions(xs []domain.Extension, favs map[string]bool) []Extension {
	out := []Extension{}
	for _, x := range xs {
		out = append(out, extension(x, favs))
	}
	return out
}

func extension(x domain.Extension, favs map[string]bool) Extension {
	return Extension{Tool: string(x.Tool), Account: x.Account, Kind: string(x.Kind), Name: san(x.Name), Key: san(x.Key),
		Origin: string(x.Origin), Scope: string(x.Scope), Project: san(x.Project), Version: san(x.Version),
		Description: san(x.Description), Path: san(x.Path), Hash: x.Hash, Size: x.Size, Copyable: app.ExtCopyable(x),
		Removable: app.ExtRemovable(x), RunsCode: x.RunsCode, Plugin: x.Plugin, HasSecrets: x.HasSecrets, Favorite: favs[x.Key],
		Warnings: warningsOrNil(x.Warnings)}
}

func warningsOrNil(ws []domain.Warning) []Warning {
	if len(ws) == 0 {
		return nil
	}
	return Warnings(ws)
}

// ExtColumn es una columna de `ext diff`: una cuenta o, con scope machine,
// lo que comparten todas.
type ExtColumn struct {
	Tool    string `json:"tool"`
	Account string `json:"account,omitempty"`
	Scope   string `json:"scope"`
}

// ExtCell es lo que hay en una columna: same, differs, missing o info.
type ExtCell struct {
	State     string     `json:"state"`
	Extension *Extension `json:"extension,omitempty"`
}

// ExtRow es una fila de `ext diff`; cells va en el orden de las columnas.
type ExtRow struct {
	Key     string    `json:"key"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name"`
	Origin  string    `json:"origin"`
	Scope   string    `json:"scope"`
	Project string    `json:"project,omitempty"`
	Cells   []ExtCell `json:"cells"`
}

// ExtDiffData es `ext diff`.
type ExtDiffData struct {
	Columns []ExtColumn `json:"columns"`
	Rows    []ExtRow    `json:"rows"`
}

// ExtDiff traduce Extensions.Matrix.
func ExtDiff(m *app.ExtMatrix) (ExtDiffData, []Warning) {
	d := ExtDiffData{Columns: []ExtColumn{}, Rows: []ExtRow{}}
	for _, c := range m.Columns {
		d.Columns = append(d.Columns, ExtColumn{Tool: string(c.Tool), Account: c.Account, Scope: string(c.Scope)})
	}
	for _, r := range m.Rows {
		row := ExtRow{Key: san(r.Key), Kind: string(r.Kind), Name: san(r.Name), Origin: string(r.Origin), Scope: string(r.Scope),
			Project: san(r.Project), Cells: []ExtCell{}}
		for _, c := range r.Cells {
			cell := ExtCell{State: string(c.State)}
			if c.Ext != nil {
				x := extension(*c.Ext, nil)
				cell.Extension = &x
			}
			row.Cells = append(row.Cells, cell)
		}
		d.Rows = append(d.Rows, row)
	}
	return d, Warnings(m.Warnings)
}

// ExtFile es un archivo de una extensión.
type ExtFile struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	Executable bool   `json:"executable"`
	Binary     bool   `json:"binary"`
}

// ExtContent es el contenido de un archivo: texto no confiable, sin
// caracteres de control (salvo saltos de línea y tabuladores) y con los
// posibles secretos tapados.
type ExtContent struct {
	Path      string `json:"path"`
	Text      string `json:"text,omitempty"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
	Redacted  bool   `json:"redacted"`
}

// ExtShowData es `ext show`.
type ExtShowData struct {
	Extension Extension   `json:"extension"`
	Files     []ExtFile   `json:"files"`
	Content   *ExtContent `json:"content,omitempty"`
	Code      []string    `json:"code"` // qué ejecuta
	// Remote, en ext remote show: la versión vista y su estado aquí.
	Remote *ExtLine `json:"remote,omitempty"`
}

// ExtShow traduce Skills.Show.
func ExtShow(r *app.ExtDetail) (ExtShowData, []Warning) {
	d := ExtShowData{Extension: extension(r.Ext, map[string]bool{r.Ext.Key: r.Favorite}), Files: []ExtFile{}, Code: sanAll(r.Code)}
	d.Extension.Warnings = nil // van en el sobre
	for _, f := range r.Files {
		d.Files = append(d.Files, ExtFile{Path: san(f.Path), Size: f.Size, Executable: f.Executable, Binary: f.Binary})
	}
	if c := r.Content; c != nil {
		d.Content = &ExtContent{Path: san(c.Path), Text: sanText(c.Text), Binary: c.Binary, Truncated: c.Truncated, Redacted: c.Redacted}
	}
	if r.Remote != nil {
		l := ExtLines([]app.HubExtLine{*r.Remote})[0]
		d.Remote = &l
	}
	return d, Warnings(r.Warnings)
}

// ExtInspectItem es una extensión de un paquete.
type ExtInspectItem struct {
	Index       int       `json:"index"` // su número: vale como referencia
	Extension   Extension `json:"extension"`
	Files       int       `json:"files"`
	Code        []string  `json:"code"`
	SecretNames []string  `json:"secret_names,omitempty"`
}

// ExtInspectData es `ext inspect`.
type ExtInspectData struct {
	Path      string           `json:"path"`
	Tool      string           `json:"tool"`
	Host      string           `json:"host,omitempty"`
	OS        string           `json:"os,omitempty"`
	CreatedAt string           `json:"created_at,omitempty"`
	Encrypted bool             `json:"encrypted"` // trae valores secretos, cifrados
	Items     []ExtInspectItem `json:"items"`
	Show      *ExtShowData     `json:"show,omitempty"` // la elegida
}

// ExtInspect traduce Skills.Inspect.
func ExtInspect(b *app.ExtBundle) (ExtInspectData, []Warning) {
	m := b.Manifest
	d := ExtInspectData{Path: san(b.Path), Tool: san(string(m.Tool)), Host: san(m.Source.Hostname), OS: san(m.Source.OS),
		CreatedAt: stamp(m.CreatedAt), Encrypted: b.Encrypted, Items: []ExtInspectItem{}}
	for _, it := range b.Items {
		d.Items = append(d.Items, ExtInspectItem{Index: it.Index, Extension: extension(it.Ext, nil), Files: it.Files,
			Code: sanAll(it.Code), SecretNames: sanAll(it.SecretNames)})
	}
	if b.Detail != nil {
		show, _ := ExtShow(b.Detail)
		d.Show = &show
	}
	return d, Warnings(b.Warnings)
}

// sanText sanea un texto conservando los saltos de línea y los tabuladores.
func sanText(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		cells := strings.Split(l, "\t")
		for j := range cells {
			cells[j] = text.Sanitize(cells[j])
		}
		lines[i] = strings.Join(cells, "\t")
	}
	return strings.Join(lines, "\n")
}

// ExtFavorite es una favorita.
type ExtFavorite struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// ExtFavData es `ext fav`: las que hay después de la orden.
type ExtFavData struct {
	Favorites []ExtFavorite `json:"favorites"`
}

// ExtFavorites traduce las favoritas.
func ExtFavorites(refs []domain.ExtRef) ExtFavData {
	d := ExtFavData{Favorites: []ExtFavorite{}}
	for _, r := range refs {
		d.Favorites = append(d.Favorites, ExtFavorite{Key: san(r.Key()), Kind: string(r.Kind), Name: san(r.Name)})
	}
	return d
}
