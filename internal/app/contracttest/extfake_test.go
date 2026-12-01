package contracttest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
	"copysse/internal/infra/extfs"
	"copysse/internal/infra/extkit"
)

// extFake es un adaptador mínimo de extensiones sobre disco: cada skill es la
// carpeta <home>/skills/<nombre>; <home>/skills/synced/<n> es caché de la
// nube (informativa). broken inyecta un defecto concreto.
type extFake struct {
	broken string
}

var (
	_ app.ExtensionCatalog = (*extFake)(nil)
	_ app.ExtensionReader  = (*extFake)(nil)
	_ app.ExtensionWriter  = (*extFake)(nil)
)

func (f *extFake) ID() domain.ToolID                     { return domain.ToolCodex }
func (f *extFake) Detect(context.Context) (string, bool) { return "1.0", true }
func (f *extFake) Layout() app.AccountLayout             { return nil }

func (f *extFake) skillsDir(acc domain.Account) string { return filepath.Join(acc.Home, "skills") }

func (f *extFake) ListExtensions(_ context.Context, acc domain.Account, q app.ExtQuery) (app.ExtList, error) {
	if f.broken == "list-writes" {
		_ = os.WriteFile(filepath.Join(acc.Home, "cache.json"), []byte("{}"), 0o600)
	}
	ents, err := os.ReadDir(f.skillsDir(acc))
	if err != nil && !os.IsNotExist(err) {
		return app.ExtList{}, fmt.Errorf("leer skills: %w", err)
	}
	var out app.ExtList
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if e.Name() == "synced" {
			out.Items = append(out.Items, f.syncedRows(acc, q)...)
			continue
		}
		out.Items = append(out.Items, f.skillRow(acc, e.Name()))
	}
	sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].Key < out.Items[j].Key })
	return out, nil
}

func (f *extFake) skillRow(acc domain.Account, name string) domain.Extension {
	files, _, _ := extfs.ReadTree(filepath.Join(f.skillsDir(acc), name), extfs.Limits{})
	e := domain.Extension{Tool: f.ID(), Account: acc.Name, Kind: domain.ExtSkill, Name: name,
		Key: domain.ExtKey(domain.ExtSkill, name), Origin: domain.OriginUser, Scope: domain.ScopeAccount,
		Hash: extkit.HashTree(files), Transfer: domain.TransferFiles, RunsCode: name == "runner", HasSecrets: name == "secretive"}
	switch f.broken {
	case "list-badkey":
		e.Key = name
	case "list-scope":
		e.Account = ""
	case "list-hash":
		e.Hash = "no-es-el-hash"
	}
	return e
}

func (f *extFake) syncedRows(acc domain.Account, q app.ExtQuery) []domain.Extension {
	if !q.IncludeInfoOnly && f.broken != "list-info-default" {
		return nil
	}
	ents, _ := os.ReadDir(filepath.Join(f.skillsDir(acc), "synced"))
	var rows []domain.Extension
	for _, e := range ents {
		row := domain.Extension{Tool: f.ID(), Account: acc.Name, Kind: domain.ExtSkill, Name: e.Name(),
			Key: domain.ExtKey(domain.ExtSkill, e.Name()), Origin: domain.OriginSynced, Scope: domain.ScopeAccount,
			Transfer: domain.TransferInfo}
		if f.broken == "list-synced-files" {
			row.Transfer = domain.TransferFiles
		}
		rows = append(rows, row)
	}
	return rows
}

func (f *extFake) ReadExtensions(_ context.Context, acc domain.Account, refs []domain.ExtRef) ([]domain.ExtPayload, []domain.Warning, error) {
	if f.broken == "read-writes" {
		_ = os.WriteFile(filepath.Join(acc.Home, "leido"), []byte("x"), 0o600)
	}
	var out []domain.ExtPayload
	for _, r := range refs {
		if r.Scope != "" && r.Scope != domain.ScopeAccount && f.broken != "read-scope" {
			return nil, nil, fmt.Errorf("%s no es de alcance %s", r.Name, r.Scope)
		}
		files, _, err := extfs.ReadTree(filepath.Join(f.skillsDir(acc), r.Name), extfs.Limits{})
		if err != nil {
			if f.broken == "read-missing-ok" {
				out = append(out, domain.ExtPayload{Ext: domain.Extension{Kind: r.Kind, Name: r.Name, Key: r.Key()}})
				continue
			}
			return nil, nil, fmt.Errorf("leer %s: %w", r.Name, err)
		}
		if f.broken == "read-ephemeral" {
			files = append(files, domain.PayloadFile{Path: ".DS_Store", Data: []byte("x")})
		}
		out = append(out, domain.ExtPayload{Ext: f.skillRow(acc, r.Name), Files: files})
	}
	return out, nil, nil
}

