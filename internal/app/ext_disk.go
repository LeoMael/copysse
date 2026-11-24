package app

// Formato en disco del índice de un paquete de extensiones
// (extensions.json). Los nombres JSON no deben cambiar: los paquetes ya
// creados tienen que seguir abriéndose.

import "copysse/internal/domain"

const extIndexFormat = 1

type diskExtIndex struct {
	Format     int       `json:"format"`
	Extensions []diskExt `json:"extensions"`
}

type diskWarning struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// diskExtFile es un archivo de la extensión: su ruta relativa y modo, y
// dónde está su contenido dentro del paquete.
type diskExtFile struct {
	Path string `json:"path"`
	Mode uint32 `json:"mode"`
	Blob string `json:"blob"`
}

type diskMCP struct {
	Name      string            `json:"name"`
	Transport string            `json:"transport"`
	Command   string            `json:"command,omitempty"`
	Args      []string          `json:"args,omitempty"`
	Env       map[string]string `json:"env,omitempty"`
	Cwd       string            `json:"cwd,omitempty"`
	URL       string            `json:"url,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Disabled  bool              `json:"disabled,omitempty"`
	Extra     map[string]any    `json:"extra,omitempty"`
}

type diskPlugin struct {
	ID          string `json:"id"`
	Marketplace string `json:"marketplace,omitempty"`
	Source      string `json:"source,omitempty"`
	Version     string `json:"version,omitempty"`
	SHA         string `json:"sha,omitempty"`
	Scope       string `json:"scope,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// diskExt es una extensión del paquete: la fila del inventario y su
// contenido (archivos, MCP o plugin). SecretNames son las variables con
// secreto, también cuando el paquete no lleva sus valores.
type diskExt struct {
	Tool        string        `json:"tool"`
	Account     string        `json:"account,omitempty"`
	Kind        string        `json:"kind"`
	Name        string        `json:"name"`
	Origin      string        `json:"origin"`
	Scope       string        `json:"scope"`
	Project     string        `json:"project,omitempty"`
	Version     string        `json:"version,omitempty"`
	Hash        string        `json:"hash,omitempty"`
	Description string        `json:"description,omitempty"`
	Path        string        `json:"path,omitempty"`
	Transfer    string        `json:"transfer"`
	HasSecrets  bool          `json:"has_secrets,omitempty"`
	RunsCode    bool          `json:"runs_code,omitempty"`
	Warnings    []diskWarning `json:"warnings,omitempty"`
	Files       []diskExtFile `json:"files,omitempty"`
	MCP         *diskMCP      `json:"mcp,omitempty"`
	Plugin      *diskPlugin   `json:"plugin,omitempty"`
	SecretNames []string      `json:"secret_names,omitempty"`
}

func extToDisk(e domain.Extension) diskExt {
	d := diskExt{Tool: string(e.Tool), Account: e.Account, Kind: string(e.Kind), Name: e.Name,
		Origin: string(e.Origin), Scope: string(e.Scope), Project: e.Project, Version: e.Version, Hash: e.Hash,
		Description: e.Description, Path: e.Path, Transfer: string(e.Transfer), HasSecrets: e.HasSecrets, RunsCode: e.RunsCode}
	for _, w := range e.Warnings {
		d.Warnings = append(d.Warnings, diskWarning{Code: w.Code, Text: w.Text})
	}
	return d
}

func extFromDisk(d diskExt) domain.Extension {
	e := domain.Extension{Tool: domain.ToolID(d.Tool), Account: d.Account, Kind: domain.ExtKind(d.Kind), Name: d.Name,
		Origin: domain.ExtOrigin(d.Origin), Scope: domain.ExtScope(d.Scope), Project: d.Project, Version: d.Version,
		Hash: d.Hash, Description: d.Description, Path: d.Path, Transfer: domain.TransferMode(d.Transfer),
		HasSecrets: d.HasSecrets, RunsCode: d.RunsCode}
	e.Key = domain.ExtKey(e.Kind, e.Name)
	for _, w := range d.Warnings {
		e.Warnings = append(e.Warnings, domain.Warning{Code: w.Code, Text: w.Text})
	}
	return e
}

func mcpToDisk(m *domain.MCPServer) *diskMCP {
	if m == nil {
		return nil
	}
	return &diskMCP{Name: m.Name, Transport: string(m.Transport), Command: m.Command, Args: m.Args, Env: m.Env,
		Cwd: m.Cwd, URL: m.URL, Headers: m.Headers, Disabled: m.Disabled, Extra: m.Extra}
}

func mcpFromDisk(d *diskMCP) *domain.MCPServer {
	if d == nil {
		return nil
	}
	return &domain.MCPServer{Name: d.Name, Transport: domain.MCPTransport(d.Transport), Command: d.Command, Args: d.Args,
		Env: d.Env, Cwd: d.Cwd, URL: d.URL, Headers: d.Headers, Disabled: d.Disabled, Extra: d.Extra}
}

func pluginToDisk(p *domain.PluginRef) *diskPlugin {
	if p == nil {
		return nil
	}
	return &diskPlugin{ID: p.ID, Marketplace: p.Marketplace, Source: p.Source, Version: p.Version, SHA: p.SHA,
		Scope: p.Scope, Enabled: p.Enabled}
}

func pluginFromDisk(d *diskPlugin) *domain.PluginRef {
	if d == nil {
		return nil
	}
	return &domain.PluginRef{ID: d.ID, Marketplace: d.Marketplace, Source: d.Source, Version: d.Version, SHA: d.SHA,
		Scope: d.Scope, Enabled: d.Enabled}
}
