package exttest

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// PlanCall es una llamada a PlanExtensionInstall.
type PlanCall struct {
	Account  domain.Account
	Payloads []domain.ExtPayload
	Req      app.ExtInstallRequest
}

// Tool es una herramienta de pruebas con catálogo, lector y escritor de
// extensiones sobre Accounts (el contenido de cada cuenta, por nombre).
type Tool struct {
	Name    domain.ToolID
	Version string
	// Accounts es el contenido de cada cuenta por nombre.
	Accounts map[string][]domain.ExtPayload
	// Unsupported son los tipos que el escritor no admite.
	Unsupported map[domain.ExtKind]bool
	// Machine son los tipos que el escritor instala con alcance machine.
	Machine map[domain.ExtKind]bool
	// OmitRunsCodeAsk hace que el escritor NO pida ConfirmRunsCode (un
	// adaptador defectuoso: app debe pedirla igualmente).
	OmitRunsCodeAsk bool
	// Lossy hace que el escritor avise de pérdidas en cada extensión.
	Lossy bool
	// ListErr, ReadErr y PlanErr hacen fallar cada puerto.
	ListErr, ReadErr, PlanErr error

	Listed  []app.ExtQuery
	Read    [][]domain.ExtRef
	Planned []PlanCall
}

// New crea una herramienta con ese ID y versión 1.0.
func New(id domain.ToolID) *Tool {
	return &Tool{Name: id, Version: "1.0", Accounts: map[string][]domain.ExtPayload{}}
}

var (
	_ app.Tool             = (*Tool)(nil)
	_ app.ExtensionCatalog = (*Tool)(nil)
	_ app.ExtensionReader  = (*Tool)(nil)
	_ app.ExtensionWriter  = (*Tool)(nil)
)

// ID es la herramienta.
func (t *Tool) ID() domain.ToolID { return t.Name }

// Detect da la versión.
func (t *Tool) Detect(context.Context) (string, bool) { return t.Version, true }

// Layout es nil: no hay cuentas con carpeta propia.
func (t *Tool) Layout() app.AccountLayout { return nil }

// Skill es una skill de usuario de una cuenta, con un SKILL.md y data.
func Skill(name, data string) domain.ExtPayload {
	e := domain.Extension{Kind: domain.ExtSkill, Name: name, Key: domain.ExtKey(domain.ExtSkill, name),
		Origin: domain.OriginUser, Scope: domain.ScopeAccount, Transfer: domain.TransferFiles, Hash: "h-" + data}
	return domain.ExtPayload{Ext: e, Files: []domain.PayloadFile{{Path: "SKILL.md", Mode: 0o644, Data: []byte(data)}}}
}

// MCP es un servidor MCP stdio de usuario.
func MCP(name, command string, secrets ...domain.SecretRef) domain.ExtPayload {
	e := domain.Extension{Kind: domain.ExtMCP, Name: name, Key: domain.ExtKey(domain.ExtMCP, name),
		Origin: domain.OriginUser, Scope: domain.ScopeAccount, Transfer: domain.TransferMerge, RunsCode: true,
		HasSecrets: len(secrets) > 0, Hash: "mcp-" + command}
	srv := &domain.MCPServer{Name: name, Transport: domain.MCPStdio, Command: command, Args: []string{"--serve"}}
	return domain.ExtPayload{Ext: e, MCP: srv, Secrets: secrets}
}

// ListExtensions devuelve las filas de la cuenta.
func (t *Tool) ListExtensions(_ context.Context, acc domain.Account, q app.ExtQuery) (app.ExtList, error) {
	t.Listed = append(t.Listed, q)
	if t.ListErr != nil {
		return app.ExtList{}, t.ListErr
	}
	var out app.ExtList
	for _, p := range t.Accounts[acc.Name] {
		e := p.Ext
		e.Tool, e.Account = t.Name, acc.Name
		if e.Scope == domain.ScopeMachine {
			e.Account = ""
		}
		out.Items = append(out.Items, e)
	}
	return out, nil
}

// ReadExtensions devuelve las cargas pedidas.
func (t *Tool) ReadExtensions(_ context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	t.Read = append(t.Read, refs)
	if t.ReadErr != nil {
		return nil, nil, t.ReadErr
	}
	var out []domain.ExtPayload
	for _, r := range refs {
		p, ok := t.findRef(acc.Name, r)
		if !ok {
			return nil, nil, fmt.Errorf("no existe %s", r.Key())
		}
		out = append(out, p)
	}
	return out, nil, nil
}