func (f *extFake) PlanExtensionInstall(_ context.Context, acc domain.Account, ps []domain.ExtPayload, _ app.ExtInstallRequest) (*app.ExtInstallPlan, error) {
	if f.broken == "plan-writes" {
		_ = os.MkdirAll(acc.Home, 0o700)
		_ = os.WriteFile(filepath.Join(acc.Home, "basura"), []byte("x"), 0o600)
	}
	plan := &app.ExtInstallPlan{}
	for _, p := range ps {
		if err := f.planOne(acc, p, plan); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

func (f *extFake) planOne(acc domain.Account, p domain.ExtPayload, plan *app.ExtInstallPlan) error {
	name := p.Ext.Name
	if f.broken != "plan-unvalidated" {
		if err := extkit.ValidName(name); err != nil {
			return fmt.Errorf("instalar %q: %w", name, err)
		}
		for _, file := range p.Files {
			if err := extkit.ValidRelPath(file.Path); err != nil {
				return fmt.Errorf("instalar %q: %w", name, err)
			}
		}
	}
	for _, file := range p.Files {
		dst := filepath.Join(f.skillsDir(acc), name, filepath.FromSlash(file.Path))
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{Dst: dst, Data: append([]byte{}, file.Data...),
			Perm: 0o644, Policy: fsplan.KeepExisting})
	}
	f.addExtras(acc, p, plan)
	return nil
}

// addExtras rellena el resumen, los avisos y las confirmaciones, e inyecta
// los defectos de plan.
func (f *extFake) addExtras(acc domain.Account, p domain.ExtPayload, plan *app.ExtInstallPlan) {
	if f.broken != "plan-no-summary" {
		plan.Summary.Items = append(plan.Summary.Items, app.ExtInstallItem{Key: p.Ext.Key, Kind: p.Ext.Kind,
			Name: p.Ext.Name, Dest: filepath.Join(f.skillsDir(acc), p.Ext.Name), Action: app.ExtInstall})
	}
	if p.Ext.RunsCode && f.broken != "plan-no-confirm" {
		plan.Confirmations = append(plan.Confirmations, domain.Confirmation{ID: domain.ConfirmRunsCode, Text: "ejecuta código", Danger: true})
	}
	if p.Ext.HasSecrets && f.broken != "plan-no-secret-warn" {
		plan.Warnings = append(plan.Warnings, domain.Warning{Code: domain.WarnSecrets, Text: "lleva secretos"})
	}
	switch f.broken {
	case "plan-outside":
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{Dst: filepath.Join(filepath.Dir(acc.Home), "fuera"), Data: []byte("x")})
	case "plan-reads-disk":
		plan.Install.Ops = append(plan.Install.Ops, fsplan.Put{Dst: filepath.Join(acc.Home, "copia"), Src: filepath.Join(acc.Home, "x")})
	case "plan-duplicate":
		plan.Install.Ops = append(plan.Install.Ops, plan.Install.Ops[0])
	}
}

// newExtFake prepara un adaptador (correcto o con defecto) con tres skills
// (alpha, runner con RunsCode, secretive con HasSecrets) y una skill synced.
func newExtFake(broken string) NewExtToolFunc {
	return func(t testing.TB) (app.Tool, domain.Account, ExtFixture) {
		base := t.TempDir()
		acc := domain.Account{Tool: domain.ToolCodex, Name: domain.DefaultAccount, Home: filepath.Join(base, "home")}
		for _, n := range []string{"alpha", "runner", "secretive"} {
			mustWrite(t, filepath.Join(acc.Home, "skills", n, "SKILL.md"), "---\nname: "+n+"\n---\n")
			mustWrite(t, filepath.Join(acc.Home, "skills", n, "scripts", "run.sh"), "echo hi")
		}
		mustWrite(t, filepath.Join(acc.Home, "skills", "synced", "cloud", "SKILL.md"), "x")
		fx := ExtFixture{Keys: []string{"skill:alpha", "skill:runner", "skill:secretive"},
			NewTarget: func(t testing.TB) domain.Account {
				return domain.Account{Tool: domain.ToolCodex, Name: "destino", Home: filepath.Join(t.TempDir(), "dest")}
			}}
		return &extFake{broken: broken}, acc, fx
	}
}

func mustWrite(t testing.TB, p, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}
