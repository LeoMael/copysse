package codex

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"copysse/internal/app"
	"copysse/internal/domain"
	"copysse/internal/fsplan"
)

// extEnv es una cuenta de Codex aislada con su ~/.agents/skills y un proyecto.
type extEnv struct {
	base    string
	tool    *Tool
	acc     domain.Account
	shared  string // ~/.agents/skills
	project string
}

func newExtEnv(t testing.TB) extEnv {
	t.Helper()
	base := env(t)
	home := filepath.Join(base, "home")
	mkdir(t, filepath.Join(base, "codex"))
	return extEnv{
		base: base, tool: &Tool{UserHome: home}, acc: account(domain.DefaultAccount, filepath.Join(base, "codex")),
		shared: filepath.Join(home, ".agents", "skills"), project: filepath.Join(base, "proy"),
	}
}

// skillMd arma un SKILL.md con name y description.
func skillMd(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\ncuerpo de " + name + "\n"
}

// putSkill escribe una skill mínima en root/<dir>.
func putSkill(t testing.TB, root, dir, name string) {
	t.Helper()
	write(t, filepath.Join(root, dir, "SKILL.md"), skillMd(name, "hace "+name))
}

func (e extEnv) list(t testing.TB, q app.ExtQuery) app.ExtList {
	t.Helper()
	l, err := e.tool.ListExtensions(t.Context(), e.acc, q)
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	return l
}

func (e extEnv) plan(t testing.TB, req app.ExtInstallRequest, ps ...domain.ExtPayload) *app.ExtInstallPlan {
	t.Helper()
	p, err := e.tool.PlanExtensionInstall(t.Context(), e.acc, ps, req)
	if err != nil {
		t.Fatalf("PlanExtensionInstall: %v", err)
	}
	return p
}

// skillPayload es una skill canónica con los archivos dados (ruta -> contenido).
func skillPayload(tool domain.ToolID, name string, files map[string]string) domain.ExtPayload {
	return payloadOf(tool, domain.ExtSkill, name, files)
}

func payloadOf(tool domain.ToolID, kind domain.ExtKind, name string, files map[string]string) domain.ExtPayload {
	var fs []domain.PayloadFile
	for p, d := range files {
		mode := uint32(0o644)
		if strings.HasPrefix(p, "scripts/") {
			mode = 0o755
		}
		fs = append(fs, domain.PayloadFile{Path: p, Mode: mode, Data: []byte(d)})
	}
	return domain.ExtPayload{Files: fs, Ext: domain.Extension{Tool: tool, Kind: kind, Name: name,
		Key: domain.ExtKey(kind, name), Origin: domain.OriginUser, Transfer: domain.TransferFiles}}
}

func claudeCommand(name, content string) domain.ExtPayload {
	return payloadOf(domain.ToolClaude, domain.ExtCommand, name, map[string]string{name + ".md": content})
}

func item(t testing.TB, plan *app.ExtInstallPlan, key string) app.ExtInstallItem {
	t.Helper()
	for _, it := range plan.Summary.Items {
		if it.Key == key {
			return it
		}
	}
	t.Fatalf("el resumen no tiene %s: %+v", key, plan.Summary.Items)
	return app.ExtInstallItem{}
}

func hasWarn(ws []domain.Warning, code, contains string) bool {
	for _, w := range ws {
		if w.Code == code && strings.Contains(w.Text, contains) {
			return true
		}
	}
	return false
}

func findExt(items []domain.Extension, key string, scope domain.ExtScope) (domain.Extension, bool) {
	for _, e := range items {
		if e.Key == key && e.Scope == scope {
			return e, true
		}
	}
	return domain.Extension{}, false
}

// applyExt ejecuta un plan como lo haría el instalador, solo con Put y
// MoveToBackup (lo único que usa este adaptador), respetando KeepExisting.
func applyExt(t testing.TB, plan *app.ExtInstallPlan) {
	t.Helper()
	for _, op := range plan.Install.Ops {
		switch o := op.(type) {
		case fsplan.Put:
			if o.Data == nil {
				t.Fatalf("Put sin contenido en línea: %s", o.Dst)
			}
			if _, err := os.Lstat(o.Dst); err == nil && o.Policy == fsplan.KeepExisting {
				continue
			}
			mkdir(t, filepath.Dir(o.Dst))
			if err := os.WriteFile(o.Dst, o.Data, o.Perm); err != nil {
				t.Fatal(err)
			}
		case fsplan.MoveToBackup:
			if err := os.Remove(o.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
		default:
			t.Fatalf("operación inesperada %T", op)
		}
	}
}

func putOps(plan *app.ExtInstallPlan) []fsplan.Put {
	var out []fsplan.Put
	for _, op := range plan.Install.Ops {
		if p, ok := op.(fsplan.Put); ok {
			out = append(out, p)
		}
	}
	return out
}

func dsts(plan *app.ExtInstallPlan) []string {
	var out []string
	for _, op := range plan.Install.Ops {
		switch o := op.(type) {
		case fsplan.Put:
			out = append(out, o.Dst)
		case fsplan.MoveToBackup:
			out = append(out, o.Path)
		}
	}
	return out
}