// findRef es find, en el alcance de la referencia si lo dice.
func (t *Tool) findRef(account string, r domain.ExtRef) (domain.ExtPayload, bool) {
	for _, p := range t.Accounts[account] {
		if p.Ext.Key == r.Key() && (r.Scope == "" || p.Ext.Scope == r.Scope) {
			return p, true
		}
	}
	return domain.ExtPayload{}, false
}

func (t *Tool) find(account, key string) (domain.ExtPayload, bool) {
	for _, p := range t.Accounts[account] {
		if p.Ext.Key == key {
			return p, true
		}
	}
	return domain.ExtPayload{}, false
}

// PlanExtensionInstall planifica como un escritor correcto: instala lo
// nuevo, omite lo idéntico, conserva lo distinto (o lo reemplaza con
// Replace), rechaza los tipos de Unsupported y pide ejecutar código.
func (t *Tool) PlanExtensionInstall(_ context.Context, acc domain.Account, ps []domain.ExtPayload, req app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	t.Planned = append(t.Planned, PlanCall{Account: acc, Payloads: ps, Req: req})
	if t.PlanErr != nil {
		return nil, t.PlanErr
	}
	plan := &app.ExtInstallPlan{}
	for _, p := range ps {
		it := t.item(acc, p, req)
		plan.Summary.Items = append(plan.Summary.Items, it)
		if it.Action == app.ExtInstall || it.Action == app.ExtReplace {
			plan.Install.Ops = append(plan.Install.Ops, t.ops(acc, p, it.Action)...)
			t.addNotices(plan, p)
		}
		if t.Lossy {
			plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnLossy, Text: p.Ext.Name + ": se pierde un dato"})
		}
	}
	return plan, nil
}

func (t *Tool) item(acc domain.Account, p domain.ExtPayload, req app.ExtInstallRequest) app.ExtInstallItem {
	it := app.ExtInstallItem{Key: p.Ext.Key, Kind: p.Ext.Kind, Name: p.Ext.Name, Action: app.ExtInstall,
		Dest: filepath.Join(acc.Home, string(p.Ext.Kind), p.Ext.Name)}
	if t.Machine[p.Ext.Kind] {
		it.Scope = domain.ScopeMachine
	}
	old, exists := t.find(acc.Name, p.Ext.Key)
	switch {
	case t.Unsupported[p.Ext.Kind]:
		it.Action, it.Dest, it.Reason = app.ExtUnsupported, "", "el destino no admite "+string(p.Ext.Kind)
	case exists && old.Ext.Hash == p.Ext.Hash:
		it.Action, it.Reason = app.ExtSame, "ya está igual"
	case exists && req.Replace:
		it.Action = app.ExtReplace
	case exists:
		it.Action, it.Reason = app.ExtKeep, "ya existe distinta"
	}
	return it
}

// ops son los Put en línea de una extensión (un MCP, un JSON de su servidor).
func (t *Tool) ops(acc domain.Account, p domain.ExtPayload, a app.ExtInstallAction) []fsplan.Op {
	pol := fsplan.KeepExisting
	if a == app.ExtReplace {
		pol = fsplan.Replace
	}
	base := filepath.Join(acc.Home, string(p.Ext.Kind), p.Ext.Name)
	if p.MCP != nil {
		body := p.MCP.Command + " " + strings.Join(p.MCP.Args, " ")
		return []fsplan.Op{fsplan.Put{Dst: base + ".json", Data: []byte(body), Perm: 0o600, Policy: pol}}
	}
	var out []fsplan.Op
	for _, f := range p.Files {
		out = append(out, fsplan.Put{Dst: filepath.Join(base, filepath.FromSlash(f.Path)),
			Data: append([]byte{}, f.Data...), Perm: 0o644, Policy: pol})
	}
	return out
}

func (t *Tool) addNotices(plan *app.ExtInstallPlan, p domain.ExtPayload) {
	if p.Ext.RunsCode && !t.OmitRunsCodeAsk {
		plan.Confirmations = append(plan.Confirmations, domain.Confirmation{ID: domain.ConfirmRunsCode, Danger: true,
			Text: p.Ext.Name + " ejecuta código"})
	}
	if p.Ext.HasSecrets {
		plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnSecrets, Text: p.Ext.Name + " lleva secretos"})
	}
}
